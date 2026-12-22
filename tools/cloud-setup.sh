#!/bin/sh
# SE's cloud setup (MS1.5): the cloud environment's setup script calls this file, fetched from main, as root after
# the clone, from the folder that holds the checkouts. It installs SE from main, whatever branch the session's
# checkout is on, and removes the old status band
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
	# No --depth here: it would cut the history of the branch in the session's clone.
	if ! git -C "$repo" fetch -q origin "$branch"; then
		say "cannot fetch $branch; SE is not installed"
		return 0
	fi
	# The branch's tree goes into a folder of its own: the session's checkout stays on its branch, untouched.
	tree=$(mktemp -d "${TMPDIR:-/tmp}/se-install.XXXXXX") || {
		say "no folder in ${TMPDIR:-/tmp} for $branch; SE is not installed"
		return 0
	}
	git -C "$repo" archive FETCH_HEAD | tar -x -C "$tree"
	if [ ! -f "$tree/RUNME.cmd" ]; then # sh does not see a failure of git before the pipe
		say "cannot unpack $branch; SE is not installed"
	elif (cd "$tree" && sh RUNME.cmd setup install </dev/null); then # sh can read this script from its input
		say "SE from $branch ($(git -C "$repo" rev-parse --short FETCH_HEAD)) is installed"
	else
		say "the install of SE from $branch failed; the session starts without SE"
	fi
	rm -rf "$tree"
}

setup
exit 0
