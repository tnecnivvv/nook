# Changelog

Notable changes to Nook. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/)
and versions follow [Semantic Versioning](https://semver.org/).

## 0.7.0 - 2026-12-27

Icons can be dragged out of a stack and put in a different order. Until now a shortcut only came out through the right-click menu, and the order was fixed.

### Added

- Drag an icon inside the popup to change the order. The other icons make room while you hold it, the popup scrolls when you hold it at the top or bottom, and the tile shows the new order right away. Esc or a right click cancels. ([#24](https://github.com/tnecnivvv/nook/pull/24))
- Drag an icon out of the popup onto a free spot on the desktop. The popup closes, and a glass frame shows the free cell the icon will get. If the name is already taken, the icon gets a number and a notification says so. Where nothing takes the icon it stays in its stack. ([#24](https://github.com/tnecnivvv/nook/pull/24))
- Drag an icon out of the popup onto another stack. The stack grows while you hold the icon over it and takes it at the end. Nook still remembers where the shortcut came from, so dissolving puts it back there. ([#24](https://github.com/tnecnivvv/nook/pull/24))
- Drag an icon out of the popup onto a shortcut on the desktop to make a new stack of both. It gets the place of that shortcut. If one of them can't be moved, both stay where they were. For a shortcut on the public desktop, Windows asks for admin rights first. ([#24](https://github.com/tnecnivvv/nook/pull/24))
- Drag an icon out of the popup into a folder, onto the Recycle Bin or into a program that takes files, like a browser. Folders on the same drive get the shortcut itself, hold Ctrl for a copy. The icon leaves its stack only when its file is really gone from there, so a program that just opens it changes nothing. Dissolving and uninstalling don't bring back a shortcut that you moved into a folder. ([#24](https://github.com/tnecnivvv/nook/pull/24))
- `drop`: `Out` starts a drag from Nook. Nook handles drops on the desktop and on stacks, Windows handles all others. Links are not allowed, they would break once the icon leaves its stack. ([#24](https://github.com/tnecnivvv/nook/pull/24))
- `msgwin`: `Nested` keeps animations running while Windows has its own message loop during a drag. ([#24](https://github.com/tnecnivvv/nook/pull/24))

### Changed

- The issue forms ask for a summary, steps to reproduce, and expected and actual behavior. All fields are required, so a report has everything needed to look into it. ([#22](https://github.com/tnecnivvv/nook/pull/22))
- The release notes end with a link that compares the version with the one before. ([#24](https://github.com/tnecnivvv/nook/pull/24))

## 0.6.1 - 2026-12-25

### Added

- Nook tells you at the start when it runs as administrator. "Restart" starts it again without admin rights. As administrator Windows blocks dropping shortcuts on a stack, and everything opened from a stack runs as administrator too.

### Fixed

- Stacks slide, grow and shrink once per frame of the display. On fast screens it was only about 60 uneven frames per second, and saving the position held up the start. Menus and the dialog fade the same way now.

### Internal

- `msgwin`: an `Animation` replaces `Animate`, so several can run at the same time. Tiles, the glass over an icon, menus and the dialog use it instead of their own timers.
- `desktop`: `Launch` lets Explorer open a file, so it runs with the rights of Explorer. `app` compares both rights, and `Acquire` returns a function that lets go of the single instance before the restart.
- `dialog`: a question can name its second button.
- `app`: the crash test skips a case when Go bug 81238 hides the reason of the crash. It happens on some server CPUs and made the CI fail now and then.

## 0.6.0 - 2026-12-23

### Added

- Drag one shortcut onto another on the desktop to make a stack. It takes the place of the shortcut below. Dragging several at once works too.
- "New stack" in the tray menu puts an empty stack into the first free spot from the top right of the main screen.
- An empty stack opens now, so you can give it a name.
- Drag one or more shortcuts from the desktop onto a stack to add them at the end. The stack grows and gets brighter while you hold them over it. Other files show the forbidden sign.
- Shortcuts from the public desktop can go into a stack too. Windows asks for admin rights first. If you decline, the shortcut stays where it is. Out of the stack it goes to your own desktop, so other users of the PC don't see it anymore.
- Nook starts with Windows once you put the first shortcut into a stack, and tells you so. "Start with Windows" in the tray menu turns it off and on. The switch also shows when it was turned off in Task Manager.
- `--uninstall` removes the start with Windows too.

### Changed

- The warning sign of a dead shortcut is orange and sits in the middle of its icon.
- The tooltip opens right over the name. It shows the full name and, for a dead shortcut, what is wrong below it.

### Fixed

- On small screens with high scaling a stack with four rows reached below the screen. The popup shows fewer rows there and scrolls.
- When `--uninstall` can't move a shortcut back, the message names the shortcut instead of an internal error.

### Internal

- `tile`: `New` takes an `Events` interface instead of five callbacks. `NewStack` makes a tile while Nook runs and saves its position right away, so new stacks don't swap places.
- `glassmenu`: an item can have a line above it.
- `popup`: `fit` cuts the shown rows to the height of the work area. A stack without entries has no picture of its rows, and the arrow keys do nothing there. The tooltip lays out name and reason as two texts, so the reason gets its own color.
- `drop`: new package, takes files that Explorer drags onto a window. It answers every drop with "nothing done", so Explorer never moves or deletes a file itself. The main thread starts OLE instead of plain COM for it.
- `stack`: `AddAll` replaces `Add` and goes on when one shortcut can't be moved. Both checks and moves are in `add.go` now.
- `tile`: `swell.go` has the growing and `drop.go` moves the shortcuts after Explorer is done with the drop.
- `tile`: `follow.go` follows a drag over the desktop icons every 15 ms and `overlay.go` puts a glass window over the icon under the mouse, which takes the drop. Both exist only while something is dragged. `gone.go` keeps a new tile in its cell while Explorer still shows the moved icon.
- `desktop`: `Read` returns the path of every icon too.
- `stack`: `Fill` moves several shortcuts into a new stack and puts them back when less than two could be moved.
- `autostart`: new package for the entry under `HKCU\...\Run`. At start Nook corrects the path only when the old file is gone, so a second copy doesn't take over.
- `settings`: new package for `settings.json` in the data folder. So far it only remembers that the start with Windows was decided.
- `app`: `WriteFile` has the safe write through a temp file, `stack` and `settings` share it.
- `glassmenu`: an item can have a switch. A click changes it and the menu stays open. `theme` reads the accent color for it.
- `win`: `MoveInto` moves files through `IFileOperation`, which shows the admin question of Windows. It shares its code with `Recycle`.
- `stack`: `Fetch` moves the shortcuts of the public desktop before `AddAll` and `Fill` add them. It only touches files, so `tile/fetch.go` runs it on another thread and Nook keeps running while the question is open.

## 0.5.1 - 2026-12-21

### Changed

- When Nook crashes, the reason is in `debug.log` now.

### Fixed

- Nook froze when a shortcut with a name of about 250 characters went back to the desktop and the name was taken there. Names that get too long with a number are now cut and end with dots.
- When Explorer took longer than a second to answer while Nook read the icon positions, the late answer could land in memory that Nook had already freed. Nook now leaves that memory alone and stops asking.
- A stack that was only half dissolved because Nook was ended in between made `--uninstall` fail. Nook now cleans up what is left.
- Opening a stack with a missing shortcut kept one CPU core busy for about a second every time. Nook now only searches for the missing target at start, after a program was installed or uninstalled, and once when it goes missing.
- `--uninstall` said shortcuts were left behind when only other files were left in Nook's folder. It has its own message now.

### Internal

- `app`: the log file is also stderr and stays open until the process ends, because Go prints a crash after all deferred calls.
- `desktop`: after a timeout the 4 KB block inside Explorer is not freed, and the remaining icons are not asked for.
- `target`, `tile`: a check takes a flag that says whether Windows may search for a moved target. Opening a stack leaves it off for targets already known as missing.
- `stack`: `All` removes stacks without an `items` folder. The search for a free name ends after 1000 tries.
- Tests for loading, dissolving and uninstalling, fuzz tests for `stack.json`, `.url` files, the Steam library list and the title field, and random layouts for tiles and panel. CI also runs the race detector.
- Go 1.27.5 fixes GO-2026-7038 in `encoding/json`.

## 0.5.0 - 2026-12-14

### Added

- Right-click an icon in the panel and pick "Remove from stack" to put the shortcut back where it came from. On the desktop it lands in the free grid cell closest to the tile. When only one shortcut is left, the stack dissolves.
- Right-click a tile and pick "Dissolve stack" to put all its shortcuts back. Nook asks first.
- If the name of a returned shortcut is already taken, it gets a number like `Raft (2).url` and Nook tells you.
- Shortcuts whose program, file or Steam game is gone look faded and get a warning sign. The tooltip says "Not installed" or "Target is missing". Nook checks at start, when a stack opens and after a program was uninstalled.
- Faded shortcuts have a "Delete" entry in their menu. It asks first and moves the shortcut to the Recycle Bin.
- The menu key and Shift+F10 open the menu in the panel.

## 0.4.0 - 2026-12-13

### Added

- Clicking a tile opens its stack in a glass panel next to it, with large icons and names, over a dimmed desktop. The content zooms out of the tile.
- Clicking an icon starts it and closes the panel. If it can't start, a note under the icon says so.
- Arrow keys, Enter and Esc work in the panel. Stacks with more than four rows scroll with the mouse wheel or the scroll bar.
- Names that are cut show in full in a tooltip.
- Clicking the title or pressing F2 renames the stack.

### Changed

- Tiles show up right away and get their icons a moment later.
- Nook reserves about 32 MB less memory.
- Nook starts about 40 ms faster on a Windows that isn't in English.

### Performance

Measured with 22 shortcuts in a stack, on an i7-14700F at 125 % scaling and 165 Hz.

| | |
|---|---|
| Memory in use after opening a stack 50 times | 25 MB |
| CPU time while idle | 4 ms per minute |
| Click to first picture | 13 ms |
| Drawing one frame of the zoom | 0.7 ms |
| CPU time per frame while scrolling | 2.7 ms |

## 0.3.1 - 2026-12-11

### Added

- After a change of display scaling without signing out, Explorer keeps reporting the old icon grid until the next sign in. Tiles stay where they are then, and Nook asks once in a notification to sign out and back in.

### Fixed

- When Windows puts an icon into the cell of a tile, the tile slides to the nearest free cell and stays there. This covers new files on the desktop, "Auto arrange icons", "Align icons to grid" and icons dropped on a tile's name or next to its glass.
- Tiles line up with the center of the icon images, also with "Auto arrange icons" on and with large icons at 150 % and more.
- The name under a tile no longer sits off center after the grid cell changes.

## 0.3.0 - 2026-12-10

### Added

- Every stack shows up on the desktop as a glass tile behind all windows, the size of a desktop icon, with the icons of its first nine shortcuts and its name below in the same font as icon names.
- New tiles go into the first free cell of the desktop icon grid, starting at the top right. They follow the icon size when it changes in the View menu or with Ctrl and the mouse wheel.
- Tiles can be dragged and snap into the nearest free cell of the icon grid when dropped, on every monitor. The position is saved per monitor and kept across restarts, monitor changes and scaling changes.
- Tiles stay visible after Win+D and explorer restarts, follow the light or dark app theme and hide together with the desktop icons.

### Changed

- `stack.json` is now version 2 and stores the tile position. Nook 0.2.0 can't read it.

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
