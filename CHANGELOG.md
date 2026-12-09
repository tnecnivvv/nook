# Changelog

Notable changes to Nook. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/)
and versions follow [Semantic Versioning](https://semver.org/).

## Unreleased

## 0.2.0 - 2026-12-09

### Added

- Stacks are stored in `%LOCALAPPDATA%\Nook\stacks\`, one folder per stack with the moved shortcuts and a `stack.json`. No UI for them yet.
- The folder wins: shortcuts added or removed by hand show up in `stack.json` on the next start. A broken `stack.json` is moved to `%LOCALAPPDATA%\Nook\broken\` and the stack is rebuilt.
- Dissolving a stack moves every shortcut back where it came from. A taken name becomes `Name (2)`.
- `nook.exe --uninstall` quits a running Nook, dissolves all stacks and deletes Nook's data.

## 0.1.0 - 2026-12-08

First release. Nook doesn't do stacks yet, this is the base the rest builds on.

### Added

- Tray icon with a glass menu (Acrylic, light and dark theme, short fade) to quit Nook.
- Single instance per user session.
- Debug log in `%LOCALAPPDATA%\Nook\debug.log`.
- Icons are read from `.lnk` and `.url` files, without the shortcut arrow. Not shown anywhere yet.
- CI on GitHub Actions: gofmt, vet, staticcheck, tests and build. Version tags build the exe for a release.
