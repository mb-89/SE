#!/bin/sh
# Builds the SE concept book: the generator, then obs with the obs-html adapter.
# Needs Python 3 and obs (set OBS to its folder; default: an obs clone beside this repository).
# book/gen.py is a throw-away generator for this iteration; the next iteration ports it to se.
set -eu
book="$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)"
obs="${OBS:-$book/../../obs}"
[ -x "$obs/RUNME.sh" ] || { echo "build.sh: no obs in $obs; remedy: clone https://github.com/mb-89/obs there, or set OBS" >&2; exit 2; }
python3 "$book/gen.py"
# obs refuses a destination inside the vault (book/), so the HTML goes to book-out/ at the repository root.
mkdir -p "$book/../book-out"
"$obs/RUNME.sh" --source "$book/manifest.md" --adapter obs-html --destination "$book/../book-out/se-book.html"
