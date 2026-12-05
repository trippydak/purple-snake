# Purple Snake: Classic Edition

![Purple Snake icon](assets/purple-snake.svg)

A small offline arcade game inspired by classic desktop Snake games and Windows XP-era interfaces. Original implementations with a purple snake, red apples, and progressively faster gameplay. No Microsoft game assets are included.

## Downloads

Version 1.0.0. The binaries are hosted in this repository's `downloads/` folder.

| Platform | Download |
| --- | --- |
| Windows 10/11, x86-64 | [PurpleSnake.exe](downloads/PurpleSnake.exe?raw=true) |
| Debian, amd64 | [purple-snake_1.0.0_amd64.deb](downloads/purple-snake_1.0.0_amd64.deb?raw=true) |
| Integrity | [SHA-256 checksums](downloads/SHA256SUMS) |

### Windows

Download `PurpleSnake.exe` and double-click it. No installer is needed. The executable is unsigned, so Windows may show a SmartScreen prompt. Verify the checksum before running a downloaded copy.

### Debian

Download the `.deb` from the table, then run in the folder containing it:

```sh
sudo apt install ./purple-snake_1.0.0_amd64.deb
/usr/games/purple-snake
```

Requires a graphical X11 or XWayland session, AMD64, libc6 (>= 2.34), libx11-6 and xfonts-base. APT resolves available dependencies. The game also appears in the applications menu.

To download and install on another Debian amd64 machine:

```sh
wget https://raw.githubusercontent.com/trippydak/purple-snake/main/downloads/purple-snake_1.0.0_amd64.deb
sudo apt install ./purple-snake_1.0.0_amd64.deb
/usr/games/purple-snake
```

Uninstall with `sudo apt remove purple-snake`. The Debian high score is stored in `~/.purple-snake-score`.

## Controls

| Key | Action |
| --- | --- |
| Arrow keys / WASD | Move |
| Space | Start / pause / resume |
| F2 | Reset |
| Esc | Pause |

Collect apples to grow and earn 10 points each. Avoid walls and your own body. Difficulty increases every 50 points. The Windows version tracks best score for the running session; the Debian version saves it locally.

## Build from source

The Windows and Debian editions use separate native implementations (Go/Win32 and C/X11, respectively). Their grid sizes and layouts differ slightly.

On Debian, install build tools:

```sh
sudo apt install build-essential libx11-dev dpkg-dev golang-go
sh scripts/build-debian.sh
sh scripts/build-windows.sh
```

The Windows build can also be compiled on a Windows machine with Go installed, from `src/windows`:

```powershell
go test .
go build -ldflags '-s -w -H=windowsgui' -o PurpleSnake.exe .
```

Build outputs on Debian are under `build/`. The prebuilt binaries in `downloads/` are the original supplied builds, not guaranteed to be byte-identical to later rebuilds.

## Test

```sh
cd src/windows
go test game.go game_test.go
```

On Debian, run `/usr/games/purple-snake --self-test` after installing. The Linux package requires AMD64; ARM builds are not included.

## Project layout

- `downloads/`: original executable, Debian package and SHA-256 checksums.
- `src/windows/`: Windows game source and logic tests.
- `src/debian/`: Debian game source and embedded self-test.
- `packaging/debian/`: package metadata and desktop launcher.
- `assets/`: original SVG application icon.
- `scripts/`: build scripts.

## Licensing

No public redistribution or open-source license has been selected by the project owner. The game is an independent recreation and is not affiliated with Microsoft.
