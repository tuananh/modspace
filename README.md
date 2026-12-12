<h1 align="center">modspace</h1>

<p align="center">
  A dead simple app launcher for Linux.
</p>

<p align="center">
  <img src="docs/hero.jpg" width="80%" alt="modspace command palette" />
</p>

modspace opens one quiet palette from anywhere. Search your applications and
system commands, copy what you need, and get back to work.

## Features

- **Application search** with icons, fuzzy matching and a little frecency:
  frequently opened apps rise to the top.
- **Favorites and suggestions** for the things you use most.
- **System commands**: terminal, files, settings, lock, logout, reboot,
  shutdown, suspend, screenshots and volume controls.
- **Clipboard history** for text, links, colors, files and images, with
  search and type filters.
- **Quick AI** for a question without leaving the palette, with streaming
  Markdown answers and local chat history.
- **AI Commands**: reusable prompts in root search, managed from Preferences → AI.
- **Emoji picker** with categories, search, pinned emoji and skin tones.
- **Themes**: modspace Dark and Light, Catppuccin Mocha and Latte, Monokai,
  and GitHub Light and Dark.
- **Keyboard first**: open, search, move, launch and copy without leaving the
  keyboard.
- **Remembers where you put it** across restarts.

## Install

Requirements: Linux, GTK 4.14 or newer.

Desktop compatibility notes and known assumptions are documented in
[docs/linux-compatibility.md](docs/linux-compatibility.md).

```sh
git clone https://github.com/tuananh/modspace.git modspace
cd modspace
make install
```

`make install` puts the app at `/usr/bin/modspace` and adds its desktop
entry and icons. For a local build without installing:

```sh
go build -o modspace .
./modspace
```

## Use

Open modspace with **Super+Space**. Press `Esc` to hide it.

Keep modspace running for the shortcut to stay available. Enable
**Open at Login** in Preferences to start it quietly with your session.

Launch directly into a view:

```sh
modspace --view ai
modspace --view emoji
modspace --view clipboard
modspace --view settings
modspace --toggle
```

`--toggle` shows or hides the running palette. It is the fallback for desktop
keyboard shortcuts when the compositor does not provide the GlobalShortcuts
portal. Bare positional words are reserved for future CLI commands.

For example, bind emoji search in i3:

```i3
bindsym $mod+period exec --no-startup-id modspace --view emoji
```

The same command also works while modspace is already running: the second
process hands the view to the running palette.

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

## Quick AI

Type a question and choose **Quick AI**, or launch it directly with
`modspace --view ai`.

Configure an API key and endpoint in **Preferences → AI**. Quick AI speaks the
OpenAI-compatible chat-completions protocol. **Load Models** fetches the
endpoint's model list and saves it locally, so the model picker stays populated
between launches. If Quick AI is opened before it is configured, it offers to
open the AI settings.

<p align="center">
  <img src="docs/ai.png" width="60%" alt="Quick AI" />
</p>

Actions:

- **New Chat**
- **Copy Last Response**
- **Chat History**

Answers stream in as they arrive; **Stop** cancels the request. Chat history is
stored locally under `~/.local/share/modspace/` with mode `0600`.

## Clipboard history

Copy anything while modspace is running, then run **Clipboard History** or
search for `clipboard`.

- Filter by text, links, colors, files or images
- Preview the selected entry
- `Enter` copies it back to the clipboard

The history is stored privately under `~/.local/share/modspace/` with mode
`0600`. **Actions → Clear Clipboard History** removes it.

<p align="center">
  <img src="docs/clipboard.png" width="60%" alt="Clipboard history" />
</p>

## Emoji

Type `:` or run **Emoji Search**. Search by name, filter by category, choose
a skin tone, and pin the emoji you use most. `Enter` copies the selected
emoji.

<p align="center">
  <img src="docs/emoji.png" width="60%" alt="Emoji picker" />
</p>

## Themes

Built-in themes are selected in **Preferences → Theme**. Custom JSON themes
go in `~/.config/modspace/themes/`.

Settings live in `~/.config/modspace/config.json`.

## License

modspace is licensed under AGPL-3.0. See [LICENSE](LICENSE).
