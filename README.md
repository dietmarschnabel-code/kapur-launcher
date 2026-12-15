# Kapur Launcher

Small Go program that bundles the [Kapur](https://github.com/rioastamal/kapur)
Markdown editor (with "Copy HTML" buttons) into one executable for Windows,
Linux and macOS. It serves the editor on `127.0.0.1` only, opens it in its own
window (Chrome/Edge/Brave/Chromium in app mode, otherwise the default browser)
and quits automatically when the window is closed. Nothing is installed and
nothing leaves your computer.

## Build

1. Install Go 1.18 or newer from <https://go.dev/dl/>.
2. Nothing else to copy: `app/index.html` already contains Kapur with CodeMirror,
   Showdown and all CSS inlined, and `LICENSE` includes the third-party license
   notices.
3. Run `./build.sh` (Linux, macOS, WSL or Git Bash). The binaries appear in `dist/`.

Single platform, for example on Windows PowerShell:

```
$env:GOOS="windows"; $env:GOARCH="amd64"; go build -ldflags "-s -w -H=windowsgui" -o kapur.exe .
```

## Installers (deb, rpm, Windows)

`./package.sh` builds everything and creates, in `dist/`:

- `kapur_<version>_amd64.deb` and `_arm64.deb` (Debian, Ubuntu, Mint, ...)
- `kapur-<version>-1.x86_64.rpm` and `.aarch64.rpm` (Fedora, openSUSE, ...)
- `kapur-setup-<version>.exe`, a Windows installer with Start menu entry,
  optional desktop shortcut and uninstaller (installs per user, no admin needed)
- `kapur-windows-amd64.exe`, the portable Windows program (icon embedded)

Requirements on the build machine (Linux is enough): Go and NSIS for the
Windows installer (`sudo apt install nsis` or `sudo dnf install mingw32-nsis`).
`nfpm` (deb/rpm tool) and `rsrc` (exe icon) are installed automatically with
`go install`.

The version is read from the file `VERSION`. Icons are in `assets/` (`kapur.svg`
is the source, the PNG sizes and `kapur.ico` are generated from it).

## Options

- `-no-app` open in the default browser instead of an app-style window
- `-no-open` do not open anything, only print the URL
- `-port 8080` fixed port instead of a random free one

## Notes

- Unsigned programs: Windows SmartScreen ("More info" -> "Run anyway") and
  macOS Gatekeeper (right-click -> Open) show a warning the first time.
- Closing the window ends the program after about 3 seconds.

## License

MIT License, see the file `LICENSE`.

Copyright (c) 2026 Dietmar Schnabel, `dietmar.schnabel<at>gmail.com`

This project is based on [Kapur](https://github.com/rioastamal/kapur) by Rio Astamal
(MIT License, Copyright (c) 2019), whose copyright notice is kept in `LICENSE`.
`LICENSE` also includes the full third-party license texts for the components
inlined in `app/index.html` (CodeMirror 5.43.0 under the MIT License, Showdown
1.8.6 under the BSD 3-Clause License, GitHub2 preview CSS, and the Stack
Overflow-credited `saveAsFile` helper).
