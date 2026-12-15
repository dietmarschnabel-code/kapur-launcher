# Kapur Launcher

Small Go program that bundles the [Kapur](https://github.com/rioastamal/kapur)
Markdown editor (with "Copy HTML" buttons) into one executable for Windows,
Linux and macOS. It serves the editor on `127.0.0.1` only, opens it in its own
window (Chrome/Edge/Brave/Chromium in app mode, otherwise the default browser)
and quits automatically when the window is closed. Nothing is installed and
nothing leaves your computer.

## Features

- Markdown to HTML with live preview. The **Copy** button in the preview copies the
  formatted text, exactly like selecting everything in the preview and pressing
  Ctrl+C, so it can be pasted with its formatting into Word, LibreOffice or a mail
  program (select part of the preview and press Ctrl+C to copy less). The menu has
  **Copy HTML source** (body content) and **Copy HTML source (full page)** (a
  complete page with CSS) for the HTML code itself.
- **Export Markdown + images (.zip)** (menu): pictures embedded in the Markdown as
  `data:image/...;base64,...` (Markdown images, reference definitions and HTML
  `<img>` tags) are extracted to the folder `images/` (`image-001.png`, ...) and the
  Markdown refers to them with relative paths such as `images/image-001.png`. This is
  the layout that importers like Confluence's Markdown import expect. The ZIP is named
  after the first heading, identical pictures share one file, remote images
  (`https://...`) stay untouched and the editor content is not changed.
- HTML to Markdown, in three ways:
  - **HTML to MD** button (or menu **HTML to Markdown**): converts the selected
    text, or the whole editor content, from HTML source to Markdown. Ctrl+Z undoes it.
  - **Paste as Markdown** (on by default, switchable in the menu): formatted text
    copied from a web page, Google Docs, Word or from the preview pane is converted
    to Markdown when you paste it. Plain text and code-editor content is pasted unchanged.
  - Open an `.html` file with **Open**, then click **HTML to MD**.
- The converter (`htmlToMarkdown` in `app/index.html`) handles headings, bold, italic,
  strikethrough, inline code, code blocks with language, links, images, nested and
  task lists, blockquotes, tables with alignment and horizontal rules. Layout-only
  HTML (colors, fonts, positioning) is dropped, and lists that Word fakes with
  paragraphs are not recognized.

## Build

1. Install Go 1.18 or newer from <https://go.dev/dl/>.
2. Nothing else to copy: `app/index.html` already contains Kapur with CodeMirror,
   Showdown and all CSS inlined. Optionally add the original license files of
   Kapur, CodeMirror and Showdown to `app/` (for example `app/LICENSE-kapur.txt`).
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

Copyright (c) 2026 Dietmar Schnabel, `dschnabel64@gmail.com`

This project is based on [Kapur](https://github.com/rioastamal/kapur) by Rio Astamal
(MIT License, Copyright (c) 2019), whose copyright notice is kept in `LICENSE`.
The inlined libraries CodeMirror and Showdown keep their own licenses (MIT as far
as I know, please verify in their repositories and add their license texts if you
redistribute the packages).
