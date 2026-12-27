#!/bin/sh
# The test of a merge: se-flow runs it before it pushes the joined commit, in a clean checkout of that commit. It builds
# the se of the commit itself, and that se runs the tests that the commit touches against main. The installed se can be older
# than the commit: it would choose the tests by rules that the commit changed.
#
# The line of the setting merge_test:
#   sh tools/merge-test.sh
#
#   FLOW_BASE    the commit of main that was joined
#   FLOW_RESULT  the file for the counts: {"ran": 2, "passed": 2, "failed": 0, "not_run": 1}
#
# The tests of this script need SE_REAL=1, so a commit that changes only this script gets no result from it.
#
# It ends with 0 for a pass and with 1 for a fault of the commit. For everything else, such as a missing tool, it writes no
# counts and ends with another code: then nobody knows whether the commit is good.
set -u
unset CDPATH

none() {
	echo "merge-test: no result: $*" >&2
	exit 5
}

# broken tells that the commit does not build: one failed test, for no other one can run.
broken() {
	echo "merge-test: the joined commit does not build" >&2
	echo '{"ran":1,"passed":0,"failed":1,"not_run":0}' >"$result" || none "cannot write $result"
	exit 1
}

base="${FLOW_BASE:-}" result="${FLOW_RESULT:-}"
[ -n "$result" ] || none "FLOW_RESULT is not set"
rm -f "$result" || none "cannot remove $result"
[ -n "$base" ] || none "FLOW_BASE is not set"
cd "$(dirname "$0")/.." || none "no checkout"
out="$PWD/.build/merge-test"
rm -rf "$out"
mkdir -p "$out/bin" || none "cannot write $out"

# The tests judge the commit, and not the settings of the one who merges: no variable of SE counts. So no test starts a paid
# session (SE_REAL, SE_PAID, SE_SUITE, SE_REPLAY). With the hub off, this se starts none and asks none of another version.
for v in $(env | sed -n -e 's/^\(SE_[A-Za-z0-9_]*\)=.*/\1/p' -e 's/^\(FLOW_[A-Za-z0-9_]*\)=.*/\1/p'); do
	unset "$v"
done
[ -z "${SE_REAL:-}${SE_PAID:-}${SE_SUITE:-}${SE_REPLAY:-}" ] || none "a variable for paid tests is still set"
export SE_HUB_OFF=1

# No test finds the agent. A folder of the PATH that holds it can hold node too: a folder of links to all else stands for it.
path="" n=0
set -f
IFS=:
for d in $PATH; do
	case "$d" in /*) ;; *) continue ;; esac
	for c in claude claude.exe claude.cmd claude.bat claude.ps1; do
		if [ -e "$d/$c" ] || [ -L "$d/$c" ]; then
			n=$((n + 1))
			mkdir "$out/path$n" || none "cannot write $out"
			set +f
			ln -s "$d"/* "$out/path$n/" || none "cannot link the programs of $d"
			set -f
			(cd "$out/path$n" && rm -f claude claude.exe claude.cmd claude.bat claude.ps1)
			d="$out/path$n"
			break
		fi
	done
	path="${path:+$path:}$d"
done
unset IFS
set +f
export PATH="$path"
! command -v claude >/dev/null 2>&1 || none "claude is still on the PATH"
command -v go >/dev/null 2>&1 || none "go is not installed"

# step runs go in the module. The end says whether the commit is at fault, by what go names; no network, a full disk or no memory is not.
machine='signal: |fatal error: |no space left|cannot allocate|out of memory'
step() {
	(cd se && go "$@") >"$out/log" 2>&1 && return
	code=$?
	cat "$out/log" >&2
	[ "$code" -lt 126 ] || exit "$code"
	if ! grep -Eq "$machine" "$out/log" && grep -Eq "$faults" "$out/log"; then
		broken
	fi
	none "go $1 failed"
}
faults='go\.(mod|sum):[0-9]+:'
step mod download # the tests reach no network
faults='\.go:[0-9]+|go\.(mod|sum)|import cycle|directory not found|no Go files'
step build -buildvcs=false -o ../.build/merge-test/bin/ ./cmd/se

"$out/bin/se" test --since "$base" --counts
code=$?
[ "$code" -lt 126 ] || exit "$code"
[ -s .se/results/counts.txt ] || none "se test gave no counts (exit $code)"
cp .se/results/counts.txt "$result" || none "cannot write $result"
exit "$code"
