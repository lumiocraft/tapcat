<p align="center">
  <img src="assets/demo.gif" alt="TapCat: a small cat taps along with typing" width="275">
</p>

<h1 align="center">TapCat</h1>

<p align="center">
  <a href="https://github.com/lumiocraft/tapcat/actions/workflows/ci.yml"><img src="https://github.com/lumiocraft/tapcat/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/lumiocraft/tapcat?color=555555" alt="License"></a>
  <a href="https://github.com/lumiocraft/tapcat/releases/latest"><img src="https://img.shields.io/github/v/release/lumiocraft/tapcat?color=555555" alt="Release"></a>
</p>

<p align="center">
  A tiny cat that sits on your desktop and taps along while you type.<br>
  Cute, light and quiet. Windows 10 and 11. Free and open source (MIT).
</p>

<p align="center">
  <a href="../../releases/latest"><b>Download for Windows</b></a>
  &nbsp;|&nbsp;
  <a href="#how-it-works">How it works</a>
  &nbsp;|&nbsp;
  <a href="#build-it-yourself">Build it yourself</a>
</p>

---

## What it does

- The cat sits above your taskbar, always on top, and never gets in the way. Clicks pass straight through the empty space around it.
- Every key you press makes a paw tap. Left-hand keys use the left paw, right-hand keys use the right paw, space uses both.
- Type fast and it gets happy. Keep going and hearts float up.
- Stop typing and it gets sleepy, then naps with little Zs after 45 seconds. Press any key and it wakes up surprised.
- Click the cat to pet it. Drag it anywhere you like. It remembers where you left it.

<p align="center"><img src="assets/poses.png" alt="Idle, tapping, happy and sleeping" width="760"></p>

## Install

1. Open the [latest release](../../releases/latest) and download `tapcat-1.0.2-windows-amd64.zip`.
2. Unzip it anywhere and double-click `tapcat.exe`.
3. The cat appears bottom right, and a small cat icon appears in the tray.

No installer, no admin rights, no background services, no network access.

> Windows SmartScreen may say "Windows protected your PC" because the file is new and not code-signed. Choose **More info**, then **Run anyway**. If you prefer, [build it yourself](#build-it-yourself) in about 10 seconds.

## Use it

| Action | What happens |
| --- | --- |
| Type | The cat taps along |
| Click the cat | Pets it (hearts) |
| Drag the cat | Moves it, position is saved |
| Right-click the cat or the tray icon | Menu: Pause, Size (Tiny, Small, Medium, Large), Start with Windows, TapCat on GitHub, Quit |

Command line (all optional): `tapcat.exe --scale 1.4` picks a size for this run, `--export-gif cat.gif` writes a demo animation, `--version` prints the version.

Settings live in `%AppData%\TapCat\config.json`.

## Uninstall

TapCat is a portable app, so there is nothing to run. Right-click it (or its tray icon) and, if **Start with Windows** is ticked, untick it first: that deletes the `TapCat` value it wrote under `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`. Then choose **Quit** and delete the folder you extracted. Deleting the exe first leaves the startup entry pointing at a missing file; re-download, tick and untick once, or delete that value in Task Manager > Startup apps. To remove saved settings too, delete `%AppData%\TapCat`. That is optional, and keeping it restores your settings if you reinstall.

## Privacy

TapCat has to see key presses to tap along, so it uses the standard Windows low-level keyboard hook. Here is exactly what it does with them:

- It only works out which half of the keyboard a key is on (left, right or space). That is in [`internal/overlay/keys_windows.go`](internal/overlay/keys_windows.go).
- It never stores, logs or sends which key you pressed. The only thing counted is how many presses happened, in memory.
- It makes no network connections at all. There is no telemetry and no update checker.
- The only file it reads or writes is its own settings file, `%AppData%\TapCat\config.json`. If you tick Start with Windows it also adds a `TapCat` startup entry for your user (a registry value, not a file), which unticking removes.

Because keyboard hooks are also used by keyloggers, some antivirus tools can be suspicious of any program that uses one. The whole source is small enough to read in an evening, or you can build the exe yourself.

## How it works

- The cat is drawn with a small vector renderer (anti-aliased, 220 x 190 design units, scaled to the size you pick). Frames are rendered only when something moves.
- The window is a transparent layered Win32 window that is always on top and does not take focus.
- Everything is plain Go with direct Win32 calls: no cgo, no GUI toolkit, no web view. The exe is about 2.7 MB. A frame takes under a millisecond to draw, and the cat only redraws about 15 times a second when idle (it speeds up while you type).
- Animation logic is separate from the Windows code (`internal/cat`) and has unit tests.

## Build it yourself

You need [Go](https://go.dev/dl/) 1.22 or newer.

```sh
git clone https://github.com/lumiocraft/tapcat.git
cd tapcat
./build.sh          # Linux, macOS or Git Bash
# or on Windows PowerShell:
./build.ps1
```

This writes `dist/tapcat-1.0.2-windows-amd64.zip`. Run the tests with `go test ./...`. Regenerate the README images and icon with `go run ./internal/genassets`.

## Status and roadmap

- Windows 10/11 (64-bit): supported.
- macOS and Linux: planned. The cat and animation are already cross-platform, only the overlay window and key hook need a port. On those systems you can already run `--export-gif` to preview the cat.
- Ideas: more cat colours, a dog, sounds (off by default), a typing speed counter.

Ideas and bug reports are welcome in [Issues](../../issues).

## Credits and license

MIT licensed, see [LICENSE](LICENSE). Third-party modules are listed in [NOTICE.md](NOTICE.md). The cat is original art drawn in code by this project.

## Upgrading from an older version

Versions before this rename kept their settings in `%AppData%\Lumio\TapCat` and a startup entry named `LumioTapCat`. On first start the settings are copied to `%AppData%\TapCat` and the startup entry is copied to `TapCat`. Nothing is overwritten and the old settings folder is left in place, so you can delete it once you are happy.


---

Made by Lumiocraft - https://github.com/lumiocraft
