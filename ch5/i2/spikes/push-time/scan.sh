#!/bin/sh
# Emulates the start scan of a managed machine: wait SCAN_MS milliseconds, then run the program (go -toolexec, -exec).
sleep "$(awk "BEGIN{print ${SCAN_MS:-100}/1000}")"
exec "$@"
