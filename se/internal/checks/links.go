package checks

import (
	"fmt"
	"path"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	sio "se/internal/io"
)

// link is a Markdown inline link or image: [text](target "title"), or [text](<a target with spaces>).
var link = regexp.MustCompile(`!?\[[^\]]*\]\(\s*(?:<([^<>]*)>|((?:[^()<>\s]|\([^()\s]*\))+))(?:\s+"[^"]*")?\s*\)`)

// percentCode is one byte of a name, as a link may write it: %20 for a space.
var percentCode = regexp.MustCompile(`%[0-9A-Fa-f]{2}`)

// brokenLinks is doc-001 (C05, IF3): each link of the Markdown file p to a file of the repository that is not there.
// A link with a scheme (https:, mailto:) or to an anchor of the same file is not read; an anchor is cut off. A target
// names a file as it is written, or with its percent codes decoded.
func brokenLinks(x sio.IO, t *checkRun, p string, b []byte) []Finding {
	var out []Finding
	lines, _ := codeless(b, false)
	for i, l := range lines {
		for _, m := range link.FindAllStringSubmatch(l, -1) {
			target, _, _ := strings.Cut(m[1]+m[2], "#")
			if target == "" || strings.Contains(target, ":") {
				continue
			}
			names := []string{target}
			plain := percentCode.ReplaceAllStringFunc(target, func(c string) string {
				n, _ := strconv.ParseUint(c[1:], 16, 8)
				return string([]byte{byte(n)})
			})
			if plain != target && utf8.ValidString(plain) {
				names = append(names, plain)
			}
			to, found := "", false
			for _, n := range names {
				if to = path.Join(path.Dir(p), n); strings.HasPrefix(n, "/") {
					to = strings.TrimPrefix(path.Clean(n), "/")
				}
				t.rests.links = append(t.rests.links, to)
				if found = exists(x.Files, to) || isDir(x.Files, to); found {
					break
				}
			}
			if !found {
				out = append(out, Finding{Line: i + 1, Cause: fmt.Sprintf("the link %s does not resolve: no %s", m[1]+m[2], to),
					Remedy: "fix the link, or add " + to})
			}
		}
	}
	return out
}

// isDir says whether the folder p holds files.
func isDir(f sio.Files, p string) bool {
	names, err := f.List(p)
	return err == nil && len(names) > 0
}
