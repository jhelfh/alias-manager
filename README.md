# Alias Manager

A terminal UI for managing Bash aliases on Ubuntu. View, add, edit, rename and delete aliases from a green hacker-style menu. Changes show up in every open Bash session on the next prompt.

```
╔══════════════════════════════════════════════════════════════════╗
║                                                                  ║
║                █████╗ ██╗     ██╗ █████╗ ███████╗                ║
║               ██╔══██╗██║     ██║██╔══██╗██╔════╝                ║
║               ███████║██║     ██║███████║███████╗                ║
║               ██╔══██║██║     ██║██╔══██║╚════██║                ║
║               ██║  ██║███████╗██║██║  ██║███████║                ║
║               ╚═╝  ╚═╝╚══════╝╚═╝╚═╝  ╚═╝╚══════╝                ║
║                       M  A  N  A  G  E  R                        ║
║   v0.1.0                                    bash alias control   ║
╟──────────────────────────────────────────────────────────────────╢
║  NAME        COMMAND                                  13 aliases ║
║                                                                  ║
║    biggest   du -h --max-depth=1 . | sort -h                     ║
║    c         clear                                               ║
║    dw        cd ~/Downloads                                      ║
║  ▶ ll        ls -la                                              ║
║    proj      cd ~/Projects                                       ║
║    update    sudo apt update && sudo apt upgrade                 ║
║    vpn       windscribe-cli connect                              ║
║                                                                  ║
╟──────────────────────────────────────────────────────────────────╢
║  [a]dd [e]dit [r]ename [d]elete [/]search [q]uit                 ║
╚══════════════════════════════════════════════════════════════════╝
  // made by reiethereal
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
sudo apt install ./alias-manager_<version>_amd64.deb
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
| `↑` `↓` | move |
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
| Ubuntu 26.04 LTS amd64 | Ptyxis | not verified |
| Ubuntu 24.04 LTS amd64 | GNOME Terminal | not verified |
| Ubuntu 24.04 / 26.04 | VS Code (Snap) integrated terminal | not verified |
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
make deb
```

Requires Go 1.22+.

## License

MIT, see [LICENSE](LICENSE).
