package main

import (
	"context"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

func (l *launcher) openAI() {
	if strings.TrimSpace(l.cfg.AIKey) == "" || strings.TrimSpace(aiBaseURL(l.cfg)) == "" {
		l.promptAISetup()
		return
	}
	l.newAIChat()
	l.aiOpen.Set(true)
	l.aiHistoryOpen.Set(false)
	l.aiError.Set("")
	l.emojiOpen.Set(false)
	l.clipOpen.Set(false)
	l.menu.Set(menuNone)
	l.query.Set("")
	l.aiModel.Set(aiModel(l.cfg))
	l.aiReasoning.Set(aiReasoning(l.cfg))
	l.scrollAI()
	l.focusAI()
}

func (l *launcher) promptAISetup() {
	l.menu.Set(menuNone)
	l.pending.Set(&confirmRequest{
		title:  "Configure Quick AI",
		body:   "Quick AI needs an API key and endpoint before it can answer. Add them in Preferences → AI, then try again.",
		action: "Open Preferences",
		glyph:  glyphSpark,
		tint:   tintPurple,
		run: func() error {
			l.openSettingsTab("ai")
			return nil
		},
	})
}

// openAIQuery starts a fresh conversation with q and asks it immediately.
func (l *launcher) openAIQuery(q string) {
	l.openAI()
	l.query.Set(q)
	l.submitAI()
}

func (l *launcher) openAIHistory() {
	l.aiHistoryOpen.Set(true)
	l.aiChats.Set(loadAIChats())
	l.aiError.Set("")
}

func (l *launcher) loadAIChat(chat aiChat) {
	l.aiChatID = chat.ID
	l.aiMessages.Set(append([]aiMessage(nil), chat.Messages...))
	if chat.Model == "" {
		l.aiModel.Set(aiModel(l.cfg))
	} else {
		l.aiModel.Set(chat.Model)
	}
	l.aiHistoryOpen.Set(false)
	l.aiError.Set("")
	l.focusAI()
	l.scrollAI()
}

func (l *launcher) newAIChat() {
	l.stopAI()
	l.aiChatID = ""
	l.aiMessages.Set([]aiMessage{})
	l.aiError.Set("")
	l.aiHistoryOpen.Set(false)
	l.query.Set("")
	l.focusAI()
	l.scrollAI()
}

func aiDotFrames() []ui.Keyframe {
	return []ui.Keyframe{
		{At: 0, Value: 0.25},
		{At: 220 * time.Millisecond, Value: 1, Ease: ui.EaseOut},
		{At: 650 * time.Millisecond, Value: 0.25, Ease: ui.EaseInOut},
	}
}

func (l *launcher) setAIThinking(busy bool) {
	for i, dot := range l.aiDots {
		if busy {
			dot.Play(aiDotFrames(), ui.KeyframeOptions{Repeat: ui.RepeatForever, Delay: time.Duration(i) * 110 * time.Millisecond})
		} else {
			dot.Stop()
		}
	}
}

func (l *launcher) closeAIState() {
	l.stopAI()
	l.aiOpen.Set(false)
	l.aiHistoryOpen.Set(false)
	l.aiError.Set("")
}

func (l *launcher) closeAI() {
	l.closeAIState()
	l.query.Set("")
	if l.input.Valid() {
		l.input.Focus()
	}
}

func (l *launcher) focusAI() {
	if l.panel == nil {
		return
	}
	l.after(20*time.Millisecond, func() {
		l.panel.Update(func() {
			if l.aiOpen.Peek() && l.aiInput.Valid() {
				l.aiInput.Focus()
			}
		})
	})
}

func (l *launcher) scrollAI() {
	l.after(30*time.Millisecond, func() {
		if l.panel == nil {
			return
		}
		l.panel.Update(func() {
			if l.aiScroll != nil {
				l.aiScroll.ScrollTo(0, 0)
			}
		})
	})
}

func (l *launcher) aiPost(fn func()) {
	if l.panel == nil {
		return
	}
	l.panel.Update(fn)
}

func (l *launcher) submitAI() {
	if !l.aiOpen.Peek() || l.aiBusy.Peek() {
		return
	}
	prompt := strings.TrimSpace(l.query.Peek())
	if prompt == "" {
		return
	}
	if strings.TrimSpace(l.cfg.AIKey) == "" {
		l.aiError.Set("Add an API key in Preferences → AI.")
		return
	}
	msgs := append([]aiMessage(nil), l.aiMessages.Peek()...)
	user := newAIMessage("user", prompt)
	answer := newAIMessage("assistant", "")
	msgs = append(msgs, user, answer)
	l.aiMessages.Set(msgs)
	l.query.Set("")
	l.aiError.Set("")
	l.aiBusy.Set(true)
	if l.aiChatID == "" {
		l.aiChatID = newAIChatID()
	}

	ctx, cancel := context.WithCancel(context.Background())
	l.aiCancel = cancel
	wire := make([]aiMessage, 0, len(msgs)-1)
	for _, m := range msgs[:len(msgs)-1] {
		wire = append(wire, aiMessage{Role: m.Role, Content: m.Content})
	}
	go func() {
		err := l.aiStream(ctx, l.cfg, wire, func(delta string) {
			l.aiPost(func() {
				if !l.aiOpen.Peek() || !l.aiBusy.Peek() {
					return
				}
				cur := append([]aiMessage(nil), l.aiMessages.Peek()...)
				for i := len(cur) - 1; i >= 0; i-- {
					if cur[i].ID == answer.ID {
						cur[i].Content += delta
						break
					}
				}
				l.aiMessages.Set(cur)
			})
		})
		l.aiPost(func() {
			if !l.aiOpen.Peek() {
				return
			}
			l.aiBusy.Set(false)
			l.aiCancel = nil
			if err != nil && ctx.Err() == nil {
				l.aiError.Set(err.Error())
			}
			l.saveAICurrentChat()
		})
	}()
}

func (l *launcher) stopAI() {
	if l.aiCancel != nil {
		l.aiCancel()
		l.aiCancel = nil
	}
	if l.aiBusy.Peek() {
		l.aiBusy.Set(false)
		l.saveAICurrentChat()
	}
}

func (l *launcher) saveAICurrentChat() {
	msgs := l.aiMessages.Peek()
	if len(msgs) == 0 {
		return
	}
	last := ""
	for _, m := range msgs {
		if m.Role == "assistant" && strings.TrimSpace(m.Content) != "" {
			last = m.Content
		}
	}
	if last == "" {
		return
	}
	if l.aiChatID == "" {
		l.aiChatID = newAIChatID()
	}
	chat := aiChat{
		ID:        l.aiChatID,
		Title:     aiChatTitle(msgs),
		Model:     l.aiModel.Peek(),
		Messages:  append([]aiMessage(nil), msgs...),
		UpdatedAt: time.Now().Unix(),
	}
	chats := append([]aiChat(nil), l.aiChats.Peek()...)
	updated := false
	for i := range chats {
		if chats[i].ID == chat.ID {
			chats[i] = chat
			updated = true
			break
		}
	}
	if !updated {
		chats = append([]aiChat{chat}, chats...)
	}
	if len(chats) > maxAIChats {
		chats = chats[:maxAIChats]
	}
	l.aiChats.Set(chats)
	_ = saveAIChats(chats)
}

func (l *launcher) copyLastAI() {
	msgs := l.aiMessages.Peek()
	for i := len(msgs) - 1; i >= 0; i-- {
		if msgs[i].Role == "assistant" && strings.TrimSpace(msgs[i].Content) != "" {
			mygo.Clipboard.WriteText(msgs[i].Content)
			l.showToast("Response copied", toastSuccess)
			return
		}
	}
	l.showToast("No response to copy", toastPlain)
}

func (l *launcher) aiActionMenu() []menuItem {
	return []menuItem{
		{label: "New Chat", glyph: glyphRefresh, run: l.newAIChat},
		{label: "Copy Last Response", glyph: glyphCopy, run: l.copyLastAI},
		{label: "Chat History", glyph: glyphList, run: l.openAIHistory},
	}
}

func (l *launcher) aiView() {
	m := l.metrics
	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Radius(m.radius),
		s.Background(colors.panelTop),
	).Children(func() {
		l.aiHeader(m)
		ui.ScrollView().Style(
			s.Grow(1), s.Width(s.Fill),
			s.Padding(m.v(18), m.v(24)),
		).ScrollbarInsets(s.Pad(m.v(8), m.v(7), m.v(8), 0)).
			ScrollbarStyle(ui.ScrollbarStyle{
				TrackWidth: m.v(10), ThumbWidth: m.v(5), Radius: m.v(3),
				Thumb: colors.textTertiary, Hover: colors.textSecondary, Active: colors.textPrimary,
			}).
			TrackScroll(l.aiScroll).
			Children(func() {
				ui.Dynamic(func() {
					if l.aiHistoryOpen.Get() {
						l.aiHistoryBody(m)
					} else {
						l.aiChatBody(m)
					}
				})
			})
		l.aiFooter(m)
	})
}

