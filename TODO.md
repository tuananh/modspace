# modspace TODO

Planned features, in rough priority order. Each feature is a complete slice:
data, palette UI, keyboard flow, persistence, tests, documentation and a
packaged build. Designs and their implementation checklists live in docs.

## 1. File Search

Design and implementation checklist: [docs/file-search.md](docs/file-search.md).

## 2. Linux compatibility hardening

Design, remaining work and test matrix:
[docs/linux-compatibility.md](docs/linux-compatibility.md).

## 3. Quicklinks

Design and implementation checklist: [docs/quicklinks.md](docs/quicklinks.md).

## Shared plumbing

- [ ] **Atomic user data:** a small helper for files under
      `~/.local/share/modspace` that creates parent directories, uses `0600`,
      writes a temporary file and renames it.
- [ ] **Palette sections:** support a non-list grid section and keep
      keyboard navigation, scroll position and the footer hint consistent.

## Suggested order

1. **File Search** — [design](docs/file-search.md).
2. **Quicklinks** — [design](docs/quicklinks.md).
3. **Linux compatibility hardening** — [design](docs/linux-compatibility.md).
4. **Polish** — images/files, pinning, direct paste.
