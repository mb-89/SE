#!/bin/sh
# This hook is SE's: SE writes it at the start of a session, and only where the repository has none of its own.
# It judges the act of an agent where Git does it. A normal act ends here with no start of a program, but for a push that
# moves a branch of the remote: it asks Git whether it overwrites one.
agent=$CLAUDE_CODE_SESSION_ID$CLAUDE_CODE_CHILD_SESSION # not CLAUDECODE: the terminal of an editor has it too
[ -n "$agent" ] || exit 0 # the person's own terminal, and SE's own Git
name=${0##*/} se=@se@
ask() { # the sentinel of SE knows the rules and their levels; 1 is its refusal
  [ -x "$se" ] || { echo "se: not checked: SE is not there ($se), so git goes on; remedy: RUNME setup install" >&2; return 0; }
  unset SE_HUB_OFF
  "$se" hook "$name" "$@" < /dev/null
  case $? in 0) ;; 1) exit 1 ;; *) echo "se: not checked: SE gave no answer, so git goes on; remedy: se status" >&2 ;; esac
}
usual() { case $1 in refs/heads/main | refs/heads/master | refs/heads/@dev@ | refs/heads/@release@) return 0 ;; esac; return 1; }
head() { read -r _ at < "${GIT_DIR:-.git}/HEAD" && usual "$at"; }
case $name in
commit-msg)
  while IFS= read -r l || [ -n "$l" ]; do # a line with an indent is a quote of another commit: git merge --squash
    case $l in SE-[A-Z]*:*) ask record "$l" ;; esac
  done < "$1"
  head && ask commit "$at" ;;
post-merge) # 1: --squash moved no branch
  [ "$1" != 1 ] && head && ! git merge-base --is-ancestor HEAD "refs/remotes/origin/${at#refs/heads/}" 2>/dev/null && ask merge "$at" ;;
pre-push)
  while read -r _ new ref old; do
    case $ref in refs/tags/*) ask push "$ref" ;; *) usual "$ref" && ask push "$ref" ;; esac
    case $old$new in *0000000000000000000000000000000000000000*) ;; *)
      git merge-base --is-ancestor "$old" "$new" 2>/dev/null || ask force "$ref" ;;
    esac
  done ;;
esac
exit 0
