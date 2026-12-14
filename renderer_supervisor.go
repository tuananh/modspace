package main

import (
	"errors"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
)

// Environment markers between the supervising process and the app it runs.
// The supervisor sets them; only the fallback notice is meant for the app.
const (
	rendererChildMarker    = "MODSPACE_RENDERER_CHILD"
	rendererFallbackMarker = "MODSPACE_RENDERER_FALLBACK"
	rendererReadyFD        = "MODSPACE_READY_FD"
)

// rendererStartupTimeout is how long a GPU run may take to draw its first
// frame before it is taken as stuck and retried on the CPU.
const rendererStartupTimeout = 20 * time.Second

var (
	rendererChild    atomic.Pointer[os.Process]
	rendererStopping atomic.Bool
)

// superviseRenderer runs the program again as a child when GPU rendering is
// selected, and once more on the CPU when that child fails before it draws
// its first frame. A Vulkan driver that crashes or a renderer that cannot
// start otherwise leaves the palette blank, with no way for the app to see
// it from inside the run that failed.
//
// The child reports its first frame by writing a byte to the ready pipe
// (rendererReadyFD). A child that exits unsuccessfully, or draws nothing
// for rendererStartupTimeout, without doing that is retried on the CPU. The
// CPU choice is saved, so later launches do not fail the same way again. A
// clean exit, as a second modspace that handed its command line over, is
// not a failure.
//
// It reports whether it supervised, and the status the process should exit
// with.
func superviseRenderer(path string) (int, bool) {
	if !rendererSupervisionWanted(loadConfig(path), os.Getenv) {
		return 0, false
	}
	exe, err := os.Executable()
	if err != nil {
		return 0, false
	}
	forwardRendererSignals()
	if rendererStopping.Load() {
		return 0, true
	}
	args := processArgs()
	status, ready, err := runRendererChild(exe, args, false, rendererStartupTimeout)
	if err != nil {
		log.Printf("modspace: could not start the GPU renderer: %v", err)
		return 1, true
	}
	if ready || status == 0 || rendererStopping.Load() {
		return status, true
	}
	log.Printf("modspace: GPU rendering failed; falling back to the CPU renderer")
	cfg := loadConfig(path)
	cfg.Renderer = rendererCPU
	if err := cfg.save(); err != nil {
		log.Printf("modspace: could not save the CPU renderer: %v", err)
	}
	status, _, err = runRendererChild(exe, args, true, 0)
	if err != nil {
		log.Printf("modspace: could not start the CPU renderer: %v", err)
		return 1, true
	}
	return status, true
}

// rendererSupervisionWanted reports whether this launch should run under the
// renderer supervisor: the app selected the GPU renderer, the user did not
// choose a renderer for GTK, and this is not already a supervised child.
func rendererSupervisionWanted(cfg *config, getenv func(string) string) bool {
	if parseRenderer(cfg.Renderer) != rendererGPU {
		return false
	}
	if getenv(rendererChildMarker) != "" || getenv("MYGO_GPU") == "0" {
		return false
	}
	// GTK's own choice wins over MYGO_GPU, so a CPU retry would change
	// nothing the user asked for.
	return getenv("GSK_RENDERER") == "" && getenv("GDK_DISABLE") == "" && getenv("GDK_DEBUG") == ""
}

// processArgs returns the arguments this process was started with, read from
// /proc/self/cmdline rather than os.Args: mygo takes --mygo-opened-at-login
// out of os.Args before main, and the supervised child must get it again or
// it would show the palette when the session starts.
func processArgs() []string {
	data, err := os.ReadFile("/proc/self/cmdline")
	if err != nil {
		return os.Args[1:]
	}
	args := splitNulArgs(data)
	if len(args) == 0 {
		return os.Args[1:]
	}
	return args[1:]
}

func splitNulArgs(data []byte) []string {
	s := strings.TrimRight(string(data), "\x00")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\x00")
}

