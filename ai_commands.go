package main

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// aiCommand is a user-defined prompt that appears in root search.
type aiCommand struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Prompt  string `json:"prompt"`
	Keyword string `json:"keyword,omitempty"`
}

func newAICommandID() string {
	return fmt.Sprintf("ai-%d", time.Now().UnixNano())
}

// expandAICommandPrompt fills the supported placeholders. The second result
// reports whether the prompt needs copied text that was not available.
var aiCommandPlaceholder = regexp.MustCompile(`(?i)\{\s*(selection|clipboard|date|time)\s*\}`)

func expandAICommandPrompt(prompt, clipboard string, now time.Time) (string, bool) {
	needsText := false
	for _, match := range aiCommandPlaceholder.FindAllStringSubmatch(prompt, -1) {
		switch strings.ToLower(match[1]) {
		case "selection", "clipboard":
			if strings.TrimSpace(clipboard) == "" {
				needsText = true
			}
		}
	}
	prompt = aiCommandPlaceholder.ReplaceAllStringFunc(prompt, func(match string) string {
		sub := aiCommandPlaceholder.FindStringSubmatch(match)
		switch strings.ToLower(sub[1]) {
		case "selection", "clipboard":
			return clipboard
		case "date":
			return now.Format("Jan 2, 2006")
		case "time":
			return now.Format("15:04")
		}
		return match
	})
	return strings.TrimSpace(prompt), needsText
}

func (l *launcher) runAICommand(cmd aiCommand) {
	if strings.TrimSpace(l.cfg.AIKey) == "" {
		l.promptAISetup()
		return
	}
	prompt, needsText := expandAICommandPrompt(cmd.Prompt, mygo.Clipboard.ReadText(), l.now())
	l.openAI()
	if needsText {
		l.aiError.Set("Copy the text you want to use, then run the command again.")
		l.showToast("Copy some text first", toastPlain)
		return
	}
	if prompt == "" {
		l.aiError.Set("This AI command has an empty prompt.")
		return
	}
	l.query.Set(prompt)
	l.submitAI()
}

func (l *launcher) refreshAICommands() {
	l.commands = l.commandEntries()
	l.reloadApps(false)
}

