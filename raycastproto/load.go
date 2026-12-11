// Package raycastproto is an uncommitted prototype that runs a prebuilt
// Raycast CommonJS command in QuickJS and keeps the session alive for
// actions and navigation.
package raycastproto

import (
	"bytes"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/buke/quickjs-go"
)

//go:embed runtime.js
var runtimeJS []byte

//go:embed pokedex.js
var pokedexJS []byte

type Action struct {
	Title   string
	Section string
	Handler string
}

type Filter struct {
	Title string
	Value string
}

type MetadataTag struct {
	Text  string
	Color string
	Icon  string
}

type MetadataItem struct {
	Kind   string // link, label, tags, separator
	Title  string
	Text   string
	Target string
	Icon   string
	Tags   []MetadataTag
}

type Layout struct {
	Kind             string
	Columns          int
	Placeholder      string
	Filtering        bool
	ShowingDetail    bool
	SelectionHandler string
}

type DetailData struct {
	Markdown string
	Title    string
	Metadata []MetadataItem
	Actions  []Action
}

type Mon struct {
	ID             int
	Key            string
	ItemID         string
	Name           string
	Num            string
	Image          string
	Generation     string
	Actions        []Action
	Detail         []MetadataItem
	DetailMarkdown string
}

type timer struct {
	deadline time.Time
	repeat   time.Duration
}

type Extension struct {
	ctx        *quickjs.Context
	tiny       *quickjs.Value
	session    string
	timers     map[string]*timer
	rendered   string
	renderedAt time.Time
	failure    string
	pending    atomic.Int32
	lastHost   atomic.Int64
	root       string
	cache      map[string]map[string]string
	cachePath  string
}

func NewPokedex() (*Extension, error) {
	return newExtensionWith(pokedexJS, "/tmp/pokedex/src/pokemon.js", "/tmp/pokedex",
		map[string]any{"language": "9", "duration": "7", "artwork": "official"},
		"pokedex", "pokemon", "/tmp/pokedex", "/tmp/pokedex-support")
}

// NewExtension loads an installed Raycast extension command.
func NewExtension(dir, command string) (*Extension, error) {
	var manifest struct {
		Name     string `json:"name"`
		Commands []struct {
			Name string `json:"name"`
		} `json:"commands"`
		Preferences []struct {
			Name    string `json:"name"`
			Default any    `json:"default"`
		} `json:"preferences"`
	}
	data, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, err
	}
	if command == "" && len(manifest.Commands) > 0 {
		command = manifest.Commands[0].Name
	}
	if command == "" {
		return nil, fmt.Errorf("extension has no commands")
	}
	code, err := os.ReadFile(filepath.Join(dir, command+".js"))
	if err != nil {
		return nil, fmt.Errorf("command %s: %w", command, err)
	}
	prefs := map[string]any{}
	for _, pref := range manifest.Preferences {
		if pref.Name != "" && pref.Default != nil {
			prefs[pref.Name] = pref.Default
		}
	}
	return newExtensionWith(code, filepath.Join(dir, command+".js"), dir,
		prefs, manifest.Name, command, filepath.Join(dir, "assets"), filepath.Join(dir, "support"))
}

// NewInstalledPokedex runs the bundled optimized Pokedex command against an
// installed extension's assets and preferences.
func NewInstalledPokedex(dir string) (*Extension, error) {
	var manifest struct {
		Name        string `json:"name"`
		Preferences []struct {
			Name    string `json:"name"`
			Default any    `json:"default"`
		} `json:"preferences"`
	}
	data, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, err
	}
	prefs := map[string]any{}
	for _, pref := range manifest.Preferences {
		if pref.Name != "" && pref.Default != nil {
			prefs[pref.Name] = pref.Default
		}
	}
	return newExtensionWith(pokedexJS, filepath.Join(dir, "pokemon.js"), dir,
		prefs, manifest.Name, "pokemon", filepath.Join(dir, "assets"), filepath.Join(dir, "support"))
}

