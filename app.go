package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"

	"modspace/internal/calculator"
	"modspace/raycastproto"
)

const (
	appName = "modspace"
)

var appVersion = "dev"

// menuKind is which of the palette's pop-over menus is open.
type menuKind int

const (
	menuNone menuKind = iota
	menuActions
	menuOptions
)

// menuItem is a row of the Actions or Options menu.
type menuItem struct {
	label    string
	shortcut string
	glyph    *ui.SVG
	checked  bool
	disabled bool
	run      func()
}

// toast is a transient message pill above the footer.
type toast struct {
	text string
	tone toastTone
}

type toastTone int

const (
	toastPlain toastTone = iota
	toastSuccess
	toastError
)

// confirmRequest is a command that changes the session and asks first.
type confirmRequest struct {
	title       string
	body        string
	action      string
	glyph       *ui.SVG
	tint        tint
	destructive bool
	run         func() error
}

// launcher is the app: the palette window and all of its state. Everything
// here is read and changed on the main thread, except a background app scan,
// which hands its result back through Window.Update.
type launcher struct {
	panel   *mygo.Window
	tray    *mygo.Tray
	cfg     *config
	metrics paletteMetrics
	look    *look
	display mygo.Display

	entries             *ui.Signal[[]entry]
	query               *ui.Signal[string]
	loading             *ui.Signal[bool]
	favorites           *ui.Signal[[]string]
	chosen              *ui.Signal[string]
	usageRev            *ui.Signal[int]
	menu                *ui.Signal[menuKind]
	menuIndex           *ui.Signal[int]
	about               *ui.Signal[bool]
	settingsOpen        *ui.Signal[bool]
	settingsTab         *ui.Signal[string]
	pending             *ui.Signal[*confirmRequest]
	confirmChoice       *ui.Signal[int]
	volumeOpen          *ui.Signal[bool]
	volumeDraft         *ui.Signal[string]
	volumeChoice        *ui.Signal[int]
	emojiOpen           *ui.Signal[bool]
	emojiCategory       *ui.Signal[string]
	emojiTone           *ui.Signal[string]
	emojiChosen         *ui.Signal[string]
	emojiHover          *ui.Signal[string]
	emojiPinsRev        *ui.Signal[int]
	emojiRecentsRev     *ui.Signal[int]
	emojiMemo           *ui.Memo[emojiResults]
	clipOpen            *ui.Signal[bool]
	clipFilter          *ui.Signal[string]
	calcInline          *ui.Signal[calcResult]
	calcInlineEngine    *calculator.Engine
	calcRatesAt         time.Time
	calcRatesRev        *ui.Signal[int]
	clipChosen          *ui.Signal[string]
	clipRev             *ui.Signal[int]
	aiOpen              *ui.Signal[bool]
	weatherOpen         *ui.Signal[bool]
	weatherLoading      *ui.Signal[bool]
	weatherPicker       *ui.Signal[bool]
	weatherSearch       *ui.Signal[string]
	weatherResults      *ui.Signal[[]weatherPlace]
	weatherSearching    *ui.Signal[bool]
	weatherSelected     *ui.Signal[int]
	weatherRev          *ui.Signal[int]
	weatherInput        ui.Element
	weatherData         *weatherForecast
	weatherErr          string
	weatherReq          int
	weatherSearchReq    int
	weatherChart        *ui.Bitmap
	weatherChartKey     string
	extOpen             *ui.Signal[bool]
	extQuery            *ui.Signal[string]
	extChosen           *ui.Signal[string]
	extImageRev         *ui.Signal[int]
	extLoading          *ui.Signal[bool]
	extDetailOpen       *ui.Signal[bool]
	extDetailRev        *ui.Signal[int]
	extDataRev          *ui.Signal[int]
	extScroll           *ui.ScrollState
	extInput            ui.Element
	extRuntime          *raycastproto.Extension
	extWorker           *raycastproto.Worker
	extMons             []raycastproto.Mon
	extImages           map[string]ui.ImageSource
	extRequested        map[string]bool
	extDetailInfo       raycastproto.DetailData
	extDetailKey        string
	extDetailImage      string
	extProfileReq       int
	extProfiles         map[string]extensionProfile
	extFilters          []raycastproto.Filter
	extFilterValue      string
	extFilterTitle      string
	extFilterHandler    string
	extFilterOpen       *ui.Signal[bool]
	extColumns          int
	extPlaceholder      string
	extKind             string
	extShowingDetail    bool
	extSelectionHandler string
	extExtensionName    string
	extCommandTitle     string
	extDir              string
	extCommandName      string
	extLoadID           int
	aiMessages          *ui.Signal[[]aiMessage]
	aiBusy              *ui.Signal[bool]
	aiError             *ui.Signal[string]
	aiModel             *ui.Signal[string]
	aiReasoning         *ui.Signal[string]
	aiHistoryOpen       *ui.Signal[bool]
	aiChats             *ui.Signal[[]aiChat]
	aiChatID            string
	aiCancel            context.CancelFunc
	aiInput             ui.Element
	aiScroll            *ui.ScrollState
	aiMarkdown          markdown.Options
	extMarkdown         markdown.Options
	extMarkdownImages   map[string]ui.ImageSource
	extMarkdownMu       sync.Mutex
	aiStream            func(context.Context, *config, []aiMessage, func(string)) error
	themeRev            *ui.Signal[int]
	toastMsg            *ui.Signal[*toast]

	sections         *ui.Memo[[]launcherSection]
	rows             *ui.Memo[[]listRow]
	input            ui.Element
	scroll           *ui.ScrollState
	volumeInput      ui.Element
	emojiEls         map[string]ui.Element
	clipEls          map[string]ui.Element
	clipImageCache   map[string]*ui.Bitmap
	clipImagePending map[string]bool
	clips            []clipItem
	clipPending      bool
	clipWatchOff     func()
	clipReadText     func() string
	clipReadFiles    func() ([]string, error)
	clipReadPNG      func() []byte
	clipWriteText    func(string)
	clipWriteFiles   func(...string) error
	clipWriteImage   func([]byte) error
	lastClipboardKey string
	lastClipboardAt  time.Time
	viewReady        bool
	initialView      string

	displayScale   float64
	rowEls         map[string]ui.Element
	iconCache      map[string]*ui.Bitmap
	iconTheme      string
	commands       []entry
	menuItems      []menuItem
	shortcut       string
	shortcutErr    string
	shortcutNotice bool
	rendererNotice bool
	shortcutRev    *ui.Signal[int]
	settings       *mygo.Window
	winW, winH     float32

	loadedAt         time.Time
	loadingNow       bool
	quitting         bool
	shownAt          time.Time
	frameDX, frameDY int
	frameOffsetSet   bool

	// Hooks, so a test can run the view and the actions without a window.
	now            func() time.Time
	launchApp      func(mygo.InstalledApp) error
	openExternal   func(string) error
	openPath       func(string) error
	openAtLogin    func() bool
	setOpenAtLogin func(bool) error
	systemPoweroff func() error
	systemReboot   func() error
	systemLogout   func() error
	volumeSet      func(int) error
	volumeToggle   func() error
	volumeStatus   func() (int, bool, error)
	notify         func(title, body string)
	after          func(time.Duration, func())
	onHide         func()
	setSystemTheme func(bool)
}

