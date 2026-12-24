cd /tmp/claude-0/s/696064399085/scratchpad/r-cn/se
for b in se se-hub se-hook; do CGO_ENABLED=1 nice go build -race -trimpath -ldflags='-s -w' -o /tmp/claude-0/s/696064399085/scratchpad/rs-w2b/bin/race/ ./cmd/$b; done; echo DONE
