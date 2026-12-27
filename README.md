<div align="center">

<img src="cmd/nook/winres/icon.png" alt="Nook icon" width="112">

# Nook

**Folder stacks for the Windows desktop, like on iOS.**

Put a few shortcuts into one stack and it shows up as a glass tile with small icons.
Click it and a popup opens with the big icons.

<br>

![Status](https://img.shields.io/badge/status-early%20work-9D8CFF?style=flat-square)
![CI](https://github.com/tnecnivvv/nook/actions/workflows/ci.yml/badge.svg)
![Platform](https://img.shields.io/badge/platform-Windows%2011%2024H2+-0C0C0C?style=flat-square&logo=windows&logoColor=white)
![Go](https://img.shields.io/badge/Go-1.27-00ADD8?style=flat-square&logo=go&logoColor=white)
![License](https://img.shields.io/badge/license-AGPL--3.0-6A4FE0?style=flat-square)

</div>

<br>

> [!NOTE]
> Nook is early work. You can make stacks and use them, but there is no installer and no settings page yet.
> Both come next.

## Why

Shortcuts pile up on the desktop. A folder hides them behind a window, and the Start menu is one
more click away. On an iPhone you drop apps into a folder and the folder stays on the home screen.
Nook does that on the Windows desktop.

## How to use it

Start the exe. Nook has no window of its own, only an icon in the tray.

- **Make a stack:** drag one shortcut onto another on the desktop. Or click the tray icon and pick "New stack" for an empty one.
- **Add shortcuts:** drag one or more from the desktop onto the tile. Only `.lnk` and `.url` files work.
- **Open it:** click the tile, then click an icon to start it. The arrow keys and Enter work too, Esc closes the popup.
- **Rename it:** click the title in the popup or press F2.
- **Change the order:** drag an icon to another place in the popup.
- **Take a shortcut out:** drag it out of the popup onto a free spot on the desktop, or right-click it and pick "Remove from stack". When only one is left, the stack dissolves.
- **Move it somewhere else:** drag it onto another stack, or onto a shortcut on the desktop to make a new stack of both. Folders, the Recycle Bin and programs that take files work too. Esc cancels.
- **Dissolve a stack:** right-click the tile and pick "Dissolve stack". The shortcuts go back to the desktop.

Nook starts with Windows once you put the first shortcut into a stack. "Start with Windows" in the
tray menu turns that off.

Shortcuts of programs installed for all users are on the public desktop, so Windows asks for admin
rights before they move. When they come back out, they go to your own desktop.

## Planned for 1.0

- A stack holds `.lnk` and `.url` shortcuts and sits on the desktop behind all windows, in the same grid as your icons.
- Each stack is a small glass tile with mini icons, in Acrylic or Mica, with round corners like the rest of Windows 11.
- Clicking a tile opens a glass popup with large icons. Clicking an icon starts it.
- To make a stack, drag one shortcut onto another, or right-click the empty desktop and pick "New stack".
- Dissolving a stack puts its shortcuts back on the desktop. Uninstalling does that for every stack.
- Nothing runs inside explorer, there's no service, and registry entries only go under your own user (HKCU).
- One exe written in Go with plain Win32 and DWM, no runtime or web view. Low RAM and CPU while idle.
- Nook runs in the background with a tray icon, and you quit it from there.

## Roadmap

- [x] Base: single instance, tray icon, debug log
- [x] Icons read from `.lnk` and `.url` files
- [x] Stack data with dissolve and uninstall
- [x] Tile window on the desktop
- [x] Popup with large icons
- [x] Removing shortcuts, dissolving stacks, finding dead shortcuts
- [x] Creating stacks by drag and drop, start with Windows
- [x] Dragging shortcuts out and changing their order
- [ ] Settings and installer

What changed in each version is in [CHANGELOG.md](CHANGELOG.md).

## Safety

Nook moves real shortcuts on a real desktop, so it sticks to four rules:

1. Undo came first. Dissolving a stack and uninstalling worked before anything else touched your shortcuts.
2. Shortcuts are moved into the stack, never copied or changed.
3. Nook deletes a shortcut only when you pick "Delete" and confirm it, and then it goes to the Recycle Bin. You can also drag it there yourself.
4. The only registry entry is the start with Windows, under HKCU. Everything else is in `%LOCALAPPDATA%\Nook`.

## Download

Grab `nook-<version>-windows-amd64.exe` from [Releases](https://github.com/tnecnivvv/nook/releases).

The exe isn't code-signed, so Windows may show "Windows protected your PC" on the first start.
Click "More info", then "Run anyway". Each release also has a `.sha256` file to check the
download against:

```powershell
(Get-FileHash .\nook-<version>-windows-amd64.exe -Algorithm SHA256).Hash
```

### Removing Nook

Quit Nook in the tray menu, then run the exe once with `--uninstall`. It puts all shortcuts back on
the desktop and removes the start with Windows and Nook's data. Shortcuts you dragged into a folder
stay there. After that you can delete the exe.

```powershell
.\nook-<version>-windows-amd64.exe --uninstall
```

## Building from source

You need [Go 1.27](https://go.dev/dl/) or newer. No C compiler needed.

```powershell
go build -trimpath -ldflags "-H=windowsgui -s -w" -o build\nook.exe .\cmd\nook
```

Icon and manifest live in `cmd/nook/winres`. After changing them, rebuild the `.syso` file with
[go-winres](https://github.com/tc-hib/go-winres):

```powershell
go install github.com/tc-hib/go-winres@latest
cd cmd\nook
go-winres make --arch amd64
```

## License

Released under the [GNU Affero General Public License v3.0](LICENSE).

---

© 2026 tnecnivvv
