package main

import (
	"gohook/needs"

	"golang.org/x/tools/go/analysis/unitchecker"
)

func main() { unitchecker.Main(needs.Analyzer) }
