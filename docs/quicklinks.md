# Quicklinks — Design

Status: **draft, not implemented**

Goal: save a URL, search, file, folder, network location or app deeplink as
a launcher entry. Placeholders can ask for values when the quicklink opens.

Quicklinks are **off by default**. Turning the feature off hides every
quicklink and quicklink command, but keeps the saved records.

## MVP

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

## Linux selection behavior

- X11: read the PRIMARY selection for `{selection}` when available.
- Wayland: use a compositor-supported selection protocol where possible;
  otherwise fall back to clipboard and explain the limitation.
- Never fail silently when `{selection}` is empty.
- Do not require Accessibility-style permissions.

## Design notes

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

## Later

- Tags and tag filtering.
- Per-quicklink global shortcuts with conflict diagnostics.
- Raycast quicklink import.
- Share/export selected quicklinks.
- Custom icon picker.
- Advanced browser selection for “Open in new window”.
- Search Quicklinks detail pane with link, app, shortcut and creation date.

## Done when

- A quicklink with `{argument}` can be created, searched, filled in and opened.
- Clipboard and date placeholders resolve at open time.
- Turning the feature off hides all entries without deleting data.
- Import/export round-trips safely and skips duplicates.
- Tests cover storage, destination detection, encoding, placeholder parsing,
  field validation and disabled-state behavior.
