<h1 align="center">modspace</h1>

<p align="center">
  One quiet palette for your Linux desktop.
</p>

<p align="center">
  <a href="https://github.com/tuananh/modspace/actions/workflows/ci.yml"><img src="https://github.com/tuananh/modspace/actions/workflows/ci.yml/badge.svg" alt="CI" /></a>
</p>

<p align="center">
  <img src="docs/hero.jpg" width="85%" alt="modspace over a very nostalgic desktop" />
</p>

modspace is a keyboard-first launcher for Linux. Open it from anywhere, find
what you need, and get back to work. No dock, no clutter, no browser tab.

Screenshots use the included **GitHub Light** theme, over a completely serious
and professional desktop background.

## Everything in one place

- **Search applications and commands** with icons, fuzzy matching and learned
  frecency.
- **Run a shell command** from the search field — type `>` and a command, like
  `>top`, to start your terminal with it.
- **Favorites and suggestions** that put the things you use most first.
- **System actions**: terminal, files, settings, lock, logout, restart,
  shutdown, suspend, screenshots and volume.
- **Clipboard history** for text, links, colors, files and images.
- **Emoji search** with categories, pins and skin tones.
- **Calculator** for natural-language math, units, dates and quick conversions.
- **Quick AI** with streaming Markdown answers and local chat history.
- **AI Commands** — save a prompt once, run it from root search forever.
- **Weather** without opening another app.
- **Themes** including modspace Light/Dark, Catppuccin, Monokai, and GitHub
  Light/Dark.
- **Keyboard-first** from search to launch, copy and dismiss.

## Search and launch

Start typing. modspace mixes applications, system commands, AI commands and
built-in actions in one ranked list.

<p align="center">
  <img src="docs/search.jpg" width="72%" alt="Searching applications and commands" />
</p>

Frequently used items rise to the top. Pin favorites with
`Ctrl+Shift+F`, or use the Actions menu for file-manager and copy shortcuts.

### Run a command in the terminal

Type `>` followed by a shell command and press `Enter`. modspace opens your
default terminal with the command running there:

```text
>top
```

The terminal is chosen the same way as **Open Terminal**: `$TERMINAL` first,
then the terminals modspace knows. The window stays open with your shell after
the command exits.

<p align="center">
  <img src="docs/actions.jpg" width="72%" alt="Application actions menu" />
</p>

## Clipboard history

Copy anything while modspace is running, then search **Clipboard History**.
Filter by text, links, colors, files or images, preview an entry, and press
`Enter` to put it back on the clipboard.

History is stored privately on your machine.

<p align="center">
  <img src="docs/clipboard.jpg" width="72%" alt="Clipboard history with search and type filters" />
</p>

## Emoji

Type `:` or run **Emoji Search**. Browse categories, search by name, pick a
skin tone, pin the emoji you use most, and press `Enter` to copy.

<p align="center">
  <img src="docs/emoji.jpg" width="72%" alt="Emoji picker with categories and skins" />
</p>

## Calculator

Type an expression in modspace and the Calculator result appears above the
search results. It handles arithmetic, percentages, unit conversions, dates
and compact durations. Press `Enter` to copy the answer.

```text
20% of 150              → 30
10 km in miles          → 6.214 miles
2h30m in minutes        → 150 minutes
today + 3 weeks         → date
```

<p align="center">
  <img src="docs/calculator.jpg" width="72%" alt="Calculator with a live result" />
</p>

## Quick AI and AI Commands

Ask a question without leaving the palette. Quick AI streams Markdown answers
and keeps your chat history locally.

**AI Commands** turn the prompts you repeat into launcher entries. Add a name,
prompt and optional keyword in **Preferences → AI**, then run the command from
root search. Use `{clipboard}` or `{selection}` to bring in copied text, and
`{date}` or `{time}` for the current date and time.

<p align="center">
  <img src="docs/ai.jpg" width="72%" alt="Running a reusable AI command" />
</p>

<p align="center">
  <img src="docs/ai-commands.jpg" width="72%" alt="Managing AI Commands in Preferences" />
</p>

Quick AI speaks the OpenAI-compatible chat-completions protocol. Add an endpoint
and API key in **Preferences → AI**.

## Weather

Type **Weather** and get the current conditions, a seven-day forecast, hourly
temperature chart, wind, humidity, pressure and UV. Search a city and set it as
the default location from the top-right control. Switch between
**°C · km/h** and **°F · mph** in one click.

Weather data comes from [Open-Meteo](https://open-meteo.com/).

<p align="center">
  <img src="docs/weather.jpg" width="72%" alt="Weather forecast in modspace" />
</p>

## System actions

Lock, suspend, log out, restart or shut down from the same palette. Destructive
actions ask first.

<p align="center">
  <img src="docs/confirm.jpg" width="72%" alt="Confirming a system action" />
</p>

Take screenshots into your Pictures folder, set the volume to an exact level,
or toggle mute. Volume changes dismiss the palette immediately.

## Make it yours

Choose a theme, glass level, interface scale and renderer in
**Preferences → Appearance**.

<p align="center">
  <img src="docs/settings.jpg" width="72%" alt="modspace Preferences with GitHub Light" />
</p>

Built-in themes are written in Raycast’s JSON theme format. Drop a Raycast
theme export into `~/.config/modspace/themes/`; legacy flat modspace themes
still load for compatibility.

A Raycast theme may include an optional `modspace` object for roles Raycast
does not expose, such as exact selection opacity, borders, cards, menus and
glass. Raycast ignores the extra object; modspace applies it after deriving
its defaults.

## Install

Requirements: Linux, GTK 4.14 or newer.

```sh
git clone https://github.com/tuananh/modspace.git modspace
cd modspace
make install
```

`make install` puts the app at `/usr/bin/modspace`, installs its desktop entry
and icons, and asks for `sudo` as needed.

For a local build:

```sh
go build -o modspace .
./modspace
```

Desktop compatibility notes and known assumptions are documented in
[docs/linux-compatibility.md](docs/linux-compatibility.md).

## Use

Open modspace with **Super+Space**. Press `Esc` to hide it.

```sh
modspace --view ai
modspace --view emoji
modspace --view clipboard
modspace --view settings
modspace --toggle
```

`--toggle` shows or hides the running palette. It is the fallback for desktop
keyboard shortcuts when the compositor does not provide the GlobalShortcuts
portal.

For example:

```i3
bindsym $mod+space exec --no-startup-id modspace --toggle
```

```sway
bindsym $mod+space exec modspace --toggle
```

```hypr
bind = SUPER, Space, exec, modspace --toggle
```

### Keyboard

| Key | Action |
| --- | --- |
| `↑` / `↓` | Move selection |
| `Enter` | Open the selected item |
| `Esc` | Close the palette |
| `Ctrl+K` | Actions menu |
| `Ctrl+P` | Preferences |
| `Ctrl+Shift+F` | Favorite or pin the selected item |
| `Ctrl+R` | Reload applications |
| `Ctrl+Q` | Quit |

Change the shortcut in **Preferences → Show modspace**.

## Privacy

modspace keeps its data local. Clipboard history and chat history live under
`~/.local/share/modspace/`, with private permissions. Weather requests go to
Open-Meteo, currency rates to `open.er-api.com`, and AI requests only to the
endpoint you configure. Currency rates are cached under
`~/.cache/modspace/currency-rates.json`.

## License

modspace is licensed under AGPL-3.0. See [LICENSE](LICENSE).
