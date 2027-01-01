# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/).

## [Unreleased]

## [0.2.0] - 2027-01-01

Minor release: UI internationalization, CH340 clone detection, CI hardening.

### Added
- **UI internationalization**: English (default), Russian, and Chinese. Language is auto-selected from the system locale (`LANG`/`LC_ALL`); unrecognized locales fall back to English. Translations live in `internal/assets/translations/{en,ru,zh}.json` and are embedded via `//go:embed`.
- **CH340 clone detection**: Hex Loader detects CH340/CH340G/CH340R USB-to-serial chips by VID/PID from `arduino-cli board list --json` output.
- **Auto-suggest FQBN for CH340 clones**: When a CH340 clone is detected without a recognized board type, Hex Loader automatically suggests `arduino:avr:nano:cpu=atmega328old` (Old Bootloader).
- **"📋 Copy" button in all error and info dialogs**: copies the full message into the clipboard.
- **Translation coverage tests**: `TestTranslationsCoverage`, `TestTranslationsConsistency`, `TestTranslationsNoOrphans` — verify every `lang.L(...)` key exists in all three JSON files, that key sets are consistent across languages, and log orphan keys.
- **`CHANGELOG.md`** (English, Keep a Changelog format) and per-release notes in `docs/release-notes/<tag>/{en,ru,zh}.md`.
- **Multilingual README**: `README.md` (English, default), `README.ru.md`, `README.zh.md`.

### Changed
- **CI**: `test` job now runs `go test -v ./...` for readable logs.
- **CI**: added `timeout-minutes` (20–30) to all jobs.
- **CI**: added `overwrite: true` to `release` uploads (so re-runs don't fail with `already_exists`).
- **CI**: `CGO_ENABLED: 1` explicitly in `build-packages`.
- **CI**: `-trimpath` in builds.
- **CI**: pinned `nfpm@v2.38.0` + binary cache.
- **CI**: `concurrency` no longer cancels tag-triggered runs.

### Removed
- **AppImage build removed from CI**. Pre-built AppImages from `v0.1.4` remain available on their release pages.
- `appimagetool` dependency removed from the build pipeline.

## [0.1.5] - 2026-12-14

Patch release: internal refactoring and unit tests. No user-facing behavior changes.

### Added
- Unit tests for the `arduino-cli board list --json` parser (12 tests): all three response formats (`detected_ports`, `boards`, array), empty output, invalid JSON, empty `address`, real CH340 output, `detected_ports` precedence over `boards`.

### Changed
- `getAvailableBoards` split into pure `parseBoardListJSON` and a thin `exec` wrapper. Application behavior is unchanged.
- CI: added `go test -v ./...` step to the `test` job.
- CI: `timeout-minutes` (20–30) for all jobs — hang protection.
- CI: `-trimpath` in builds — reproducible binaries.
- CI: pinned `nfpm@v2.38.0`, added binary cache.

### Fixed
- CI: `overwrite: true` for release artifacts — workflow re-runs no longer fail with `already_exists`.
- CI: explicit `CGO_ENABLED: 1` in `build-appimage` and `build-packages` — independence from `ubuntu-latest` image changes.

## [0.1.4] - 2026-11-25

### Added
- AppImage in GitHub Releases.
- Multilingual README: English (`README.md`), Russian (`README.ru.md`), Chinese (`README.zh.md`).

### Changed
- CI: `concurrency` no longer cancels tag-triggered runs (`cancel-in-progress: ${{ !startsWith(github.ref, 'refs/tags/') }}`).

### Removed
- macOS build temporarily removed from CI (issues with `.app` packaging and click handling on macOS 26 / Apple Silicon M3).

## [0.1.3] - 2026-11-20

### Added
- `.deb` and `.rpm` packaging via [nFPM](https://nfpm.goreleaser.com/).

### Fixed
- CI: `nfpm package -t` paths now point to a file, not a directory (`Open dist/: is a directory` error).
- CI: `nfpm-deb.yaml` and `nfpm-rpm.yaml` added to the repository.

## [0.1.2] - 2026-11-17

### Fixed
- **Critical:** restored board detection. Parser supports `{"detected_ports": [...]}`, `{"boards": [...]}`, and array `[...]` formats. Boards were not detected in `v0.1.0`–`v0.1.1` due to incorrect JSON structure.
- macOS: removed false `dialout` group warning — permission check is now Linux-only.
- "Select FQBN" dialog: removed invisible clickable artifact under the "OK" button (`NewCustomWithoutButtons`), reduced height, Enter closes the dialog.
- Title and version centered and readable in light theme (`widget.RichText` instead of `canvas.Text`).

### Added
- "🔄 Refresh ports" button — re-checks the port list without restarting the app.

### Changed
- Timeouts for all `arduino-cli` calls: `board list`/`core list` — 15 s, `upload` — 120 s.
- Cancel upload on window close via `context`.
- Double-click protection for "Upload".
- HEX file existence check before upload.
- FQBN validation (`vendor:architecture:board`).
- Error handling for `arduino-cli core list` (was ignored before).

## [0.1.1] - 2026-11-10

### Fixed
- Added `arduino-cli` dependency to `.deb` and `.rpm` packages. Package manager now checks CLI presence during installation.

## [0.1.0] - 2026-11-04

### Added
- Adaptive light/dark theme (background, text, button borders).
- Embedded app icon via `//go:embed`.
- Version display under the title (`-X main.version=...`).
- Custom buttons with border and larger font.
- Enlarged FQBN selection field with a border.
- Last selected HEX file persistence.
- First AppImage build (manual, via `appimagetool`).

### Changed
- Fyne theme: removed dialog shadow.

## [0.0.2] - 2026-10-20

### Added
- AppImage build instructions in README.

### Fixed
- Minor README and CI fixes.

## [0.0.1] - 2026-10-15

### Added
- First working prototype: select HEX, select port, upload via `arduino-cli`.
- Fyne GUI, Linux build.
- GitHub Actions CI (gofmt, go vet, smoke-build).

[Unreleased]: https://github.com/rurewa/hex-loader/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/rurewa/hex-loader/compare/v0.1.5...v0.2.0
[0.1.5]: https://github.com/rurewa/hex-loader/compare/v0.1.4...v0.1.5
[0.1.4]: https://github.com/rurewa/hex-loader/compare/v0.1.3...v0.1.4
[0.1.3]: https://github.com/rurewa/hex-loader/compare/v0.1.2...v0.1.3
[0.1.2]: https://github.com/rurewa/hex-loader/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/rurewa/hex-loader/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/rurewa/hex-loader/compare/v0.0.2...v0.1.0
[0.0.2]: https://github.com/rurewa/hex-loader/compare/v0.0.1...v0.0.2
[0.0.1]: https://github.com/rurewa/hex-loader/releases/tag/v0.0.1
