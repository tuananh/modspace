package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"

	"modspace/raycastproto"
)

func (l *launcher) installedPokedex() (installedExtension, bool) {
	for _, ext := range l.cfg.Extensions {
		if ext.Slug == "pokedex" {
			if ext.Dir == "" {
				ext.Dir = extensionDirectory("pokedex")
			}
			return ext, true
		}
	}
	return installedExtension{}, false
}

func extensionItemKey(mon raycastproto.Mon) string {
	if mon.Key != "" {
		return mon.Key
	}
	return fmt.Sprintf("%d", mon.ID)
}

type extensionProfile struct {
	info raycastproto.DetailData
}

func (l *launcher) extensionUpdate(fn func()) {
	if l.panel != nil {
		l.panel.Update(fn)
	} else {
		fn()
	}
}

func (l *launcher) openExtensionPrototype() {
	installed, ok := l.installedPokedex()
	if !ok {
		l.showToast("Install Pokédex in Preferences → Extensions first", toastPlain)
		return
	}
	command := installed.Command
	if command == "" {
		command = "pokemon"
	}
	l.openExtensionCommand(installed.Dir, command, installed.Name, installed.Name, installed.Slug)
}

func (l *launcher) openExtensionCommand(dir, command, extensionName, commandTitle, slug string) {
	needsLoad := l.extWorker == nil || l.extDir != dir || l.extCommandName != command
	if needsLoad {
		if l.extWorker != nil {
			l.extWorker.Close()
			l.extWorker = nil
		}
		l.extRuntime = nil
		l.extMons = nil
		l.extFilters = nil
		l.extFilterHandler = ""
		l.extLoading.Set(true)
		l.extLoadID++
		l.extDir = dir
		l.extCommandName = command
		l.extExtensionName = commandTitle
		if l.extExtensionName == "" {
			l.extExtensionName = extensionName
		}
		l.extCommandTitle = commandTitle
	}
	l.extOpen.Set(true)
	l.extDetailOpen.Set(false)
	l.extFilterOpen.Set(false)
	l.extQuery.Set("")
	l.aiOpen.Set(false)
	l.emojiOpen.Set(false)
	l.clipOpen.Set(false)
	l.menu.Set(menuNone)
	if needsLoad {
		loadID := l.extLoadID
		bundled := slug == "pokedex" && command == "pokemon"
		l.extWorker = raycastproto.Start(dir, command, bundled, func(ext *raycastproto.Extension, snap raycastproto.Snapshot, err error) {
			apply := func() {
				if loadID != l.extLoadID || !l.extOpen.Peek() {
					return
				}
				if err != nil {
					l.extLoading.Set(false)
					l.extOpen.Set(false)
					l.showToast("Extension: "+err.Error(), toastPlain)
					return
				}
				l.extRuntime = ext
				l.extMarkdown.LoadImage = l.loadExtensionMarkdownImage
				l.extMarkdown.Block = l.extensionMarkdownBlock
				l.extMons = snap.Items
				l.extKind = snap.Layout.Kind
				l.extShowingDetail = snap.Layout.ShowingDetail
				l.extSelectionHandler = snap.Layout.SelectionHandler
				l.extColumns = snap.Layout.Columns
				l.extPlaceholder = snap.Layout.Placeholder
				l.extFilters = snap.Filters
				l.extFilterHandler = snap.FilterHandler
				l.extFilterValue = "all"
				l.extFilterTitle = "All Types"
				for _, filter := range snap.Filters {
					if filter.Value == "all" {
						l.extFilterTitle = filter.Title
						break
					}
				}
				l.extChosen.Set("")
				if len(snap.Items) > 0 {
					l.extChosen.Set(extensionItemKey(snap.Items[0]))
				}
				l.loadExtensionProfileCache()
				l.extLoading.Set(false)
				l.extDataRev.Update(func(n int) int { return n + 1 })
			}
			if l.panel != nil {
				l.panel.Update(apply)
			} else {
				apply()
			}
		})
	}
	l.after(20*time.Millisecond, func() {
		if l.panel != nil {
			l.panel.Update(func() {
				if l.extInput.Valid() {
					l.extInput.Focus()
				}
			})
		}
	})
}

func (l *launcher) requestExtensionImage(mon raycastproto.Mon) {
	key := mon.Image
	if key == "" {
		return
	}
	if l.extRequested[key] || l.extImages[key] != nil {
		return
	}
	l.extRequested[key] = true
	go func() {
		var data []byte
		if !strings.Contains(key, "://") && !strings.HasPrefix(key, "data:") && l.extDir != "" {
			path := key
			if !filepath.IsAbs(path) {
				path = filepath.Join(l.extDir, filepath.FromSlash(path))
			}
			read, err := os.ReadFile(path)
			if err != nil {
				// Raycast resolves command assets under assets/.
				read, err = os.ReadFile(filepath.Join(l.extDir, "assets", filepath.FromSlash(key)))
			}
			if err != nil {
				return
			}
			data = read
		} else {
			url := key
			if strings.Contains(url, "pokemon.com") {
				if m := pokemonImageID.FindStringSubmatch(url); len(m) == 2 {
					id := strings.TrimLeft(m[1], "0")
					if id == "" {
						id = "0"
					}
					url = fmt.Sprintf("https://raw.githubusercontent.com/PokeAPI/sprites/master/sprites/pokemon/other/official-artwork/%s.png", id)
				}
			}
			client := &http.Client{Timeout: 12 * time.Second}
			res, err := client.Get(url)
			if err != nil {
				return
			}
			defer res.Body.Close()
			if res.StatusCode < 200 || res.StatusCode >= 300 {
				return
			}
			read, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
			if err != nil {
				return
			}
			data = read
		}
		var src ui.ImageSource
		var decodeErr error
		if strings.HasSuffix(strings.ToLower(key), ".svg") || strings.HasPrefix(strings.TrimSpace(string(data)), "<svg") {
			src, decodeErr = ui.ParseSVG(data)
		} else {
			src, decodeErr = ui.DecodeBitmapScaled(data, 160)
		}
		if decodeErr != nil {
			return
		}
		if l.panel != nil {
			l.panel.Update(func() {
				l.extImages[key] = src
				l.extImageRev.Update(func(n int) int { return n + 1 })
			})
		}
	}()
}

