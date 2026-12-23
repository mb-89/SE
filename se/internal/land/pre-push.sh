#!/bin/sh
# Git runs this before each push. It asks SE, which stops a push to the default branch or the release branch while an error
# is open, and a push of private data to a public host. It holds no rule itself. Switched on in this clone by: se pre-push --on
# Off again: git config --unset core.hooksPath
if [ -n "$SE_PUSH" ]; then exit 0; fi # SE pushes, and has checked
unchecked() {
  echo "se: pre-push: $1; the push goes unchecked" >&2
  exit 0
}
command -v se >/dev/null 2>&1 || unchecked "SE is not installed (https://github.com/mb-89/SE)"
se pre-push -h </dev/null >/dev/null 2>&1 || unchecked "the installed SE is older than this hook (RUNME setup install)"
se pre-push "$1" --refs -
case $? in
0) exit 0 ;;
2) exit 2 ;; # a refusal, the only answer that stops a push
*) unchecked "SE failed" ;;
esac
