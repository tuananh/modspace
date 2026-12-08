<h1 align="center">modspace</h1>

<p align="center">
  A dead simple app launcher for Linux,<br>
  drawn with <a href="https://mygo.run">MyGo</a>'s native UI.
</p>

![modspace's command palette](docs/hero.jpg)

modspace is a dead simple app launcher for Linux: one borderless palette,
summoned from anywhere, that finds installed applications and system commands.
Its look: a 750 × 475 palette at 100%, 12-point corners, a gradient and ink
from its JSON theme, a floating header and footer, and configurable Liquid
Glass over the main surface and its controls.

It is written from scratch in Go. There is no Electron, no JavaScript and
no webview: MyGo draws the whole interface on the GPU, and modspace starts in
well under a second.

## What it does

- **Fuzzy search over your installed applications**, read from the desktop
  entries the system already shows in its menus, with the icons the icon
  theme draws for them. Names, desktop IDs and word starts all match;
  `vsc` finds Visual Studio Code.
- **Commands for the everyday Linux actions**: open a terminal, open your
  files, System Settings, lock the screen, log out, restart, shut down,
  suspend, take a screenshot, toggle mute, turn the volume up or down,
  set it to 0/25/50/75/100%, or type an exact percentage, and reach modspace's
  own Preferences, About and Quit. Log out, Restart and Shut Down ask for
  confirmation first.
- **Favorites and Suggestions**: pin an entry with `Ctrl+Shift+F`; the
  launcher learns what you open and puts it first. On a first run it
  suggests a few well-known applications it finds installed.
- **Keyboard first**: arrow keys, `↵`, `Esc`, `Ctrl+K`, `Ctrl+P`,
  `Ctrl+Shift+F`, `Ctrl+R` and `Ctrl+Q`. modspace dismisses when you click
  another window or press `Esc`; a focus change alone does not close it.
- **JSON themes**: modspace Dark, modspace Light, Catppuccin Mocha, Catppuccin Latte
  and Monokai are built in, and custom themes load from
  `~/.config/modspace/themes/`. Switch them in Preferences.
- **Liquid Glass**: the main surface, footer controls, menus, cards and the
  Quick Web chip use MyGo's glass material. Choose Off, Subtle, Regular or
  Strong in Preferences.
- **GPU or CPU rendering**: GPU is the default; a lower-memory CPU renderer
  is available in Preferences.
- **Emoji picker**: type `:` or run **Emoji Search** to browse a searchable
  grid by category; pins stay at the top and `Enter` copies the emoji.
- **Clipboard history**: copy text, links, colors, files or images and run
  **Clipboard History**; search it, filter by type, preview an entry and
  copy it back with `Enter`. The history is stored privately with mode
  `0600`.
- **No backdrop capture**: the surface is a solid gradient from the selected
  theme, so the palette looks the same over any application and needs no
  compositor or screenshot permission.
- **Native desktop integration**: a global shortcut, a panel above every
  window and out of the taskbar, open-at-login through XDG autostart, and a
  tray icon where a notification-area host exists. The palette remembers
  where you moved it, across restarts too, and recenters only if that spot
  is no longer on a display.
- **Warm start**: the app list and icons are cached under `~/.cache/modspace`, so
  later launches show the last result set immediately instead of scanning
  first.

## Requirements

- Linux, Go 1.27 or later, and GTK 4.14 or later. A GPU with Vulkan or
  OpenGL makes the drawing smooth; MyGo falls back to the CPU otherwise.
- On X11 the frameless window is cut to the 12-point corners through the
  Shape extension. On Wayland the compositor draws the panel; a Wayland
  panel uses `libgtk4-layer-shell` when it is installed.
- Image clipboard entries are read through the X11 selection protocol; no
  external clipboard helper is required.
- Shut Down and Restart use `systemctl`, falling back to `loginctl`. Log Out
  uses the session manager of i3, Sway, GNOME, Xfce or Cinnamon, then
  `loginctl` for anything else. Volume uses `wpctl` (PipeWire), `pactl`
  (PulseAudio), `pamixer` or `amixer`, whichever answers.

Nothing else is needed at build time. The app has no WebKit dependency and
no frontend toolchain.

## Run, build, install

```sh
# run from the repository
go run .

# a binary for this machine
go build -o modspace .

# package it: the executable, a .deb, an .rpm, a PKGBUILD, an archive and
# install.sh, in build/linux-amd64/
go tool mygo build

# install for the current user, without root
cd build/linux-amd64 && sh install.sh
```

`go run .` and the packaged app both start in the background and open the
palette once. Start it again (or press the shortcut) to summon it.

### Starting from i3

To summon modspace with the i3 modifier instead of its own global shortcut, bind
it and give the launcher window the focus when it first appears:

```i3
# replace the default "$mod+space focus mode_toggle" binding
bindsym $mod+space exec --no-startup-id modspace
for_window [class="^modspace$"] floating enable, border none, focus
```

`modspace` is fetched from `PATH`; with `make install` that is `/usr/bin/modspace`. If
modspace is already running, the second launch hands the command to it and the
running palette is shown; the focus rule is what keeps the first launch from
being handed back to the window that was active before.

i3's `floating_modifier $mod` (present in the default config) makes the
floating palette movable: hold `$mod` and drag it with the left mouse
button. modspace keeps that position when it is hidden and shown again.

Or use the Makefile:

```sh
make            # compile bin/modspace
make run        # go run .
make test       # go test ./...
make package    # build/linux-amd64/ artifacts
make install    # package, then install system-wide to /usr/bin (sudo)
make uninstall  # remove /usr/bin/modspace and its menu entry (sudo)
make clean      # remove bin/, build/ and .mygo/
make help       # list every target
```

`make install` asks for sudo and puts the launcher at `/usr/bin/modspace`, its
desktop entry at `/usr/share/applications/modspace.desktop`, and its icons under
`/usr/share/icons/hicolor/`. `make uninstall` removes them. Use
`PREFIX=/usr/local` for another prefix, or `DESTDIR=/tmp/stage SUDO=` to
stage an install without root. The archive's `install.sh` remains available
for a per-user install in `~/.local` if you prefer that.

## The shortcut

modspace tries, in order, the shortcut saved in its config, then `Super+Space`,
`Ctrl+Space`, `Alt+Shift+Space` and `Ctrl+Alt+Space`, and keeps the first
one the desktop does not already own. On most i3 and Xfce setups that is
`Ctrl+Space`. Change it in **Preferences → Show modspace**: click the field and
press the chord you want.

## Keys

| Key | What it does |
| --- | --- |
| `Ctrl+Space` (or your shortcut) | show or hide the palette |
| Type | search applications and commands |
| `↑` / `↓` | move the highlight |
| `↵` | open the application, run the command, or use the query's fallback |
| `Esc` | close a menu or card, clear the query, then close the palette |
| `Ctrl+K` | the selected row's Actions menu |
| `Ctrl+Shift+F` | add or remove the selected row from Favorites |
| `Ctrl+P` | Preferences |
| `Ctrl+R` | rescan installed applications |
| `Ctrl+Q` | quit modspace |
| `Ctrl+↵` | show the selected application's desktop entry in the file manager |
| `Ctrl+C` | copy the selected name (or path) |

## Clipboard history

Copy text, a link, a color, a file or an image while modspace is running, then
run **Clipboard History** from the search field. The left column groups
entries by day; the right shows a preview and its type, source, size, image
dimensions and copy time. The **All Types** dropdown filters to text, links,
colors, files or images, and the search field filters the history. `Enter`
or **Copy to Clipboard** puts the selected entry back on the clipboard and
closes the palette.

modspace keeps at most 100 entries, moves repeated copies back to the top, ignores
clips it writes itself for a moment, and truncates very large text. Image
clips are capped at 8 MB and eight entries. On X11, modspace reads the image/png
selection directly in Go, including INCR transfers, so no helper binary is
needed. The history is stored at `~/.local/share/modspace/clipboard.json` with mode `0600`; image files live beside
it in `clipboard-images/` with mode `0600`. Neither is logged.
**Actions → Clear Clipboard History** removes both from disk.

<p align="center">
  <img src="docs/clipboard.png" width="60%" alt="Clipboard history with preview and type filter" />
</p>

## Emoji

Type `:` in the search field, or run **Emoji Search** from the commands, to
open the picker. Search names and CLDR keywords, or use the category bar to
narrow the grid. `Enter` or a click copies the selected emoji and closes the
palette.

Use the back arrow at the left of the search field, or `Esc`, to return to
application search.

Select an emoji and press `Ctrl+Shift+F`, or use **Actions → Pin Emoji**, to
keep it in the Pinned section above the grid. Pins are saved in the
`pinnedEmoji` config list. The grid fills the palette width with twelve columns and is paged while
browsing.

The tone dropdown beside the category filter selects the default skin tone
for emoji that support one; emoji without a variant keep their default
presentation. The choice is saved as `emojiTone`.

The emoji table is embedded from Unicode 16.0 `emoji-test.txt` and CLDR
English annotations; no network access is needed. Single-tone variants are
embedded with their base emoji; multi-person multi-tone sequences are left
for a later release. The data and its license are in [`emoji/`](emoji/).

<p align="center">
  <img src="docs/emoji.png" width="60%" alt="Emoji picker with pinned emoji and category dropdown" />
</p>

## Startup and cache

The first launch has no cache and scans the installed applications and
their icons. modspace publishes the application names as soon as the desktop
entries are listed, then decodes the icons in the background, so results do
not wait on the slower icon pass.

That scan writes the app list to `~/.cache/modspace/apps.json` and each icon to
`~/.cache/modspace/icons/`. Icons are cached per GTK icon theme; changing the
icon theme and summoning modspace (or pressing `Ctrl+R`) reloads them for the new
theme. A later launch loads the list and icons before its first frame; on
this machine the palette and its cached results appear in roughly 120–150 ms.
The cache is considered fresh for five minutes, after which the next summon
refreshes it in the background. `Ctrl+R` / **Reload Applications** always
rescans. The cache directory is safe to delete.

## Renderer

modspace draws with the GPU by default. Preferences → **Renderer** can switch to
**CPU (lower memory)**, which avoids Mesa's Vulkan/LLVM stack and lowers
memory use, at the cost of drawing the UI on the CPU. The renderer is chosen
before GTK starts, so the change applies when modspace restarts.

## Configuration

modspace stores its state in `$XDG_CONFIG_HOME/modspace/config.json` — normally
`~/.config/modspace/config.json`. It is written atomically and is safe to edit
while modspace is not running.

```json
{
  "version": 1,
  "shortcut": "Ctrl+Space",
  "favorites": ["app:/usr/share/applications/firefox.desktop"],
  "usage": {
    "app:/usr/share/applications/firefox.desktop": { "count": 4, "last": 1796650872 }
  },
  "scale": 1,
  "theme": "monokai",
  "glass": "regular",
  "renderer": "gpu",
  "pinnedEmoji": ["😀", "🔥"],
  "seeded": true
}
```

- `shortcut` is an accelerator such as `Super+Space` or `Ctrl+Alt+K`.
- `favorites` are entry IDs: `app:<desktop file>` or `cmd:<command>`.
- `scale` enlarges the palette (`1`, or absent, is 100%; `1.25` is 125%).
- `theme` is the id of the selected theme (`modspace` by default).
- `glass` is `off`, `subtle`, `regular` or `strong`.
- `renderer` is `gpu` (default) or `cpu` (lower memory; applies after restart).
- `pinnedEmoji` is the ordered list of pinned emoji characters.
- `emojiTone` is `default`, `light`, `medium-light`, `medium`,
  `medium-dark` or `dark`.
- `seeded` records that the first run suggested favorites, so removing
  them all does not bring them back.
- `windowX`, `windowY` and `windowSet` store the palette's last position.

**Preferences** also has buttons to open the config file, reset the learned
usage, and quit modspace.

## How the look is made

The design tokens are: a 750 × 475 panel at 100%, an 12-point continuous
corner, `26`-point row icons, `md` insets, and a `10`-point row corner. The
palette is 100% by default on every display; set `"scale": 1.25` (or
another factor) in the config to make it larger.

The surface is a vertical gradient from the selected theme, with its ink,
selection, borders and button colors from the same JSON. modspace Dark uses
`#26262c` to `#141417`; Catppuccin, Monokai and custom themes supply their
own. The window is clipped to the same 12-point corner as the rows and
bars.
There is no desktop capture, blur or screenshot permission in the drawing
path. On X11 the frameless window itself is cut to that rounded rectangle
with the Shape extension, so the desktop shows through the corners even
without a compositor; on Wayland the compositor rounds and shadows the
window.

The panel itself is a MyGo [panel window](https://mygo.run/docs/launchers):
borderless, out of the taskbar, above other windows, and hidden rather than
destroyed when it closes. Preferences is an in-palette screen rather than
a second window.

## Themes

modspace ships with five JSON themes:

| Theme | Id |
| --- | --- |
| modspace Dark | `modspace` |
| modspace Light | `modspace-light` |
| Catppuccin Mocha | `catppuccin-mocha` |
| Catppuccin Latte | `catppuccin-latte` |
| Monokai | `monokai` |

Choose one in **Preferences → Theme**. The palette rebuilds in place
instantly, with no restart or flash. The selection is saved as `"theme"` in
the config.

<p align="center">
  <img src="docs/modspace-light.png" width="49%" alt="The modspace Light theme" />
</p>

Custom themes are JSON files in `~/.config/modspace/themes/`. Each theme needs an
`id` and a `name`; the other fields are optional, and any field left out
falls back to modspace Dark. Color values accept `#rgb`, `#rgba`, `#rrggbb` and
`#rrggbbaa`:

```json
{
  "id": "midnight",
  "name": "Midnight",
  "dark": true,
  "panelTop": "#1b1b22",
  "panelBottom": "#0f0f12",
  "textPrimary": "#f5f5f7",
  "textSecondary": "#f5f5f799",
  "textTertiary": "#f5f5f766",
  "accent": "#66c7ff",
  "selection": "#66c7ff26",
  "primary": "#66c7ff",
  "primaryHover": "#8fd8ff",
  "onPrimary": "#0f0f12"
}
```

The full schema is visible in the files under [`themes/`](themes/). New
custom files appear after modspace restarts. A dark theme sets the app's system
appearance preference to dark; a light theme such as Catppuccin Latte sets
it to light.

## Glass

modspace uses MyGo's Liquid Glass on the main palette surface, the footer menu
button and action capsule, the Quick Web chip, menus and cards. The
**Glass** dropdown in Preferences sets it to **Off**, **Subtle**,
**Regular** or **Strong** and applies the change instantly.

Because modspace does not capture the desktop, the main surface is glass over the
theme's own gradient rather than a blur of the windows behind it. It still
gets the glass rim, refraction and tint; the theme's `glass` color controls
its tint, and the four levels change its clarity. A true desktop blur would
need a compositor or a captured backdrop.

<p align="center">
  <img src="docs/glass.png" width="49%" alt="Liquid Glass on the palette surface" />
</p>

## A closer look

<p align="center">
  <img src="docs/search.png" width="49%" alt="Searching applications and commands" />
  <img src="docs/actions.png" width="49%" alt="The Actions menu" />
</p>
<p align="center">
  <img src="docs/settings.png" width="49%" alt="Preferences" />
  <img src="docs/about.png" width="49%" alt="About modspace" />
</p>
<p align="center">
  <img src="docs/confirm.png" width="49%" alt="Confirmation before shutting down" />
</p>
<p align="center">
  <img src="docs/monokai.png" width="49%" alt="The Monokai theme" />
  <img src="docs/catppuccin-latte.png" width="49%" alt="The Catppuccin Latte theme" />
</p>

## Scope

modspace covers the launcher. It does not include clipboard history, notes, AI
chat, snippets, quicklinks, window management, an emoji picker, or a
third-party extension ecosystem; those would each be a feature of their
own.
The commands that need a Linux counterpart (terminal, settings, screen
locker, screenshot, suspend) are detected from the executables available
on the machine.

Planned next: clipboard history and emoji search, tracked in
[TODO.md](TODO.md).

X11 is the display server where the panel shape, global shortcut and panel
behaviour are exercised. Wayland runs with the compositor's own panel and
window shape. Mixed-DPI multi-monitor setups place the palette on the
display with the pointer.

## Credits and license

modspace's UI toolkit, launcher panel, global shortcuts and application
discovery come from [MyGo](https://mygo.run) by egoist.

modspace is licensed under AGPL-3.0. See [LICENSE](LICENSE).