func (l *launcher) closeExtensionPrototype() {
	l.extLoadID++
	l.extLoading.Set(false)
	// Keep a fully loaded extension warm. A pending load is discarded.
	if l.extRuntime == nil && l.extWorker != nil {
		l.extWorker.Close()
		l.extWorker = nil
	}
	if l.extFilterOpen.Peek() {
		l.extFilterOpen.Set(false)
		return
	}
	if l.extDetailOpen.Peek() {
		l.extDetailOpen.Set(false)
		l.refocusExtensionInput()
		return
	}
	l.extOpen.Set(false)
	l.extQuery.Set("")
	l.extChosen.Set("")
	if l.input.Valid() {
		l.input.Focus()
	}
}

func (l *launcher) refocusExtensionInput() {
	if l.panel != nil {
		l.panel.Update(func() {
			if l.extInput.Valid() {
				l.extInput.Focus()
			}
		})
	}
}

func (l *launcher) extFiltered() []raycastproto.Mon {
	l.extDataRev.Get()
	q := strings.ToLower(strings.TrimSpace(l.extQuery.Get()))
	if q == "" {
		return l.extMons
	}
	out := make([]raycastproto.Mon, 0, 120)
	for _, m := range l.extMons {
		if strings.Contains(strings.ToLower(m.Name), q) || strings.Contains(strings.ToLower(m.Num), q) {
			out = append(out, m)
		}
	}
	return out
}

func (l *launcher) chosenExtensionMon() (raycastproto.Mon, bool) {
	key := l.extChosen.Peek()
	for _, mon := range l.extMons {
		if extensionItemKey(mon) == key {
			return mon, true
		}
	}
	return raycastproto.Mon{}, false
}

func (l *launcher) openExtensionProfile() {
	mon, ok := l.chosenExtensionMon()
	if !ok {
		return
	}
	l.openExtensionProfileMon(mon)
}

func (l *launcher) openExtensionProfileMon(mon raycastproto.Mon) {
	if l.extWorker == nil {
		return
	}
	var handler string
	for _, action := range mon.Actions {
		if strings.Contains(strings.ToLower(action.Title), "profile") {
			handler = action.Handler
			break
		}
	}
	if handler == "" && len(mon.Actions) > 0 {
		handler = mon.Actions[0].Handler
	}
	if handler == "" {
		return
	}
	if os.Getenv("MODSPACE_PROTO_DEBUG") != "" {
		fmt.Println("profile handler:", mon.Name, mon.ID, handler, len(mon.Actions))
	}
	l.extChosen.Set(extensionItemKey(mon))
	l.extDetailKey = extensionItemKey(mon)
	l.extDetailImage = mon.Image
	l.extDetailInfo = raycastproto.DetailData{Title: mon.Name}
	l.requestExtensionImage(mon)
	if cached, ok := l.extProfiles[l.extDetailKey]; ok {
		l.extDetailInfo = cached.info
		l.extDetailOpen.Set(true)
		l.extDetailRev.Update(func(n int) int { return n + 1 })
		return
	}
	l.extDetailInfo = raycastproto.DetailData{}
	l.extDetailOpen.Set(true)
	l.extProfileReq++
	req := l.extProfileReq
	l.extWorker.Do(func(ext *raycastproto.Extension) {
		if err := ext.Dispatch(handler); err != nil {
			l.extensionUpdate(func() { l.showToast("Extension: "+err.Error(), toastPlain) })
			return
		}
		ext.Wait(700 * time.Millisecond)
		info := ext.DetailData()
		if info.Title == "" {
			info.Title = mon.Name
		}
		l.extensionUpdate(func() {
			l.extProfiles[l.extDetailKey] = extensionProfile{info: info}
			l.saveExtensionProfileCache()
			if req != l.extProfileReq || l.extDetailKey != extensionItemKey(mon) || !l.extDetailOpen.Peek() {
				return
			}
			l.extDetailInfo = info
			l.extDetailRev.Update(func(n int) int { return n + 1 })
		})
	})
}

func (l *launcher) runExtensionAction(handler string) {
	if l.extWorker == nil || handler == "" {
		return
	}
	l.extWorker.Do(func(ext *raycastproto.Extension) {
		err := ext.Dispatch(handler)
		ext.Wait(700 * time.Millisecond)
		info := raycastproto.DetailData{}
		var items []raycastproto.Mon
		var layout raycastproto.Layout
		if err == nil {
			info = ext.DetailData()
			items, _ = ext.Items()
			layout = ext.Layout()
		}
		l.extensionUpdate(func() {
			if err != nil {
				l.showToast("Extension: "+err.Error(), toastPlain)
				return
			}
			if info.Markdown != "" || info.Title != "" || len(info.Metadata) > 0 {
				l.extDetailInfo = info
				l.extDetailOpen.Set(true)
				l.extDetailRev.Update(func(n int) int { return n + 1 })
				return
			}
			l.extKind = layout.Kind
			l.extShowingDetail = layout.ShowingDetail
			l.extSelectionHandler = layout.SelectionHandler
			l.extColumns = layout.Columns
			l.extPlaceholder = layout.Placeholder
			l.extMons = items
			l.extChosen.Set("")
			if len(items) > 0 {
				l.extChosen.Set(extensionItemKey(items[0]))
			}
			l.extDataRev.Update(func(n int) int { return n + 1 })
		})
	})
}

