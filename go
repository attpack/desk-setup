#!/bin/bash
# Set up this Omarchy computer: downloads the setup from https://attpack.github.io/desk-setup, checks it,
# and starts it. Every step says what it does and asks first.
set -euo pipefail
url=https://attpack.github.io/desk-setup
sum=ee86d536eef5a51cce566667955588a0dd4d626aea44b649b09ea0ff0c34f832
dir=$(mktemp -d)
echo "Downloading the setup..."
curl -fsSL "$url/desk-picks.tar.gz" -o "$dir/setup.tar.gz"
echo "$sum  $dir/setup.tar.gz" | sha256sum -c --quiet - || { echo "The download was damaged. Try again."; exit 1; }
tar -C "$dir" -xzf "$dir/setup.tar.gz"
exec bash "$dir/desk-picks/desk-stack" install "$@" </dev/tty
