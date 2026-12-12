# modspace TODO

Planned features, in rough priority order. Each feature is a complete slice:
data, palette UI, keyboard flow, persistence, tests, documentation and a
packaged build.

## 1. Clipboard history

**Goal:** make recently copied text searchable from the palette and put it
back on the clipboard with one selection.

### MVP

- [x] Add a **Clipboard History** command with keywords such as
      `clipboard`, `paste`, `history` and `recent`.
- [x] Show clips newest first, with a one-line preview and type.
- [x] `Enter` on a clip writes it back to the clipboard and hides the
      palette.
- [x] Watch the clipboard while modspace runs through MyGo:
  - [ ] X11: use XFixes selection notifications for `CLIPBOARD`.
  - [ ] Wayland: use `wl-paste --watch` when `wl-clipboard` is installed.
  - [ ] If neither is available, keep the command but explain that
        clipboard history is unavailable in Preferences.
- [x] Ignore changes modspace makes itself for a moment.
- [x] Deduplicate identical clips and move them to the top.
- [x] Keep at most 100 entries.
- [x] Store history at `~/.local/share/modspace/clipboard.json` with mode `0600`,
      written atomically.
- [x] Add **Clear Clipboard History** to the clipboard Actions menu.
- [ ] Add a pause/resume switch in Preferences.
- [x] Add tests for truncation, deduplication, the entry cap, file
      permissions, corrupt-file recovery and the UI.

### Design notes

- Keep clipboard entries separate from application and command entries:
  add a `kindClipboard` row kind rather than pretending they are commands.
- A clip is not a "command": selecting it should never call `Shell` or
  open a URL, and it should not affect application frecency.
- Store text only in the MVP. Cap a single clip at 100 KB and truncate
  longer text with a clear marker.
- Track `createdAt` and `lastUsedAt` so the list can age out old clips and
  promote frequently reused ones.
- Do not log clipboard contents, including in error messages.
- Clearing history must also clear the on-disk file, not just the view.
- The clipboard writer is shared with the emoji feature.

### Privacy and security

- The history stays on the machine and is readable only by the user.
- Provide a visible pause control. A password manager cannot always be
  identified from the clipboard owner, so do not promise automatic
  exclusion; offer pause and clear instead.
- Add a config option for maximum entries and maximum clip size.
- Do not capture selections made in modspace's own text field.

### Later

- [x] Images and copied files, stored as separate blobs with a size cap.
- [ ] Pin important clips so they survive clearing and trimming.
- [ ] "Paste" directly into the previously focused application, if the
      platform and the app support it reliably. Copy-only is the safe
      default.
- [ ] Optional encrypted-at-rest history.
- [ ] Per-application exclusion rules, if the clipboard API can report the
      owner reliably.

### Done when

- Copying text in another app makes it searchable in modspace within a second.
- Selecting a clip copies it and hides the palette.
- Pausing stops new entries; clearing removes them from disk.
- Tests cover the storage and UI paths; the feature is documented.

## 2. Emoji search

**Goal:** type a name, keyword or shortcode and copy an emoji from modspace.

### MVP

- [x] Add an **Emoji Search** command and a `:` search trigger. A plain
      query still finds apps first.
- [x] Embed an emoji data set with the character, name, CLDR keywords,
      group and subgroup.
- [x] Search names and keywords, with exact keyword and name-prefix
      matches ranked first.
- [x] Render results in a responsive grid that fills the palette width at 100%
      scale.
- [x] Show the current emoji's name on selection.
- [x] `Enter` copies the emoji to the clipboard and hides the palette.
- [ ] Keep the last 24 used emoji in a **Recent** row.
- [ ] Store recents in modspace's existing config or data directory, capped and
      written atomically.
- [x] Add a no-results state.
- [x] Tests for data loading, keyword ranking and pins; recents remain.

### Design notes

- Generate a Go table or embed a JSON file at build time from a
  Unicode-licensed source. No network access at runtime.
- Include the data source's license notice in the repository and in the
  About/credits documentation.
- Rendering depends on an installed color emoji font (for example Noto
  Color Emoji). Detect a missing font only if it can be done cheaply;
  otherwise document the dependency and keep a readable fallback.
- Do not load thousands of emoji into the view at once. Filter first, then
  build the visible grid, and page or scroll the results.
- Reuse the clipboard write path from the clipboard feature.

### Later