func newLauncher(cfg *config, m paletteMetrics, lk *look, d mygo.Display) *launcher {
	if cfg.SquareCorners {
		m.radius = 0
		lk = newLook(m)
	}
	l := &launcher{
		cfg:               cfg,
		metrics:           m,
		look:              lk,
		display:           d,
		entries:           ui.NewSignalFunc[[]entry]([]entry{}, nil),
		query:             ui.NewSignal(""),
		loading:           ui.NewSignal(true),
		favorites:         ui.NewSignalFunc[[]string](append([]string(nil), cfg.Favorites...), nil),
		chosen:            ui.NewSignal(""),
		usageRev:          ui.NewSignal(0),
		menu:              ui.NewSignal(menuNone),
		menuIndex:         ui.NewSignal(0),
		about:             ui.NewSignal(false),
		settingsOpen:      ui.NewSignal(false),
		settingsTab:       ui.NewSignal("general"),
		pending:           ui.NewSignal[*confirmRequest](nil),
		confirmChoice:     ui.NewSignal(0),
		volumeOpen:        ui.NewSignal(false),
		volumeDraft:       ui.NewSignal(""),
		volumeChoice:      ui.NewSignal(1),
		emojiOpen:         ui.NewSignal(false),
		emojiCategory:     ui.NewSignal("all"),
		emojiTone:         ui.NewSignal(normalizeEmojiTone(cfg.EmojiTone)),
		emojiChosen:       ui.NewSignal(""),
		emojiHover:        ui.NewSignal(""),
		emojiPinsRev:      ui.NewSignal(0),
		emojiRecentsRev:   ui.NewSignal(0),
		emojiEls:          map[string]ui.Element{},
		clipOpen:          ui.NewSignal(false),
		clipFilter:        ui.NewSignal(""),
		calcInline:        ui.NewSignal(calcResult{}),
		calcInlineEngine:  calculator.NewEngine(),
		calcRatesRev:      ui.NewSignal(0),
		clipChosen:        ui.NewSignal(""),
		clipRev:           ui.NewSignal(0),
		aiOpen:            ui.NewSignal(false),
		weatherOpen:       ui.NewSignal(false),
		weatherLoading:    ui.NewSignal(false),
		weatherPicker:     ui.NewSignal(false),
		weatherSearch:     ui.NewSignal(""),
		weatherResults:    ui.NewSignalFunc[[]weatherPlace](nil, nil),
		weatherSearching:  ui.NewSignal(false),
		weatherSelected:   ui.NewSignal(0),
		weatherRev:        ui.NewSignal(0),
		extOpen:           ui.NewSignal(false),
		extQuery:          ui.NewSignal(""),
		extChosen:         ui.NewSignal(""),
		extImageRev:       ui.NewSignal(0),
		extLoading:        ui.NewSignal(false),
		extDetailOpen:     ui.NewSignal(false),
		extDetailRev:      ui.NewSignal(0),
		extDataRev:        ui.NewSignal(0),
		extFilterOpen:     ui.NewSignal(false),
		extColumns:        6,
		extDetailKey:      "",
		extProfiles:       map[string]extensionProfile{},
		extMarkdownImages: map[string]ui.ImageSource{},
		extImages:         map[string]ui.ImageSource{},
		extRequested:      map[string]bool{},
		aiMessages:        ui.NewSignalFunc[[]aiMessage]([]aiMessage{}, nil),
		aiBusy:            ui.NewSignal(false),
		aiError:           ui.NewSignal(""),
		aiModel:           ui.NewSignal(aiModel(cfg)),
		aiReasoning:       ui.NewSignal(aiReasoning(cfg)),
		aiHistoryOpen:     ui.NewSignal(false),
		aiChats:           ui.NewSignalFunc[[]aiChat](loadAIChats(), nil),
		aiStream:          streamAI,
		clipEls:           map[string]ui.Element{},
		clipReadText:      mygo.Clipboard.ReadText,
		clipReadFiles:     mygo.Clipboard.ReadFiles,
		clipReadPNG:       readClipboardPNG,
		clipWriteText:     mygo.Clipboard.WriteText,
		clipWriteFiles:    mygo.Clipboard.WriteFiles,
		clipWriteImage:    mygo.Clipboard.WriteImage,
		themeRev:          ui.NewSignal(0),
		shortcutRev:       ui.NewSignal(0),
		toastMsg:          ui.NewSignal[*toast](nil),
		rowEls:            map[string]ui.Element{},
		iconCache:         map[string]*ui.Bitmap{},
		iconTheme:         "default",
		now:               time.Now,
		launchApp:         mygo.Shell.LaunchApp,
		openExternal:      mygo.Shell.OpenExternal,
		openPath:          mygo.Shell.OpenPath,
		openAtLogin:       mygo.App.OpenAtLogin,
		setOpenAtLogin:    mygo.App.SetOpenAtLogin,
		after:             func(d time.Duration, fn func()) { time.AfterFunc(d, fn) },
		setSystemTheme: func(dark bool) {
			if dark {
				mygo.Theme.SetSource(mygo.ThemeDark)
			} else {
				mygo.Theme.SetSource(mygo.ThemeLight)
			}
		},
	}
	l.displayScale = d.ScaleFactor
	l.systemPoweroff = l.powerOff
	l.systemReboot = l.reboot
	l.systemLogout = l.logOut
	l.volumeSet = setSystemVolume
	l.volumeToggle = toggleSystemMute
	l.volumeStatus = systemVolumeStatus
	l.commands = l.commandEntries()
	l.winW = m.panelW
	l.winH = m.panelH
	return l
}

// view builds the palette. It runs once as the window opens.
func (l *launcher) view() {
	l.viewReady = true
	l.sections = ui.NewMemoFunc(func() []launcherSection {
		l.usageRev.Get() // recompute as usage changes
		return buildSections(l.entries.Get(), l.query.Get(), l.favorites.Get(), l.cfg, l.now(), l.openAIQuery)
	}, sectionsEqual)
	l.rows = ui.NewMemoFunc(func() []listRow { return buildRows(l.sections.Get()) }, rowsEqual)
	l.emojiMemo = ui.NewMemoFunc(func() emojiResults {
		l.emojiPinsRev.Get()
		l.emojiRecentsRev.Get()
		return searchEmojiRecents(l.query.Get(), l.emojiCategory.Get(), l.cfg.PinnedEmoji, l.cfg.RecentEmoji)
	}, emojiResultsEqual)
	l.scroll = ui.NewScrollState()
	l.aiScroll = ui.NewScrollState()
	l.extScroll = ui.NewScrollState()
	ui.Watch(l.extQuery.Get, func(_, _ string) {
		if l.extScroll != nil {
			l.extScroll.ScrollTo(0, 0)
		}
	})
	ui.WatchFunc(l.weatherSearch.Get, func(q, prev string) {
		if q == prev || !l.weatherPicker.Peek() {
			return
		}
		l.scheduleWeatherSearch(q)
	}, func(a, b string) bool { return a == b })

	ui.WatchFunc(l.query.Get, func(q, prev string) {
		if q == prev {
			return
		}
		l.menu.Set(menuNone)
		if l.aiOpen.Peek() || l.extOpen.Peek() {
			return
		}
		if l.clipOpen.Peek() {
			l.landClipboard()
			if l.scroll != nil {
				l.scroll.ScrollTo(0, 0)
			}
			return
		}
		if l.emojiOpen.Peek() {
			l.emojiHover.Set("")
			l.landEmoji()
			if l.scroll != nil {
				l.scroll.ScrollTo(0, 0)
			}
			return
		}
		if strings.HasPrefix(strings.TrimSpace(q), ":") {
			l.openEmojiQuery(strings.TrimPrefix(strings.TrimSpace(q), ":"))
			return
		}
		l.evalInlineCalc(q)
		l.land()
	}, func(a, b string) bool { return a == b })

	ui.WatchFunc(l.emojiCategory.Get, func(cat, prev string) {
		if cat == prev || !l.emojiOpen.Peek() {
			return
		}
		l.emojiChosen.Set("")
		l.emojiHover.Set("")
		l.landEmoji()
		if l.scroll != nil {
			l.scroll.ScrollTo(0, 0)
		}
		l.input.Focus()
	}, func(a, b string) bool { return a == b })

	ui.WatchFunc(l.emojiTone.Get, func(tone, prev string) {
		if tone == prev {
			return
		}
		l.emojiHover.Set("")
		l.cfg.EmojiTone = normalizeEmojiTone(tone)
		_ = l.cfg.save()
		l.input.Focus()
	}, func(a, b string) bool { return a == b })

	ui.WatchFunc(l.clipFilter.Get, func(kind, prev string) {
		if kind == prev || !l.clipOpen.Peek() {
			return
		}
		l.clipChosen.Set("")
		l.landClipboard()
		if l.scroll != nil {
			l.scroll.ScrollTo(0, 0)
		}
		l.input.Focus()
	}, func(a, b string) bool { return a == b })

	ui.WatchFunc(l.clipRev.Get, func(_, _ int) {
		if l.clipOpen.Peek() {
			l.landClipboard()
		}
	}, func(a, b int) bool { return a == b })
	ui.WatchFunc(l.sections.Get, func(secs, _ []launcherSection) {
		flat := flatten(secs)
		if len(flat) == 0 {
			l.chosen.Set("")
			return
		}
		if !containsEntry(flat, l.chosen.Peek()) {
			l.chosen.Set(flat[0].id)
		}
	}, sectionsEqual)

	ui.Watch(l.pending.Get, func(req, prev *confirmRequest) {
		if req != nil && req != prev {
			l.confirmChoice.Set(0)
		}
	})
	ui.Shortcut(0, ui.KeyEscape, l.escape)
	ui.Shortcut(0, ui.KeyDown, func() { l.move(1) })
	ui.Shortcut(0, ui.KeyUp, func() { l.move(-1) })
	ui.Shortcut(0, ui.KeyEnter, l.enter)
	ui.Shortcut(ui.Ctrl, ui.KeyK, l.toggleActions)
	ui.Shortcut(ui.Ctrl, ui.KeyComma, l.openSettings)
	ui.Shortcut(ui.Ctrl, ui.KeyP, l.openSettings)
	ui.Shortcut(ui.Ctrl, ui.KeyQ, func() { mygo.App.Quit() })
	ui.Shortcut(ui.Ctrl, ui.KeyR, func() { l.reloadApps(true) })
	ui.Shortcut(ui.Ctrl|ui.Shift, ui.KeyF, func() {
		if l.emojiOpen.Peek() {
			l.toggleEmojiPin()
			return
		}
		l.toggleFavorite()
	})
	ui.Shortcut(ui.Ctrl, ui.KeyEnter, l.revealChosen)
	ui.Shortcut(ui.Ctrl, ui.KeyC, l.copyChosen)

	ui.Dynamic(func() {
		l.themeRev.Get()
		if activeTheme.Dark {
			ui.Current().SetTheme(ui.DarkTheme())
		} else {
			ui.Current().SetTheme(ui.LightTheme())
		}
		ui.Box().Style(l.look.root, s.Background(s.Transparent)).Children(l.panelBody)
	})
}

