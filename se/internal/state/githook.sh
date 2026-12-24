#!/bin/sh
# This hook is SE's: SE writes it at the start of a session, and only where the repository has none of its own.
# It judges the act of an agent where Git does it. A normal act ends here with no start of a program, but for a push that
# moves a branch of the remote: it asks Git whether it overwrites one. A person's push is checked where they switched that on: se pre-push --on
name=${0##*/} se=@se@
agent=$CLAUDE_CODE_SESSION_ID$CLAUDE_CODE_CHILD_SESSION # not CLAUDECODE: the terminal of an editor has it too
[ -n "$SE_PUSH" ] && [ -z "$agent" ] && exit 0 # SE pushes, and has checked
if [ "$name" = pre-push ]; then refs=$(cat); fi
if [ "$name" = pre-push ] && [ -z "$SE_PUSH" ] && [ "$(git config --get se.pre-push)" = true ]; then
  printf '%s\n' "$refs" | "$se" pre-push "$1" --refs -
  case $? in 0) ;; 2) exit 1 ;; *) echo "se: pre-push: SE gave no answer; the push goes unchecked" >&2 ;; esac
fi
[ -n "$agent" ] || exit 0 # the person's own terminal, and SE's own Git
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
gone() { # an agent takes its own branch away once its work is in the default branch
  case $2 in refs/heads/work/* | refs/heads/provisional/*) git merge-base --is-ancestor "$3" "refs/remotes/$1/"@dev@ 2>/dev/null && return 0 ;; esac
  return 1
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
  while read -r _ new ref old; do
    case $ref in '') continue ;; refs/tags/*) ask push "$ref" ;; *) usual "$ref" && ask push "$ref" "$1" ;; esac
    none=0000000000000000000000000000000000000000 # 64 of them in a repository of sha256
    case $new in $none*) gone "$1" "$ref" "$old" || ask delete "$ref"; continue ;; esac
    case $old in $none*) old= ;; *) git merge-base --is-ancestor "$old" "$new" 2>/dev/null || ask force "$ref" ;; esac
    # Git reads the trailers, as SE does: SE-Blessed : x is one too
    ask sent "$1" "$new" "$old"
    yes=$(git log --format='%(trailers:only,unfold)' "$new" --not --remotes $old -- 2>/dev/null | grep -m 1 '^SE-Blessed *:') && ask blessed "$yes"
  done <<REFS
$refs
REFS
  ;;
esac
exit 0
