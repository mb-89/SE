package keep

import (
	"path"
	"slices"
	"strings"
)

// IsScript says whether the ending of the file name p is that of a script.
func IsScript(p string) bool {
	return slices.Contains(strings.Fields(".py .sh .bash .zsh .ps1 .js .mjs .cjs .ts .rb .pl .php .lua .go .r .jl .sql .awk .jq .bat .cmd"),
		strings.ToLower(path.Ext(strings.ReplaceAll(p, `\`, "/"))))
}
