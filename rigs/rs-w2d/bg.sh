#!/bin/bash
# bg.sh script.py out : runs apart from the chat, as a person's shell would
cd /tmp/claude-0/s/696064399085/scratchpad/rs-w2d
(env -i PATH=/usr/bin:/bin HOME=/tmp setsid nohup python3 "$1" "${@:3}" > "$2" 2>&1; echo DONE >> "$2") </dev/null >/dev/null 2>&1 &
