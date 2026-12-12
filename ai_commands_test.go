package main

import (
	"strings"
	"testing"
	"time"
)

func TestExpandAICommandPrompt(t *testing.T) {
	now := time.Date(2026, 12, 12, 9, 5, 0, 0, time.Local)
	got, needs := expandAICommandPrompt("Fix this: {selection}\nOn {date} at {time}.", "hello", now)
	if needs {
		t.Fatal("prompt unexpectedly needed input")
	}
	for _, want := range []string{"Fix this: hello", "Dec 12, 2026", "09:05"} {
		if !strings.Contains(got, want) {
			t.Errorf("prompt = %q, missing %q", got, want)
		}
	}
	if _, needs := expandAICommandPrompt("{selection}", "  ", now); !needs {
		t.Error("empty clipboard should report missing selection")
	}
	spaced, needs := expandAICommandPrompt("Fix this:\n{ clipboard }", "hello", now)
	if needs || strings.Contains(spaced, "clipboard") || !strings.Contains(spaced, "hello") {
		t.Errorf("spaced placeholder = %q needs=%v", spaced, needs)
	}
}

func TestAICommandCatalogEntry(t *testing.T) {
	l, cfg, _ := testLauncher(t)
	cfg.AICommands = []aiCommand{{ID: "one", Name: "Fix Grammar", Prompt: "Fix: {selection}", Keyword: "grammar"}}
	l.commands = l.commandEntries()
	found := false
	for _, e := range l.commands {
		if e.id == "cmd:ai-command:one" {
			found = true
			if e.name != "Fix Grammar" || e.subtitle != "AI Command" {
				t.Errorf("entry = %+v", e)
			}
		}
	}
	if !found {
		t.Fatal("AI command entry missing")
	}
}

func TestSettingsAICommands(t *testing.T) {
	l, _, _ := testLauncher(t)
	tt := settingsTester(t, l)
	if err := tt.Click("AI"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("AI Commands") {
		t.Fatalf("AI Commands card missing: %v", tt.Texts())
	}
	if err := tt.Click("Add Command"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Prompt") || !tt.HasText("Save") {
		t.Fatalf("editor did not open: %v", tt.Texts())
	}
}
