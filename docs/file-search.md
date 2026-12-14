# File Search — Design

Status: **draft, not implemented**

Goal: a Raycast-class file search in the modspace binary. No `plocate`, `fd`,
`ripgrep`, daemon, database server, or separately installed helper binary.
Everything ships in the modspace executable and stores one compact local index.

Performance is the product. A query should feel like filtering an in-memory
slice, not launching a filesystem walk.

## What Raycast does

Raycast's current File Search documentation says:

- Filename search uses Raycast's own local index.
- Default scopes are the home folder and `/Applications` on macOS.
- Additional scopes can be added.
- Hidden files are excluded by default.
- `.gitignore`, `.ignore`, Git excludes, and `.rayignore` are respected.
- Common caches, build output, and dependency directories are skipped.
- The file index is local and never uploaded.
- Content Search is separate and delegates to the OS index (Spotlight on
  macOS, Windows Search on Windows).

Source: <https://manual.raycast.com/file-search>

The reference implementation goes further in the filename-only direction:

- Own filename index, no Spotlight
- Default scope is only `~`
- Filesystem-event updates
- 857k entries crawled in ~5.2s
- ~16.6 MB index
- 0.3–2.7 ms queries

That is the closest design target.

## Goals

- Sub-5 ms warm queries on a 1M-entry home index.
- Cold index of 1M paths in a few seconds, without blocking the palette.
- No external executable, package, daemon, or network service.
- Index only filenames by default.
- Instant freshness for normal changes without re-crawling everything.
- Small on disk and memory-mappable.

## Non-goals for v1

- Full-text content search
- OCR or image text
- Indexing `/` by default
- Network or removable-volume indexing by default
- A cross-machine synced index

Content search is a separate feature. The filename index must not pay for it.

## Scope

Default roots:

```text
$HOME
```

Linux applications are already covered by modspace's application index; do not
add `/usr/share/applications` or `/Applications` to file search.

Optional roots:

- Extra folders
- External/removable mounts
- Network shares, explicitly enabled

Rules:

- A root inside another root folds into the outer root at crawl time.
- Never cross mount points during a crawl.
- Never follow symlinks. Index the link itself.
- Skip hidden names by default.
- Skip inaccessible directories without failing the crawl.

## Index shape

One file:

```text
$XDG_CACHE_HOME/modspace/file-index-v1.bin
```

The index is a read-only memory map at query time. No SQLite, no JSON, no
per-query allocation of the whole database.

Conceptual layout:

```text
Header
  magic, version, policy fingerprint
  scope table offsets
  name metadata offset
  name bytes offset
  folder table offset
  entry table offset
  overlay generation

Folders
  each folder's children start..end and subtree end

Name metadata (fixed width, scanned by queries)
  character mask (64-bit)
  name bytes offset
  first entry id

Name bytes
  unique name bytes once
  lowercase/folded form once

Entries, grouped by folder and sorted by name bytes
  name id
  mtime
  flags (directory, hidden, symlink, executable, ignored)
```

The name metadata is fixed-width and contiguous, separate from the name bytes,
so a query scans masks and offsets without touching the strings; a name's
bytes are read only when its mask matches. Keep each section page-aligned.

No parent column. A folder's children are contiguous, so the parent is the
block containing the entry. The first entry of a folder is its first child.

Approximate budget: **8–12 bytes per entry**, plus one copy of each distinct
name. The reference measured about 9 bytes/entry before names were shared.

The policy fingerprint covers:

- roots
- ignore patterns
- hidden-file setting
- mount/network settings

Changing any of them invalidates the index atomically. The old mapped index
continues serving queries until the new file is renamed into place.

## Crawl

Use `getdents64` through `golang.org/x/sys/unix`, not `filepath.Walk`:

- One syscall returns many directory entries.
- Use `d_type`; avoid `stat` unless mtime is needed.
- Do not sort during the crawl; sort each folder's children once before
  writing its block.
- Use a bounded worker pool over a shared directory stack.
- Read directory entries in large buffers.
- Prune ignored directories before opening them.
- Skip permission-denied trees and keep going.
- Never enter another mount point.
- Do not materialize cloud/dataless files.

Crawler isolation:

- Put the crawler in `internal/fileindex`.
- Run it on a dedicated goroutine.
- Stay in process initially; add a same-binary helper mode
  (`--file-index-helper`) only if the crawl's peak memory proves disruptive.
  The helper is not a dependency: it is the same binary, selected by a flag.

## Ignore rules

Built-in defaults, compiled into the binary:

