# Screens

Green text on the terminal profile background. Errors are red. The cursor is a vertical bar blinking every 500 ms. When the window is smaller than 50x26 the logo collapses into one line.

## Main list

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

## Add

```
ADD ALIAS
----------------------------------------------------------------
name     > gs│
command  > git status

name: letters, digits and _ - . @ + : , % ^
command: any single line, stored as typed
----------------------------------------------------------------

[tab] next  [enter] save  [esc] cancel

alias-manager > editing
```

## Delete

```
DELETE ALIAS
----------------------------------------------------------------
ll  ->  ls -la

Delete this alias? [y/N]
```

## Error (red)

```
✖ ERROR: invalid alias name "g s": allowed letters, digits and _ - . @ + : , % ^
```

## First run

```
FIRST RUN // BASH INTEGRATION
----------------------------------------------------------------
Enable Bash integration?

> a marked block is added to ~/.bashrc
> a backup of ~/.bashrc is saved first
> aliases appear in open Bash sessions on the next prompt
> without it aliases are stored but not loaded into Bash
----------------------------------------------------------------

[y] enable  [n] skip
```
