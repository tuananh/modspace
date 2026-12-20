package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestStreamAI(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Errorf("auth = %q", got)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"Hello\"}}]}\n\n")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\" world\"}}]}\n\n")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()
	cfg := &config{AIKey: "test-key", AIBaseURL: srv.URL, AIModel: "gpt-4o-mini"}
	var out strings.Builder
	err := streamAI(context.Background(), cfg, []aiMessage{{Role: "user", Content: "hi"}}, func(s string) {
		out.WriteString(s)
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.String() != "Hello world" {
		t.Fatalf("got %q", out.String())
	}
}

func TestStreamAIRequiresKey(t *testing.T) {
	if err := streamAI(context.Background(), &config{}, nil, func(string) {}); err == nil || !strings.Contains(err.Error(), "API key") {
		t.Fatalf("err = %v", err)
	}
}

func TestAIChatsRoundTrip(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	chats := []aiChat{{ID: "1", Title: "Hello", Messages: []aiMessage{{ID: "m", Role: "user", Content: "Hi"}}, UpdatedAt: 1}}
	if err := saveAIChats(chats); err != nil {
		t.Fatal(err)
	}
	path, _ := aiChatsPath()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %o", info.Mode().Perm())
	}
	got := loadAIChats()
	if len(got) != 1 || got[0].Title != "Hello" {
		t.Fatalf("got %+v", got)
	}
}

func TestQuickAIFallback(t *testing.T) {
	var asked string
	secs := buildSections(nil, "what", nil, &config{}, nowForTest(), func(q string) { asked = q }, nil)
	found := false
	for _, sec := range secs {
		for _, e := range sec.entries {
			if e.id == "ai:what" {
				found = true
				if e.run == nil {
					t.Fatal("no run")
				}
				_ = e.run()
			}
		}
	}
	if !found || asked != "what" {
		t.Fatalf("found=%v asked=%q", found, asked)
	}
}

func TestQuickAIPromptsWhenUnconfigured(t *testing.T) {
	l, _, tt := testLauncher(t)
	l.openAI()
	tt.Frame()
	if !tt.HasText("Configure Quick AI") || !tt.HasText("Open Preferences") {
		t.Fatalf("no setup prompt: %v", tt.Texts())
	}
	if l.aiOpen.Peek() {
		t.Fatal("AI view opened without configuration")
	}
}

func TestAIHistoryPath(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	path, err := aiChatsPath()
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(path) != "ai-chats.json" || filepath.Base(filepath.Dir(path)) != "modspace" {
		t.Fatalf("path = %s", path)
	}
}

func TestAIConfigPermissions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	cfg := defaultConfig()
	cfg.path = path
	cfg.AIKey = "secret"
	if err := cfg.save(); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %o", info.Mode().Perm())
	}
}

func TestAIQuickEntryFromSearch(t *testing.T) {
	l, _, tt := testLauncher(t)
	l.cfg.AIKey = "test-key"
	l.aiStream = func(context.Context, *config, []aiMessage, func(string)) error { return nil }
	if err := tt.Focus("Search apps and commands"); err != nil {
		t.Fatal(err)
	}
	tt.Type("what")
	tt.Frame()
	if !tt.HasText("Quick AI") {
		t.Fatalf("no Quick AI entry: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !l.aiOpen.Peek() || !tt.HasText("Model") {
		t.Fatalf("Quick AI did not open: %v", tt.Texts())
	}
}

func TestAIActionMenu(t *testing.T) {
	l, _, tt := testLauncher(t)
	l.cfg.AIKey = "test-key"
	l.aiStream = func(context.Context, *config, []aiMessage, func(string)) error { return nil }
	l.openAI()
	l.aiMessages.Set([]aiMessage{{ID: "u", Role: "user", Content: "hi"}, {ID: "a", Role: "assistant", Content: "hello"}})
	l.toggleActions()
	tt.Frame()
	for _, text := range []string{"New Chat", "Copy Last Response", "Chat History"} {
		if !tt.HasText(text) {
			t.Fatalf("missing %q: %v", text, tt.Texts())
		}
	}
	if tt.HasText("Continue in AI Chat") {
		t.Fatal("unwanted continue action")
	}
}

func TestFetchAIModels(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer k" {
			t.Errorf("auth = %q", r.Header.Get("Authorization"))
		}
		fmt.Fprint(w, `{"data":[{"id":"gpt-4o-mini"},{"id":"text-embedding-3-small"},{"id":"o4-mini"},{"id":"gpt-4o-mini"}]}`)
	}))
	defer srv.Close()
	models, err := fetchAIModels(context.Background(), srv.URL+"/v1", "k")
	if err != nil {
		t.Fatal(err)
	}
	if len(models) != 2 || models[0] != "gpt-4o-mini" || models[1] != "o4-mini" {
		t.Fatalf("models = %v", models)
	}
}
