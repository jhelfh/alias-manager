#!/usr/bin/env bash
hi=$'\e[1;92m'; g=$'\e[32m'; dim=$'\e[2;32m'; r=$'\e[1;31m'; z=$'\e[0m'
boot=("[ OK ] loading alias store" "[ OK ] lock acquired" "[ OK ] bash hook linked" "[ OK ] 13 aliases decrypted")
for l in "${boot[@]}"; do printf '%s%s%s\n' "$dim" "$l" "$z"; sleep 0.15; done
dir=$(dirname "$0")
awk '/^## Main list/{f=1;next} f&&/^```/{c++; if(c==2)exit; next} f&&c==1' "$dir/screens.md" | while IFS= read -r l; do
  case $l in
    *"█"*|*"╚═╝"*|*"M  A  N"*) printf '%s%s%s\n' "$hi" "$l" "$z";;
    *"▶"*) printf '%s%s%s\n' "$hi" "$l" "$z";;
    *"//"*|*"╔"*|*"╚═══"*|*"╟"*) printf '%s%s%s\n' "$dim" "$l" "$z";;
    *) printf '%s%s%s\n' "$g" "$l" "$z";;
  esac
done
printf '%s ✖ ACCESS DENIED: invalid alias name "g s"%s\n' "$r" "$z"
printf '%sroot@alias-manager:~$ %s' "$g" "$z"
for i in 1 2 3 4 5 6; do printf '\e[6 q\e[?25h'; sleep 0.5; printf '\e[?25l'; sleep 0.5; done
printf '\e[?25h\e[0 q\n'