- [ ] Skin-tone variants, with the chosen tone remembered per base emoji.
- [x] Category browsing: smileys, people, nature, food, travel, activities,
      objects, symbols, flags.
- [ ] Shortcode aliases such as `:thumbsup:` and `:shipit:`.
- [ ] Frequently used section in addition to recent.
- [ ] Optional fuzzy matching for misspelled names.

### Done when

- Searching a name or keyword shows the matching emoji in a responsive
  grid.
- `Enter` copies the selected emoji and hides the palette.
- Recents survive a restart and are capped.
- The data license is documented and tests pass without network access.

## 3. File Search

**Goal:** find any file under the home folder from the palette in a few
milliseconds, with no external package, daemon or helper binary. Design:
[docs/file-search.md](docs/file-search.md).

### MVP

- [ ] Build a compact filename-only index under
      `~/.cache/modspace/file-index-v1.bin`, memory-mapped at query time.
- [ ] Default scope is `$HOME`; allow extra folders, excluding system paths.
- [ ] Crawl with `getdents64`, bounded parallelism and `d_type`; do not cross
      mount points or follow symlinks.
- [ ] Use built-in ignore rules plus `.gitignore`, `.ignore`, `.git/info/exclude`
      and `.modignore`; prune ignored directories before opening them.
- [ ] Index each unique name once and keep folder children contiguous.
- [ ] Query with character masks and substring matching; rank by exact,
      prefix, word boundary, frecency and path length.
- [ ] Keep the top results only; never sort the whole result set.
- [ ] Run queries on multiple cores and cancel superseded keystrokes.
- [ ] Empty query shows recent files.
- [ ] Add a **Search Files** command and a launcher keyword.
- [ ] Open, reveal, copy path, copy file and Quick Look equivalents.
- [ ] Show a native loading/progress state while the first index builds.
- [ ] Persist the index atomically and invalidate it when scope, ignore or
      hidden-file settings change.
- [ ] Track inotify changes with a debounced directory re-list and overlay.
- [ ] Degrade to periodic rebuild when inotify is unavailable or overflows.
- [ ] Keep all filesystem work off the UI thread.
- [ ] Add a Preferences section for scopes, hidden files, ignore patterns and
      rebuilding the index.

### Performance targets

- [ ] 1M-entry cold crawl under 5 s.
- [ ] Warm query under 5 ms; single-term query under 3 ms.
- [ ] Live update under 20 ms.
- [ ] 1M-entry index under 12 MB and resident index under 40 MB.
- [ ] Benchmark 100k, 500k and 1M synthetic trees plus a real home snapshot.

### Decisions

- [ ] Filename search only in v1. Content search is separate.
- [ ] Own Go index; no embedded or system `plocate`, `fd` or `ripgrep`.
- [ ] Do not embed plocate helpers. Its GPL/process model and lack of live
      updates conflict with the palette; add Go trigram posting lists later
      if whole-disk scale is required.
- [ ] Crawler stays in-process initially; add a same-binary helper mode only
      if peak crawl memory proves disruptive.
- [ ] Store one index file, not a database.

### Later

- [ ] Content search through a separate on-demand scanner.
- [ ] Trigram posting lists for tens of millions of files.
- [ ] fanotify path for very large trees.
- [ ] Network and removable scopes.
- [ ] File-type filters and saved searches.

### Done when

- Typing in the palette returns ranked file hits within the target latency.
- New, renamed and deleted files appear without a manual rebuild.
- No external binary or daemon is required.
- The index is local, permission-safe and survives restarts.
- Tests cover crawl, ignore rules, ranking, invalidation, overflow recovery
  and concurrent queries.

## 4. Linux compatibility hardening

**Goal:** make the launcher behave predictably across X11, Wayland, major
desktop environments, GPU vendors and non-systemd distros. Full audit:
[docs/linux-compatibility.md](docs/linux-compatibility.md).

### High priority

- [ ] Fix Wayland click-outside dismissal. The current X11-only pointer query
      makes the blur handler keep the palette open.
- [x] Try compositor-specific lockers before `loginctl`; add `hyprlock` and
      verify i3, Sway and Hyprland actually lock.
- [x] Surface global-shortcut failure in Preferences and document binding the
      shortcut in the compositor when no portal is available.
- [ ] Add non-systemd power/suspend paths or clear, actionable errors.
- [ ] Use `xdg-user-dir PICTURES` for screenshots and add Spectacle,
      xfce4-screenshooter, Cinnamon and MATE screenshot tools.
