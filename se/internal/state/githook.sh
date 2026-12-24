#!/bin/sh
# This hook is SE's: SE writes it by itself in each project that it leads, and only where the repository has none of its own.
# It asks SE before each push, whoever pushes: an open error stops it, and a warning stops nothing. A person goes past it with git push
# --no-verify, and switches it off with git config se.pre-push false. The other acts it judges for an agent alone, and ends for a person at once.
name=${0##*/} se=@se@
agent=$CLAUDE_CODE_SESSION_ID$CLAUDE_CODE_CHILD_SESSION # not CLAUDECODE: the terminal of an editor has it too
if [ "$name" = pre-push ]; then refs=$(cat); fi
( # what SE asks: its exit ends these brackets alone, and the hook of Git LFS comes after them
[ -n "$SE_PUSH" ] && [ -z "$agent" ] && exit 0 # SE pushes, and has checked
checked() { # a SE that is broken or gone stops no push; a program that breaks can end with 1 or 2, so 4 is the refusal
  [ -n "$refs" ] && [ -z "$SE_PUSH" ] && [ "$(git config --bool --get se.pre-push 2>/dev/null)" != false ] || return 0
  printf '%s\n' "$refs" | "$se" pre-push "$1" --refs - --hook
  case $? in 0) ;; 4) exit 1 ;; *) echo "se: pre-push: SE gave no answer; the push goes unchecked" >&2 ;; esac
}
if [ -z "$agent" ]; then # the person's own terminal, and SE's own Git
  [ "$name" != pre-push ] || checked "$1"
  exit 0
fi
ask() { # the sentinel of SE knows the rules and their levels; 1 is its refusal
  [ -x "$se" ] || { echo "se: not checked: SE is not there ($se), so git goes on; remedy: RUNME setup install" >&2; [ "$1" != files ] || cat > /dev/null; return 0; } # else git diff breaks off
  unset SE_HUB_OFF
  if [ "$1" = files ]; then "$se" hook "$name" "$@"; else "$se" hook "$name" "$@" < /dev/null; fi
  case $? in 0) ;; 1) exit 1 ;; *) echo "se: not checked: SE gave no answer, so git goes on; remedy: se status" >&2 ;; esac
}
usual() { case $1 in refs/heads/main | refs/heads/master | refs/heads/@dev@ | refs/heads/@release@) return 0 ;; esac; return 1; }
held() { # an amend, or a squash, keeps the records of the commits that it takes in
  for c in HEAD ORIG_HEAD REBASE_HEAD; do git log -1 --format=%B "$c" -- 2>/dev/null; done | grep -qxF -e "$1"
}
head() { read -r _ at < "${GIT_DIR:-.git}/HEAD" && usual "$at"; }
merged() { ! usual "$2" && git merge-base --is-ancestor "$3" "refs/remotes/$1/"@dev@ 2>/dev/null; } # nothing goes with such a branch
why() { # the reason that git -c se.why=... gives this one push; a setting that stays gives none
  is=$(git config --show-scope --get se.why 2>/dev/null)
  case $is in command?*) printf %s "${is#command?}" ;; esac
}
case $name in
commit-msg)
  while IFS= read -r l || [ -n "$l" ]; do # IFS=: a line of a diff, or of a quoted message, begins with a space
    case $l in SE-Decision:*) ;; SE-Blessed*:*) ask record "$l" ;; SE-[A-Z]*:*) held "$l" || ask record "$l" ;; esac
  done < "$1"
  head && ask commit "$at"
  # The files that the commit takes, from the index that Git writes it from: no other look needs the whole tree. Of a merge, what its branches have
  brings=
  if [ -f "${GIT_DIR:-.git}/MERGE_HEAD" ]; then while read -r m; do brings="$brings $m"; done < "${GIT_DIR:-.git}/MERGE_HEAD"; fi
  { git diff --cached --raw --no-abbrev --no-renames -z || echo "se: not checked: Git does not say which files the commit takes" >&2; } |
    ask files $brings || exit 1 ;;
post-merge) # 1: --squash moved no branch
  [ "$1" != 1 ] && head && ! git merge-base --is-ancestor HEAD "refs/remotes/origin/${at#refs/heads/}" 2>/dev/null && ask merge "$at" ;;
pre-push)
  gone=
  while read -r _ new ref old; do
    case $ref in '') continue ;; refs/tags/*) ask push "$ref" ;; *) usual "$ref" && ask push "$ref" "$1" ;; esac
    none=0000000000000000000000000000000000000000 # 64 of them in a repository of sha256
    case $new in
    $none*)
      if merged "$1" "$ref" "$old"; then git update-ref -d "refs/se/gone/${ref#refs/heads/}"; else gone="$gone $ref $old"; fi # with nothing lost, the name is free
      continue ;;
    esac
    case $old in $none*) old= # a branch that an agent deleted with a reason comes back with its history: else both pushes are a forced one
      was=$(git rev-parse -q --verify "refs/se/gone/${ref#refs/heads/}") && ! git merge-base --is-ancestor "$was" "$new" && ask force "$ref" "$was" ;;
    *) git merge-base --is-ancestor "$old" "$new" 2>/dev/null || ask force "$ref" ;; esac
    # Git reads the trailers, as SE does: SE-Blessed : x is one too
    ask sent "$1" "$new" "$old"
    yes=$(git log --format='%(trailers:only,unfold)' "$new" --not --remotes $old -- 2>/dev/null | grep -m 1 '^SE-Blessed *:') && ask blessed "$yes"
  done <<REFS
$refs
REFS
  checked "$1" # after the sentinel, which names the tool of the agent
  [ -n "$gone" ] || exit 0
  why=$(why)
  ask delete "$1" "$why" $gone # last: what stops the push is asked before SE notes that a branch goes
  [ -n "$why" ] || exit 0
  set -- $gone
  while [ $# -gt 1 ]; do git update-ref "refs/se/gone/${1#refs/heads/}" "$2" || echo "se: this clone does not keep the commit $2 of $1" >&2; shift 2; done ;;
esac
exit 0
) || exit
# This hook stands where the one of Git LFS would, which sends the large files of a push: where the clone uses Git LFS it runs here
case $name in pre-push) [ -n "$refs" ] ;; post-merge) ;; *) false ;; esac || exit 0
if ! command -v git-lfs > /dev/null; then
  [ "$name" = pre-push ] && [ -d "$(git rev-parse --git-common-dir)/lfs" ] || exit 0
  echo "se: this clone uses Git LFS, and git-lfs is not there: the large files would not go; remedy: install git-lfs, then push again" >&2
  exit 1
fi
[ -d "$(git rev-parse --git-common-dir)/lfs" ] || grep -qs filter=lfs .gitattributes || exit 0
if [ "$name" = pre-push ]; then printf '%s\n' "$refs" | git lfs pre-push "$@"; else git lfs "$name" "$@"; fi
