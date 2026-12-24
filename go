#!/bin/bash
# Set up this Omarchy computer: downloads the setup from https://attpack.github.io/desk-setup, checks it,
# and starts it. Every step says what it does and asks first.
set -euo pipefail
url=https://attpack.github.io/desk-setup
sum=58c56a05fb7dccfdeb819de1b34fac89dda0b26c75ba7f7e61aa4d4360d0cafc
dir=$(mktemp -d)
echo "Downloading the setup..."
curl -fsSL "$url/desk-picks.tar.gz" -o "$dir/setup.tar.gz"
echo "$sum  $dir/setup.tar.gz" | sha256sum -c --quiet - || { echo "The download was damaged. Try again."; exit 1; }
tar -C "$dir" -xzf "$dir/setup.tar.gz"
# Piped from curl, stdin is the script itself: answer from the keyboard.
if { : </dev/tty; } 2>/dev/null; then exec bash "$dir/desk-picks/desk-stack" install "$@" </dev/tty
else exec bash "$dir/desk-picks/desk-stack" install "$@" </dev/null; fi
