#!/bin/bash
# Bootstrap F38 check for chapter 8 landings: blockscan.sh SE-ROOT (the `se` folder of the tree to check).
here="$(cd "$(dirname "$0")" && pwd)"
cd "$here/blockscan" && go run . "$here/../ch6/contracts.json" "$1"