// runRendererChild starts the app again with the renderer markers set, and
// waits for it: for the ready byte of its first frame, or its exit.
func runRendererChild(exe string, args []string, cpu bool, readyTimeout time.Duration) (status int, ready bool, err error) {
	r, w, err := os.Pipe()
	if err != nil {
		return 1, false, err
	}
	cmd := exec.Command(exe, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	cmd.ExtraFiles = []*os.File{w}
	cmd.Env = rendererChildEnv(os.Environ(), cpu, 3)
	if err := cmd.Start(); err != nil {
		r.Close()
		w.Close()
		return 1, false, err
	}
	w.Close()
	rendererChild.Store(cmd.Process)
	defer rendererChild.Store(nil)

	readyCh := make(chan bool, 1)
	go func() {
		buf := make([]byte, 1)
		n, _ := r.Read(buf)
		r.Close()
		readyCh <- n == 1
	}()
	waitCh := make(chan error, 1)
	go func() { waitCh <- cmd.Wait() }()

	var (
		timeout <-chan time.Time
		timer   *time.Timer
	)
	if readyTimeout > 0 {
		timer = time.NewTimer(readyTimeout)
		timeout = timer.C
	}
	stopTimer := func() {
		if timer != nil {
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			timer = nil
			timeout = nil
		}
	}
	for {
		select {
		case ok := <-readyCh:
			ready = ready || ok
			if ready {
				stopTimer()
			}
		case err := <-waitCh:
			if !ready {
				// The byte may be in the pipe before the exit is seen.
				select {
				case ok := <-readyCh:
					ready = ok
				case <-time.After(100 * time.Millisecond):
				}
			}
			stopTimer()
			return exitStatus(err), ready, nil
		case <-timeout:
			timeout = nil
			_ = cmd.Process.Kill()
			err := <-waitCh
			return exitStatus(err), false, nil
		}
	}
}

// signalRendererReady tells the supervising parent that the palette drew its
// first frame, so a GPU run that came this far is not retried on the CPU.
func signalRendererReady() {
	fd, err := strconv.Atoi(os.Getenv(rendererReadyFD))
	if err != nil || fd <= 0 {
		return
	}
	f := os.NewFile(uintptr(fd), "modspace-ready")
	if f == nil {
		return
	}
	_, _ = f.Write([]byte{1})
	_ = f.Close()
}

// forwardRendererSignals passes a stop request on to the child, so stopping
// the supervisor stops the app, and records that the exit it causes is not
// a renderer failure to retry.
func forwardRendererSignals() {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	go func() {
		for sig := range ch {
			rendererStopping.Store(true)
			if p := rendererChild.Load(); p != nil {
				_ = p.Signal(sig)
			}
		}
	}()
}

// rendererChildMarker builds the child's environment: the parent's with the
// supervisor's markers, and with the CPU forced for the retry. Values the
// parent had for those keys are replaced, not duplicated.
func rendererChildEnv(base []string, cpu bool, readyFD int) []string {
	env := replaceEnv(base, rendererChildMarker, "1")
	env = replaceEnv(env, rendererReadyFD, strconv.Itoa(readyFD))
	if cpu {
		env = replaceEnv(env, "MYGO_GPU", "0")
		env = replaceEnv(env, rendererFallbackMarker, "1")
	}
	return env
}

func replaceEnv(env []string, key, value string) []string {
	prefix := key + "="
	out := make([]string, 0, len(env)+1)
	for _, kv := range env {
		if !strings.HasPrefix(kv, prefix) {
			out = append(out, kv)
		}
	}
	return append(out, prefix+value)
}

// exitStatus is the exit status a process that ended with err left: its own
// code, 128+signal when a signal ended it, or 1 for other errors.
func exitStatus(err error) int {
	if err == nil {
		return 0
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		if ws, ok := ee.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
			return 128 + int(ws.Signal())
		}
		if code := ee.ExitCode(); code >= 0 {
			return code
		}
	}
	return 1
}