func (l *launcher) aiHeader(m paletteMetrics) {
	ui.Row().Style(
		s.Width(s.Fill), s.Height(m.v(64)), s.Padding(0, m.v(20)),
		s.Align(s.Center), s.Gap(m.v(8)),
		s.Background(colors.panelTop),
	).Children(func() {
		back := ui.Row().Style(
			s.Width(m.v(26)), s.Height(m.v(26)), s.Radius(m.v(13)),
			s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
			s.Hover(s.Background(colors.controlFill)),
		).Role(ui.RoleButton).Label("Back to application search").Focusable().OnClick(func() {
			if l.aiHistoryOpen.Peek() {
				l.aiHistoryOpen.Set(false)
				l.focusAI()
				return
			}
			l.closeAI()
		})
		back.Children(func() {
			ui.Icon(glyphArrowLeft).Style(s.Width(m.v(16)), s.Height(m.v(16)), s.TextColor(colors.textSecondary))
		})
		l.aiInput = ui.TextInput(l.query).
			Placeholder("Ask anything…").
			OnSubmit(l.submitAI).
			Label("Ask anything").
			Style(l.look.input, s.Grow(1), s.MinWidth(m.v(120)))
		l.aiModelSelect(m)
		l.aiReasoningSelect(m)
		l.keyCap("esc")
	})
}

