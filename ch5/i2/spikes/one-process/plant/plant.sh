#!/bin/sh
# plant.sh <se folder of a copy of the sources> <output folder>: builds se with the faults planted in the guard
# (today in the hub process) and in sedoc (today in the module host).
set -e
here=$(cd "$(dirname "$0")" && pwd)
for p in guard sedoc; do sed "s/PKG/$p/" "$here/plant.go.txt" > "$1/internal/$p/plant.go"; done
sed -i 's/^	\/\/ The hub checks the ask against contracts.cue before this.*/	plant(fmt.Sprint(a.Args))/' "$1/internal/guard/verdict.go"
sed -i 's/^			a, err := fn(r)$/			plant(fmt.Sprint(r.Args)); a, err := fn(r)/' "$1/internal/sedoc/service.go"
grep -q 'plant(' "$1/internal/guard/verdict.go" && grep -q 'plant(' "$1/internal/sedoc/service.go"
grep -q '^	"fmt"' "$1/internal/sedoc/service.go" || sed -i '0,/^import (/s//import (\n	"fmt"/' "$1/internal/sedoc/service.go"
cd "$1" && go build -buildvcs=false -o "$2/" ./cmd/se ./cmd/se-hook