- [ ] Add a GPU initialization fallback to the CPU renderer, or a startup
      diagnostic that tells the user how to switch.

### Desktop coverage

- [ ] Expand terminal discovery with `$TERMINAL`, Ghostty, qterminal,
      lxterminal, terminator, tilix, urxvt, st and Guake/Yakuake.
- [ ] Expand System Settings discovery for Budgie, Deepin, UKUI and LXDE.
- [ ] Audit GNOME, KDE, XFCE, Cinnamon, MATE, LXQt, i3, Sway and Hyprland
      for tray, panel, focus and multi-monitor behavior.
- [ ] Verify window placement and rounded corners on Wayland compositors that
      do not let clients position windows.

### Build and packaging

- [ ] Decide the supported Linux architecture set. Several helpers are
      compiled only for amd64 and arm64.
- [ ] Document GTK 4.14 + CGO build requirements and test on Ubuntu 24.04,
      Fedora, Arch, Debian 13 and one non-systemd distro.
- [ ] Finish a reproducible package for at least deb/rpm/Arch, including the
      desktop file and icons.
- [ ] Add a runtime dependency check or a clear first-run error for missing
      GTK, X11, icon themes or color emoji fonts.

### Test matrix

- [ ] X11: i3, XFCE, GNOME Xorg, KDE X11.
- [ ] Wayland: GNOME, KDE, Sway, Hyprland.
- [ ] GPU: Intel, AMD, NVIDIA, plus forced CPU rendering.
- [ ] Single monitor, multi-monitor and HiDPI/fractional scaling.
- [ ] Minimal Wayland without X11 libs, no tray, no color emoji font.

### Done when

- Clicking outside dismisses the palette on both X11 and Wayland.
- Lock, logout, suspend, screenshot and shortcut actions work or fail with a
  clear explanation on every supported desktop.
- The supported architecture, distro and GTK requirements are documented and
  tested.
- A GPU failure can recover without editing the config by hand.

## 5. Quicklinks

**Goal:** save a URL, search, file, folder, network location or app deeplink as
a launcher entry. Placeholders can ask for values when the quicklink opens.

Quicklinks are **off by default**. Turning the feature off hides every
quicklink and quicklink command, but keeps the saved records.

### MVP

- [ ] Add quicklink storage under the modspace data directory:
      `quicklinks.json`, atomic `0600` writes, corrupt-file recovery.
- [ ] Enable the feature in Preferences; default off.
- [ ] Add `Create Quicklink` and `Search Quicklinks` commands.
- [ ] Editor fields:
  - [ ] Name
  - [ ] Link
  - [ ] Open With: default app or a specific installed app
  - [ ] Icon: automatic by destination kind or a chosen symbol
  - [ ] Pin to top
  - [ ] Show in root search
  - [ ] Enabled
- [ ] Launcher section:
  - [ ] Search by quicklink name only, plus optional aliases/keywords
  - [ ] Pinned items first, then name order
  - [ ] Hidden when the feature is off
- [ ] Actions:
  - [ ] Open
  - [ ] Open With Default App when a specific app is set
  - [ ] Copy Link without expanding placeholders
  - [ ] Edit
  - [ ] Duplicate
  - [ ] Pin / Unpin
  - [ ] Delete with confirmation
- [ ] Destination detection:
  - [ ] `~/Notes`, absolute paths and `file://`
  - [ ] `https://` and `http://`
  - [ ] `smb:`, `nfs:`, `ftp:`, `sftp:`, `ftps:`
  - [ ] `mailto:` and app deeplinks such as `spotify:`, `slack:`
  - [ ] Bare domains get `https://`
  - [ ] File/folder existence check before opening
- [ ] Placeholders:
  - [ ] `{argument}`
  - [ ] `{argument name="Repository"}`
  - [ ] `{argument options="work,personal"}`
  - [ ] `{selection}`
  - [ ] `{clipboard}`
  - [ ] `{date}` and `{date format="yyyy-MM-dd"}`
  - [ ] `{query}` as an alias for `{argument}`
  - [ ] `| raw` to disable encoding
  - [ ] `{cursor}` and snippet placeholders stay literal
- [ ] Encode inserted values for web/deeplink destinations; never encode file
      paths.
- [ ] Fill argument fields in the search bar:
  - [ ] Show one field per argument
  - [ ] Tab cycles fields
  - [ ] Return opens; focus the first empty required field
  - [ ] Escape returns to the search field
  - [ ] Required-field validation