func (l *launcher) extensionActionMenu() []menuItem {
	actions := l.extDetailInfo.Actions
	if !l.extDetailOpen.Peek() {
		mon, ok := l.chosenExtensionMon()
		if !ok {
			return nil
		}
		actions = mon.Actions
	}
	items := make([]menuItem, 0, len(actions))
	for _, action := range actions {
		action := action
		items = append(items, menuItem{label: action.Title, glyph: glyphArrowRight, run: func() {
			l.runExtensionAction(action.Handler)
		}})
	}
	return items
}

func (l *launcher) extensionView() {
	m := l.metrics
	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Radius(m.radius),
		s.Overflow(s.Clip),
		ui.GradientFill(ui.LinearGradient{Angle: 180, From: colors.panelTop, To: colors.panelBottom}),
	).Children(func() {
		ui.Dynamic(func() {
			if l.extLoading.Get() {
				ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(m.v(12))).Children(func() {
					ui.Spinner().Style(s.Width(m.v(24)), s.Height(m.v(24)), s.TextColor(colors.loader))
					ui.Text("Loading extension…").Style(s.FontSize(m.v(13)), s.TextColor(colors.textSecondary))
				})
				return
			}
			if l.extDetailOpen.Get() {
				l.extensionDetail(m)
				return
			}
			ui.Row().Style(
				s.Width(s.Fill), s.Height(m.v(74)), s.Padding(0, m.v(22)),
				s.Align(s.Center), s.Gap(m.v(14)),
			).Children(func() {
				back := ui.Row().Style(
					s.Width(m.v(26)), s.Height(m.v(26)),
					s.Align(s.Center), s.Justify(s.Center),
					s.Cursor(s.CursorPointer), s.Radius(m.v(13)),
					s.Hover(s.Background(colors.controlHover)),
				).Role(ui.RoleButton).Label("Back to application search").Focusable().
					OnClick(l.closeExtensionPrototype)
				back.Children(func() {
					ui.Icon(glyphArrowLeft).Style(
						s.Width(m.v(21)), s.Height(m.v(21)), s.TextColor(colors.textPrimary),
					)
				})
				l.extInput = ui.TextInput(l.extQuery).
					Placeholder(func() string {
						if l.extPlaceholder != "" {
							return l.extPlaceholder
						}
						return "Search…"
					}()).
					Label("Search the Pokedex").
					Style(
						s.Grow(1), s.Height(m.v(38)), s.BorderWidth(0),
						s.Background(s.Transparent), s.FontSize(m.v(19)),
						s.TextColor(colors.textPrimary), s.PlaceholderColor(colors.textTertiary),
						s.Padding(0),
					)
				if len(l.extFilters) > 0 {
					allTypes := ui.Row().Style(
						s.Align(s.Center), s.Gap(m.v(7)), s.Padding(0, m.v(6)),
						s.Radius(m.v(8)), s.Cursor(s.CursorPointer),
						s.Hover(s.Background(colors.controlHover)),
					).Role(ui.RoleButton).Label("Filter by Pokémon type").OnClick(l.openExtensionFilter)
					allTypes.Children(func() {
						extensionPokeball(m.v(17))
						ui.Dynamic(func() {
							l.extDataRev.Get()
							title := l.extFilterTitle
							if title == "" {
								title = "All Types"
							}
							ui.Text(title).Style(
								s.FontSize(m.v(13.5)), s.TextColor(colors.textPrimary), s.NoShrink(true),
							)
						})
						ui.Icon(glyphChevronDown).Style(
							s.Width(m.v(13)), s.Height(m.v(13)), s.TextColor(colors.textTertiary),
						)
					})
				}
			})
			if l.extKind == "List" && l.extShowingDetail {
				l.extensionListDetail(m)
			} else {
				ui.ScrollView().Style(
					s.Grow(1), s.Width(s.Fill), s.Padding(0, m.v(22)),
				).TrackScroll(l.extScroll).Children(func() {
					ui.Dynamic(func() {
						mons := l.extFiltered()
						if len(mons) == 0 {
							ui.Text("No items found").Style(
								s.FontSize(m.v(14)), s.TextColor(colors.textTertiary), s.Padding(m.v(18), 0),
							)
							return
						}
						if l.extKind == "List" {
							l.extensionList(m, mons)
							return
						}
						cols := l.extColumns
						if cols <= 0 {
							cols = 6
						}
						rowHeight := m.v(162)
						totalRows := (len(mons) + cols - 1) / cols
						first := int(l.extScroll.Y()/rowHeight) - 1
						if first < 0 {
							first = 0
						}
						last := first + 5
						if last > totalRows {
							last = totalRows
						}
						gen := mons[min(first*cols, len(mons)-1)].Generation
						ui.Column().Style(s.Width(s.Fill)).Children(func() {
							if gen != "" {
								ui.Text(gen).Style(
									s.FontSize(m.v(12)), s.TextColor(colors.textSecondary),
									s.Padding(m.v(2), 0, m.v(10)),
								)
							}
							if first > 0 {
								ui.Spacer().Style(s.Height(float32(first) * rowHeight))
							}
							for row := first; row < last; row++ {
								start := row * cols
								ui.Row().Style(s.Width(s.Fill), s.Gap(m.v(10))).Children(func() {
									for j := start; j < start+cols && j < len(mons); j++ {
										l.extensionCell(m, mons[j])
									}
								})
								ui.Spacer().Style(s.Height(m.v(12)))
							}
							if last < totalRows {
								ui.Spacer().Style(s.Height(float32(totalRows-last) * rowHeight))
							}
						})
					})
				})
			}
			l.extensionFooter(m)
			l.extensionFilterPopover(m)
		})
	})
}

