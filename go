#!/bin/bash
# Desk: set up and look after this Omarchy computer. Downloads the newest Desk
# from https://attpack.github.io/desk-setup, checks it, and starts it. Every change says what it does and asks first.
set -euo pipefail
url=https://attpack.github.io/desk-setup
sum=e57398f8ab993de6063c556edfc86b44fafc52dac338ff7e37596ab853585160
dir=$(mktemp -d)
echo "Downloading Desk..."
curl -fsSL "$url/desk.tar.gz" -o "$dir/desk.tar.gz"
echo "$sum  $dir/desk.tar.gz" | sha256sum -c --quiet - || { echo "The download was damaged. Try again."; exit 1; }
tar -C "$dir" -xzf "$dir/desk.tar.gz"
# Piped from curl, stdin is the script itself: answer from the keyboard.
if { : </dev/tty; } 2>/dev/null; then exec bash "$dir/desk/desk" "$@" </dev/tty
else exec bash "$dir/desk/desk" "$@" </dev/null; fi
