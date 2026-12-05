#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
[ "$(dpkg --print-architecture)" = amd64 ] || { echo 'AMD64 Debian build required' >&2; exit 1; }
root=$(mktemp -d)
trap 'rm -rf "$root"' EXIT
install -d "$root/DEBIAN" "$root/usr/games" "$root/usr/share/applications" "$root/usr/share/icons/hicolor/scalable/apps" "$root/usr/share/doc/purple-snake"
install -m 644 packaging/debian/control "$root/DEBIAN/control"
cc -O2 -Wall -Wextra src/debian/snake.c -o "$root/usr/games/purple-snake" -lX11
"$root/usr/games/purple-snake" --self-test
strip "$root/usr/games/purple-snake"
install -m 644 packaging/debian/purple-snake.desktop "$root/usr/share/applications/"
install -m 644 assets/purple-snake.svg "$root/usr/share/icons/hicolor/scalable/apps/"
printf '%s\n' 'Purple Snake - Classic Edition. See repository README for controls.' > "$root/usr/share/doc/purple-snake/README"
mkdir -p build
dpkg-deb --root-owner-group --build "$root" build/purple-snake_1.0.0_amd64.deb