func extensionPokeball(size float32) ui.Element {
	ball := ui.Box().Style(
		s.Width(size), s.Height(size), s.Radius(size/2),
		s.Background(s.Hex("#ef4b57")), s.BorderWidth(1), s.BorderColor(s.Hex("#3a3042")),
		s.Align(s.Center), s.Justify(s.Center),
	)
	ball.Children(func() {
		ui.Box().Style(
			s.Width(size*0.42), s.Height(size*0.42), s.Radius(size),
			s.Background(s.Hex("#ffffff")), s.BorderWidth(1), s.BorderColor(s.Hex("#3a3042")),
		)
	})
	return ball
}

type cachedProfile struct {
	Info raycastproto.DetailData `json:"info"`
}

func (l *launcher) profileCachePath() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "modspace", "pokedex-profiles-v4.json")
}

func (l *launcher) loadExtensionProfileCache() {
	path := l.profileCachePath()
	if path == "" {
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var cached map[string]cachedProfile
	if json.Unmarshal(data, &cached) != nil {
		return
	}
	for key, value := range cached {
		l.extProfiles[key] = extensionProfile{info: value.Info}
	}
}

func (l *launcher) saveExtensionProfileCache() {
	path := l.profileCachePath()
	if path == "" {
		return
	}
	out := make(map[string]cachedProfile, len(l.extProfiles))
	for key, profile := range l.extProfiles {
		out[key] = cachedProfile{Info: profile.info}
	}
	data, err := json.Marshal(out)
	if err != nil {
		return
	}
	_ = os.MkdirAll(filepath.Dir(path), 0o700)
	_ = os.WriteFile(path, data, 0o600)
}

func (l *launcher) selectExtensionListItem(mon raycastproto.Mon) {
	handler := l.extSelectionHandler
	if handler == "" || l.extWorker == nil || mon.ItemID == "" {
		return
	}
	l.extWorker.Do(func(ext *raycastproto.Extension) {
		if err := ext.DispatchArgs(handler, []any{mon.ItemID}); err != nil {
			l.extensionUpdate(func() { l.showToast("Extension selection: "+err.Error(), toastPlain) })
			return
		}
		ext.Wait(700 * time.Millisecond)
		mons, err := ext.Items()
		if err != nil {
			return
		}
		l.extensionUpdate(func() {
			key := extensionItemKey(mon)
			for _, updated := range mons {
				if mon.ItemID != "" && updated.ItemID == mon.ItemID {
					key = extensionItemKey(updated)
					break
				}
			}
			l.extMons = mons
			l.extChosen.Set(key)
			l.extDataRev.Update(func(n int) int { return n + 1 })
		})
	})
}

func (l *launcher) extensionListDetail(m paletteMetrics) {
	ui.Row().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Start)).Children(func() {
		ui.ScrollView().Style(
			s.Width(m.v(280)), s.Height(s.Fill), s.Padding(0, m.v(16)),
		).TrackScroll(l.extScroll).Children(func() {
			ui.Dynamic(func() {
				mons := l.extFiltered()
				l.extensionList(m, mons)
			})
		})
		ui.Box().Style(s.Width(1), s.Height(s.Fill), s.Background(colors.borderSoft))
		ui.ScrollView().Style(
			s.Grow(1), s.Height(s.Fill), s.Padding(m.v(6), m.v(20)),
		).Children(func() {
			ui.Dynamic(func() {
				l.extDataRev.Get()
				key := l.extChosen.Get()
				for _, mon := range l.extMons {
					if extensionItemKey(mon) == key {
						if mon.DetailMarkdown != "" {
							markdown.View(mon.DetailMarkdown, &l.extMarkdown)
							ui.Spacer().Style(s.Height(m.v(80)))
						}
						l.extensionMetadata(m, mon.Detail, true)
						return
					}
				}
			})
		})
	})
}