```text
node_modules
.git
build
dist
DerivedData
.venv
__pycache__
.cache
.npm
.cargo/registry
target
```

User rules:

- Global comma-separated or newline patterns
- Per-directory `.modignore`
- `.gitignore`, `.ignore`, and `.git/info/exclude` when present

Pattern semantics:

| Pattern | Matches |
| --- | --- |
| no slash, no glob chars | entry name, case-insensitive |
| no slash, glob chars | entry name with `fnmatch` |
| contains slash or `~/` | absolute path, substring/glob aware |

Prune a matching directory and its whole subtree.

Ignore parsing must be incremental: a folder's rules apply below it, and a
crawl never builds full paths for entries that a name-only rule rejects.

## Query

Do not start with trigrams. A home index has ~10⁵–10⁶ distinct names; a linear
scan of interned names with a character mask is already sub-millisecond.

Pipeline:

1. Fold the query once: lowercase, strip diacritics, split terms.
2. OR the terms' character masks.
3. Scan distinct names:
   - reject quickly when a name's mask cannot contain the query mask
   - ASCII substring compare on bytes
   - Unicode names use the folded form
4. Score names:
   - exact match
   - name starts with first term
   - word/camel boundary
   - terms in order
   - suffix/word end
   - frecency/prior
   - shorter name and shorter path tie-break
5. Walk matching name's entries; apply type filter.
6. Keep the top N per chunk; merge only the final N.

Search across all cores with `runtime.GOMAXPROCS` chunks. Keep per-chunk
top-N buffers to avoid a global lock.

Path queries:

- `/`, `~/`, `/…`, `~` and `file://` are resolved directly on disk.
- `/` and a leading `~/` are dropped while typing.
- Terms separated by `/` may match folder names.

Recent view:

- Empty query returns the newest N files with home/cloud prior.
- Keep recent rows across session closes.
- Recompute only when a live change touches a file Recent can show.

## Ranking

One score, no result-type reordering:

```text
exact name                  +4000
starts with first term      +2000
word/camel boundary         +1000
terms in order              +1500
first term ends word        +500
prior                        ×1500
name length                 −4 per byte
```

Ties: shorter path.

Prior values:

- 2: under home and cloud drives
- 1: visible paths outside home; hidden home paths
- 0: system folders, `~/Library`, bundle contents

## Live updates

Use **inotify** first. It is unprivileged and available everywhere.

- Watch every indexed directory.
- One watch per directory.
- On `ENOSPC`, mark live updates degraded and fall back to periodic rescans.
- Batch events with a ~750 ms debounce.
- Relist the changed directory, never recursively unless the event says so.
- Diff the folder's children against its block.
- Deleted directory: mark its whole subtree dead.
- New directory: crawl it.
- New file: add to an overlay.
- Modified mtime: update the overlay.

Overlay:

- Small in-memory list keyed by path.
- Merged into query results after base-index hits.
- Never rewrites the base index synchronously.

Fallbacks:

- Periodic full rebuild when:
  - inotify is unavailable
  - watchers overflow
  - the index policy changes
  - the index is older than N days
- Manual reindex from the UI.

Optional later: fanotify for huge trees. It reduces watch pressure but has
privilege requirements, so it cannot be the default.

## Cold start and freshness

On palette startup:

1. Memory-map an existing valid index.
2. Start queries immediately.
3. If missing or stale, start a background crawl.
4. Show partial results only after the first scope is published.

Do not load the whole index into Go slices at startup. Decode names on demand
from the mapped bytes.

The first crawl should publish scope-by-scope so the home root becomes
searchable before external scopes finish.

## Threading model

- One index-owner goroutine.
- Reader access through an immutable snapshot pointer.
- A new generation is written to a temporary file, fsynced and renamed into
  place; the live index is never modified in place. The snapshot pointer is
  swapped only after the rename.
- Snapshots are reference-counted: the owner holds the current one and each
  query takes one while it runs; a superseded mapping is unmapped only when
  its last reference is released.
- Query workers read the snapshot without locks.
- Overlay updates are serialized on the owner goroutine.
- The UI only receives ranked row models, never filesystem calls.

No filesystem calls on the UI thread.

## Performance targets

For a home index:

| Metric | Target |
| --- | --- |
| 1M-entry cold crawl | < 5 s |
| Warm query, 3 terms | < 5 ms |
| Warm query, 1 term | < 3 ms |
| Top 200 result paths built | < 1 ms |
| Live update | < 20 ms |
| 1M-entry index size | < 12 MB |
| Resident index memory | < 40 MB |

Benchmarks must run on synthetic 100k, 500k, and 1M trees, plus a real home
directory snapshot.

