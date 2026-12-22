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
#
# The container's disk is kept for days, and new sessions start from it: they would run the SE of the first one. So the
# setup leaves a copy of this script in ~/.se/cloud, and in the file "from" the commit, the branch and the clone. The
# start of a session runs that copy with --renew in the background (se renew): it takes a newer SE from the branch. The
# file "renew" says "runs <Unix time>" or "failed", for the status band; "log" holds the words of the last renewal.
set -u
repo="${1:-SE}"
branch="${SE_BRANCH:-main}"

say() { echo "se cloud setup: $*" >&2; }

# It asks nobody for a password, and gives up on a silent server.
git_() { GIT_TERMINAL_PROMPT=0 git -c http.lowSpeedLimit=1000 -c http.lowSpeedTime=20 -C "$repo" "$@"; }

# newest gives the newest commit of the branch at the remote, with that commit in the clone. A session may work in the
# clone: its FETCH_HEAD stays, and there is no --depth, which would cut the history of the branch.
newest() {
	new=$(git_ ls-remote origin "refs/heads/$branch" 2>/dev/null | cut -f 1)
	[ -n "$new" ] && { git_ cat-file -e "$new" 2>/dev/null || git_ fetch -q --no-write-fetch-head origin "$branch"; }
}

# keep leaves what the renewal needs.
keep() {
	mkdir -p "$HOME/.se/cloud" && git_ show "$new:tools/cloud-setup.sh" >"$HOME/.se/cloud/setup.new" &&
		mv "$HOME/.se/cloud/setup.new" "$HOME/.se/cloud/setup.sh" &&
		printf '%s\n' "$new" "$branch" "$(cd "$repo" && pwd)" >"$HOME/.se/cloud/from"
}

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
	if ! newest; then
		say "cannot fetch $branch; SE is not installed"
		return 0
	fi
	# The branch's tree goes into a folder of its own: the session's checkout stays on its branch, untouched.
	tree=$(mktemp -d "${TMPDIR:-/tmp}/se-install.XXXXXX") || {
		say "no folder in ${TMPDIR:-/tmp} for $branch; SE is not installed"
		return 0
	}
	git_ archive "$new" | tar -x -C "$tree"
	if [ ! -f "$tree/RUNME.cmd" ]; then # sh does not see a failure of git before the pipe
		say "cannot unpack $branch; SE is not installed"
	# sh can read this script from its input. With -trimpath the build does not depend on the folder's name, so a renewal
	# builds only what changed.
	elif (cd "$tree" && GOFLAGS="${GOFLAGS:-} -trimpath" sh RUNME.cmd setup install </dev/null); then
		say "SE from $branch ($(git_ rev-parse --short "$new")) is installed"
		keep || say "cannot write $HOME/.se/cloud; this SE does not renew itself"
	else
		say "the install of SE from $branch failed; the session starts without SE"
	fi
	rm -rf "$tree"
}

# renew installs the SE of the branch when it is another program than the installed one. With no network, or no clone, it
# says and does nothing. The new commit's own script does the work.
renew() {
	cd "$HOME/.se/cloud" 2>/dev/null || return 0
	{ read -r have && read -r branch && read -r repo; } <from || return 0
	newest 2>/dev/null && [ "$new" != "$have" ] || return 0
	if git_ diff --quiet "$have" "$new" -- se RUNME.cmd se.yaml tools/cloud-setup.sh 2>/dev/null; then
		rm -f renew # a commit that did not install is out of the branch again
		return 0
	fi
	echo "runs $(date +%s)" >renew
	git_ show "$new:tools/cloud-setup.sh" | SE_BRANCH=$branch nice sh -s -- "$repo" >log 2>&1
	read -r now <from
	if [ "$now" = "$have" ]; then echo failed >renew; else rm -f renew; fi
}

if [ "$repo" = --renew ]; then renew; else setup; fi
exit 0
