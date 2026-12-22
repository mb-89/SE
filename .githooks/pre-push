#!/bin/sh
# Git runs this before each push. It asks SE, which stops a push to the default branch or the release branch while an error
# is open. It holds no rule itself. Switched on in this clone by: se pre-push --on
# Off again: git config --unset core.hooksPath
if [ -n "$SE_PUSH" ]; then exit 0; fi # SE pushes, and has checked
if ! command -v se >/dev/null 2>&1; then
  echo "se: pre-push: SE is not installed; the push goes unchecked" >&2
  exit 0
fi
se pre-push "$1" --refs -
if [ $? -eq 2 ]; then exit 2; fi # a refusal; anything else is a fault of SE, which stops no push
exit 0
