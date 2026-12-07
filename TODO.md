# Cue TODO

Planned features, in rough priority order. Each feature is a complete slice:
data, palette UI, keyboard flow, persistence, tests, documentation and a
packaged build.

## 1. Clipboard history

**Goal:** make recently copied text searchable from the palette and put it
back on the clipboard with one selection.

### MVP

- [ ] Add a **Clipboard History** command with keywords such as
      `clipboard`, `paste`, `history` and `recent`.
- [ ] Show the most recent text clips in the palette, newest first, with a
      short one-line preview replacing tabs and newlines.
- [ ] `Enter` on a clip writes it back to the clipboard and hides the
      palette. Do not launch an application.
- [ ] Watch the clipboard while Cue runs:
  - [ ] X11: use XFixes selection notifications for `CLIPBOARD`.
  - [ ] Wayland: use `wl-paste --watch` when `wl-clipboard` is installed.
  - [ ] If neither is available, keep the command but explain that
        clipboard history is unavailable in Preferences.
- [ ] Ignore changes Cue makes itself, so selecting a clip does not create
      a second entry.
- [ ] Deduplicate identical clips: move the existing entry to the top
      instead of adding another.
- [ ] Keep at most 100 text entries by default.
- [ ] Store history at `~/.local/share/cue/clipboard.json` with mode `0600`.
      Write atomically (temporary file plus rename).
- [ ] Add a **Clear Clipboard History** button in Preferences and a menu
      action.
- [ ] Add a pause/resume switch in Preferences.
- [ ] Add tests for truncation, deduplication, the entry cap, file
      permissions, corrupt-file recovery and the copy-and-hide flow.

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
- Do not capture selections made in Cue's own text field.

### Later

- [ ] Images and copied files, stored as separate blobs with a size cap.
- [ ] Pin important clips so they survive clearing and trimming.
- [ ] "Paste" directly into the previously focused application, if the
      platform and the app support it reliably. Copy-only is the safe
      default.
- [ ] Optional encrypted-at-rest history.
- [ ] Per-application exclusion rules, if the clipboard API can report the
      owner reliably.

### Done when

- Copying text in another app makes it searchable in Cue within a second.
- Selecting a clip copies it and hides the palette.
- Pausing stops new entries; clearing removes them from disk.
- Tests cover the storage and UI paths; the feature is documented.

## 2. Emoji search

**Goal:** type a name, keyword or shortcode and copy an emoji from Cue.

### MVP

- [ ] Add an **Emoji Search** command and a search trigger such as
      `emoji ` or `:`. A plain query should still find apps first.
- [ ] Embed an emoji data set with, per emoji: the character, name,
      CLDR/Unicode keywords, group and subgroup.
- [ ] Search names and keywords, with exact keyword and name-prefix
      matches ranked first.
- [ ] Render results in a grid, not the single-column app list. Start with
      eight columns at 100% scale and scale the cells with the palette.
- [ ] Show the current emoji's name on selection/hover.
- [ ] `Enter` copies the emoji to the clipboard and hides the palette.
- [ ] Keep the last 24 used emoji in a **Recent** row.
- [ ] Store recents in Cue's existing config or data directory, capped and
      written atomically.
- [ ] Add a no-results state and a "copy the query" fallback for search
      terms that are not emoji.
- [ ] Tests for data loading, keyword ranking, recents, copy-and-hide and
      the empty state.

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
- [ ] Category browsing: smileys, people, nature, food, travel, objects,
      symbols, flags.
- [ ] Shortcode aliases such as `:thumbsup:` and `:shipit:`.
- [ ] Frequently used section in addition to recent.
- [ ] Optional fuzzy matching for misspelled names.

### Done when

- Searching a name or keyword shows the matching emoji in a responsive
  grid.
- `Enter` copies the selected emoji and hides the palette.
- Recents survive a restart and are capped.
- The data license is documented and tests pass without network access.

## Shared plumbing

- [ ] **Clipboard abstraction:** one pair of functions for reading and
      writing the clipboard, with X11 and Wayland implementations and a
      clear `ErrUnsupported` on platforms without one.
- [ ] **Atomic user data:** a small helper for files under
      `~/.local/share/cue` that creates parent directories, uses `0600`,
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
  Cue fall back to the data-control protocol where available?
- Where should emoji data come from, and how large a binary size increase
  is acceptable?
- Which shortcut, if any, should open clipboard history? A command avoids
  conflicts with terminal paste shortcuts.

## Suggested order

1. **Clipboard text MVP** — X11 watcher, storage, Clipboard History screen,
   copy-and-hide, tests.
2. **Clipboard privacy** — pause, clear, retention settings, docs.
3. **Emoji data and search** — embedded data, grid, copy, recents, tests.
4. **Polish** — images/files, pinning, skin tones, categories, direct paste.