## Testing

- Golden index round-trip
- Policy fingerprint invalidation
- Ignore-pattern unit tests, including `.gitignore` negation
- Symlink and mount-boundary tests
- Permission-denied crawl
- Inotify overflow/recovery
- Atomic swap under concurrent queries
- Unicode/case-folding tests
- Ranking golden tests
- Benchmarks with `testing.B` for crawl, query, and live diff

## Why not existing tooling

- **plocate**: excellent whole-disk trigram search, but periodic database,
  usually root-owned, no per-app scope or live overlay.
- **fd / ripgrep**: no index; fine for a project scope, bad for every keystroke
  over a home directory. ripgrep is content search, not filename search.
- **FSearch**: right architecture, but a separate GTK application and database.
- **Tracker / Baloo / Recoll**: desktop daemons with content/metadata weight and
  their own lifecycle. Too much for a filename-first palette.

We borrow the compact block index idea from plocate/FSearch and the reference
implementation, but implement it in Go with no external process.

Prior art:

- [plocate](https://plocate.sesse.net/) — compressed trigram index for
  whole-disk filename search
- [FSearch](https://github.com/cboxdoerfer/fsearch) — desktop filename index
  with filesystem monitoring
- [fd](https://github.com/sharkdp/fd) — fast parallel walker, no index
- [ripgrep](https://github.com/BurntSushi/ripgrep) — on-demand content search
- [Recoll](https://www.recoll.org/) — full-text desktop index


## Appendix: what if we embedded plocate?

Plocate is not available as a Go library. Its build produces three separate
C++ executables:

```text
plocate        query engine
plocate-build  convert another index
updatedb       crawler / database builder
```

Private, unprivileged database creation is supported:

```sh
updatedb -l 0 -o ~/.cache/modspace/plocate.db -U "$HOME"
plocate -d ~/.cache/modspace/plocate.db --pattern
```

So the user would not need to install plocate. There are four ways to ship it.

| Option | How it works | Main cost |
| --- | --- | --- |
| Embed prebuilt helpers | Compress `plocate` + `updatedb` into the Go binary; extract and exec | Architecture-specific binaries, process spawn per query, GPL |
| Link plocate into modspace | Cgo wrapper around a static C++ library | No stable library API; C++/zstd/liburing build complexity |
| Spawn a persistent helper | Long-lived process owns DB and answers queries | Still a separate runtime process; plocate has no server mode |
| Port the trigram index to Go | Reimplement the useful parts | Development time, but no external process or binary |

Practical problems with embedding:

- **Per-query process spawn.** `plocate` exits after each query. Every
  keystroke would pay exec + DB open. Debouncing helps, but it is not an
  in-process index.
- **No live updates.** Plocate has no inotify/fanotify integration. We still
  need a Go watcher or periodic `updatedb`.
- **Build dependencies.** C++17, mandatory zstd, optional liburing. A release
  build would need per-architecture static helpers.
- **Binary trust.** Extracted helpers must live in a private runtime directory
  and should be verified before execution.
- **Licensing.** Plocate is GPL-2.0-or-later; its `updatedb` is GPL-2.0-only.
  modspace is AGPL-3.0. Embedding or linking needs a license review; invoking
  separate helper processes avoids some linking questions but not source
  distribution obligations.

**Decision:** do not make embedded plocate the core. Its whole-disk index is
excellent, but the extra process and lack of live updates work against the
interaction model. If whole-disk scale becomes a requirement, add a Go trigram
index instead. That keeps one process, one binary, and the same event loop.

## Implementation checklist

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

## Later

- Content search through a separate on-demand scanner.
- Trigram posting lists for tens of millions of files.
- fanotify path for very large trees.
- Network and removable scopes.
- File-type filters and saved searches.
- Persistent base and overlay generations, searched together with overlay
  paths masking their base entries, if full rebuilds become too expensive.
- Per-root index segments so adding or removing a scope does not invalidate
  the home index.

## Done when

- Typing in the palette returns ranked file hits within the target latency.
- New, renamed and deleted files appear without a manual rebuild.
- No external binary or daemon is required.
- The index is local, permission-safe and survives restarts.
- Tests cover crawl, ignore rules, ranking, invalidation, overflow recovery
  and concurrent queries.

## Open questions

- Should `.gitignore` parsing be v1 or `.modignore` only initially?
- Is self-helper crawl isolation worth the extra process for v1?
- Should the first launch index hidden paths or strictly visible by default?
- How aggressively should removable/network scopes be supported?
- Should recent files be persisted separately from the index?