func (l *launcher) aiModelSelect(m paletteMetrics) {
	choice := l.aiModel
	sel := ui.SelectBase(choice)
	sel.Trigger.Label("Model").Style(
		s.Width(m.v(132)), s.Height(m.v(26)), s.Padding(0, m.v(9)), s.Radius(m.v(13)),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(m.v(5)),
		s.Background(colors.controlFill),
		s.Hover(s.Background(colors.controlHover)),
		s.Cursor(s.CursorPointer), s.NoShrink(true),
	).Children(func() {
		ui.Text(func() string { return choice.Get() }).Style(
			s.FontSize(m.v(11.5)), s.TextColor(colors.textSecondary), s.SingleLine(true),
		)
		ui.Icon(glyphChevronDown).Style(s.Width(m.v(12)), s.Height(m.v(12)), s.TextColor(colors.textTertiary))
	})
	sel.Popup(func(panel ui.Element) {
		panel.Style(
			s.Background(colors.menu), s.Padding(m.v(6)), s.Radius(m.v(12)),
			s.BorderWidth(m.v(1)), s.BorderColor(colors.menuBorder),
			s.Shadow(s.BoxShadow{Y: m.v(8), Blur: m.v(24), Color: colors.shadow}),
		)
		choices := aiModelList(l.cfg)
		current := choice.Peek()
		for _, name := range choices {
			item := sel.Item(name).Label(name).Style(
				s.Height(m.v(30)), s.Width(s.Fill), s.Padding(0, m.v(8)), s.Radius(m.v(7)),
				s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(m.v(8)),
				s.Hover(s.Background(colors.controlFill)),
			)
			item.Children(func() {
				ui.Text(name).Style(s.Grow(1), s.FontSize(m.v(12.5)), s.TextColor(colors.textPrimary))
				if name == current {
					ui.Icon(glyphCheck).Style(s.Width(m.v(14)), s.Height(m.v(14)), s.TextColor(colors.success))
				}
			})
		}
	})
	ui.Watch(choice.Get, func(model, prev string) {
		if model == prev {
			return
		}
		l.cfg.AIModel = model
		_ = l.cfg.save()
	})
}