- [ ] Open in a new window setting where the target app supports it.
- [ ] Pass selected text as the first argument when a quicklink is opened from
      its own shortcut.
- [ ] Expose a quicklink as a `Use … with` fallback when it has an argument.
- [ ] Import/export JSON:
  - [ ] Plain list or `{version, quicklinks}` object
  - [ ] Skip duplicate names/links
  - [ ] Report how many were imported, skipped or invalid
  - [ ] Preserve unknown fields on export where practical

### Linux selection behavior

- [ ] X11: read the PRIMARY selection for `{selection}` when available.
- [ ] Wayland: use a compositor-supported selection protocol where possible;
      otherwise fall back to clipboard and explain the limitation.
- [ ] Never fail silently when `{selection}` is empty.
- [ ] Do not require Accessibility-style permissions.

### Design notes

- Keep quicklink records separate from application/command entries and AI
  commands.
- Do not shell out with substituted values. Encode web values and use the
  platform URL/path opener.
- Store the saved link exactly as entered; expand placeholders only at open
  time.
- `Copy Link` must copy the unexpanded saved destination.
- A shortcut that needs missing values opens Search Quicklinks with the
  quicklink selected and the first field focused.
- A deleted target app should produce a clear “Open with Default” fallback.
- Pinned is ordering inside the Quicklinks section, not promotion above apps.
- Duplicating creates a new ID and does not copy the original shortcut.

### Later

- [ ] Tags and tag filtering.
- [ ] Per-quicklink global shortcuts with conflict diagnostics.
- [ ] Raycast quicklink import.
- [ ] Share/export selected quicklinks.
- [ ] Custom icon picker.
- [ ] Advanced browser selection for “Open in new window”.
- [ ] Search Quicklinks detail pane with link, app, shortcut and creation date.

### Done when

- A quicklink with `{argument}` can be created, searched, filled in and opened.
- Clipboard and date placeholders resolve at open time.
- Turning the feature off hides all entries without deleting data.
- Import/export round-trips safely and skips duplicates.
- Tests cover storage, destination detection, encoding, placeholder parsing,
  field validation and disabled-state behavior.

## Shared plumbing

- [ ] **Clipboard abstraction:** one pair of functions for reading and
      writing the clipboard, with X11 and Wayland implementations and a
      clear `ErrUnsupported` on platforms without one.
- [ ] **Atomic user data:** a small helper for files under
      `~/.local/share/modspace` that creates parent directories, uses `0600`,
      writes a temporary file and renames it.
- [ ] **Row kinds:** extend `entry`/`listRow` for clipboard and emoji
      results without making them look like launchable commands.
- [ ] **Palette sections:** support a non-list grid section and keep
      keyboard navigation, scroll position and the footer hint consistent.
- [ ] **Preferences:** a Privacy section for clipboard pause, retention and
      clear; emoji recents clear.
- [ ] **Docs:** README feature list, a clipboard privacy note, the optional
      `wl-clipboard` dependency and screenshots.
- [ ] **Packaging:** keep the runtime dependency-free on X11; declare
      `wl-clipboard` as optional on Wayland. Verify `make test`,
      `make package` and the installed binary.

## Open questions

- Should clipboard history persist across restarts by default, or only for
  the session?
- Is copy-only enough, or is direct paste into the previous app required
  for the first release?
- Should images and files be part of the clipboard MVP, or follow text?
- Which Wayland compositors can use `wl-paste --watch` reliably, and should
  modspace fall back to the data-control protocol where available?
- Where should emoji data come from, and how large a binary size increase
  is acceptable?
- Which shortcut, if any, should open clipboard history? A command avoids
  conflicts with terminal paste shortcuts.

## Suggested order

1. **Clipboard text MVP** — X11 watcher, storage, Clipboard History screen,
   copy-and-hide, tests.
2. **Clipboard privacy** — pause, clear, retention settings, docs.
3. **Emoji data and search** — embedded data, grid, copy, recents, tests.
4. **File Search** — compact Go index, home scope, instant queries, live
   updates, Preferences and benchmarks.
5. **Quicklinks** — saved destinations, placeholder fields, fallbacks,
   import/export and Linux selection support.
6. **Linux compatibility hardening** — Wayland dismissal, session actions,
   screenshots, shortcut diagnostics and the compatibility matrix.
7. **Polish** — images/files, pinning, skin tones, categories, direct paste.
