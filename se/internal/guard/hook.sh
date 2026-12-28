#!/bin/sh
# This hook is SE's: SE writes it at the start of a session, and only where the repository has none of its own.
# It judges the act of an agent where Git does it. A normal act starts few programs or none: a push that moves a branch of the
# remote asks Git whether it overwrites one. After that it calls Git LFS, whose hook would stand here: so git lfs install finds a
# hook already, and that is right. Do not use --force there: the rest of SE's hook would go.
name=${0##*/} se=@se@ refs=
# with no other program and no file: a check that cannot read the lines would let the push go
[ "$name" != pre-push ] || refs=$(while IFS= read -r l; do printf '%s\n' "$l"; done)
( # the check of SE: its exit ends these brackets alone
agent=$CLAUDE_CODE_SESSION_ID$CLAUDE_CODE_CHILD_SESSION
if [ -z "$agent$VSCODE_INJECTION$VSCODE_IPC_HOOK_CLI$VSCODE_GIT_IPC_HANDLE" ]; then # the terminal of an editor has CLAUDECODE too
  case $TERM_PROGRAM/$TERMINAL_EMULATOR in vscode/* | */JetBrains*) ;; *) agent=$CLAUDECODE ;; esac
fi
[ -n "$agent" ] || exit 0 # the person's own terminal, and SE's own Git
ask() { # the sentinel of SE knows the rules and their levels; 1 is its refusal
  [ -x "$se" ] || { echo "se: not checked: SE is not there ($se), so git goes on; remedy: RUNME setup install" >&2; return 0; }
  unset SE_HUB_OFF
  "$se" hook "$name" "$@" < /dev/null
  case $? in 0) ;; 1) exit 1 ;; *) echo "se: not checked: SE gave no answer, so git goes on; remedy: se status" >&2 ;; esac
}
usual() { case $1 in refs/heads/main | refs/heads/master | refs/heads/@dev@ | refs/heads/@into@ | refs/heads/@release@) return 0 ;; esac; return 1; }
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
  [ -z "$refs" ] || printf '%s\n' "$refs" | while read -r _ new ref old; do
    case $ref in refs/tags/*) ask push "$ref" ;; *) usual "$ref" && ask push "$ref" "$new" "$old" ;; esac
    case $old$new in *0000000000000000000000000000000000000000*) ;; *)
      git merge-base --is-ancestor "$old" "$new" 2>/dev/null || ask force "$ref" ;;
    esac
    :
  done || exit 1 ;;
esac
exit 0
) || [ "$name" = post-merge ] || exit 1 # a merge stands already
# Git LFS sends the large files of a push in this hook. It gets the words and the lines of Git, and its end is that of the hook.
case $name in pre-push) [ -n "$refs" ] || exit 0 ;; post-merge) ;; *) exit 0 ;; esac
dir=${GIT_DIR:-.git}
if [ -f "$dir/commondir" ] && read -r up < "$dir/commondir"; then # a second work tree
  case $up in /* | ?:*) dir=$up ;; *) dir=$dir/$up ;; esac
fi
uses() { # the objects of Git LFS, its attribute, or a place of its own for them
  [ ! -d "$dir/lfs/objects" ] || return 0
  [ ! -f .gitattributes ] || while read -r l; do case $l in *filter=lfs*) return 0 ;; esac; done < .gitattributes
  [ "$name" = pre-push ] && git config --get lfs.storage > /dev/null
}
uses || exit 0
if ! command -v git-lfs > /dev/null 2>&1; then
  [ "$name" = pre-push ] && [ -d "$dir/lfs/objects" ] || exit 0
  echo "se: this repository uses Git LFS, and git-lfs is not there: its large files would stay here; remedy: install git-lfs, then push again" >&2
  exit 1
fi
if [ "$name" = pre-push ]; then printf '%s\n' "$refs" | git lfs pre-push "$@"; else git lfs "$name" "$@"; fi
