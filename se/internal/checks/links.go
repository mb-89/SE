package checks

import (
	"fmt"
	"path"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"se/internal/checks/prose"
	"se/internal/checks/store"
	sio "se/internal/io"
	"se/internal/vc"
)

// link is a Markdown inline link or image: [text](target "title"), or [text](<a target with spaces>).
var link = regexp.MustCompile(`!?\[[^\]]*\]\(\s*(?:<([^<>]*)>|((?:[^()<>\s]|\([^()\s]*\))+))(?:\s+"[^"]*")?\s*\)`)

// percentCode is one byte of a name, as a link may write it: %20 for a space.
var percentCode = regexp.MustCompile(`%[0-9A-Fa-f]{2}`)

// brokenLinks is chk-030 (C05, IF3): each link of the Markdown file p to a file of the repository that is not there.
// A link with a scheme (https:, mailto:) or to an anchor of the same file is not read; an anchor is cut off. A target
// names a file as it is written, or with its percent codes decoded. A docs site
// has addresses of its own: a page with no ending, or a place from the top of the site (elsewhere). A page that says how
// its site shows it (vc.SitePage) names a file from the top of the site too, which is one of the folders above it, and any
// other address there; only the site can tell a dead address.
func brokenLinks(x sio.IO, t *checkRun, p string, b []byte) []store.Finding {
	var out []store.Finding
	site := vc.SitePage(b)
	lines, _ := prose.Codeless(b, false)
	for i, l := range lines {
		for _, m := range link.FindAllStringSubmatch(l, -1) {
			target := m[1] + m[2]
			if i := strings.IndexAny(target, "#?"); i >= 0 { // an anchor, or what a server gets
				target = target[:i]
			}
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
				t.Rests.Links = append(t.Rests.Links, to)
				if found = exists(x.Files, to) || isDir(x.Files, to) || elsewhere(x.Files, n); found {
					break
				}
				for _, e := range []string{".md", ".mdx"} {
					if page(target) {
						break
					}
					t.Rests.Links = append(t.Rests.Links, to+e)
					found = found || exists(x.Files, to+e)
				}
				if found {
					break
				}
			}
			if site && !found {
				found = !page(target) || above(x.Files, t, p, target)
			}
			if !found {
				out = append(out, store.Finding{Line: i + 1, Cause: fmt.Sprintf("the link %s does not resolve: no %s", m[1]+m[2], to),
					Remedy: "fix the link, or add " + to})
			}
		}
	}
	return out
}

// elsewhere says whether the target counts from the top of a site, not of the repository: it starts with a folder that the
// repository does not have.
func elsewhere(f sio.Files, target string) bool {
	first, _, deep := strings.Cut(strings.Trim(target, "/"), "/")
	return strings.HasPrefix(target, "/") && !page(target) && (deep || path.Ext(first) == "") && !isDir(f, first)
}

// page says whether the target is a page by its ending.
func page(target string) bool { return path.Ext(target) == ".md" || path.Ext(target) == ".mdx" }

// above says whether a folder above p holds the target.
func above(f sio.Files, t *checkRun, p, target string) bool {
	for dir := path.Dir(p); ; dir = path.Dir(dir) {
		to := path.Join(dir, target)
		t.Rests.Links = append(t.Rests.Links, to)
		if exists(f, to) {
			return true
		}
		if dir == "." || dir == "/" {
			return false
		}
	}
}

// isDir says whether the folder p holds files.
func isDir(f sio.Files, p string) bool {
	names, err := f.List(p)
	return err == nil && len(names) > 0
}