// panelBody is the palette's surface: one deep charcoal gradient, the
// floating header and footer, and the list between them.
func (l *launcher) panelBody() {
	m := l.metrics
	ui.Box().Style(l.look.panel).Children(func() {
		if material, ok := l.panelGlassMaterial(); ok {
			ui.Box().Style(
				s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
				s.Radius(m.radius),
			).Material(material).IgnoreInput(true)
		}
		l.paletteContent()
		ui.Show(func() bool { return l.volumeOpen.Get() }, l.volumeOverlay)
		ui.Show(func() bool { return l.pending.Get() != nil }, l.confirmOverlay)
		ui.Show(func() bool { return l.toastMsg.Get() != nil }, l.toastOverlay)
		// Keep the stroke flush with the window edge; insetting it leaves a
		// visible 1px surface seam between the outer window and inner border.
		ui.Box().Style(
			s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
			s.Radius(m.radius),
			s.BorderWidth(m.v(1)), s.BorderColor(colors.panelBorder),
		).IgnoreInput(true)
	})
}

// paletteContent is the launcher proper: the list under the floating bars.
func (l *launcher) paletteContent() {
	m := l.metrics
	ui.Dynamic(func() {
		if l.clipOpen.Get() {
			l.clipboardContent()
			return
		}
		if l.emojiOpen.Get() {
			ui.ScrollView().
				Style(l.look.list, s.Padding(0, m.listPadX)).
				ScrollbarInsets(s.Pad(m.headerTop+m.headerHeight+m.v(4), m.v(7), m.footerHeight+m.footerInset+m.v(4), 0)).
				ScrollbarStyle(ui.ScrollbarStyle{
					TrackWidth: m.v(10), ThumbWidth: m.v(5), Radius: m.v(3),
					Thumb: colors.textTertiary, Hover: colors.textSecondary, Active: colors.textPrimary,
				}).
				TrackScroll(l.scroll).
				Mask(fadeMask(m)).
				Children(l.emojiContent)
			return
		}
		l.listScroll()
	})

	// The bars float, but the list under them fades rather than colliding
	// with the search text and the action pill.
	ui.Box().Style(
		s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0),
		s.Height(m.headerTop+m.headerHeight),
		ui.GradientFill(ui.LinearGradient{Angle: 180, From: colors.scrim, To: s.Transparent}),
	)
	ui.Box().Style(
		s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0),
		s.Height(m.footerHeight+m.footerInset*2),
		ui.GradientFill(ui.LinearGradient{Angle: 0, From: colors.scrim, To: s.Transparent}),
	)
	l.headerBar()
	l.footerBar()
	ui.Show(func() bool { return l.extOpen.Get() }, l.extensionView)
	ui.Show(func() bool { return l.aiOpen.Get() }, l.aiView)
	ui.Show(func() bool { return l.weatherOpen.Get() }, l.weatherView)
	l.overlays()
}

// listScroll is the applications and commands list.
func (l *launcher) listScroll() {
	m := l.metrics
	// The list fills the surface and dissolves under the bars.
	ui.ScrollView().
		Style(l.look.list, s.Padding(0, m.listPadX)).
		ScrollbarInsets(s.Pad(m.headerTop+m.headerHeight+m.v(4), m.v(7), m.footerHeight+m.footerInset+m.v(4), 0)).
		ScrollbarStyle(ui.ScrollbarStyle{
			TrackWidth: m.v(10), ThumbWidth: m.v(5), Radius: m.v(3),
			Thumb: colors.textTertiary, Hover: colors.textSecondary, Active: colors.textPrimary,
		}).
		TrackScroll(l.scroll).
		Mask(fadeMask(m)).
		Children(func() {
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				ui.Spacer().Style(s.Height(m.headerTop + m.headerHeight - m.v(18)))
				ui.Dynamic(func() {
					l.calcRatesRev.Get()
					state := l.calcInline.Get()
					if strings.TrimSpace(state.Result) == "" {
						return
					}
					l.inlineCalcCard(m, state)
					ui.Spacer().Style(s.Height(m.v(10)))
				})
				ui.Dynamic(func() {
					if strings.TrimSpace(l.calcInline.Get().Result) == "" {
						return
					}
					ui.Text(fmt.Sprintf("Use %q with…", l.calcInline.Get().Expression)).Style(
						s.FontSize(m.v(10.5)), s.TextColor(colors.textTertiary), s.Padding(0, m.v(8)),
					)
				})
				ui.Show(func() bool {
					secs := l.sections.Get()
					return len(secs) > 0 && secs[0].title == ""
				}, func() {
					// The query fallback has no section header; reserve the
					// same height as one so its rows keep the usual rhythm.
					ui.Text("\u00a0").Style(l.look.section, s.TextColor(s.Transparent)).Label("Results")
				})
				ui.For(l.rows, func(r listRow) string { return r.key }, func(r listRow) {
					if r.header {
						ui.Text(r.title).Style(l.look.section).Label(r.title + " section")
						return
					}
					l.row(r.entry)
				})
				ui.Show(func() bool {
					return len(l.rows.Get()) == 0 && strings.TrimSpace(l.calcInline.Get().Result) == ""
				}, l.emptyState)
				ui.Spacer().Style(s.Height(m.footerHeight + m.footerInset + m.v(30)))
			})
		})

}

func (l *launcher) headerBar() {
	m := l.metrics
	ui.Row().Style(l.look.header).Children(func() {
		ui.Show(func() bool { return !l.emojiOpen.Get() && !l.clipOpen.Get() }, func() {
			ui.Icon(glyphSearch).Style(l.look.search)
		})
		ui.Show(func() bool { return l.emojiOpen.Get() || l.clipOpen.Get() }, func() {
			back := ui.Row().Style(
				s.Width(m.v(26)), s.Height(m.v(26)), s.Radius(m.v(13)),
				s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
				s.Hover(s.Background(colors.controlFill)),
			).Role(ui.RoleButton).Label("Back to application search").Focusable().
				OnClick(func() {
					if l.clipOpen.Peek() {
						l.closeClipboard()
					} else {
						l.closeEmoji()
					}
				})
			back.Children(func() {
				ui.Icon(glyphArrowLeft).Style(s.Width(m.v(16)), s.Height(m.v(16)), s.TextColor(colors.textSecondary))
			})
		})
		l.input = ui.TextInput(l.query).
			Placeholder(func() string {
				if l.clipOpen.Get() {
					return "Type to filter entries…"
				}
				if l.emojiOpen.Get() {
					return "Search emoji…"
				}
				return "Search for apps and commands…"
			}).
			OnSubmit(l.enter).
			OnTextKey(l.textKey).
			Search().
			Label("Search apps and commands").
			Style(l.look.input)
		ui.Dynamic(func() {
			l.calcInline.Get()
			ui.Show(func() bool {
				return !l.emojiOpen.Get() && !l.clipOpen.Get() &&
					!l.inlineCalcVisible() && strings.TrimSpace(l.query.Get()) != ""
			}, func() {
				quick := ui.Row().Style(
					s.Height(l.metrics.v(26)), s.Padding(0, l.metrics.v(10)), s.Radius(l.metrics.v(13)),
					s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(l.metrics.v(6)),
					s.Background(colors.controlFill),
					s.Hover(s.Background(colors.controlHover)),
					s.Cursor(s.CursorPointer), s.NoShrink(true),
				)
				quick = l.glassify(quick, true)
				quick.OnClick(func() {
					q := strings.TrimSpace(l.query.Peek())
					if q == "" {
						return
					}
					l.hide()
					if err := l.openExternal(webSearchURL(q)); err != nil {
						l.report("Could not open the browser", err)
					}
				}).Children(func() {
					ui.Text("Quick Web").Style(s.FontSize(l.metrics.v(12.5)), s.FontWeight(s.Medium), s.TextColor(colors.textSecondary))
					ui.Icon(glyphArrowRight).Style(s.Width(l.metrics.v(14)), s.Height(l.metrics.v(14)), s.TextColor(colors.textTertiary))
				})
				l.keyCap("esc")
			})
		})
		ui.Show(func() bool { return l.emojiOpen.Get() }, func() {
			l.emojiToneSelect()
			l.emojiCategorySelect()
			l.keyCap("esc")
		})
		ui.Show(func() bool { return l.clipOpen.Get() }, func() {
			l.clipFilterSelect()
			l.keyCap("esc")
		})
	})
}

