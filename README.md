# Purple Snake: Classic Edition

An original offline arcade game inspired by the Windows XP era, featuring a purple snake, red apples, score tracking and progressively faster gameplay.

## Downloads

Windows (64-bit) and Debian (amd64) builds will be available on the [Releases page](https://github.com/trippydak/purple-snake/releases) once a release build is published.

### Debian

```sh
wget https://github.com/trippydak/purple-snake/releases/download/v1.0.0/purple-snake_1.0.0_amd64.deb
sudo apt install ./purple-snake_1.0.0_amd64.deb
/usr/games/purple-snake
```

### Windows

Download `PurpleSnake.exe` from Releases and double-click it. The executable is unsigned.

## Controls

Arrow keys or WASD to move; Space to start/pause; F2 to reset; Esc to pause. Collect apples and avoid walls and your own body.

## Building

On Debian: `sudo apt install build-essential libx11-dev dpkg-dev golang-go`, then run `sh scripts/build-debian.sh` and `sh scripts/build-windows.sh`. Output goes to `build/`.

No Microsoft assets are included. A public software license has not yet been selected.
