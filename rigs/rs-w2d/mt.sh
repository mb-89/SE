cd /tmp/claude-0/s/696064399085/scratchpad/rs-w2d/new
env -u CLAUDECODE HOME=$PWD/../mh XDG_RUNTIME_DIR=$PWD/../mh/run GOCACHE=$(HOME=/root go env GOCACHE) GOMODCACHE=$(HOME=/root go env GOMODCACHE) PATH=/tmp/claude-0/s/696064399085/scratchpad/rs-w2d/mh/.se/bin:$PATH timeout ${T:-540} se test "$@" 2>&1
