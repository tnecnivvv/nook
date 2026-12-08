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
> Nook is in early development and nothing is usable yet. The list below is what 1.0 is going to do.

## ✦ Why

The desktop is where shortcuts pile up. Folders hide them behind a window, and the start
menu is one more click away. On the iPhone you just drop apps into a folder and they stay
right there on the home screen. Nook does the same on the real Windows desktop.

## ✦ Planned for 1.0

- 🗂️ **Stacks on the desktop**: a stack holds your `.lnk` and `.url` shortcuts and sits on the desktop behind all windows.
- 🪟 **Glass tiles**: each stack is a small tile with mini icons, in Acrylic or Mica, rounded like Windows 11.
- 🖱️ **One click**: click a tile and a glass popup opens with large icons. Click an icon to start it.
- ➕ **New stack**: right-click the empty desktop and pick "New stack", then drag shortcuts onto it.
- ↩️ **Undo everything**: dissolve a stack and its shortcuts go back to the desktop. Uninstalling puts everything back too.
- 🧹 **Leaves Windows alone**: no explorer hooks, no services, registry entries only under your own user (HKCU).
- 🪶 **Small and native**: one exe written in Go with plain Win32 and DWM. No runtime, no web view, low RAM and CPU while idle.
- 🔔 **Tray icon**: Nook runs in the background with an icon in the tray and quits from there.

## ✦ Roadmap

- [x] Base: single instance, tray icon, debug log
- [x] Icons read from `.lnk` and `.url` files
- [ ] Stack data with dissolve and uninstall
- [ ] Tile window on the desktop
- [ ] Popup with large icons
- [ ] Creating stacks and drag and drop
- [ ] Settings and installer

What changed in each version is in [CHANGELOG.md](CHANGELOG.md).

## ✦ Safety first

Nook moves real shortcuts on a real desktop, so it follows a few rules:

1. **Undo first**: dissolving a stack and uninstalling are built before anything else touches your shortcuts.
2. **Originals stay originals**: shortcuts are moved into the stack, not copied or changed.
3. **Only your user**: settings only under HKCU, stack data only in your own profile.

## ✦ Building from source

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

## ✦ License

Released under the [GNU Affero General Public License v3.0](LICENSE).

---

© 2026 tnecnivvv