func (l *launcher) aiReasoningSelect(m paletteMetrics) {
	choice := l.aiReasoning
	sel := ui.SelectBase(choice)
	sel.Trigger.Label("Reasoning").Style(
		s.Width(m.v(94)), s.Height(m.v(26)), s.Padding(0, m.v(9)), s.Radius(m.v(13)),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(m.v(5)),
		s.Background(colors.controlFill),
		s.Hover(s.Background(colors.controlHover)),
		s.Cursor(s.CursorPointer), s.NoShrink(true),
	).Children(func() {
		ui.Text(func() string { return strings.Title(choice.Get()) }).Style(
			s.FontSize(m.v(11.5)), s.TextColor(colors.textSecondary), s.SingleLine(true),
		)
		ui.Icon(glyphChevronDown).Style(s.Width(m.v(12)), s.Height(m.v(12)), s.TextColor(colors.textTertiary))
	})
	sel.Popup(func(panel ui.Element) {
		panel.Style(
			s.Background(colors.menu), s.Padding(m.v(6)), s.Radius(m.v(12)),
			s.BorderWidth(m.v(1)), s.BorderColor(colors.menuBorder),
			s.Shadow(s.BoxShadow{Y: m.v(8), Blur: m.v(24), Color: colors.shadow}),
		)
		for _, level := range []string{"minimal", "low", "medium", "high"} {
			item := sel.Item(level).Label(strings.Title(level)).Style(
				s.Height(m.v(30)), s.Width(s.Fill), s.Padding(0, m.v(8)), s.Radius(m.v(7)),
				s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(m.v(8)),
				s.Hover(s.Background(colors.controlFill)),
			)
			item.Children(func() {
				ui.Text(strings.Title(level)).Style(s.Grow(1), s.FontSize(m.v(12.5)), s.TextColor(colors.textPrimary))
				if level == choice.Peek() {
					ui.Icon(glyphCheck).Style(s.Width(m.v(14)), s.Height(m.v(14)), s.TextColor(colors.success))
				}
			})
		}
	})
	ui.Watch(choice.Get, func(level, prev string) {
		if level == prev {
			return
		}
		l.cfg.AIReasoning = level
		_ = l.cfg.save()
	})
}

