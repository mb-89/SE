#!/bin/sh
# SE's cloud setup (MS1.5): the cloud environment's setup script calls this file, fetched from the night branch, as
# root after the clone, from the folder that holds the checkouts. It installs SE from the night branch, whatever
# branch the session's checkout is on (GitHub's default branch holds the old SE), and removes the old status band
# se-band (AB5.3), so a session shows one band: SE's. It never fails the container start: every failure is a line
# on standard error, and the exit code is 0.
#
# Usage: sh cloud-setup.sh [checkout]
#   checkout  the folder of the clone of mb-89/SE; default SE
#   SE_BRANCH the branch to install from; default claude/happy-tesla-va0d5i-night
set -u
repo="${1:-SE}"
branch="${SE_BRANCH:-claude/happy-tesla-va0d5i-night}"

say() { echo "se cloud setup: $*" >&2; }

setup() {
	# The old band of AB5.3 is a plugin of its own; SE's plugin draws the band now (AB5).
	rm -rf "${HOME:?}/.claude/skills/se-band"
	if [ ! -d "$repo/.git" ]; then
		say "no clone of SE in $repo; SE is not installed"
		return 0
	fi
	if ! git -C "$repo" fetch -q origin "$branch"; then
		say "cannot fetch $branch; SE is not installed"
		return 0
	fi
	# Night's tree goes into a folder of its own: the session's checkout stays on its branch, untouched.
	tree=$(mktemp -d "${TMPDIR:-/tmp}/se-night.XXXXXX") || return 0
	if git -C "$repo" archive FETCH_HEAD | tar -x -C "$tree"; then
		if (cd "$tree" && sh RUNME.cmd setup install); then
			say "SE from $branch ($(git -C "$repo" rev-parse --short FETCH_HEAD)) is installed"
		else
			say "the install of SE from $branch failed; the session starts without SE"
		fi
	else
		say "cannot unpack $branch; SE is not installed"
	fi
	rm -rf "$tree"
}

setup
exit 0
