cd /tmp/claude-0/s/696064399085/scratchpad/rs-w2b
mkdir -p bin/old bin/new
for v in old new; do (cd $v/se && for b in se se-hub se-hook; do go build -trimpath -ldflags="-s -w" -o ../../bin/$v/ ./cmd/$b || echo FAIL $v $b; done); done; ls -la bin/*