func (l *launcher) aiChatBody(m paletteMetrics) {
	msgs := l.aiMessages.Get()
	ui.Column().Style(s.Width(s.Fill), s.Gap(m.v(18))).Children(func() {
		if len(msgs) == 0 {
			ui.Column().Style(s.Gap(m.v(8)), s.Padding(m.v(10), m.v(4))).Children(func() {
				ui.Text("Ask anything.").Style(s.FontSize(m.v(18)), s.FontWeight(s.Medium), s.TextColor(colors.textPrimary))
				ui.Text("Quick AI answers with the model and endpoint configured in Preferences → AI.").
					Style(s.FontSize(m.v(12.5)), s.TextColor(colors.textTertiary), s.LineHeight(1.5))
			})
		}
		for _, msg := range msgs {
			if msg.Role == "user" {
				ui.Row().Style(s.Justify(s.End), s.Width(s.Fill)).Children(func() {
					ui.Text(msg.Content).Style(
						s.MaxWidth(m.v(560)), s.Padding(m.v(9), m.v(13)),
						s.Radius(m.v(12)), s.Background(colors.controlFill),
						s.FontSize(m.v(13)), s.LineHeight(1.45), s.TextColor(colors.textPrimary),
					)
				})
				continue
			}
			content := msg.Content
			if content == "" && l.aiBusy.Get() {
				content = "…"
			}
			ui.Row().Style(s.Width(s.Fill), s.Gap(m.v(8)), s.Align(s.Start)).Children(func() {
				ui.Box().Style(s.MarginTop(m.v(5))).Children(func() {
					l.iconTile(glyphSpark, tintPurple, m.v(32))
				})
				if content == "" && l.aiBusy.Get() {
					ui.Row().Style(
						s.Height(m.v(40)), s.Padding(0, m.v(15)),
						s.Radius(m.v(12)), s.Background(colors.menu),
						s.BorderWidth(m.v(1)), s.BorderColor(colors.borderSoft),
						s.Align(s.Center), s.Gap(m.v(5)),
					).Children(func() {
						for _, dot := range l.aiDots {
							ui.Box().Style(
								s.Width(m.v(5)), s.Height(m.v(5)), s.Radius(m.v(3)),
								s.Background(colors.textSecondary), ui.LiveOpacity(dot),
							)
						}
					})
					return
				}
				ui.Box().Style(
					s.MaxWidth(m.v(620)), s.Padding(m.v(11), m.v(14)),
					s.Radius(m.v(12)), s.Background(colors.menu),
					s.BorderWidth(m.v(1)), s.BorderColor(colors.borderSoft),
				).Children(func() {
					markdown.View(content, &l.aiMarkdown)
				})
			})
		}
		if errText := l.aiError.Get(); errText != "" {
			ui.Text(errText).Style(s.FontSize(m.v(12)), s.TextColor(colors.danger), s.LineHeight(1.4))
		}
	})
}
func (l *launcher) aiHistoryBody(m paletteMetrics) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(m.v(8))).Children(func() {
		ui.Text("Chat History").Style(s.FontSize(m.v(17)), s.FontWeight(s.Bold), s.TextColor(colors.textPrimary))
		chats := l.aiChats.Get()
		if len(chats) == 0 {
			ui.Text("No saved chats yet.").Style(s.FontSize(m.v(12.5)), s.TextColor(colors.textTertiary))
			return
		}
		for _, chat := range chats {
			chat := chat
			row := ui.Row().Style(
				s.Width(s.Fill), s.Padding(m.v(10), m.v(12)), s.Radius(m.v(9)),
				s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(m.v(10)),
				s.Background(colors.card), s.Hover(s.Background(colors.rowHover)),
				s.Cursor(s.CursorPointer),
			).Role(ui.RoleButton).Label(chat.Title).Focusable().
				OnClick(func() { l.loadAIChat(chat) })
			row.Children(func() {
				ui.Icon(glyphSpark).Style(s.Width(m.v(16)), s.Height(m.v(16)), s.TextColor(colors.textSecondary))
				ui.Column().Style(s.Grow(1), s.Gap(m.v(2))).Children(func() {
					ui.Text(chat.Title).Style(s.FontSize(m.v(12.5)), s.TextColor(colors.textPrimary), s.SingleLine(true))
					ui.Text(time.Unix(chat.UpdatedAt, 0).Format("Jan 2, 15:04")).
						Style(s.FontSize(m.v(10.5)), s.TextColor(colors.textTertiary))
				})
			})
		}
	})
}

func (l *launcher) aiFooter(m paletteMetrics) {
	ui.Row().Style(
		s.Width(s.Fill), s.Height(m.v(64)), s.Padding(0, m.v(18)),
		s.Align(s.Center), s.Background(colors.panelTop),
	).Children(func() {
		circle := ui.Row().Style(
			s.Width(m.barButton), s.Height(m.barButton), s.Radius(m.barRadius),
			s.Background(colors.controlFill),
			s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
		).Role(ui.RoleButton).Label("AI menu").Focusable().OnClick(l.toggleActions)
		circle.Children(func() {
			ui.Icon(glyphMenu).Style(s.Width(m.v(16)), s.Height(m.v(16)), s.TextColor(colors.textPrimary))
		})
		ui.Spacer()
		capsule := ui.Row().Style(l.look.actionGroup)
		capsule.Children(func() {
			ui.Row().Style(l.look.barButton, s.Hover(l.look.barHover)).OnClick(func() {
				if l.aiBusy.Peek() {
					l.stopAI()
					return
				}
				l.submitAI()
			}).Children(func() {
				ui.Text(func() string {
					if l.aiBusy.Get() {
						return "Stop"
					}
					return "Ask"
				}).Style(l.look.barText)
				l.keyCap("↵")
			})
			ui.Box().Style(s.Width(m.v(1)), s.Height(m.v(16)), s.Background(colors.border))
			ui.Row().Style(l.look.barButton, s.Hover(l.look.barHover)).OnClick(l.toggleActions).Children(func() {
				ui.Text("Actions").Style(l.look.barText)
				l.keyCap("Ctrl")
				l.keyCap("K")
			})
		})
	})
}
