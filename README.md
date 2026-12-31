# Alias Manager

A terminal UI for managing Bash aliases on Ubuntu. View, add, edit, rename and delete aliases from a green hacker-style terminal menu. Changes show up in every open Bash session on the next prompt.

```
    _    _     ___    _    ____
   / \  | |   |_ _|  / \  / ___|
  / _ \ | |    | |  / _ \ \___ \
 / ___ \| |___ | | / ___ \ ___) |
/_/   \_\_____|___/_/   \_\____/
          M A N A G E R
v0.1.0                                       made by reiethereal

YOUR ALIASES                                           8 aliases
----------------------------------------------------------------
  01  am         alias-manager
  02  biggest    du -h --max-depth=1 . | sort -h
> 03  dw         cd ~/Downloads
  04  ll         ls -la
  05  proj       cd ~/Projects
  06  update     sudo apt update && sudo apt upgrade
----------------------------------------------------------------

[a] add  [e] edit  [r] rename  [d] delete  [/] search  [q] quit

alias-manager > │
```

More screens: [docs/screens.md](docs/screens.md).

## Features

- Single static binary, no runtime dependencies
- Opens in your own terminal emulator, never installs or changes one
- Live updates: open shells pick up changes before the next prompt, without spawning a process
- Safe storage: atomic writes, file locking, corrupted data is reported and never overwritten
- Your existing aliases with the same name are restored when a managed alias is deleted
- Commands are escaped for Bash and never executed during export

## Install

Download the `.deb` for your Ubuntu version from [Releases](../../releases) and run:

```bash
sudo apt install ./alias-manager_<version>~ubuntu26.04_amd64.deb   # or ~ubuntu24.04
alias-manager
```

On first run you are asked once whether to enable Bash integration.

## Usage

```bash
alias-manager          # open in a new terminal window
alias-manager --here   # run in the current terminal (SSH, TTY, fallback)
```

| Key | Action |
|-----|--------|
| `↑` `↓` / `j` `k` | move |
| `Enter` | edit selected |
| `a` | add |
| `e` | edit command |
| `r` | rename |
| `d` | delete |
| `/` | search |
| `q`, `Ctrl+C`, `Ctrl+D` | quit |

## Terminal selection

1. `xdg-terminal-exec`, if installed
2. `x-terminal-emulator`, resolved to its real target
3. First installed of: Ptyxis, GNOME Terminal, Konsole, Kitty, Alacritty, xterm

If no window can be opened, or there is no graphical session, Alias Manager tells you why and suggests `--here`. Snap-specific variables (for example from VS Code installed as Snap) are removed from the child environment only.

Whether the window closes on exit can also depend on your terminal profile settings.

## Files

| Path | Purpose |
|------|---------|
| `${XDG_CONFIG_HOME:-~/.config}/alias-manager/aliases.json` | alias storage |
| `${XDG_CONFIG_HOME:-~/.config}/alias-manager/aliases.bash` | generated export |
| `/usr/share/alias-manager/hook.bash` | Bash hook |
| `~/.bashrc` | marked integration block |

If `~/.bashrc` is a symlink, it is not modified automatically. The block to add manually is printed instead.

The integration block does nothing if the package is removed.

## Support matrix

| Platform | Terminal | Status |
|----------|----------|--------|
| Ubuntu 26.04 LTS amd64 | Ptyxis | verified (package removal checked in CI only) |
| Ubuntu 24.04 LTS amd64 | GNOME Terminal (via gnome-terminal.wrapper) | verified |
| Ubuntu 26.04 | VS Code (Snap) integrated terminal | verified |
| Ubuntu 24.04 | VS Code (Snap) integrated terminal | verified |
| Ubuntu 24.04 / 26.04 | Konsole, Kitty, Alacritty, xterm | adapter included, not verified |
| Other distributions, ARM, zsh, fish | | planned |

A platform is marked supported only after a manual test on a clean install.

## Uninstall

```bash
sudo apt remove alias-manager
```

Your aliases in `~/.config/alias-manager` are kept. The `~/.bashrc` block stays harmless and can be removed by hand.

## Build

```bash
make test
make deb SUFFIX=~ubuntu26.04
```

Requires Go 1.22+, make and dpkg-dev. The binary is static (`CGO_ENABLED=0`), the package depends only on `bash`. The version comes from the `VERSION` file.

CI builds, tests and installs the package in clean `ubuntu:24.04` and `ubuntu:26.04` containers on every push. Pushing a tag `v<VERSION>` creates a draft release with both packages and `SHA256SUMS`.

## License

MIT, see [LICENSE](LICENSE).