func newExtensionWith(code []byte, filename, dirname string, preferences map[string]any, extensionName, commandName, assetsPath, supportPath string) (*Extension, error) {
	startAll := time.Now()
	runtime.LockOSThread()
	rt := quickjs.NewRuntime()
	ctx := rt.NewContext()
	if os.Getenv("MODSPACE_PROTO_DEBUG") != "" {
		fmt.Println("ext setup ms:", time.Since(startAll).Milliseconds())
	}
	e := &Extension{ctx: ctx, session: extensionName + "/" + commandName, timers: map[string]*timer{}, root: dirname}
	e.cachePath = filepath.Join(supportPath, "cache.json")
	e.cache = loadExtensionCache(e.cachePath)

	host := ctx.NewObject()
	host.Set("log", ctx.NewFunction(func(c *quickjs.Context, _ *quickjs.Value, args []*quickjs.Value) *quickjs.Value {
		if os.Getenv("MODSPACE_PROTO_DEBUG") != "" {
			fmt.Println("[extension]", args[0].ToString(), args[1].ToString())
		}
		return c.NewUndefined()
	}))
	host.Set("render", ctx.NewFunction(func(c *quickjs.Context, _ *quickjs.Value, args []*quickjs.Value) *quickjs.Value {
		e.rendered = args[1].ToString()
		e.renderedAt = time.Now()
		return c.NewUndefined()
	}))
	host.Set("failed", ctx.NewFunction(func(c *quickjs.Context, _ *quickjs.Value, args []*quickjs.Value) *quickjs.Value {
		e.failure = args[1].ToString()
		return c.NewUndefined()
	}))
	noop := ctx.NewFunction(func(c *quickjs.Context, _ *quickjs.Value, _ []*quickjs.Value) *quickjs.Value {
		return c.NewUndefined()
	})
	host.Set("navigationDepthChanged", noop)
	host.Set("finished", noop)
	host.Set("fieldCommand", noop)
	host.Set("invoke", ctx.NewFunction(func(c *quickjs.Context, _ *quickjs.Value, args []*quickjs.Value) *quickjs.Value {
		callID := args[0].ToString()
		api := args[1].ToString()
		method := args[2].ToString()
		argsJSON := args[3].ToString()
		if api == "cache" {
			e.cacheCall(method, argsJSON)
			tiny := c.Globals().Get("__tinycast")
			if tiny != nil {
				tiny.Call("settle", c.NewString(callID), c.NewBool(true), c.NewString("null"))
			}
			return c.NewUndefined()
		}
		if os.Getenv("MODSPACE_PROTO_DEBUG") != "" {
			fmt.Printf("host call %s.%s %s\n", api, method, argsJSON[:min(len(argsJSON), 300)])
		}
		e.pending.Add(1)
		go e.invoke(callID, api, method, argsJSON)
		return c.NewUndefined()
	}))
	host.Set("invokeSync", ctx.NewFunction(func(c *quickjs.Context, _ *quickjs.Value, args []*quickjs.Value) *quickjs.Value {
		value, err := e.invokeSync(args[0].ToString(), args[1].ToString(), args[2].ToString())
		if err != nil {
			out, _ := json.Marshal(map[string]any{"ok": false, "error": err.Error()})
			return c.NewString(string(out))
		}
		out, _ := json.Marshal(map[string]any{"ok": true, "value": value})
		return c.NewString(string(out))
	}))
	host.Set("startTimer", ctx.NewFunction(func(c *quickjs.Context, _ *quickjs.Value, args []*quickjs.Value) *quickjs.Value {
		id := args[0].ToString()
		ms := args[1].ToInt64()
		repeat := time.Duration(0)
		if args[2].ToBool() {
			repeat = time.Duration(ms) * time.Millisecond
		}
		e.timers[id] = &timer{deadline: time.Now().Add(time.Duration(ms) * time.Millisecond), repeat: repeat}
		return c.NewUndefined()
	}))
	host.Set("clearTimer", ctx.NewFunction(func(c *quickjs.Context, _ *quickjs.Value, args []*quickjs.Value) *quickjs.Value {
		delete(e.timers, args[0].ToString())
		return c.NewUndefined()
	}))
	ctx.Globals().Set("__tinycastHost", host)

	if v := ctx.Eval(`globalThis.__tinycastCompile = function(code, filename) {
		return (0, eval)("(function(exports,require,module,__filename,__dirname){\n" + code + "\n})");
	};`); v.IsException() {
		return nil, fmt.Errorf("compile shim: %v", ctx.Exception())
	}
	rtStart := time.Now()
	if v := ctx.Eval(string(runtimeJS)); v.IsException() {
		return nil, fmt.Errorf("runtime: %v", ctx.Exception())
	}
	if os.Getenv("MODSPACE_PROTO_DEBUG") != "" {
		fmt.Println("runtime eval ms:", time.Since(rtStart).Milliseconds())
	}
	e.tiny = ctx.Globals().Get("__tinycast")
	if e.tiny == nil {
		return nil, fmt.Errorf("runtime did not initialize")
	}
	config, _ := json.Marshal(map[string]any{
		"preferences": preferences,
		"environment": map[string]any{
			"commandName": commandName, "extensionName": extensionName,
			"assetsPath": assetsPath, "supportPath": supportPath,
		},
		"caches": e.cache,
		"node":   map[string]any{},
	})
	startBoot := time.Now()
	if v := e.tiny.Call("boot", ctx.NewString(string(config))); v.IsException() {
		return nil, fmt.Errorf("boot: %v", ctx.Exception())
	}
	if os.Getenv("MODSPACE_PROTO_DEBUG") != "" {
		fmt.Println("boot ms:", time.Since(startBoot).Milliseconds())
	}
	launch, _ := json.Marshal(map[string]any{
		"launchType":  "userInitiated",
		"launchProps": map[string]any{"arguments": map[string]any{"search": ""}},
	})
	startCommand := time.Now()
	if v := e.tiny.Call("start", ctx.NewString(e.session),
		ctx.NewString(string(code)), ctx.NewString(filename),
		ctx.NewString(dirname), ctx.NewString("view"), ctx.NewString(string(launch))); v.IsException() {
		return nil, fmt.Errorf("start: %v", ctx.Exception())
	}
	if os.Getenv("MODSPACE_PROTO_DEBUG") != "" {
		fmt.Println("start ms:", time.Since(startCommand).Milliseconds())
	}
	e.pump(6 * time.Second)
	if os.Getenv("MODSPACE_PROTO_DEBUG") != "" {
		fmt.Println("initial pump ms:", time.Since(startCommand).Milliseconds())
	}
	if e.rendered == "" {
		return nil, fmt.Errorf("no render: %s", e.failure)
	}
	return e, nil
}

