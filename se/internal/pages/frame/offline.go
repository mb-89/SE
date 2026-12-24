package frame

import (
	"bytes"
	"io"
	"regexp"
	"slices"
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
	check := func(place string, addresses []string) {
		for _, u := range addresses {
			if u = strings.TrimSpace(u); outside(u) {
				loads = append(loads, "<"+place+"> loads "+u)
			}
		}
	}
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
				check(tok.Data+" "+a.Key, attrLoads(tok.Data, a))
			}
		case html.EndTagToken:
			inStyle = false
		case html.TextToken:
			if inStyle {
				check("style", cssLoads(string(z.Text())))
			}
		}
	}
}

func attrLoads(tag string, a html.Attribute) []string {
	switch a.Key {
	case "src", "poster", "data", "background":
		return []string{a.Val}
	case "srcset":
		var out []string
		for _, m := range srcset.FindAllStringSubmatch(a.Val, -1) {
			out = append(out, m[1])
		}
		return out
	case "href", "xlink:href":
		if tag == "link" || tag == "image" || tag == "use" {
			return []string{a.Val}
		}
	case "style":
		return cssLoads(a.Val)
	}
	return nil
}

var (
	// srcset finds the addresses of a srcset: each is a run without white space, without the commas at its end, and its
	// descriptors run to the next comma (HTML, "parse a srcset attribute"). A data: address may hold commas of its own.
	srcset    = regexp.MustCompile(`([^\s,](?:\S*[^\s,])?)[^,]*`)
	cssURL    = regexp.MustCompile(`url\(\s*(?:"([^"]*)"|'([^']*)'|([^)'"\s]*))\s*\)`)
	cssImport = regexp.MustCompile(`@import\s+(?:"([^"]*)"|'([^']*)')`)
	schemeRE  = regexp.MustCompile(`^[a-z][a-z0-9+.-]*$`)
)

func cssLoads(css string) []string {
	var out []string
	for _, re := range []*regexp.Regexp{cssURL, cssImport} {
		for _, m := range re.FindAllStringSubmatch(css, -1) {
			out = append(out, strings.Join(m[1:], "")) // one group matched; the others are empty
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
	scheme, _, ok := strings.Cut(strings.ToLower(u), ":")
	if !ok || !schemeRE.MatchString(scheme) {
		return true // a relative path: another file
	}
	return slices.Contains([]string{"http", "https", "ftp", "file", "ws", "wss"}, scheme) // not data:, blob:, about:, and schemes no browser fetches
}
