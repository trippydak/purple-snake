#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
mkdir -p build
cd src/windows
go test game.go game_test.go
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags='-s -w -H=windowsgui' -o ../../build/PurpleSnake.exe .
