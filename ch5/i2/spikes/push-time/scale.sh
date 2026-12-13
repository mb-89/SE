#!/bin/bash
# Builds the scaled test load: the module se/ copied 10 times into one module, 240 Go packages.
# Usage: scale.sh <repository root> <target dir>
set -eu
root=$1; out=$2
rm -rf "$out"; mkdir -p "$out"; cp "$root/se/go.mod" "$root/se/go.sum" "$root/RUNME" "$root/RUNME.ps1" "$out/"
for i in $(seq -w 1 10); do
  mkdir -p "$out/c$i"; cp -r "$root/se/cmd" "$root/se/internal" "$root/se/tests" "$out/c$i/"
  find "$out/c$i" -name '*.go' -exec sed -i "s#\"se/internal/#\"se/c$i/internal/#g; s#\"se/tests/#\"se/c$i/tests/#g; s#\"se/cmd/#\"se/c$i/cmd/#g; s#\"se/internal\"#\"se/c$i/internal\"#g; s#\"se/tests\"#\"se/c$i/tests\"#g" {} +
done
