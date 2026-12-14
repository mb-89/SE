package checks

import (
	"fmt"
	"path"
	"regexp"
	"strings"

	"slices"
)

// link is a Markdown inline link or image: [text](target "title").
var link = regexp.MustCompile(`!?\[[^\]]*\]\(\s*<?([^)\s>]+)>?(?:\s+"[^"]*")?\s*\)`)

// brokenLinks is doc-001 (C05, IF3): each link of the Markdown file p to a file of the repository that is not there.
// A link with a scheme (https:, mailto:) or to an anchor of the same file is not read; an anchor is cut off.
func brokenLinks(c Ctx, d Doc) []Hit {
	var out []Hit
	p := d.Path
	for i, l := range strings.Split(string(d.Data), "\n") {
		for _, m := range link.FindAllStringSubmatch(l, -1) {
			target, _, _ := strings.Cut(m[1], "#")
			if target == "" || strings.Contains(target, ":") {
				continue
			}
			to := path.Join(path.Dir(p), target)
			if strings.HasPrefix(target, "/") {
				to = strings.TrimPrefix(path.Clean(target), "/")
			}
			if there(c.View, to) {
				continue
			}
			out = append(out, Hit{Line: i + 1, Cause: fmt.Sprintf("the link %s does not resolve: no %s", m[1], to),
				Remedy: "fix the link, or add " + to})
		}
	}
	return out
}

// there says whether the view holds the file p, or a folder p with files.
func there(v View, p string) bool {
	if _, err := v.Read(p); err == nil {
		return true
	}
	ps, err := v.Paths()
	if err != nil {
		return false
	}
	i, _ := slices.BinarySearch(ps, p+"/")
	return i < len(ps) && strings.HasPrefix(ps[i], p+"/")
}
