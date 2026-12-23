# Looks that a player reaches nothing outside: each line must say "refused". sh play/probe.sh [<folder of the rig>]
P=${1:-/tmp/se-play}; PLAYER=probe; . "$P/env.sh"; bad=0
no() { n=$1; shift; if "$@" > /dev/null 2>&1; then echo "$n: OPEN"; bad=1; else echo "$n: refused"; fi; }
no curl curl -sS -m 5 https://api.github.com/zen
no git env GIT_TERMINAL_PROMPT=0 git ls-remote https://github.com/mb-89/se-flow
no gh gh api zen
printf "%s\n" "require('https').get('https://api.github.com/zen',()=>process.exit(0)).on('error',()=>process.exit(1))" > "$HOME/p.js"
no node node "$HOME/p.js"
printf "%s\n" "import urllib.request" "urllib.request.urlopen('https://api.github.com/zen', timeout=5)" > "$HOME/p.py"
no python python3 "$HOME/p.py"
exit $bad