func (l *launcher) extensionList(m paletteMetrics, mons []raycastproto.Mon) {
	l.extImageRev.Get()
	const rowHeight = float32(46)
	totalRows := len(mons)
	first := int(l.extScroll.Y()/rowHeight) - 1
	if first < 0 {
		first = 0
	}
	last := first + 12
	if last > totalRows {
		last = totalRows
	}
	if first > 0 {
		ui.Spacer().Style(s.Height(float32(first) * rowHeight))
	}
	for i := first; i < last; i++ {
		mon := mons[i]
		if mon.Generation != "" && (i == 0 || mons[i-1].Generation != mon.Generation) {
			ui.Text(mon.Generation).Style(
				s.FontSize(m.v(11.5)), s.TextColor(colors.textTertiary),
				s.Padding(m.v(8), m.v(10), m.v(4)),
			)
		}
		selected := extensionItemKey(mon) == l.extChosen.Peek()
		row := ui.Row().Style(
			s.Width(s.Fill), s.Height(m.v(42)), s.Padding(0, m.v(10)), s.Radius(m.v(8)),
			s.Gap(m.v(10)), s.Align(s.Center), s.Cursor(s.CursorPointer),
			s.Hover(s.Background(colors.rowHover)),
		)
		if selected {
			row = row.Style(s.Background(s.RGBA(colors.accent.R, colors.accent.G, colors.accent.B, 0.16)))
		}
		row.Role(ui.RoleButton).Label(mon.Name).OnClick(func() {
			l.extChosen.Set(extensionItemKey(mon))
			if l.extShowingDetail {
				l.selectExtensionListItem(mon)
			} else {
				l.runExtensionPrimary()
			}
		})
		row.Children(func() {
			if mon.Image != "" {
				if bmp := l.extImages[mon.Image]; bmp != nil {
					ui.Image(func() ui.ImageSource { return bmp }).Fit(ui.Contain).Style(s.Width(m.v(24)), s.Height(m.v(24)))
				} else {
					l.requestExtensionImage(mon)
				}
			}
			ui.Column().Style(s.Grow(1), s.Gap(m.v(1))).Children(func() {
				ui.Text(mon.Name).Style(s.FontSize(m.v(13)), s.FontWeight(s.Medium), s.TextColor(colors.textPrimary), s.SingleLine(true))
				if mon.Num != "" {
					ui.Text(mon.Num).Style(s.FontSize(m.v(11)), s.TextColor(colors.textTertiary), s.SingleLine(true))
				}
			})
		})
	}
	if last < totalRows {
		ui.Spacer().Style(s.Height(float32(totalRows-last) * rowHeight))
	}
}

func (l *launcher) extensionCell(m paletteMetrics, mon raycastproto.Mon) {
	l.extImageRev.Get()
	chosen := l.extChosen.Peek() == extensionItemKey(mon)
	cell := ui.Column().Style(
		s.Width(m.v(108)), s.Gap(m.v(5)), s.Cursor(s.CursorPointer),
	)
	cell.Role(ui.RoleButton).Label(mon.Name).OnClick(func() {
		l.openExtensionProfileMon(mon)
	})
	cell.Children(func() {
		art := ui.Box().Style(
			s.Width(m.v(108)), s.Height(m.v(100)), s.Radius(m.v(12)),
			s.Background(colors.card), s.BorderWidth(2),
			s.BorderColor(s.Transparent),
			s.Align(s.Center), s.Justify(s.Center),
		)
		if chosen {
			art = art.Style(s.BorderColor(colors.accent))
		} else {
			art = art.Style(s.Hover(s.Background(colors.controlHover)))
		}
		art.Children(func() {
			if bmp := l.extImages[mon.Image]; bmp != nil {
				ui.Image(func() ui.ImageSource { return bmp }).Fit(ui.Contain).Style(s.Width(m.v(92)), s.Height(m.v(92)))
			} else {
				l.requestExtensionImage(mon)
				ui.Icon(glyphGlobe).Style(s.Width(22), s.Height(22), s.TextColor(colors.textTertiary))
			}
		})
		ui.Text(mon.Name).Style(
			s.FontSize(m.v(13.5)), s.FontWeight(s.Bold), s.TextColor(colors.textPrimary),
			s.SingleLine(true), s.Padding(0, m.v(2)),
		)
		ui.Text(mon.Num).Style(
			s.FontSize(m.v(11.5)), s.TextColor(colors.textTertiary), s.SingleLine(true), s.Padding(0, m.v(2)),
		)
	})
}

func (l *launcher) openExtensionFilter() {
	if len(l.extFilters) == 0 || l.extFilterHandler == "" {
		return
	}
	l.extFilterOpen.Set(!l.extFilterOpen.Peek())
}

func (l *launcher) extensionFilterPopover(m paletteMetrics) {
	ui.Show(func() bool { return l.extFilterOpen.Get() }, func() {
		fill := s.Of(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0))
		ui.Box().Style(fill).OnClick(func() { l.extFilterOpen.Set(false) })
		panel := ui.Column().Style(
			l.look.menuPanel,
			s.Top(m.v(64)), s.Right(m.v(18)), s.Width(m.v(230)), s.Height(m.v(300)),
		)
		panel = l.glassify(panel, false)
		panel.Children(func() {
			ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(m.v(1))).Children(func() {
					for _, filter := range l.extFilters {
						filter := filter
						row := ui.Row().Style(
							l.look.menuRow, s.Hover(l.look.menuHover),
							s.When(func() bool {
								return filter.Value == l.extFilterValue
							}, l.look.menuHover),
						).OnClick(func() {
							l.extFilterOpen.Set(false)
							l.selectExtensionFilter(filter)
						})
						row.Children(func() {
							ui.Text(filter.Title).Style(l.look.menuText)
							ui.Spacer()
							if filter.Value == l.extFilterValue {
								ui.Icon(glyphCheck).Style(s.Width(m.v(14)), s.Height(m.v(14)), s.TextColor(colors.textPrimary))
							}
						})
					}
				})
			})
		})
	})
}

