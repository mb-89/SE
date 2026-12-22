package checks

import (
	"fmt"
	"path"
	"regexp"
	"strings"

	sio "se/internal/io"
)

// link is a Markdown inline link or image: [text](target "title").
var link = regexp.MustCompile(`!?\[[^\]]*\]\(\s*<?([^)\s>]+)>?(?:\s+"[^"]*")?\s*\)`)

// brokenLinks is doc-001 (C05, IF3): each link of the Markdown file p to a file of the repository that is not there.
// A link with a scheme (https:, mailto:) or to an anchor of the same file is not read; an anchor is cut off.
func brokenLinks(x sio.IO, t *checkRun, p string, b []byte) []Finding {
	var out []Finding
	for i, l := range strings.Split(string(b), "\n") {
		for _, m := range link.FindAllStringSubmatch(l, -1) {
			target, _, _ := strings.Cut(m[1], "#")
			if target == "" || strings.Contains(target, ":") {
				continue
			}
			to := path.Join(path.Dir(p), target)
			if strings.HasPrefix(target, "/") {
				to = strings.TrimPrefix(path.Clean(target), "/")
			}
			t.rests.links = append(t.rests.links, to)
			if exists(x.Files, to) || isDir(x.Files, to) {
				continue
			}
			out = append(out, Finding{Line: i + 1, Cause: fmt.Sprintf("the link %s does not resolve: no %s", m[1], to),
				Remedy: "fix the link, or add " + to})
		}
	}
	return out
}

// isDir says whether the folder p holds files.
func isDir(f sio.Files, p string) bool {
	names, err := f.List(p)
	return err == nil && len(names) > 0
}
