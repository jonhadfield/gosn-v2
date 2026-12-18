# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html)
starting with `v0.1.0`. Earlier history was consumed only via Go pseudo-versions of
`master`.

## [Unreleased]

### Added

- Restored `items.Export` / `items.Import` and `cache.Session.Export` /
  `Import` after the package split, including fixture decrypt coverage.

### Fixed

- `NoteContent.GetTrashed` no longer panics when `Trashed` is nil; unset means
  not trashed.
- `TagTitle` note filters no longer depend on tag order when `MatchAny` is
  false.
- Cache rejects legacy protocol `003` items instead of attempting to process
  them.
- `TagContent.Equals` now compares item references as well as title.
- `Tag.Equals` now uses `TagContent.Equals`, so reference differences are
  detected.
- `cache.Items.ToItems` skips items with an empty `EncItemKey` instead of
  still attempting to decrypt them.
- ItemsKey handling aligned with official SNJS: `ParseItem` rejects
  `SN|ItemsKey` (use `DecryptAndParseItemsKeys`), cache sync preserves
  `isDefault` when merging keys, incremental sync merges rather than
  replacing session keys, default selection matches `FindDefaultItemsKey`,
  and ItemsKey sync conflicts keep the local copy (`KeepBase`).

### Changed

- Bumped `golang.org/x/crypto` to `v0.61.0` (and transitive
  `golang.org/x/term` to `v0.49.0`).
- Note and tag Content stubs that previously panicked or returned
  `"not implemented"` now return empty values so interface callers are safe.
- `docs/index.md` and `cache/README.md` snippets updated for the split
  packages (`auth`, `cache`, `items`).

## [0.1.0] - 2026-10-10

First tagged release of the post-split library (`auth`, `session`, `items`,
`cache`, `crypto`, `common`).

### Added

- Inline `// ggignore` labels on remaining test fixtures and a `PasswordNonce`
  false positive so GitGuardian treats them as non-leaks.
- `TestReadExportJSONFixtures` covering parse of `test.json` and
  `testuser-encrypted-backup.txt` while `Session.Export` / `Session.Import`
  remain commented out since the package split.

### Fixed

- Session key derivation for keys of 32 bytes or longer (no longer pads a full
  key as if it were a password).
- Rate-limit backoff test no longer depends on wall-clock sleep duration.
- Sync token reset no longer prints to stdout.

### Changed

- Apps can use separate keyring session slots.
- CI test concurrency is keyed by branch.
- Documentation notes tagged releases; install examples pin `v0.1.0`.

[Unreleased]: https://github.com/jonhadfield/gosn-v2/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/jonhadfield/gosn-v2/releases/tag/v0.1.0