func (l *launcher) settingsAICommands(m paletteMetrics) {
	revision := ui.NewSignal(0)
	editing := ui.NewSignal("")
	name := ui.NewSignal("")
	prompt := ui.NewSignal("")
	keyword := ui.NewSignal("")
	status := ui.NewSignal("")

	beginAdd := func() {
		editing.Set("new")
		name.Set("")
		prompt.Set("")
		keyword.Set("")
		status.Set("")
	}
	beginEdit := func(cmd aiCommand) {
		editing.Set(cmd.ID)
		name.Set(cmd.Name)
		prompt.Set(cmd.Prompt)
		keyword.Set(cmd.Keyword)
		status.Set("")
	}
	cancel := func() {
		editing.Set("")
		status.Set("")
	}
	save := func() {
		n := strings.TrimSpace(name.Peek())
		p := strings.TrimSpace(prompt.Peek())
		if n == "" || p == "" {
			status.Set("Name and prompt are required.")
			return
		}
		cmd := aiCommand{
			ID:      editing.Peek(),
			Name:    n,
			Prompt:  p,
			Keyword: strings.TrimSpace(keyword.Peek()),
		}
		if cmd.ID == "new" || cmd.ID == "" {
			cmd.ID = newAICommandID()
			l.cfg.AICommands = append(l.cfg.AICommands, cmd)
		} else {
			found := false
			for i := range l.cfg.AICommands {
				if l.cfg.AICommands[i].ID == cmd.ID {
					l.cfg.AICommands[i] = cmd
					found = true
					break
				}
			}
			if !found {
				l.cfg.AICommands = append(l.cfg.AICommands, cmd)
			}
		}
		_ = l.cfg.save()
		l.refreshAICommands()
		status.Set("Saved. Available in root search.")
		editing.Set("")
		revision.Update(func(n int) int { return n + 1 })
	}
	remove := func(id string) {
		out := l.cfg.AICommands[:0]
		for _, cmd := range l.cfg.AICommands {
			if cmd.ID != id {
				out = append(out, cmd)
			}
		}
		l.cfg.AICommands = out
		_ = l.cfg.save()
		l.refreshAICommands()
		revision.Update(func(n int) int { return n + 1 })
	}

	ui.Dynamic(func() {
		revision.Get()
		editing.Get()
		ui.Column().Style(s.Width(s.Fill), s.Gap(m.v(9))).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(m.v(8))).Children(func() {
				ui.Column().Style(s.Grow(1), s.Gap(m.v(2))).Children(func() {
					ui.Text("AI Commands").Style(s.FontSize(m.v(12.5)), s.FontWeight(s.Medium), s.TextColor(colors.textPrimary))
					ui.Text("Reusable prompts that appear in root search.").Style(s.FontSize(m.v(10.5)), s.TextColor(colors.textTertiary))
				})
				settingsButton(m, "Add Command", beginAdd)
			})
			if len(l.cfg.AICommands) == 0 {
				ui.Text("No AI commands yet. Add one above.").Style(s.FontSize(m.v(11)), s.TextColor(colors.textTertiary))
			}
			for _, cmd := range l.cfg.AICommands {
				cmd := cmd
				ui.Row().Style(
					s.Width(s.Fill), s.Padding(m.v(7), m.v(8)), s.Radius(m.v(7)),
					s.Background(colors.card), s.Align(s.Center), s.Gap(m.v(8)),
				).Children(func() {
					ui.Column().Style(s.Grow(1), s.Gap(m.v(1))).Children(func() {
						ui.Text(cmd.Name).Style(s.FontSize(m.v(11.5)), s.TextColor(colors.textPrimary), s.SingleLine(true))
						ui.Text(cmd.Prompt).Style(s.FontSize(m.v(10)), s.TextColor(colors.textTertiary), s.SingleLine(true))
					})
					settingsButton(m, "Edit", func() { beginEdit(cmd) })
					settingsButton(m, "Delete", func() { remove(cmd.ID) })
				})
			}
			ui.Text(func() string { return status.Get() }).Style(
				s.FontSize(m.v(10.5)), s.TextColor(colors.textTertiary), s.MinHeight(m.v(14)),
			)
			if editing.Peek() != "" {
				ui.Column().Style(
					s.Width(s.Fill), s.Padding(m.v(9)), s.Gap(m.v(6)),
					s.Radius(m.v(8)), s.Background(colors.controlFill),
					s.BorderWidth(m.v(1)), s.BorderColor(colors.borderSoft),
				).Children(func() {
					ui.Text("Name").Style(s.FontSize(m.v(10)), s.TextColor(colors.textSecondary))
					ui.TextInput(name).Placeholder("Fix grammar").Style(
						s.Width(s.Fill), s.Height(m.v(28)), s.Padding(0, m.v(8)),
						s.Radius(m.v(6)), s.Background(colors.panelTop),
						s.BorderWidth(m.v(1)), s.BorderColor(colors.borderSoft),
						s.FontSize(m.v(11.5)), s.TextColor(colors.textPrimary),
					)
					ui.Text("Prompt").Style(s.FontSize(m.v(10)), s.TextColor(colors.textSecondary))
					ui.TextArea(prompt).Placeholder("Improve this text:\n{selection}").Style(
						s.Width(s.Fill), s.Height(m.v(86)), s.Padding(m.v(7), m.v(8)),
						s.Radius(m.v(6)), s.Background(colors.panelTop),
						s.BorderWidth(m.v(1)), s.BorderColor(colors.borderSoft),
						s.FontSize(m.v(11.5)), s.TextColor(colors.textPrimary),
					)
					ui.Text("Keyword (optional)").Style(s.FontSize(m.v(10)), s.TextColor(colors.textSecondary))
					ui.TextInput(keyword).Placeholder("grammar").Style(
						s.Width(s.Fill), s.Height(m.v(28)), s.Padding(0, m.v(8)),
						s.Radius(m.v(6)), s.Background(colors.panelTop),
						s.BorderWidth(m.v(1)), s.BorderColor(colors.borderSoft),
						s.FontSize(m.v(11.5)), s.TextColor(colors.textPrimary),
					)
					ui.Text("Placeholders: {selection} or {clipboard} for copied text, {date} and {time}. The command uses your default AI model.").
						Style(s.FontSize(m.v(10)), s.TextColor(colors.textTertiary), s.LineHeight(1.35))
					ui.Row().Style(s.Gap(m.v(7)), s.Justify(s.End)).Children(func() {
						settingsButton(m, "Cancel", cancel)
						settingsButton(m, "Save", save)
					})
				})
			}
		})
	})
}
