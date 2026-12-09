#!/usr/bin/env bash
# MIT License
#
# Copyright (c) 2026 Muhammad Refansa Ali Muzky
#
# Permission is hereby granted, free of charge, to any person obtaining a copy
# of this software and associated documentation files (the "Software"), to deal
# in the Software without restriction, including without limitation the rights
# to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
# copies of the Software, and to permit persons to whom the Software is
# furnished to do so, subject to the following conditions:
#
# The above copyright notice and this permission notice shall be included in all
# copies or substantial portions of the Software.
#
# THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
# IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
# FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
# AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
# LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
# OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
# SOFTWARE.

set -euo pipefail

repo=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
prefix=${PREFIX:-/usr/local}
bindir=${BINDIR:-$prefix/bin}
policy_dir=${POLKIT_ACTION_DIR:-/usr/share/polkit-1/actions}
policy_name=io.github.refansa.whatchamacallit.helper.policy
policy_template=$repo/data/$policy_name.in

usage() {
	cat <<EOF
Usage: $0 [--uninstall] [--help]

Build and install whatchamacallit and wha-helper, then install the Polkit
action that lets the CLI launch the helper through pkexec.

Run it as your normal user. The script uses sudo for the write steps.

Environment:
  PREFIX             install prefix (default: /usr/local)
  BINDIR             binary directory (default: \$PREFIX/bin)
  POLKIT_ACTION_DIR  Polkit action directory (default: /usr/share/polkit-1/actions)

The helper is installed beside the CLI because the CLI looks for wha-helper in
its own directory.

Options:
  --uninstall  remove the binaries, the Polkit action, and the helper socket
  --help       show this help
EOF
}

mode=install
case ${1:-} in
--uninstall)
	mode=uninstall
	;;
--help | -h)
	usage
	exit 0
	;;
"") ;;
*)
	usage >&2
	exit 2
	;;
esac

if [ "$EUID" -eq 0 ]; then
	echo "run as your normal user, not root; the script uses sudo for writes" >&2
	exit 1
fi

command -v sudo >/dev/null || {
	echo "sudo is required" >&2
	exit 1
}

if [ "$mode" = uninstall ]; then
	sudo rm -f "$policy_dir/$policy_name" "$bindir/whatchamacallit" "$bindir/wha-helper"
	sudo pkill -x wha-helper || true
	sudo rm -rf /run/whatchamacallit
	echo "removed whatchamacallit, wha-helper, the Polkit action, and /run/whatchamacallit"
	exit 0
fi

[ -f "$policy_template" ] || {
	echo "missing $policy_template" >&2
	exit 1
}

command -v go >/dev/null || {
	echo "go is required to build the binaries" >&2
	exit 1
}

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

(
	cd "$repo"
	go build -trimpath -o "$work/whatchamacallit" .
	go build -trimpath -o "$work/wha-helper" ./cmd/wha-helper
)

sudo install -Dm755 "$work/whatchamacallit" "$bindir/whatchamacallit"
sudo install -Dm755 "$work/wha-helper" "$bindir/wha-helper"

helper=$bindir/wha-helper
sed "s|@HELPER_PATH@|$helper|g" "$policy_template" >"$work/$policy_name"
sudo install -Dm644 "$work/$policy_name" "$policy_dir/$policy_name"

echo "installed $bindir/whatchamacallit"
echo "installed $bindir/wha-helper"
echo "installed $policy_dir/$policy_name"
echo
echo "Run: whatchamacallit cpu (or report, or tui)"
echo "The first run prompts through pkexec. daemon_autostart is on by default."
echo "Set daemon_autostart to false in the config to skip the helper."