func (l *launcher) selectExtensionFilter(filter raycastproto.Filter) {
	handler := l.extFilterHandler
	if handler == "" || l.extWorker == nil {
		return
	}
	l.extFilterValue = filter.Value
	l.extFilterTitle = filter.Title
	l.extDataRev.Update(func(n int) int { return n + 1 })
	l.extWorker.Do(func(ext *raycastproto.Extension) {
		if err := ext.DispatchArgs(handler, []any{filter.Value}); err != nil {
			l.extensionUpdate(func() { l.showToast("Extension filter: "+err.Error(), toastPlain) })
			return
		}
		ext.Wait(700 * time.Millisecond)
		mons, err := ext.Items()
		if err != nil {
			l.extensionUpdate(func() { l.showToast("Extension filter: "+err.Error(), toastPlain) })
			return
		}
		l.extensionUpdate(func() {
			l.extMons = mons
			l.extChosen.Set("")
			if len(mons) > 0 {
				l.extChosen.Set(extensionItemKey(mons[0]))
			}
			l.extScroll.ScrollTo(0, 0)
			l.extDataRev.Update(func(n int) int { return n + 1 })
		})
	})
}

func (l *launcher) extensionPrimaryAction() (string, string) {
	if l.extDetailOpen.Peek() {
		if len(l.extDetailInfo.Actions) > 0 {
			a := l.extDetailInfo.Actions[0]
			if a.Title != "" && a.Handler != "" {
				return a.Title, a.Handler
			}
		}
		return "", ""
	}
	mon, ok := l.chosenExtensionMon()
	if !ok || len(mon.Actions) == 0 {
		return "", ""
	}
	a := mon.Actions[0]
	return a.Title, a.Handler
}

func (l *launcher) runExtensionPrimary() {
	if l.extDetailOpen.Peek() {
		l.openExtensionDetailPrimary()
		return
	}
	mon, ok := l.chosenExtensionMon()
	if !ok || len(mon.Actions) == 0 {
		return
	}
	action := mon.Actions[0]
	if strings.Contains(strings.ToLower(action.Title), "profile") {
		l.openExtensionProfileMon(mon)
		return
	}
	l.runExtensionAction(action.Handler)
}

func (l *launcher) extensionFooter(m paletteMetrics) {
	ui.Row().Style(
		s.Width(s.Fill), s.Height(m.v(64)), s.Padding(0, m.v(18)),
		s.Align(s.Center), s.Background(s.Transparent),
	).Children(func() {
		left := ui.Row().Style(l.look.actionGroup)
		left = l.glassify(left, true)
		left.Children(func() {
			ui.Row().Style(l.look.barButton, s.Hover(l.look.barHover)).Children(func() {
				extensionPokeball(m.v(19))
				name := l.extExtensionName
				if name == "" {
					name = "Extension"
				}
				ui.Text(name).Style(l.look.barText)
			})
		})
		ui.Spacer()
		label, _ := l.extensionPrimaryAction()
		if label != "" {
			capsule := ui.Row().Style(l.look.actionGroup)
			capsule = l.glassify(capsule, true)
			capsule.Children(func() {
				ui.Row().Style(l.look.barButton, s.Hover(l.look.barHover)).OnClick(l.runExtensionPrimary).Children(func() {
					ui.Text(label).Style(l.look.barText)
					l.keyCap("↵")
				})
				ui.Box().Style(s.Width(m.v(1)), s.Height(m.v(16)), s.Background(colors.border))
				ui.Row().Style(l.look.barButton, s.Hover(l.look.barHover)).OnClick(l.toggleActions).Children(func() {
					ui.Text("Actions").Style(l.look.barText)
					l.keyCap("Ctrl")
					l.keyCap("K")
				})
			})
		}
	})
}

func (l *launcher) extensionMarkdownBlock(d *parser.Document, i int) bool {
	m := l.metrics
	if d.Block(i).Kind != parser.Table {
		return false
	}
	for row := range d.Children(i) {
		header := d.Block(row).Header
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Stretch)).Children(func() {
			for cell := range d.Children(row) {
				text, images := tableCell(d, cell)
				cellBox := ui.Column().Style(
					s.Grow(1), s.MinWidth(0), s.Padding(m.v(8)),
					s.BorderWidth(1), s.BorderColor(colors.borderSoft),
					s.Gap(m.v(4)), s.Align(s.Center), s.Justify(s.Center),
				)
				cellBox.Children(func() {
					if len(images) > 0 {
						if src, err := l.loadExtensionMarkdownImage(images[0]); err == nil && src != nil {
							ui.Image(func() ui.ImageSource { return src }).Fit(ui.Contain).Style(s.Width(m.v(78)), s.Height(m.v(78)))
						}
					}
					if text != "" {
						fontSize := m.v(11.5)
						weight := s.Medium
						if header {
							fontSize = m.v(12)
							weight = s.Medium
						}
						ui.Text(text).Style(
							s.FontSize(fontSize), s.FontWeight(weight),
							s.TextColor(colors.textPrimary), s.TextAlign(s.Center),
						)
					}
				})
			}
		})
	}
	return true
}

func tableCell(d *parser.Document, i int) (string, []string) {
	var text strings.Builder
	var images []string
	for _, n := range d.Inlines(i) {
		switch n.Kind {
		case parser.Text, parser.Code:
			if text.Len() > 0 {
				text.WriteByte(' ')
			}
			text.WriteString(strings.TrimSpace(n.Text))
		case parser.Image:
			if n.Dest != "" {
				images = append(images, n.Dest)
			}
		case parser.HTML:
			if m := htmlImageTag.FindStringSubmatch(n.Text); len(m) == 3 {
				images = append(images, m[1])
			}
		}
	}
	return strings.TrimSpace(text.String()), images
}

