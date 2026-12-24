#!/bin/sh
# This hook is SE's: SE writes it at the start of a session, and only where the repository has none of its own.
# It judges the act of an agent where Git does it. A normal act ends here with no start of a program, but for a push that
# moves a branch of the remote: it asks Git whether it overwrites one. A person's push is checked where they switched that on: se pre-push --on
name=${0##*/} se=@se@
[ -n "$SE_PUSH" ] && [ -z "$CLAUDECODE" ] && exit 0 # SE pushes, and has checked
if [ "$name" = pre-push ]; then refs=$(cat); fi
if [ "$name" = pre-push ] && [ -z "$SE_PUSH" ] && [ "$(git config --get se.pre-push)" = true ]; then
  printf '%s\n' "$refs" | "$se" pre-push "$1" --refs -
  case $? in 0) ;; 2) exit 1 ;; *) echo "se: pre-push: SE gave no answer; the push goes unchecked" >&2 ;; esac
fi
[ -n "$CLAUDECODE" ] || exit 0 # the person's own terminal, and SE's own Git
ask() { # the sentinel of SE knows the rules and their levels; 1 is its refusal
  [ -x "$se" ] || { echo "se: not checked: SE is not there ($se), so git goes on; remedy: RUNME setup install" >&2; return 0; }
  unset SE_HUB_OFF
  "$se" hook "$name" "$@" < /dev/null
  case $? in 0) ;; 1) exit 1 ;; *) echo "se: not checked: SE gave no answer, so git goes on; remedy: se status" >&2 ;; esac
}
usual() { case $1 in refs/heads/main | refs/heads/master | refs/heads/@dev@ | refs/heads/@release@) return 0 ;; esac; return 1; }
held() { # an amend, or a squash, keeps the records of the commits that it takes in
  for c in HEAD ORIG_HEAD REBASE_HEAD; do git log -1 --format=%B "$c" -- 2>/dev/null; done | grep -qxF -e "$1"
}
head() { read -r _ at < "${GIT_DIR:-.git}/HEAD" && usual "$at"; }
case $name in
commit-msg)
  while IFS= read -r l || [ -n "$l" ]; do # IFS=: a line of a diff, or of a quoted message, begins with a space
    case $l in SE-Decision:*) ;; SE-Blessed:*) ask record "$l" ;; SE-[A-Z]*:*) held "$l" || ask record "$l" ;; esac
  done < "$1"
  head && ask commit "$at" ;;
post-merge) # 1: --squash moved no branch
  [ "$1" != 1 ] && head && ! git merge-base --is-ancestor HEAD "refs/remotes/origin/${at#refs/heads/}" 2>/dev/null && ask merge "$at" ;;
pre-push)
  while read -r _ new ref old; do
    case $ref in '') continue ;; refs/tags/*) ask push "$ref" ;; *) usual "$ref" && ask push "$ref" ;; esac
    case $old$new in *0000000000000000000000000000000000000000*) ;; *)
      git merge-base --is-ancestor "$old" "$new" 2>/dev/null || ask force "$ref" ;;
    esac
  done <<REFS
$refs
REFS
  ;;
esac
exit 0
