#!/bin/sh
# Build stripped binaries, print sizes, run the bench. Output: results/.
set -e
mkdir -p bin results
for c in hub mod mod2 client bench bench2; do go build -ldflags="-s -w" -o bin/$c ./cmd/$c; done
for c in hub mod mod2 client; do GOOS=windows go build -ldflags="-s -w" -o bin/$c.exe ./cmd/$c; done
ls -l bin | awk 'NR>1 {printf "%s %.2f MB\n", $9, $5/1048576}' > results/sizes.txt
./bin/bench -bin bin
./bin/bench2 -bin bin
(cd index-share && go build -o ../bin/index-share . && ../bin/index-share -dir "${TMPDIR:-/tmp}/index-share")
