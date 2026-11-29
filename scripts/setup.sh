#!/bin/sh
# Installs se's git hooks (public-safety check) into a repository: se itself by default, or the
# repository given as the first argument, such as a project SE works on; --copilot (opt-in) then
# installs SE for GitHub Copilot there. Every step is scripts/se_setup.py's, whose docstring owns them; this hands it every argument
# through .githooks/se-script, which finds uv or Python.
set -eu
exec "$(dirname "$0")/../.githooks/se-script" se_setup.py "$@"
