#!/bin/bash
set -euo pipefail

deb=$(ls ./*.deb)
version=$(cat VERSION)

if command -v go >/dev/null; then
    echo "go must not be installed for the install test" >&2
    exit 1
fi

apt-get install -y "./$deb"
test "$(alias-manager --version)" = "alias-manager $version"
test -r /usr/share/alias-manager/hook.bash
dpkg -s alias-manager | grep -q '^Status: install ok installed'

useradd -m tester
home=/home/tester
su tester -c "mkdir -p $home/.config/alias-manager"
su tester -c "printf 'x=1\n' > $home/.bashrc"
su tester -c "printf '%s\n' '{\"version\":1,\"aliases\":[{\"name\":\"hi\",\"command\":\"echo smoke-ok\"}]}' > $home/.config/alias-manager/aliases.json"

(sleep 2; printf y; sleep 1; printf ' '; sleep 1; printf q) |
    su tester -c "cd && TERM=xterm script -qec 'alias-manager --here' /dev/null" > /dev/null

grep -q '# >>> alias-manager >>>' "$home/.bashrc"
ls "$home"/.bashrc.alias-manager-backup.* >/dev/null
test "$(cat "$home/.config/alias-manager/setup")" = enabled

out=$(printf 'true\nhi\nexit\n' | su tester -c 'cd && PS1= bash -i 2>/dev/null')
echo "$out"
grep -q smoke-ok <<<"$out"

out=$(DISPLAY= WAYLAND_DISPLAY= su tester -c 'alias-manager </dev/null 2>&1' || true)
echo "$out"
grep -q 'no graphical session' <<<"$out"

apt-get remove -y alias-manager
test ! -e /usr/bin/alias-manager
out=$(printf 'echo shell-ok\nexit\n' | su tester -c 'cd && PS1= bash -i 2>&1')
echo "$out"
grep -q shell-ok <<<"$out"
if grep -qi 'alias-manager' <<<"$out"; then
    echo "bashrc block is not silent after package removal" >&2
    exit 1
fi
test -f "$home/.config/alias-manager/aliases.json"
echo "install test passed"