func (l *launcher) footerBar() {
	m := l.metrics
	ui.Row().Style(l.look.footer).Children(func() {
		ui.Show(func() bool { return l.emojiOpen.Get() },
			func() { l.emojiFooterName(m) },
			func() {
				// The menu circle.
				circle := ui.Row().Style(
					s.Width(m.barButton), s.Height(m.barButton), s.Radius(m.barRadius),
					s.Background(colors.controlFill),
					s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
				)
				circle = l.glassify(circle, true)
				circle.Role(ui.RoleButton).Label("modspace menu").Focusable().
					OnClick(l.openOptions).
					Children(func() {
						ui.Icon(glyphMenu).Style(s.Width(m.v(16)), s.Height(m.v(16)), s.TextColor(colors.textPrimary))
					})
			})

		ui.Spacer()

		// The action capsule: the primary action and the Actions toggle.
		capsule := ui.Row().Style(l.look.actionGroup)
		capsule = l.glassify(capsule, true)
		capsule.Children(func() {
			ui.Row().Style(l.look.barButton, s.Hover(l.look.barHover)).OnClick(l.enter).Children(func() {
				ui.Text(func() string { return l.primaryLabel() }).Style(l.look.barText)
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

func (l *launcher) keyCap(text string) {
	ui.Text(text).Style(l.look.keyCap)
}

func (l *launcher) primaryLabel() string {
	if l.volumeOpen.Get() {
		if l.volumeChoice.Get() == 0 {
			return "Cancel"
		}
		return "Set"
	}
	if req := l.pending.Get(); req != nil {
		if l.confirmChoice.Get() == 0 {
			return "Cancel"
		}
		return req.action
	}
	if l.aiOpen.Get() {
		if l.aiBusy.Get() {
			return "Stop"
		}
		return "Ask"
	}
	if l.emojiOpen.Get() {
		return "Copy Emoji"
	}
	if l.clipOpen.Get() {
		return "Copy to Clipboard"
	}
	if l.inlineCalcVisible() {
		return "Copy Answer"
	}
	e, ok := l.chosenEntry()
	if !ok {
		return "Open"
	}
	if e.isApp() {
		return "Open Application"
	}
	return "Run Command"
}

// row draws one launcher entry: icon, name, and what kind it is.
func (l *launcher) row(e entry) {
	row := ui.Row().Style(s.Of(
		l.look.row,
		s.Hover(l.look.rowHov),
		s.When(func() bool { return l.chosen.Get() == e.id }, l.look.rowSel),
	)).OnClick(func() { l.chosen.Set(e.id); l.openEntry(e) }).
		Children(func() {
			l.entryIcon(e)
			ui.Text(e.name).Style(l.look.title)
			ui.Text(e.subtitle).Style(l.look.kind)
		})
	l.rowEls[e.id] = row
}

// emptyState is what the list says without results.
func (l *launcher) emptyState() {
	ui.Text(func() string {
		if l.loading.Get() {
			return "Finding applications…"
		}
		return "No apps or commands match."
	}).Style(s.Padding(l.metrics.v(8), l.metrics.v(6)), s.TextColor(colors.textTertiary), s.FontSize(l.metrics.titleFont))
}

// overlays draws the pop-over menus, the about card and the toast above the
// palette.
func (l *launcher) overlays() {
	l.menuOverlay()
	ui.Show(func() bool { return l.about.Get() }, l.aboutOverlay)
	ui.Show(func() bool { return l.toastMsg.Get() != nil }, l.toastOverlay)
}

// emojiTextKey borrows Left and Right for the emoji grid while the picker
// is open. Modified arrows keep their text-editing meaning.
func (l *launcher) emojiTextKey(k ui.TextKey) bool {
	if !l.emojiOpen.Peek() || k.Mods != 0 {
		return false
	}
	switch k.Key {
	case ui.KeyLeft:
		l.moveEmoji(-1, 0)
		return true
	case ui.KeyRight:
		l.moveEmoji(1, 0)
		return true
	}
	return false
}

// escape is one key that steps back: close a menu or card, clear the
// query, then hide the palette.
func (l *launcher) escape() {
	if l.volumeOpen.Peek() {
		l.closeVolumePrompt()
		return
	}
	if l.pending.Peek() != nil {
		l.cancelPending()
		return
	}
	if l.settingsOpen.Peek() {
		l.closeSettings()
		return
	}
	if l.about.Peek() {
		l.about.Set(false)
		return
	}
	if l.menu.Peek() != menuNone {
		l.menu.Set(menuNone)
		return
	}
	if l.aiHistoryOpen.Peek() {
		l.aiHistoryOpen.Set(false)
		return
	}
	if l.weatherOpen.Peek() {
		if l.weatherPicker.Peek() {
			l.closeWeatherPicker()
		} else {
			l.closeWeather()
		}
		return
	}
	if l.extOpen.Peek() {
		l.closeExtensionPrototype()
		return
	}
	if l.aiOpen.Peek() {
		l.closeAI()
		return
	}
	if l.clipOpen.Peek() {
		l.closeClipboard()
		return
	}
	if l.emojiOpen.Peek() {
		l.closeEmoji()
		return
	}
	if l.query.Peek() != "" {
		l.query.Set("")
		l.land()
		return
	}
	l.hide()
}

// enter runs the highlighted menu row, or opens the chosen entry.
func (l *launcher) enter() {
	if l.volumeOpen.Peek() {
		l.volumeSelected()
		return
	}
	if l.pending.Peek() != nil {
		l.confirmSelected()
		return
	}
	if l.settingsOpen.Peek() {
		return
	}
	if l.menu.Peek() != menuNone {
		l.runMenu(l.menuIndex.Peek())
		return
	}
	if l.weatherOpen.Peek() {
		if !l.weatherPicker.Peek() {
			l.copyWeatherAnswer()
		}
		return
	}
	if l.extOpen.Peek() {
		if !l.extDetailOpen.Peek() {
			l.openExtensionProfile()
		}
		return
	}
	if l.aiOpen.Peek() {
		l.submitAI()
		return
	}
	if l.inlineCalcAvailable() {
		l.copyInlineCalc()
		return
	}
	if l.emojiOpen.Peek() {
		l.copyChosenEmoji()
		return
	}
	if l.clipOpen.Peek() {
		l.copyChosenClip()
		return
	}
	if l.about.Peek() {
		l.about.Set(false)
		return
	}
	l.openChosen()
}

// move steps the selection, or the menu's highlight while one is open.
func (l *launcher) move(by int) {
	if l.settingsOpen.Peek() || l.about.Peek() || l.pending.Peek() != nil || l.volumeOpen.Peek() {
		return
	}
	if l.weatherOpen.Peek() {
		l.moveWeather(by)
		return
	}
	if l.aiOpen.Peek() || l.extOpen.Peek() {
		return
	}
	if l.menu.Peek() != menuNone {
		n := len(l.menuItems)
		if n == 0 {
			return
		}
		i := l.menuIndex.Peek() + by
		i = max(0, min(i, n-1))
		l.menuIndex.Set(i)
		return
	}
	if l.emojiOpen.Peek() {
		l.moveEmoji(0, by)
		return
	}
	if l.clipOpen.Peek() {
		l.moveClipboard(by)
		return
	}
	flat := flatten(l.sections.Peek())
	if len(flat) == 0 {
		return
	}
	i := indexEntry(flat, l.chosen.Peek())
	if i < 0 {
		i = 0
	}
	i = max(0, min(i+by, len(flat)-1))
	l.chosen.Set(flat[i].id)
	if el, ok := l.rowEls[flat[i].id]; ok {
		el.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Center})
	}
}

// land puts the selection on the first row and the list back at the top.
func (l *launcher) land() {
	if l.sections == nil {
		return
	}
	flat := flatten(l.sections.Peek())
	if len(flat) == 0 {
		l.chosen.Set("")
	} else {
		l.chosen.Set(flat[0].id)
	}
	if l.scroll != nil {
		l.scroll.ScrollTo(0, 0)
	}
}

func (l *launcher) chosenEntry() (entry, bool) {
	id := l.chosen.Get()
	if id == "" {
		return entry{}, false
	}
	for _, e := range flatten(l.sections.Get()) {
		if e.id == id {
			return e, true
		}
	}
	return entry{}, false
}

// openChosen activates the highlighted row.
func (l *launcher) openChosen() {
	if e, ok := l.chosenEntry(); ok {
		l.openEntry(e)
	}
}

// openEntry launches an application or runs a command, then records the
// visit. The palette closes first, so the app or the command gets the
// keyboard back.
func (l *launcher) openEntry(e entry) {
	if e.id == "" {
		return
	}
	if e.isApp() {
		l.hide()
		err := l.launchApp(mygo.InstalledApp{Name: e.name, ID: e.appID, Path: e.path})
		if err != nil {
			l.report("Could not open "+e.name, err)
			return
		}
		l.recordUse(e.id)
		return
	}
	// Commands that show something in the palette stay open; the rest close
	// first, so the command gets the keyboard back.
	if !e.keepOpen {
		l.hide()
	}
	if e.run == nil {
		l.report("Nothing to run", fmt.Errorf("%s has no action", e.name))
		return
	}
	if err := e.run(); err != nil {
		l.report("Could not run "+e.name, err)
		return
	}
	// A command that only raised a confirmation has not run yet, so it does
	// not count as used.
	if l.pending.Peek() == nil && !strings.HasPrefix(e.id, "url:") && !strings.HasPrefix(e.id, "web:") {
		l.recordUse(e.id)
	}
}

func (l *launcher) recordUse(id string) {
	l.cfg.recordUse(id, l.now())
	l.usageRev.Update(func(n int) int { return n + 1 })
}

// report tells the user something failed, without reopening the palette in
// their face when the desktop can show a notification.
func (l *launcher) report(title string, err error) {
	logf("%s: %v", title, err)
	if l.notify != nil {
		l.notify(title, err.Error())
		return
	}
	if mygo.NotificationsSupported() {
		n := mygo.NewNotification(mygo.NotificationOptions{Title: title, Body: err.Error()})
		if e := n.Show(); e != nil {
			logf("notification: %v", e)
		}
	}
}

func (l *launcher) showToast(text string, tone toastTone) {
	t := &toast{text: text, tone: tone}
	l.toastMsg.Set(t)
	l.after(2600*time.Millisecond, func() {
		if l.panel == nil {
			return
		}
		l.panel.Update(func() {
			if l.toastMsg.Peek() == t {
				l.toastMsg.Set(nil)
			}
		})
	})
}

// toggleActions opens or closes the Actions menu.
func (l *launcher) toggleActions() {
	if l.settingsOpen.Peek() || l.about.Peek() || l.pending.Peek() != nil || l.volumeOpen.Peek() {
		return
	}
	if l.menu.Peek() == menuActions {
		l.menu.Set(menuNone)
		return
	}
	if l.extOpen.Peek() {
		items := l.extensionActionMenu()
		if len(items) == 0 {
			l.showToast("Select an item first", toastPlain)
			return
		}
		l.menuItems = items
		l.menuIndex.Set(0)
		l.menu.Set(menuActions)
		return
	}
	if l.aiOpen.Peek() {
		l.menuItems = l.aiActionMenu()
		l.menuIndex.Set(0)
		l.menu.Set(menuActions)
		return
	}
	if l.emojiOpen.Peek() {
		l.menuItems = l.emojiActionMenu()
		l.menuIndex.Set(0)
		l.menu.Set(menuActions)
		return
	}
	if l.clipOpen.Peek() {
		l.menuItems = l.clipboardActionMenu()
		l.menuIndex.Set(0)
		l.menu.Set(menuActions)
		return
	}
	if l.inlineCalcAvailable() {
		l.menuItems = []menuItem{
			{label: "Copy Answer", shortcut: "↵", glyph: glyphCopy, run: l.copyInlineCalc},
			{label: "Copy Expression", glyph: glyphCalculator, run: func() { l.clipWriteText(l.calcInline.Peek().Expression) }},
		}
		l.menuIndex.Set(0)
		l.menu.Set(menuActions)
		return
	}
	if _, ok := l.chosenEntry(); !ok {
		return
	}
	l.menuItems = l.actionMenu()
	l.menuIndex.Set(0)
	l.menu.Set(menuActions)
}

// openOptions opens or closes the launcher's own menu.
func (l *launcher) openOptions() {
	if l.settingsOpen.Peek() || l.about.Peek() || l.pending.Peek() != nil || l.volumeOpen.Peek() {
		return
	}
	if l.menu.Peek() == menuOptions {
		l.menu.Set(menuNone)
		return
	}
	l.menuItems = l.optionMenu()
	l.menuIndex.Set(0)
	l.menu.Set(menuOptions)
}

// actionMenu is the Ctrl+K menu of the chosen row.
func (l *launcher) actionMenu() []menuItem {
	e, ok := l.chosenEntry()
	if !ok {
		return nil
	}
	items := []menuItem{
		{label: "Open", shortcut: "↵", glyph: glyphEnter, run: func() { l.openEntry(e) }},
	}
	if e.isApp() {
		items = append(items, menuItem{label: "Show in File Manager", glyph: glyphReveal, run: func() { mygo.Shell.ShowItemInFolder(e.path) }})
	}
	items = append(items,
		menuItem{label: "Copy Name", shortcut: "Ctrl+C", glyph: glyphCopy, run: func() {
			mygo.Clipboard.WriteText(e.name)
			l.showToast("Name copied", toastPlain)
		}},
	)
	if e.path != "" {
		items = append(items, menuItem{label: "Copy Path", glyph: glyphCopy, run: func() {
			mygo.Clipboard.WriteText(e.path)
			l.showToast("Path copied", toastPlain)
		}})
	}
	fav := l.cfg.isFavorite(e.id)
	label := "Add to Favorites"
	if fav {
		label = "Remove Favorite"
	}
	items = append(items, menuItem{label: label, shortcut: "Ctrl+Shift+F", glyph: glyphStar, run: l.toggleFavorite})
	if fav {
		idx := l.cfg.favoriteIndex(e.id)
		if idx > 0 {
			items = append(items, menuItem{label: "Move Favorite Up", glyph: glyphChevronUp, run: func() { l.moveFavorite(e.id, -1) }})
		}
		if idx >= 0 && idx < len(l.cfg.Favorites)-1 {
			items = append(items, menuItem{label: "Move Favorite Down", glyph: glyphChevronDown, run: func() { l.moveFavorite(e.id, 1) }})
		}
	}
	return items
}

// optionMenu is the menu circle's menu.
func (l *launcher) optionMenu() []menuItem {
	return []menuItem{
		{label: "Preferences…", shortcut: "Ctrl+P", glyph: glyphSliders, run: l.openSettings},
		{label: "Reload Applications", shortcut: "Ctrl+R", glyph: glyphRefresh, run: func() { l.reloadApps(true) }},
		{label: "Open at Login", glyph: glyphLogin, checked: l.openAtLogin(), run: l.toggleOpenAtLogin},
		{label: "About modspace", glyph: glyphInfo, run: func() { l.about.Set(true) }},
		{label: "Quit modspace", shortcut: "Ctrl+Q", glyph: glyphPower, run: mygo.App.Quit},
	}
}

func (l *launcher) runMenu(i int) {
	if i < 0 || i >= len(l.menuItems) {
		return
	}
	item := l.menuItems[i]
	l.menu.Set(menuNone)
	item.run()
}

func (l *launcher) toggleFavorite() {
	if l.settingsOpen.Peek() || l.about.Peek() || l.pending.Peek() != nil || l.volumeOpen.Peek() {
		return
	}
	e, ok := l.chosenEntry()
	if !ok {
		return
	}
	if l.cfg.toggleFavorite(e.id) {
		l.favorites.Set(append([]string(nil), l.cfg.Favorites...))
		l.showToast("Added to Favorites", toastSuccess)
	} else {
		l.favorites.Set(append([]string(nil), l.cfg.Favorites...))
		l.showToast("Removed from Favorites", toastPlain)
	}
}

func (l *launcher) moveFavorite(id string, by int) {
	if l.cfg.moveFavorite(id, by) {
		l.favorites.Set(append([]string(nil), l.cfg.Favorites...))
	}
}

func (l *launcher) revealChosen() {
	if l.settingsOpen.Peek() || l.about.Peek() || l.pending.Peek() != nil || l.volumeOpen.Peek() {
		return
	}
	if e, ok := l.chosenEntry(); ok && e.path != "" {
		mygo.Shell.ShowItemInFolder(e.path)
	}
}

func (l *launcher) copyChosen() {
	if l.settingsOpen.Peek() || l.about.Peek() || l.pending.Peek() != nil || l.volumeOpen.Peek() {
		return
	}
	if l.inlineCalcAvailable() {
		l.copyInlineCalc()
		return
	}
	if l.emojiOpen.Peek() {
		l.copyChosenEmoji()
		return
	}
	if l.clipOpen.Peek() {
		l.copyChosenClip()
		return
	}
	if e, ok := l.chosenEntry(); ok {
		text := e.name
		if e.path != "" {
			text = e.path
		}
		mygo.Clipboard.WriteText(text)
		l.showToast("Copied", toastPlain)
	}
}

func (l *launcher) toggleOpenAtLogin() {
	on := !l.openAtLogin()
	if err := l.setOpenAtLogin(on); err != nil {
		l.report("Could not change Open at Login", err)
		return
	}
	if on {
		l.showToast("modspace opens at login", toastSuccess)
	} else {
		l.showToast("modspace does not open at login", toastPlain)
	}
}

// openVolumePrompt asks for a percentage in the palette.
func (l *launcher) openVolumePrompt() {
	if l.volumeOpen.Peek() {
		return
	}
	l.volumeDraft.Set("")
	l.volumeChoice.Set(1)
	l.menu.Set(menuNone)
	l.about.Set(false)
	l.volumeOpen.Set(true)
	l.after(60*time.Millisecond, func() {
		if l.panel == nil || !l.volumeOpen.Peek() {
			return
		}
		l.panel.Update(func() {
			if l.volumeInput.Valid() {
				l.volumeInput.Focus()
			}
		})
	})
}

// volumeSelected runs the focused volume button.
func (l *launcher) volumeSelected() {
	if l.volumeChoice.Peek() == 0 {
		l.closeVolumePrompt()
		return
	}
	l.applyVolumePrompt()
}

func (l *launcher) volumeTextKey(k ui.TextKey) bool {
	if !l.volumeOpen.Peek() || k.Mods != 0 {
		return false
	}
	if k.Key == ui.KeyTab {
		l.volumeChoice.Set(1 - l.volumeChoice.Peek())
		return true
	}
	return false
}

// closeVolumePrompt dismisses the percentage prompt.
func (l *launcher) closeVolumePrompt() {
	l.volumeOpen.Set(false)
	l.volumeDraft.Set("")
	l.input.Focus()
}

// applyVolumePrompt reads the prompt's percentage and sets the sink.
func (l *launcher) applyVolumePrompt() {
	if !l.volumeOpen.Peek() {
		return
	}
	percent, err := parseVolumePercent(l.volumeDraft.Peek())
	if err != nil {
		l.showToast("Enter a volume from 0 to 100", toastError)
		return
	}
	if err := l.volumeSet(percent); err != nil {
		l.report("Could not set the volume", err)
		return
	}
	l.volumeOpen.Set(false)
	l.volumeDraft.Set("")
	l.hide()
}

// volumePreset sets an exact level.
func (l *launcher) volumePreset(percent int) error {
	if err := l.volumeSet(percent); err != nil {
		return err
	}
	l.volumeOpen.Set(false)
	l.hide()
	return nil
}

// volumeToggleMute toggles mute and dismisses the palette.
func (l *launcher) volumeToggleMute() error {
	if err := l.volumeToggle(); err != nil {
		return err
	}
	l.volumeOpen.Set(false)
	l.hide()
	return nil
}

// cancelPending dismisses a confirmation without running it.
func (l *launcher) cancelPending() {
	l.pending.Set(nil)
}

// confirmSelected runs the focused confirmation button. Cancel is the safe
// default for destructive actions.
func (l *launcher) confirmSelected() {
	if l.confirmChoice.Peek() == 0 {
		l.cancelPending()
		return
	}
	l.confirmPending()
}

func (l *launcher) confirmMove(by int) {
	if l.pending.Peek() == nil {
		return
	}
	next := l.confirmChoice.Peek() + by
	if next < 0 {
		next = 0
	}
	if next > 1 {
		next = 1
	}
	l.confirmChoice.Set(next)
}

func (l *launcher) textKey(k ui.TextKey) bool {
	if l.pending.Peek() != nil && k.Mods == 0 {
		switch k.Key {
		case ui.KeyLeft, ui.KeyUp:
			l.confirmMove(-1)
			return true
		case ui.KeyRight, ui.KeyDown:
			l.confirmMove(1)
			return true
		case ui.KeyTab:
			l.confirmMove(1)
			return true
		}
	}
	return l.emojiTextKey(k)
}

// confirmPending runs the action the confirmation card describes.
func (l *launcher) confirmPending() {
	req := l.pending.Peek()
	if req == nil {
		return
	}
	l.pending.Set(nil)
	l.hide()
	if req.run == nil {
		return
	}
	l.after(80*time.Millisecond, func() {
		if err := req.run(); err != nil {
			l.report("Could not "+strings.ToLower(req.action), err)
		}
	})
}

// powerOff asks the system to shut down.
func (l *launcher) powerOff() error {
	for _, args := range [][]string{{"systemctl", "poweroff"}, {"loginctl", "poweroff"}} {
		if err := startDetached(args...); err == nil {
			return nil
		}
	}
	return errors.New("shutdown needs systemd")
}

// reboot asks the system to restart.
func (l *launcher) reboot() error {
	for _, args := range [][]string{{"systemctl", "reboot"}, {"loginctl", "reboot"}} {
		if err := startDetached(args...); err == nil {
			return nil
		}
	}
	return errors.New("restart needs systemd")
}

// logOut ends the desktop session, using the session manager of the desktop
// that is running.
func (l *launcher) logOut() error {
	desktop := strings.ToLower(os.Getenv("XDG_CURRENT_DESKTOP") + " " + os.Getenv("DESKTOP_SESSION"))
	candidates := []struct {
		desktop string
		args    []string
	}{
		{"i3", []string{"i3-msg", "exit"}},
		{"sway", []string{"swaymsg", "exit"}},
		{"gnome", []string{"gnome-session-quit", "--logout", "--no-prompt"}},
		{"xfce", []string{"xfce4-session-logout", "--logout"}},
		{"cinnamon", []string{"cinnamon-session-quit", "--logout", "--no-prompt"}},
	}
	for _, c := range candidates {
		if strings.Contains(desktop, c.desktop) && startDetached(c.args...) == nil {
			return nil
		}
	}
	if sid := os.Getenv("XDG_SESSION_ID"); sid != "" {
		if startDetached("loginctl", "terminate-session", sid) == nil {
			return nil
		}
	}
	if user := os.Getenv("USER"); user != "" {
		return startDetached("loginctl", "terminate-user", user)
	}
	return errors.New("could not find how to log out")
}

// startDetached starts a program and lets it outlive modspace.
func startDetached(args ...string) error {
	if len(args) == 0 {
		return errors.New("empty command")
	}
	if _, err := exec.LookPath(args[0]); err != nil {
		return err
	}
	cmd := exec.Command(args[0], args[1:]...)
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// palettePosition returns the window's top-left corner on the display with
// the pointer: centered, a fifth of the way down.
func (l *launcher) palettePosition() (winX, winY int) {
	d := mygo.Screen.DisplayNearestPoint(mygo.Screen.CursorScreenPoint())
	panelX := float64(d.WorkArea.X) + (float64(d.WorkArea.Width)-float64(l.metrics.panelW))/2
	panelY := float64(d.WorkArea.Y) + (float64(d.WorkArea.Height)-float64(l.metrics.panelH))*0.20
	return int(panelX), int(panelY)
}

// blurAction says what a focus loss should do: keep the palette, take focus
// back, or dismiss it because the pointer click landed outside.
type blurAction int

const (
	blurKeep blurAction = iota
	blurRefocus
	blurHide
)

func blurActionFor(inside, button, dragging bool) blurAction {
	if inside {
		if dragging {
			return blurKeep
		}
		return blurRefocus
	}
	if button {
		return blurHide
	}
	return blurKeep
}

// takeFocusBack takes the keyboard back after a spurious focus loss.
func (l *launcher) takeFocusBack() {
	l.after(60*time.Millisecond, func() {
		if l.panel == nil || l.quitting {
			return
		}
		l.panel.Update(func() {
			if !l.panel.IsVisible() || l.panel.IsFocused() {
				return
			}
			l.panel.Focus()
			if l.volumeOpen.Peek() && l.volumeInput.Valid() {
				l.volumeInput.Focus()
			} else if !l.settingsOpen.Peek() {
				l.input.Focus()
			}
		})
	})
}

// measureFrameOffset learns how far the window manager's frame moves the
// content from the position modspace requested.
func (l *launcher) measureFrameOffset(requestedX, requestedY int) {
	l.after(120*time.Millisecond, func() {
		if l.panel == nil || l.quitting {
			return
		}
		l.panel.Update(func() {
			if !l.panel.IsVisible() {
				return
			}
			x, y, ok := windowPosition(l.panel)
			if !ok {
				return
			}
			l.frameDX, l.frameDY = x-requestedX, y-requestedY
			l.frameOffsetSet = true
		})
	})
}

// saveWindowPosition records where the user left the palette.
func (l *launcher) saveWindowPosition() {
	if l.panel == nil {
		return
	}
	x, y, ok := windowPosition(l.panel)
	if !ok {
		bounds := l.panel.Bounds()
		if bounds.Width == 0 || bounds.Height == 0 {
			return
		}
		x, y = bounds.X, bounds.Y
	} else if l.frameOffsetSet {
		// The saved value is the requested content position; the window
		// manager adds its frame offset on top of it.
		x -= l.frameDX
		y -= l.frameDY
	}
	if l.cfg.WindowSet && l.cfg.WindowX == x && l.cfg.WindowY == y {
		return
	}
	l.cfg.WindowX, l.cfg.WindowY = x, y
	l.cfg.WindowSet = true
	_ = l.cfg.save()
}

// positionVisible reports whether a saved top-left corner would still put
// part of the palette on a connected display.
func (l *launcher) positionVisible(x, y int) bool {
	w, h := int(l.winW), int(l.winH)
	for _, d := range mygo.Screen.Displays() {
		b := d.Bounds
		if x < b.X+b.Width && x+w > b.X && y < b.Y+b.Height && y+h > b.Y {
			return true
		}
	}
	return false
}

// show locates the palette on the display with the pointer and gives the
// search field the keyboard.
func (l *launcher) show() {
	if l.panel == nil || !l.viewReady {
		return
	}
	if l.panel.IsVisible() {
		l.input.Focus()
		return
	}
	winX, winY := l.palettePosition()
	if l.cfg.WindowSet && l.positionVisible(l.cfg.WindowX, l.cfg.WindowY) {
		winX, winY = l.cfg.WindowX, l.cfg.WindowY
	}
	l.panel.SetContentBounds(mygo.Rectangle{X: winX, Y: winY, Width: int(l.winW), Height: int(l.winH)})
	l.measureFrameOffset(winX, winY)
	l.emojiOpen.Set(false)
	l.emojiHover.Set("")
	l.emojiCategory.Set("all")
	l.clipOpen.Set(false)
	l.calcInline.Set(calcResult{})
	l.closeAIState()
	l.extOpen.Set(false)
	l.query.Set("")
	l.menu.Set(menuNone)
	l.about.Set(false)
	l.pending.Set(nil)
	l.volumeOpen.Set(false)
	if !l.loadingNow && l.refreshIconTheme() {
		l.reloadApps(false)
	}
	l.loadIfStale()
	l.land()
	l.shownAt = time.Now()
	l.panel.Show()
	roundWindow(l.panel, l.metrics.radius)
	l.after(50*time.Millisecond, func() {
		l.panel.Update(func() { roundWindow(l.panel, l.metrics.radius) })
	})
	l.panel.Focus()
	l.input.Focus()
	if l.shortcutNotice {
		l.shortcutNotice = false
		l.showToast("No global shortcut. Set one in Preferences → General.", toastPlain)
	}
	if l.rendererNotice {
		l.rendererNotice = false
		l.showToast("GPU rendering failed. Using CPU; see Preferences → Appearance.", toastPlain)
	}
}

// hide puts the palette away without destroying it, so it opens again as
// it was.
func (l *launcher) hide() {
	if l.panel == nil {
		return
	}
	l.menu.Set(menuNone)
	l.about.Set(false)
	l.settingsOpen.Set(false)
	l.pending.Set(nil)
	l.volumeOpen.Set(false)
	l.emojiOpen.Set(false)
	l.emojiHover.Set("")
	l.clipOpen.Set(false)
	l.calcInline.Set(calcResult{})
	l.closeAIState()
	l.extOpen.Set(false)
	l.saveWindowPosition()
	if l.panel != nil {
		l.panel.Hide()
	}
	if l.onHide != nil {
		l.onHide()
	}
}

func (l *launcher) toggle() {
	if l.panel != nil && l.panel.IsVisible() {
		l.hide()
		return
	}
	l.show()
}

// loadIfStale re-scans installed apps when the palette opens after a while.
func (l *launcher) loadIfStale() {
	if l.loadingNow {
		return
	}
	if l.loadedAt.IsZero() || l.now().Sub(l.loadedAt) > appCacheTTL {
		l.reloadApps(false)
	}
}

// reloadApps lists the installed applications and their icons off the main
// thread, then hands the rows to the view.
func (l *launcher) reloadApps(announce bool) {
	if l.loadingNow {
		return
	}
	l.refreshIconTheme()
	l.loadingNow = true
	l.loading.Set(true)
	panel := l.panel
	go func() {
		started := time.Now()
		apps, err := mygo.Shell.InstalledApps()
		if err != nil {
			logf("listing applications: %v", err)
		} else if len(apps) > 0 {
			if err := saveAppCache(apps); err != nil {
				logf("caching applications: %v", err)
			}
		}
		entries := appEntries(apps)
		entries = append(entries, l.commands...)
		// Publish names first; decoding every icon takes much longer than
		// listing the applications.
		base := func() {
			l.entries.Set(entries)
			l.loadedAt = l.now()
			if !l.cfg.Seeded {
				l.cfg.seedFavorites(entries)
				l.favorites.Set(append([]string(nil), l.cfg.Favorites...))
			}
			if l.chosen.Peek() == "" && l.sections != nil {
				l.land()
			}
		}
		if panel != nil {
			panel.Update(base)
		} else {
			base()
		}
		entries = l.loadIcons(entries)
		logf("applications: %d apps in %s", len(apps), time.Since(started).Round(time.Millisecond))
		apply := func() {
			l.loadingNow = false
			l.loading.Set(false)
			l.entries.Set(entries)
			l.loadedAt = l.now()
			if announce {
				l.showToast(fmt.Sprintf("%d applications", len(entries)-len(l.commands)), toastSuccess)
			}
			if l.chosen.Peek() == "" && l.sections != nil {
				l.land()
			}
		}
		if panel != nil {
			panel.Update(apply)
		} else {
			apply()
		}
	}()
}

// registerShortcut claims a global shortcut. X11 can cheaply test several
// candidates; a Wayland portal must only be asked once per launch so the user
// does not receive a stack of permission dialogs.
func (l *launcher) registerShortcut() {
	candidates := shortcutCandidates(l.cfg)
	var lastErr error
	for _, c := range candidates {
		if err := mygo.GlobalShortcut.Register(c, l.toggle); err == nil {
			l.shortcut = c
			l.shortcutErr = ""
			l.shortcutNotice = false
			if l.cfg.Shortcut == "" {
				l.cfg.Shortcut = c
				_ = l.cfg.save()
			}
			l.shortcutRev.Update(func(n int) int { return n + 1 })
			return
		} else {
			lastErr = err
			logf("shortcut %s: %v", c, err)
		}
	}
	l.shortcut = ""
	if lastErr != nil {
		l.shortcutErr = lastErr.Error()
	} else {
		l.shortcutErr = "the desktop did not provide a global shortcut"
	}
	l.shortcutNotice = true
	l.shortcutRev.Update(func(n int) int { return n + 1 })
	logf("no global shortcut could be registered")
}

func shortcutCandidates(cfg *config) []string {
	if waylandSession() {
		if cfg.Shortcut != "" {
			return []string{cfg.Shortcut}
		}
		return []string{"Super+Space"}
	}
	var candidates []string
	if cfg.Shortcut != "" {
		candidates = append(candidates, cfg.Shortcut)
	}
	for _, c := range []string{"Super+Space", "Ctrl+Space", "Alt+Shift+Space", "Ctrl+Alt+Space"} {
		if c != cfg.Shortcut {
			candidates = append(candidates, c)
		}
	}
	return candidates
}

// setShortcut re-registers the hotkey after the user records a new one.
func (l *launcher) setShortcut(accel string) error {
	if accel == "" {
		return errors.New("press a key combination")
	}
	old := l.shortcut
	if old != "" {
		mygo.GlobalShortcut.Unregister(old)
	}
	if err := mygo.GlobalShortcut.Register(accel, l.toggle); err != nil {
		if old != "" {
			_ = mygo.GlobalShortcut.Register(old, l.toggle)
		}
		l.shortcutErr = err.Error()
		l.shortcutRev.Update(func(n int) int { return n + 1 })
		return err
	}
	l.shortcut = accel
	l.shortcutErr = ""
	l.shortcutNotice = false
	l.cfg.Shortcut = accel
	_ = l.cfg.save()
	l.shortcutRev.Update(func(n int) int { return n + 1 })
	return nil
}

// setUpTray gives modspace an icon in the notification area where the desktop
// has one. A failure is not fatal: the shortcut is the main way in.
func (l *launcher) setUpTray() {
	icon, err := trayIcon()
	if err != nil {
		logf("tray icon: %v", err)
		return
	}
	tray, err := mygo.NewTray(mygo.TrayOptions{Icon: icon, ToolTip: appName})
	if err != nil {
		logf("no tray icon: %v", err)
		return
	}
	l.tray = tray
	showLabel := "Show modspace"
	if l.shortcut == "" {
		showLabel = "Show modspace (shortcut unavailable)"
	}
	menu := mygo.NewMenu([]*mygo.MenuItem{
		{Label: showLabel, Accelerator: l.shortcut, Click: func(*mygo.MenuItem, *mygo.Window) { l.show() }},
		{Label: "Preferences…", Click: func(*mygo.MenuItem, *mygo.Window) { l.openSettings() }},
		{Label: "Set Shortcut…", Click: func(*mygo.MenuItem, *mygo.Window) { l.openSettingsTab("general") }},
		{Label: "Reload Applications", Click: func(*mygo.MenuItem, *mygo.Window) { l.reloadApps(true) }},
		mygo.Separator(),
		{Label: "Open at Login", Type: mygo.MenuItemCheckbox, Checked: l.openAtLogin(), Click: func(it *mygo.MenuItem, _ *mygo.Window) {
			if err := l.setOpenAtLogin(it.Checked); err != nil {
				logf("open at login: %v", err)
			}
		}},
		mygo.Separator(),
		{Label: "About modspace", Click: func(*mygo.MenuItem, *mygo.Window) { l.show(); l.about.Set(true) }},
		{Role: mygo.RoleQuit},
	})
	tray.SetMenu(menu)
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) { tray.Destroy() })
}

// ready creates the palette window and starts the services around it.
func (l *launcher) ready() {
	migrateLegacyCache()
	l.loadClips()
	primed, cacheFresh, missingIcons := l.primeAppCache()
	l.panel = mygo.NewWindow(mygo.WindowOptions{
		Title:         appName,
		Panel:         true,
		Hidden:        true,
		Frameless:     true,
		Transparent:   true,
		Width:         int(l.winW),
		Height:        int(l.winH),
		CornerRadius:  int(l.metrics.radius),
		DisableResize: true,
		DisableMove:   true,
		SkipTaskbar:   true,
		Content:       ui.View(l.view),
	})
	l.panel.OnClose(func(e *mygo.CloseEvent) {
		if l.quitting {
			return
		}
		e.PreventDefault()
		l.hide()
	})
	l.panel.OnBlur(func() {
		if l.quitting {
			return
		}
		// modspace dismisses only for a click outside, never for a focus change
		// on its own. A mod+drag also begins with a focus loss.
		inside := pointerInWindow(l.panel)
		dragging := windowDragHeld()
		switch blurActionFor(inside, pointerButtonDown(), dragging) {
		case blurRefocus:
			l.takeFocusBack()
			return
		case blurHide:
			l.hide()
			return
		}
		// Something took focus without a click: keep the palette open. If
		// it happens just after opening, take the keyboard back too.
		if !dragging && time.Since(l.shownAt) < 500*time.Millisecond {
			l.takeFocusBack()
		}
	})
	if !mygo.App.WasOpenedAtLogin() {
		// The first frame is drawn while the window is hidden; show it as
		// soon as that frame exists instead of waiting on a timer.
		l.panel.OnReadyToShow(func() { l.showView(l.initialView) })
	}
	l.registerShortcut()
	l.setUpTray()
	l.clipWatchOff = mygo.Clipboard.OnChanged(l.clipboardChanged)
	if !primed || !cacheFresh || missingIcons {
		l.reloadApps(false)
	}
	go l.refreshCalcRates()
}

// openTerminal starts the user's terminal emulator.
func (l *launcher) openTerminal() error {
	for _, name := range []string{
		"x-terminal-emulator", "foot", "alacritty", "kitty", "wezterm",
		"gnome-terminal", "konsole", "xfce4-terminal", "xterm",
	} {
		path, err := exec.LookPath(name)
		if err != nil {
			continue
		}
		cmd := exec.Command(path)
		if err := cmd.Start(); err != nil {
			continue
		}
		_ = cmd.Process.Release()
		return nil
	}
	return errors.New("no terminal emulator was found")
}

// openSystemSettings opens the desktop's settings application, or the
// user's config folder where there is none.
func (l *launcher) openSystemSettings() error {
	for _, name := range []string{
		"gnome-control-center", "systemsettings", "xfce4-settings-manager",
		"cinnamon-settings", "mate-control-center", "lxqt-config",
	} {
		if path, err := exec.LookPath(name); err == nil {
			cmd := exec.Command(path)
			if err := cmd.Start(); err != nil {
				continue
			}
			_ = cmd.Process.Release()
			return nil
		}
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	return l.openPath(dir)
}

func (l *launcher) suspend() error {
	for _, args := range [][]string{{"systemctl", "suspend"}, {"loginctl", "suspend"}} {
		path, err := exec.LookPath(args[0])
		if err != nil {
			continue
		}
		cmd := exec.Command(path, args[1:]...)
		if err := cmd.Start(); err != nil {
			return err
		}
		_ = cmd.Process.Release()
		return nil
	}
	return errors.New("suspend needs systemd")
}

// takeScreenshot saves the screen to Pictures/modspace with the desktop's
// screenshot tool. The palette is already hidden when it runs.
func (l *launcher) takeScreenshot() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(home, "Pictures", "modspace")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	file := filepath.Join(dir, "Screenshot "+l.now().Format("2006-01-02 15.04.05")+".png")
	var cmd *exec.Cmd
	switch {
	case hasExec("grim"):
		cmd = exec.Command("grim", file)
	case hasExec("import"):
		cmd = exec.Command("import", "-window", "root", file)
	case hasExec("gnome-screenshot"):
		cmd = exec.Command("gnome-screenshot", "-f", file)
	default:
		return errors.New("no screenshot tool was found")
	}
	go func() {
		// The palette was just hidden; let the window server take it off
		// screen before the tool photographs the screen.
		time.Sleep(160 * time.Millisecond)
		if err := cmd.Start(); err != nil {
			l.notifyLater("Screenshot failed", err.Error())
			return
		}
		if err := cmd.Wait(); err != nil {
			l.notifyLater("Screenshot failed", err.Error())
			return
		}
		l.notifyLater("Screenshot saved", file)
	}()
	return nil
}

// notifyLater reports from a goroutine.
func (l *launcher) notifyLater(title, body string) {
	if l.panel != nil {
		l.panel.Update(func() { l.notifyDesktop(title, body) })
		return
	}
	l.notifyDesktop(title, body)
}

func (l *launcher) notifyDesktop(title, body string) {
	if l.notify != nil {
		l.notify(title, body)
		return
	}
	if !mygo.NotificationsSupported() {
		logf("%s: %s", title, body)
		return
	}
	n := mygo.NewNotification(mygo.NotificationOptions{Title: title, Body: body})
	if err := n.Show(); err != nil {
		logf("%s: %s: %v", title, body, err)
	}
}

func hasExec(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

// trayIcon draws a white magnifier on a transparent ground.
func trayIcon() ([]byte, error) {
	img := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	ink := color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			dx, dy := float64(x)-13, float64(y)-13
			r := dx*dx + dy*dy
			if r >= 6.2*6.2 && r <= 9.2*9.2 {
				img.Set(x, y, ink)
			}
		}
	}
	for i := 0; i < 8; i++ {
		draw.Draw(img, image.Rect(20+i, 20+i, 23+i, 23+i), image.NewUniform(ink), image.Point{}, draw.Src)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func containsEntry(list []entry, id string) bool { return indexEntry(list, id) >= 0 }

func indexEntry(list []entry, id string) int {
	for i, e := range list {
		if e.id == id {
			return i
		}
	}
	return -1
}