func (e *Extension) invokeSync(api, method, argsJSON string) (any, error) {
	if api != "fs" {
		return nil, nil
	}
	var args []json.RawMessage
	if err := json.Unmarshal([]byte(argsJSON), &args); err != nil {
		return nil, err
	}
	str := func(i int) string {
		if i >= len(args) {
			return ""
		}
		var s string
		_ = json.Unmarshal(args[i], &s)
		return s
	}
	path := str(0)
	switch method {
	case "exists":
		_, err := os.Stat(path)
		return err == nil, nil
	case "stat":
		info, err := os.Lstat(path)
		if err != nil {
			return nil, err
		}
		return map[string]any{
			"_isFile": info.Mode().IsRegular(), "_isDirectory": info.IsDir(),
			"_isSymbolicLink": info.Mode()&os.ModeSymlink != 0,
			"size":            info.Size(), "mode": uint32(info.Mode().Perm()),
			"mtimeMs": info.ModTime().UnixMilli(), "atimeMs": info.ModTime().UnixMilli(),
			"ctimeMs": info.ModTime().UnixMilli(), "birthtimeMs": info.ModTime().UnixMilli(),
		}, nil
	case "readFile":
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		return base64.StdEncoding.EncodeToString(data), nil
	case "readdir":
		entries, err := os.ReadDir(path)
		if err != nil {
			return nil, err
		}
		out := make([]map[string]any, 0, len(entries))
		for _, entry := range entries {
			info, _ := entry.Info()
			out = append(out, map[string]any{
				"name": entry.Name(), "parentPath": path,
				"_isFile": entry.Type().IsRegular(), "_isDirectory": entry.IsDir(),
				"_isSymbolicLink": entry.Type()&os.ModeSymlink != 0,
				"size": func() int64 {
					if info != nil {
						return info.Size()
					}
					return 0
				}(),
			})
		}
		return out, nil
	case "realpath":
		real, err := filepath.EvalSymlinks(path)
		if err != nil {
			return nil, err
		}
		return real, nil
	case "mkdir":
		recursive := false
		if len(args) > 1 {
			_ = json.Unmarshal(args[1], &recursive)
		}
		if recursive {
			return nil, os.MkdirAll(path, 0o755)
		}
		return nil, os.Mkdir(path, 0o755)
	case "writeFile":
		if len(args) < 2 {
			return nil, fmt.Errorf("writeFile needs data")
		}
		var encoded string
		_ = json.Unmarshal(args[1], &encoded)
		data, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			return nil, err
		}
		return nil, os.WriteFile(path, data, 0o644)
	}
	return nil, nil
}