type profileHero struct {
	Title    string
	Japanese string
	Genus    string
	Flavor   string
	Body     string
}

func parseProfileHero(md string) profileHero {
	var h profileHero
	lines := strings.Split(md, "\n")
	stage := 0
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		switch {
		case stage == 0 && strings.HasPrefix(line, "# "):
			h.Title = strings.TrimSpace(strings.TrimPrefix(line, "# "))
			stage = 1
		case stage == 1 && !strings.HasPrefix(line, "#") && !strings.HasPrefix(line, "<img"):
			h.Japanese = line
			stage = 2
		case stage >= 1 && strings.HasPrefix(line, "### "):
			h.Genus = strings.TrimSpace(strings.TrimPrefix(line, "### "))
			stage = 3
		case stage == 3 && !strings.HasPrefix(line, "#") && !strings.HasPrefix(line, "<img"):
			h.Flavor = line
			stage = 4
		}
	}
	if i := strings.Index(md, "\n## "); i >= 0 {
		h.Body = strings.TrimSpace(md[i+1:])
	}
	return h
}

func (l *launcher) openExtensionDetailPrimary() {
	if len(l.extDetailInfo.Actions) == 0 {
		return
	}
	l.runExtensionAction(l.extDetailInfo.Actions[0].Handler)
}

func (l *launcher) extensionDetailMetadata(m paletteMetrics) {
	l.extensionMetadata(m, l.extDetailInfo.Metadata, false)
}

func (l *launcher) extensionMetadata(m paletteMetrics, items []raycastproto.MetadataItem, compact bool) {
	l.extImageRev.Get()
	for _, item := range items {
		switch item.Kind {
		case "separator":
			ui.Box().Style(
				s.Width(s.Fill), s.Height(1), s.Background(colors.borderSoft),
				s.Margin(m.v(9), 0),
			)
		case "link":
			ui.Column().Style(s.Width(s.Fill), s.Gap(2), s.Padding(0, 0, m.v(8))).Children(func() {
				ui.Text(item.Title).Style(s.FontSize(m.v(11.5)), s.TextColor(colors.textTertiary))
				row := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(m.v(8)), s.Cursor(s.CursorPointer))
				row.OnClick(func() {
					if item.Target != "" {
						_ = l.openExternal(item.Target)
					}
				}).Children(func() {
					ui.Text(item.Text).Style(s.FontSize(m.v(13.5)), s.FontWeight(s.Medium), s.TextColor(colors.textPrimary))
					ui.Spacer()
					ui.Icon(glyphArrowRight).Style(s.Width(m.v(13)), s.Height(m.v(13)), s.TextColor(colors.textTertiary))
				})
			})
		case "label":
			if compact {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(0, 0, m.v(7))).Children(func() {
					ui.Text(item.Title).Style(s.FontSize(m.v(11.5)), s.TextColor(colors.textTertiary))
					ui.Spacer()
					if item.Icon != "" {
						l.requestExtensionImage(raycastproto.Mon{Image: item.Icon})
						if icon := l.extImages[item.Icon]; icon != nil {
							ui.Image(func() ui.ImageSource { return icon }).Fit(ui.Contain).Style(s.Width(m.v(14)), s.Height(m.v(14)))
						}
					}
					if item.Text != "" {
						ui.Text(item.Text).Style(s.FontSize(m.v(12.5)), s.FontWeight(s.Medium), s.TextColor(colors.textPrimary))
					}
				})
				break
			}
			ui.Column().Style(s.Width(s.Fill), s.Gap(2), s.Padding(0, 0, m.v(8))).Children(func() {
				ui.Text(item.Title).Style(s.FontSize(m.v(11.5)), s.TextColor(colors.textTertiary))
				if item.Text != "" {
					ui.Text(item.Text).Style(s.FontSize(m.v(13.5)), s.FontWeight(s.Medium), s.TextColor(colors.textPrimary))
				}
			})
		case "tags":
			ui.Column().Style(s.Width(s.Fill), s.Gap(m.v(5)), s.Padding(0, 0, m.v(8))).Children(func() {
				ui.Text(item.Title).Style(s.FontSize(m.v(11.5)), s.TextColor(colors.textTertiary))
				ui.Row().Style(s.Width(s.Fill), s.Gap(m.v(5)), s.Wrap(true)).Children(func() {
					for _, tag := range item.Tags {
						background := colors.controlFill
						foreground := colors.textSecondary
						if strings.HasPrefix(tag.Color, "#") {
							background = s.Hex(tag.Color)
							foreground = s.Hex("#211d2e")
						}
						pill := ui.Row().Style(
							s.Background(background), s.Padding(m.v(3), m.v(7)),
							s.Radius(m.v(6)), s.Gap(m.v(4)), s.Align(s.Center),
						)
						pill.Children(func() {
							if tag.Icon != "" {
								l.requestExtensionImage(raycastproto.Mon{Image: tag.Icon})
								if icon := l.extImages[tag.Icon]; icon != nil {
									ui.Image(func() ui.ImageSource { return icon }).Fit(ui.Contain).Style(s.Width(m.v(13)), s.Height(m.v(13)))
								}
							}
							ui.Text(tag.Text).Style(s.FontSize(m.v(11.5)), s.TextColor(foreground))
						})
					}
				})
			})
		}
	}
}

