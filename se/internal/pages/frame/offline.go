package frame

import (
	"bytes"
	"io"
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

// Offline gives each load of the page from outside its file (F6): a src, srcset, poster or data attribute, a link's
// href, an SVG image's or use's href, and a CSS url() or @import in a style element or attribute, that names a
// network address or another file. A link a reader clicks is no load; nor is a data:, blob: or #fragment address.
// Script text is code, not markup, and is not read.
func Offline(page []byte) []string {
	var loads []string
	z := html.NewTokenizer(bytes.NewReader(page))
	inStyle := false
	for {
		switch z.Next() {
		case html.ErrorToken:
			if z.Err() == io.EOF {
				return loads
			}
			return append(loads, "the page is no readable HTML: "+z.Err().Error())
		case html.StartTagToken, html.SelfClosingTagToken:
			tok := z.Token()
			inStyle = tok.Data == "style"
			for _, a := range tok.Attr {
				for _, u := range attrLoads(tok.Data, a) {
					if outside(u) {
						loads = append(loads, "<"+tok.Data+" "+a.Key+"> loads "+u)
					}
				}
			}
		case html.EndTagToken:
			inStyle = false
		case html.TextToken:
			if inStyle {
				for _, u := range cssLoads(string(z.Text())) {
					if outside(u) {
						loads = append(loads, "<style> loads "+u)
					}
				}
			}
		}
	}
}

func attrLoads(tag string, a html.Attribute) []string {
	switch a.Key {
	case "src", "poster", "data", "background":
		return []string{strings.TrimSpace(a.Val)}
	case "srcset":
		return srcset(a.Val)
	case "href", "xlink:href":
		if tag == "link" || tag == "image" || tag == "use" {
			return []string{strings.TrimSpace(a.Val)}
		}
	case "style":
		return cssLoads(a.Val)
	}
	return nil
}

// srcset gives the addresses of a srcset: each is a run without white space, and its descriptors run to the next
// comma (HTML, "parse a srcset attribute"). A data: address may hold commas of its own.
func srcset(v string) []string {
	var out []string
	for {
		v = strings.TrimLeft(v, " \t\n\r\f,")
		if v == "" {
			return out
		}
		end := strings.IndexAny(v, " \t\n\r\f")
		if end < 0 {
			end = len(v)
		}
		u := v[:end]
		v = v[end:]
		if trimmed := strings.TrimRight(u, ","); trimmed != u {
			out = append(out, trimmed) // no descriptors: the comma ends the candidate
			continue
		}
		out = append(out, u)
		if i := strings.IndexByte(v, ','); i >= 0 {
			v = v[i+1:]
		} else {
			v = ""
		}
	}
}

var (
	cssURL    = regexp.MustCompile(`url\(\s*(?:"([^"]*)"|'([^']*)'|([^)'"\s]*))\s*\)`)
	cssImport = regexp.MustCompile(`@import\s+(?:"([^"]*)"|'([^']*)')`)
	schemeRE  = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*$`)
)

func cssLoads(css string) []string {
	var out []string
	for _, re := range []*regexp.Regexp{cssURL, cssImport} {
		for _, m := range re.FindAllStringSubmatch(css, -1) {
			out = append(out, strings.TrimSpace(strings.Join(m[1:], ""))) // one group matched; the others are empty
		}
	}
	return out
}

// outside says whether an address leaves the file: a network scheme, a scheme-relative address, or a path to
// another file. An empty address, a #fragment and the schemes that a browser resolves inside the page are not.
func outside(u string) bool {
	if u == "" || strings.HasPrefix(u, "#") {
		return false
	}
	if strings.HasPrefix(u, "//") {
		return true
	}
	scheme, _, ok := strings.Cut(u, ":")
	if ok && schemeRE.MatchString(scheme) {
		switch strings.ToLower(scheme) {
		case "http", "https", "ftp", "file", "ws", "wss":
			return true
		}
		return false // data:, blob:, about:, and schemes no browser fetches
	}
	return true // a relative path: another file
}