// Wait keeps processing extension jobs for a short settling window. It must
// run on the worker that owns the context.
func (e *Extension) Wait(d time.Duration) {
	deadline := time.Now().Add(d)
	for time.Now().Before(deadline) {
		e.ctx.ProcessJobs()
		e.ctx.LoopOnce()
		now := time.Now()
		for id, t := range e.timers {
			if now.Before(t.deadline) {
				continue
			}
			if t.repeat > 0 {
				t.deadline = now.Add(t.repeat)
			} else {
				delete(e.timers, id)
			}
			if tiny := e.ctx.Globals().Get("__tinycast"); tiny != nil {
				tiny.Call("fireTimer", e.ctx.NewString(id))
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func (e *Extension) pump(max time.Duration) {
	deadline := time.Now().Add(max)
	for time.Now().Before(deadline) {
		e.ctx.ProcessJobs()
		e.ctx.LoopOnce()
		now := time.Now()
		for id, t := range e.timers {
			if now.Before(t.deadline) {
				continue
			}
			if t.repeat > 0 {
				t.deadline = now.Add(t.repeat)
			} else {
				delete(e.timers, id)
			}
			if tiny := e.ctx.Globals().Get("__tinycast"); tiny != nil {
				tiny.Call("fireTimer", e.ctx.NewString(id))
			}
		}
		if e.rendered != "" && e.pending.Load() == 0 && len(e.timers) == 0 &&
			time.Since(e.renderedAt) > 450*time.Millisecond &&
			time.Since(time.Unix(0, e.lastHost.Load())) > 50*time.Millisecond {
			return
		}
		time.Sleep(time.Millisecond)
	}
}

func loadExtensionCache(path string) map[string]map[string]string {
	out := map[string]map[string]string{}
	data, err := os.ReadFile(path)
	if err != nil {
		return out
	}
	_ = json.Unmarshal(data, &out)
	return out
}

func (e *Extension) cacheCall(method, argsJSON string) {
	var args []json.RawMessage
	if json.Unmarshal([]byte(argsJSON), &args) != nil {
		return
	}
	str := func(i int) string {
		if i >= len(args) {
			return ""
		}
		var s string
		_ = json.Unmarshal(args[i], &s)
		return s
	}
	namespace := str(0)
	if namespace == "" {
		namespace = "default"
	}
	switch method {
	case "set":
		key, value := str(1), str(2)
		if e.cache[namespace] == nil {
			e.cache[namespace] = map[string]string{}
		}
		if value == "" {
			delete(e.cache[namespace], key)
		} else {
			e.cache[namespace][key] = value
		}
	case "remove":
		delete(e.cache[namespace], str(1))
	case "clear":
		delete(e.cache, namespace)
	}
	if e.cachePath != "" {
		data, _ := json.Marshal(e.cache)
		_ = os.MkdirAll(filepath.Dir(e.cachePath), 0o700)
		_ = os.WriteFile(e.cachePath, data, 0o600)
	}
}

func (e *Extension) invoke(callID, api, method, argsJSON string) {
	defer func() {
		e.lastHost.Store(time.Now().UnixNano())
		e.pending.Add(-1)
	}()
	value, err := e.hostRequest(api, method, argsJSON)
	if os.Getenv("MODSPACE_PROTO_DEBUG") != "" {
		fmt.Println("async host done", callID, api, err, len(value))
	}
	ok := e.ctx.Schedule(func(c *quickjs.Context) {
		if os.Getenv("MODSPACE_PROTO_DEBUG") != "" {
			fmt.Println("schedule settle", callID)
		}
		tiny := c.Globals().Get("__tinycast")
		if tiny == nil {
			return
		}
		if err != nil {
			tiny.Call("settle", c.NewString(callID), c.NewBool(false), c.NewString(err.Error()))
			return
		}
		r := tiny.Call("settle", c.NewString(callID), c.NewBool(true), c.NewString(value))
		if r != nil && r.IsException() {
			fmt.Println("settle exception:", c.Exception())
		}
	})
	if os.Getenv("MODSPACE_PROTO_DEBUG") != "" {
		fmt.Println("schedule result", callID, ok)
	}
}

func (e *Extension) hostRequest(api, method, argsJSON string) (string, error) {
	if api != "fetch" || method != "request" {
		return `null`, nil
	}
	var args []json.RawMessage
	if err := json.Unmarshal([]byte(argsJSON), &args); err != nil || len(args) == 0 {
		return "", fmt.Errorf("bad host args")
	}
	var req struct {
		URL        string            `json:"url"`
		Method     string            `json:"method"`
		Headers    map[string]string `json:"headers"`
		BodyBase64 string            `json:"bodyBase64"`
		SocketPath string            `json:"socketPath"`
	}
	if err := json.Unmarshal(args[0], &req); err != nil {
		return "", err
	}
	var body io.Reader
	if req.BodyBase64 != "" {
		b, err := base64.StdEncoding.DecodeString(req.BodyBase64)
		if err != nil {
			return "", err
		}
		body = bytes.NewReader(b)
	}
	request, err := http.NewRequest(strings.ToUpper(req.Method), req.URL, body)
	if err != nil {
		return "", err
	}
	for k, v := range req.Headers {
		request.Header.Set(k, v)
	}
	client := &http.Client{Timeout: 20 * time.Second}
	start := time.Now()
	res, err := client.Do(request)
	if os.Getenv("MODSPACE_PROTO_DEBUG") != "" {
		fmt.Println("host fetch ms:", time.Since(start).Milliseconds(), req.URL)
	}
	if err != nil {
		if os.Getenv("MODSPACE_PROTO_DEBUG") != "" {
			fmt.Println("host fetch error:", err)
		}
		return "", err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 20<<20))
	if err != nil {
		return "", err
	}
	if os.Getenv("MODSPACE_PROTO_DEBUG") != "" {
		fmt.Println("host fetch response:", res.StatusCode, len(data), req.URL)
	}
	headers := map[string]any{}
	for k, v := range res.Header {
		if len(v) == 1 {
			headers[strings.ToLower(k)] = v[0]
		} else {
			headers[strings.ToLower(k)] = v
		}
	}
	out, err := json.Marshal(map[string]any{
		"status": res.StatusCode, "statusText": res.Status,
		"url": req.URL, "headers": headers,
		"bodyBase64": base64.StdEncoding.EncodeToString(data),
	})
	return string(out), err
}

func (e *Extension) Dispatch(handler string) error {
	return e.DispatchArgs(handler, nil)
}

func (e *Extension) DispatchArgs(handler string, args []any) error {
	e.rendered = ""
	e.failure = ""
	start := time.Now()
	if args == nil {
		args = []any{}
	}
	argsJSON, _ := json.Marshal(args)
	v := e.tiny.Call("dispatch", e.ctx.NewString(e.session), e.ctx.NewString(handler), e.ctx.NewString(string(argsJSON)), e.ctx.NewBool(false))
	if os.Getenv("MODSPACE_PROTO_DEBUG") != "" {
		fmt.Println("dispatch call ms:", time.Since(start).Milliseconds(), "render:", len(e.rendered))
	}
	if v.IsException() {
		err := fmt.Errorf("dispatch: %v", e.ctx.Exception())
		if os.Getenv("MODSPACE_PROTO_DEBUG") != "" {
			fmt.Println("dispatch exception:", err)
		}
		return err
	}
	afterCall := time.Now()
	e.pump(15 * time.Second)
	if os.Getenv("MODSPACE_PROTO_DEBUG") != "" {
		fmt.Println("dispatch pump ms:", time.Since(afterCall).Milliseconds(), "render:", len(e.rendered), "pending:", e.pending.Load())
	}
	// Drain any promise reaction queued by the last settle.
	for i := 0; i < 4; i++ {
		e.ctx.ProcessJobs()
		e.ctx.LoopOnce()
		time.Sleep(10 * time.Millisecond)
	}
	if os.Getenv("MODSPACE_PROTO_DEBUG") != "" {
		fmt.Println("dispatch complete ms:", time.Since(start).Milliseconds())
	}
	if e.rendered == "" {
		return fmt.Errorf("dispatch produced no render: %s", e.failure)
	}
	if os.Getenv("MODSPACE_PROTO_DEBUG") != "" {
		_ = os.WriteFile("/tmp/profile-current.json", []byte(e.rendered), 0o644)
	}
	return nil
}

func (e *Extension) Tree() (map[string]any, error) {
	var tree map[string]any
	if err := json.Unmarshal([]byte(e.rendered), &tree); err != nil {
		return nil, err
	}
	return tree, nil
}

// Layout reads the Grid's own layout hints.
func (e *Extension) Layout() Layout {
	tree, err := e.Tree()
	if err != nil {
		return Layout{Columns: 6}
	}
	var out Layout
	var walk func(map[string]any)
	walk = func(n map[string]any) {
		if n["type"] == "Grid" || n["type"] == "List" {
			if props, ok := n["props"].(map[string]any); ok {
				out.Kind, _ = n["type"].(string)
				if cols, ok := props["columns"].(float64); ok {
					out.Columns = int(cols)
				}
				out.Placeholder, _ = props["searchBarPlaceholder"].(string)
				out.Filtering, _ = props["filtering"].(bool)
				out.ShowingDetail, _ = props["isShowingDetail"].(bool)
				if fn, ok := props["onSelectionChange"].(map[string]any); ok {
					out.SelectionHandler, _ = fn["$fn"].(string)
				}
				return
			}
		}
		for _, c := range n["children"].([]any) {
			if cm, ok := c.(map[string]any); ok {
				walk(cm)
			}
		}
	}
	walk(tree)
	if out.Columns <= 0 {
		out.Columns = 6
	}
	return out
}

// Filters reads the Grid.Dropdown that the extension returned as its
// searchBarAccessory, plus the handler its onChange calls.
func (e *Extension) Filters() ([]Filter, string) {
	tree, err := e.Tree()
	if err != nil {
		return nil, ""
	}
	var filters []Filter
	var handler string
	var visit func(map[string]any, bool)
	visit = func(n map[string]any, inDropdown bool) {
		if n["type"] == "Grid" || n["type"] == "List" {
			if props, ok := n["props"].(map[string]any); ok {
				if accessory, ok := props["searchBarAccessory"].(map[string]any); ok {
					visit(accessory, true)
				}
			}
		}
		if inDropdown && (n["type"] == "Grid.Dropdown" || n["type"] == "List.Dropdown") {
			if props, ok := n["props"].(map[string]any); ok {
				if fn, ok := props["onChange"].(map[string]any); ok {
					handler, _ = fn["$fn"].(string)
				}
			}
		}
		if inDropdown && (n["type"] == "Grid.Dropdown.Item" || n["type"] == "List.Dropdown.Item") {
			if props, ok := n["props"].(map[string]any); ok {
				title, _ := props["title"].(string)
				value, _ := props["value"].(string)
				if title != "" && value != "" {
					filters = append(filters, Filter{Title: title, Value: value})
				}
			}
		}
		if children, ok := n["children"].([]any); ok {
			for _, child := range children {
				if cm, ok := child.(map[string]any); ok {
					visit(cm, inDropdown)
				}
			}
		}
	}
	visit(tree, false)
	return filters, handler
}

func (e *Extension) Mons() ([]Mon, error) { return e.Items() }

// Items reads Grid.Item and List.Item nodes from the active screen.
func (e *Extension) Items() ([]Mon, error) {
	tree, err := e.Tree()
	if err != nil {
		return nil, err
	}
	var mons []Mon
	var walk func(map[string]any, string)
	walk = func(n map[string]any, section string) {
		if n["type"] == "Grid.Section" || n["type"] == "List.Section" {
			if props, ok := n["props"].(map[string]any); ok {
				if title, ok := props["title"].(string); ok && title != "" {
					section = title
				}
			}
		}
		if n["type"] == "Grid.Item" || n["type"] == "List.Item" {
			props, _ := n["props"].(map[string]any)
			title, _ := props["title"].(string)
			subtitle, _ := props["subtitle"].(string)
			image, _ := props["content"].(string)
			if image == "" {
				if icon, ok := props["icon"].(string); ok {
					image = icon
				} else if icon, ok := props["icon"].(map[string]any); ok {
					image, _ = icon["source"].(string)
				}
			}
			if title != "" {
				id := len(mons)
				if n, err := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(subtitle, "#"))); err == nil {
					id = n
				}
				key := fmt.Sprintf("%v", n["id"])
				if key == "<nil>" || key == "" {
					key = title + "\x00" + subtitle
				}
				itemID, _ := props["id"].(string)
				m := Mon{ID: id, Key: key, ItemID: itemID, Name: title, Num: subtitle, Image: image, Generation: section}
				if actions, ok := props["actions"].(map[string]any); ok {
					m.Actions = walkActions(actions)
				}
				if detail, ok := props["detail"].(map[string]any); ok {
					if dp, ok := detail["props"].(map[string]any); ok {
						if metadata, ok := dp["metadata"].(map[string]any); ok {
							m.Detail = walkMetadata(metadata)
						}
						m.DetailMarkdown, _ = dp["markdown"].(string)
					}
				}
				mons = append(mons, m)
			}
		}
		if children, ok := n["children"].([]any); ok {
			for _, child := range children {
				if cm, ok := child.(map[string]any); ok {
					walk(cm, section)
				}
			}
		}
	}
	walk(tree, "")
	return mons, nil
}

func walkActions(n map[string]any) []Action {
	var out []Action
	section := ""
	if n["type"] == "ActionPanel.Section" {
		props, _ := n["props"].(map[string]any)
		section, _ = props["title"].(string)
	}
	if n["type"] == "Action" {
		props, _ := n["props"].(map[string]any)
		title, _ := props["title"].(string)
		handler := ""
		if fn, ok := props["onAction"].(map[string]any); ok {
			handler, _ = fn["$fn"].(string)
		}
		if title != "" && handler != "" {
			out = append(out, Action{Title: title, Section: section, Handler: handler})
		}
	}
	if children, ok := n["children"].([]any); ok {
		for _, child := range children {
			if cm, ok := child.(map[string]any); ok {
				out = append(out, walkActions(cm)...)
			}
		}
	}
	return out
}

// DetailData returns the active Detail screen: its Markdown, title,
// metadata sidebar, and actions.
func (e *Extension) DetailData() DetailData {
	tree, err := e.Tree()
	if err != nil {
		return DetailData{}
	}
	var out DetailData
	var walk func(map[string]any, bool)
	walk = func(n map[string]any, active bool) {
		if n["type"] == "__screen" {
			if p, ok := n["props"].(map[string]any); ok {
				active, _ = p["active"].(bool)
			}
		}
		if active && n["type"] == "Detail" {
			if p, ok := n["props"].(map[string]any); ok {
				out.Markdown, _ = p["markdown"].(string)
				out.Title, _ = p["navigationTitle"].(string)
				if actions, ok := p["actions"].(map[string]any); ok {
					out.Actions = walkActions(actions)
				}
				if metadata, ok := p["metadata"].(map[string]any); ok {
					out.Metadata = walkMetadata(metadata)
				}
			}
		}
		for _, c := range n["children"].([]any) {
			if cm, ok := c.(map[string]any); ok {
				walk(cm, active)
			}
		}
	}
	walk(tree, false)
	return out
}

func metadataIcon(value any) string {
	switch icon := value.(type) {
	case string:
		return icon
	case map[string]any:
		source, _ := icon["source"].(string)
		return source
	default:
		return ""
	}
}

func walkMetadata(n map[string]any) []MetadataItem {
	var out []MetadataItem
	if children, ok := n["children"].([]any); ok {
		for _, child := range children {
			cm, ok := child.(map[string]any)
			if !ok {
				continue
			}
			props, _ := cm["props"].(map[string]any)
			switch cm["type"] {
			case "Detail.Metadata.Link":
				title, _ := props["title"].(string)
				text, _ := props["text"].(string)
				target, _ := props["target"].(string)
				out = append(out, MetadataItem{Kind: "link", Title: title, Text: text, Target: target})
			case "Detail.Metadata.Label":
				title, _ := props["title"].(string)
				text, _ := props["text"].(string)
				icon := metadataIcon(props["icon"])
				out = append(out, MetadataItem{Kind: "label", Title: title, Text: text, Icon: icon})
			case "Detail.Metadata.TagList":
				title, _ := props["title"].(string)
				item := MetadataItem{Kind: "tags", Title: title}
				if tags, ok := cm["children"].([]any); ok {
					for _, tag := range tags {
						tm, ok := tag.(map[string]any)
						if !ok {
							continue
						}
						tp, _ := tm["props"].(map[string]any)
						text, _ := tp["text"].(string)
						color, _ := tp["color"].(string)
						icon := metadataIcon(tp["icon"])
						if text != "" {
							item.Tags = append(item.Tags, MetadataTag{Text: text, Color: color, Icon: icon})
						}
					}
				}
				out = append(out, item)
			case "Detail.Metadata.Separator":
				out = append(out, MetadataItem{Kind: "separator"})
			}
		}
	}
	return out
}

func (e *Extension) Detail() (string, string) {
	d := e.DetailData()
	return d.Markdown, d.Title
}
