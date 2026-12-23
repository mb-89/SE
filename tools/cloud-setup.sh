#!/bin/sh
# SE's cloud setup (MS1.5): the cloud environment's setup script calls this file, fetched from main, as root after
# the clone, from the folder that holds the checkouts. It installs SE from main, whatever branch the session's
# checkout is on, out of a clone of its own in ~/.se/src. The cloud keeps this home for days: later sessions see in the bar
# that main has moved, and se update takes it there. The script also removes the old status band
# se-band (AB5.3), so a session shows one band: SE's. It never fails the container start: every failure is a line
# on standard error, and the exit code is 0.
#
# The setup script of the environment is this one line:
#   git -C SE fetch -q origin main && git -C SE show FETCH_HEAD:tools/cloud-setup.sh | sh -s -- SE || true
#
# Usage: sh cloud-setup.sh [checkout]
#   checkout  the folder of the clone of mb-89/SE; default SE
#   SE_BRANCH the branch to install from; default main
set -u
repo="${1:-SE}"
branch="${SE_BRANCH:-main}"

say() { echo "se cloud setup: $*" >&2; }

setup() {
	if [ -z "${HOME:-}" ]; then
		say "HOME is not set; SE is not installed"
		return 0
	fi
	# The old band of AB5.3 is a plugin of its own; SE's plugin draws the band now (AB5).
	rm -rf "$HOME/.claude/skills/se-band"
	if [ ! -d "$repo/.git" ]; then
		say "no clone of SE in $repo; SE is not installed"
		return 0
	fi
	# SE keeps a clone of its own, on the branch: the session's clone is new each time and stands on a work branch. There SE
	# looks for a newer SE, and se update takes it.
	src="$HOME/.se/src"
	rm -rf "$src"
	if ! git clone -q --depth 1 --branch "$branch" "$(git -C "$repo" remote get-url origin)" "$src" 2>/dev/null; then
		say "cannot fetch $branch; SE is not installed"
		return 0
	fi
	if [ ! -f "$src/RUNME.cmd" ]; then
		say "no RUNME.cmd in $branch; SE is not installed"
	elif (cd "$src" && sh RUNME.cmd setup install </dev/null); then # sh can read this script from its input
		say "SE from $branch ($(git -C "$src" rev-parse --short HEAD)) is installed"
		if [ -f "$src/se/go.mod" ]; then # the modules that a test with no network reads; without them it is not run, and says so
			(cd "$src/se" && GOTOOLCHAIN=auto go mod tidy -diff) >/dev/null 2>&1 || say "the Go modules for the tests are not fetched"
		fi
		return 0
	else
		say "the install of SE from $branch failed; the session starts without SE"
	fi
	rm -rf "$src"
}

setup
exit 0
