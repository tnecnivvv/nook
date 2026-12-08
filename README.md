# Nook

Folder stacks for the Windows desktop, like on iOS. Put a few shortcuts into one stack and it
shows up as a glass tile with small icons. Click it and a popup opens with the big icons.

Early work in progress, nothing usable yet.

## Requirements

- Windows 11 24H2 or newer
- Go 1.27

## Build

```powershell
go build -trimpath -ldflags "-H=windowsgui -s -w" -o build\nook.exe .\cmd\nook
```

Icon and manifest live in `cmd/nook/winres`. After changing them, rebuild the `.syso` files:

```powershell
go install github.com/tc-hib/go-winres@latest
cd cmd\nook
go-winres make --arch amd64,arm64
```

## License

AGPL-3.0, see [LICENSE](LICENSE).

© 2026 tnecnivvv
