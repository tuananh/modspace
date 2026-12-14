# modspace TODO

Planned features, in rough priority order. Each feature is a complete slice:
data, palette UI, keyboard flow, persistence, tests, documentation and a
packaged build.

## 1. File Search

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

## 2. Linux compatibility hardening

**Goal:** make the launcher behave predictably across X11, Wayland, major
desktop environments, GPU vendors and non-systemd distros. Remaining
assumptions: [docs/linux-compatibility.md](docs/linux-compatibility.md).

### High priority

- [ ] Fix Wayland click-outside dismissal. The current X11-only pointer query
      makes the blur handler keep the palette open.
- [x] Try compositor-specific lockers before `loginctl`; add `hyprlock` and
      verify i3, Sway and Hyprland actually lock.
- [x] Surface global-shortcut failure in Preferences and document binding the
      shortcut in the compositor when no portal is available.
- [x] Add non-systemd power/suspend paths or clear, actionable errors.
- [ ] Use `xdg-user-dir PICTURES` for screenshots and add Spectacle,
      xfce4-screenshooter, Cinnamon and MATE screenshot tools.
- [x] Add a GPU initialization fallback to the CPU renderer, or a startup
      diagnostic that tells the user how to switch.

### Desktop coverage

- [x] Expand terminal discovery with `$TERMINAL`, Ghostty, qterminal,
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

## 3. Quicklinks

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

- [ ] **Atomic user data:** a small helper for files under
      `~/.local/share/modspace` that creates parent directories, uses `0600`,
      writes a temporary file and renames it.
- [ ] **Palette sections:** support a non-list grid section and keep
      keyboard navigation, scroll position and the footer hint consistent.

- [ ] **Docs:** README feature list and screenshots.
- [ ] **Packaging:** verify `make test`, `make package` and the installed
      binary.


## Suggested order

1. **File Search** — compact Go index, home scope, instant queries, live
   updates, Preferences and benchmarks.
2. **Quicklinks** — saved destinations, placeholder fields, fallbacks,
   import/export and Linux selection support.
3. **Linux compatibility hardening** — Wayland dismissal, session actions,
   screenshots, shortcut diagnostics and the compatibility matrix.
4. **Polish** — images/files, pinning, direct paste.
