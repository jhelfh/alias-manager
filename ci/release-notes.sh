#!/bin/bash
set -euo pipefail
dir=$1
version=$(cat VERSION)
cat <<NOTES
Alias Manager ${version}

## Install

Pick the package for your Ubuntu version:

\`\`\`bash
sudo apt install ./alias-manager_${version}~ubuntuXX.04_amd64.deb
alias-manager
\`\`\`

## Packages

| File | SHA256 |
|------|--------|
NOTES
while read -r sum file; do
    printf '| `%s` | `%s` |\n' "$file" "$sum"
done < "$dir/SHA256SUMS"
cat <<'NOTES'

## Platforms

| Platform | Automated (CI) | Manual check |
|----------|----------------|--------------|
| Ubuntu 26.04 LTS amd64 (Ptyxis, VS Code Snap terminal) | build, tests, install in clean container | verified, package removal checked in CI only |
| Ubuntu 24.04 LTS amd64 (GNOME Terminal, VS Code Snap terminal) | build, tests, install in clean container | verified |
| Konsole, Kitty, Alacritty, foot, WezTerm, xterm and others | adapter unit tests | not verified |
| Other distributions, ARM, zsh, fish | | planned |

A platform is listed as supported only after a manual test on a clean desktop install.
NOTES