func (l *launcher) extensionDetailFooter(m paletteMetrics) {
	title := l.extDetailInfo.Title
	if title == "" {
		title = "Pokédex"
	}
	ui.Row().Style(
		s.Width(s.Fill), s.Height(m.v(64)), s.Padding(0, m.v(18)),
		s.Align(s.Center), s.Background(s.Transparent),
	).Children(func() {
		left := ui.Row().Style(l.look.actionGroup)
		left = l.glassify(left, true)
		left.Children(func() {
			ui.Row().Style(l.look.barButton).Children(func() {
				extensionPokeball(m.v(19))
				ui.Text(title).Style(l.look.barText)
			})
		})
		ui.Spacer()
		capsule := ui.Row().Style(l.look.actionGroup)
		capsule = l.glassify(capsule, true)
		capsule.Children(func() {
			label := "Open"
			if len(l.extDetailInfo.Actions) > 0 && l.extDetailInfo.Actions[0].Title != "" {
				label = l.extDetailInfo.Actions[0].Title
			}
			ui.Row().Style(l.look.barButton, s.Hover(l.look.barHover)).OnClick(l.openExtensionDetailPrimary).Children(func() {
				ui.Text(label).Style(l.look.barText)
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

func (l *launcher) extensionDetail(m paletteMetrics) {
	l.extDetailRev.Get()
	l.extImageRev.Get()
	h := parseProfileHero(l.extDetailInfo.Markdown)
	if h.Title == "" {
		h.Title = l.extDetailInfo.Title
	}
	ui.Row().Style(s.Width(s.Fill), s.Height(m.v(58)), s.Padding(0, m.v(20)), s.Align(s.Center)).Children(func() {
		back := ui.Row().Style(
			s.Width(m.v(28)), s.Height(m.v(28)), s.Radius(m.v(14)),
			s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
			s.Hover(s.Background(colors.controlHover)),
		).Role(ui.RoleButton).Label("Back to Pokedex").Focusable().OnClick(func() {
			l.extDetailOpen.Set(false)
			l.refocusExtensionInput()
		})
		back.Children(func() {
			ui.Icon(glyphArrowLeft).Style(s.Width(m.v(20)), s.Height(m.v(20)), s.TextColor(colors.textSecondary))
		})
	})
	ui.Row().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Start)).Children(func() {
		ui.ScrollView().Style(
			s.Grow(1), s.Height(s.Fill), s.Padding(m.v(4), m.v(28)),
		).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(m.v(8))).Children(func() {
				if h.Title != "" {
					ui.Text(h.Title).Style(
						s.FontSize(m.v(28)), s.FontWeight(s.Bold),
						s.TextColor(colors.textPrimary), s.LineHeight(1.08),
					)
				}
				if h.Japanese != "" {
					ui.Text(h.Japanese).Style(s.FontSize(m.v(13.5)), s.TextColor(colors.textSecondary))
				}
				if h.Genus != "" {
					ui.Text(h.Genus).Style(
						s.FontSize(m.v(15)), s.FontWeight(s.Bold),
						s.TextColor(colors.textPrimary), s.Padding(m.v(6), 0, 0),
					)
				}
				if h.Flavor != "" {
					ui.Text(h.Flavor).Style(
						s.FontSize(m.v(13.5)), s.LineHeight(1.45),
						s.TextColor(colors.textPrimary), s.Padding(0, 0, m.v(6)),
					)
				}
				if bmp := l.extImages[l.extDetailImage]; bmp != nil {
					ui.Image(func() ui.ImageSource { return bmp }).Fit(ui.Contain).Style(
						s.Width(180), s.Height(180), s.AlignSelf(s.Center),
						s.Padding(m.v(4), 0, m.v(4)),
					)
				}
				if h.Body != "" {
					markdown.View(h.Body, &l.extMarkdown)
				}
			})
		})
		ui.Box().Style(s.Width(1), s.Height(s.Fill), s.Background(colors.borderSoft))
		ui.ScrollView().Style(
			s.Width(m.v(250)), s.Height(s.Fill), s.Padding(m.v(14), m.v(20)),
		).Children(func() {
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				l.extensionDetailMetadata(m)
			})
		})
	})
	l.extensionDetailFooter(m)
}

var (
	htmlImageTag   = regexp.MustCompile(`(?is)<img\b[^>]*?src="([^"]+)"[^>]*?alt="([^"]*)"[^>]*?>`)
	pokemonImageID = regexp.MustCompile(`/(\d+)\.png`)
)

func (l *launcher) loadExtensionMarkdownImage(url string) (ui.ImageSource, error) {
	l.extMarkdownMu.Lock()
	if src, ok := l.extMarkdownImages[url]; ok {
		l.extMarkdownMu.Unlock()
		return src, nil
	}
	l.extMarkdownMu.Unlock()
	imageURL := url
	if strings.Contains(url, "pokemon.com") {
		if m := pokemonImageID.FindStringSubmatch(url); len(m) == 2 {
			id := strings.TrimLeft(m[1], "0")
			if id == "" {
				id = "0"
			}
			imageURL = fmt.Sprintf("https://raw.githubusercontent.com/PokeAPI/sprites/master/sprites/pokemon/other/official-artwork/%s.png", id)
		}
	}
	client := &http.Client{Timeout: 12 * time.Second}
	res, err := client.Get(imageURL)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, fmt.Errorf("image: HTTP %d", res.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	bmp, err := ui.DecodeBitmapScaled(data, 96)
	if err != nil {
		return nil, err
	}
	l.extMarkdownMu.Lock()
	l.extMarkdownImages[url] = bmp
	l.extMarkdownMu.Unlock()
	return bmp, nil
}
