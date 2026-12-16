package raycastproto

import (
	"runtime"
	"sync"
)

// Snapshot is the initial state a worker extracts before handing control to
// the UI.
type Snapshot struct {
	Items         []Mon
	Layout        Layout
	Filters       []Filter
	FilterHandler string
}

// Worker owns a QuickJS context on one goroutine. Every Extension method
// runs there, so the UI thread never touches QuickJS.
type Worker struct {
	jobs chan func(*Extension)
	done chan struct{}
	once sync.Once
}

// Start loads the extension command on a new QuickJS worker and reports its
// initial snapshot through onReady.
func Start(dir, command string, onReady func(*Extension, Snapshot, error)) *Worker {
	w := &Worker{jobs: make(chan func(*Extension)), done: make(chan struct{})}
	go func() {
		runtime.LockOSThread()
		ext, err := NewExtension(dir, command)
		var snap Snapshot
		if err == nil {
			snap.Items, err = ext.Items()
		}
		if err == nil {
			snap.Layout = ext.Layout()
			snap.Filters, snap.FilterHandler = ext.Filters()
		}
		onReady(ext, snap, err)
		if err != nil {
			return
		}
		for {
			select {
			case <-w.done:
				return
			case job := <-w.jobs:
				if job != nil {
					job(ext)
				}
			}
		}
	}()
	return w
}

// Do queues work on the extension's thread. It returns false when the worker
// has been closed.
func (w *Worker) Do(job func(*Extension)) bool {
	if w == nil {
		return false
	}
	select {
	case <-w.done:
		return false
	default:
	}
	select {
	case w.jobs <- job:
		return true
	case <-w.done:
		return false
	}
}

// Close stops the worker once its current job finishes. It is safe to call
// more than once or on a nil Worker.
func (w *Worker) Close() {
	if w == nil {
		return
	}
	w.once.Do(func() { close(w.done) })
}
