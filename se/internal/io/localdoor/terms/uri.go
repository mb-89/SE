package terms

import (
	"net/url"
	"strings"
)

// The files of an editor: it names each by a URI (CK6.1).

// PathOf gives the path of a file URI, with slashes: file:///c%3A/work is c:/work, and file://host/share is //host/share.
// "" for a URI of no file, such as a document that has no name yet.
func PathOf(uri string) string {
	u, err := url.Parse(uri)
	if err != nil || u.Scheme != "file" {
		return ""
	}
	p := u.Path
	if u.Host != "" && u.Host != "localhost" {
		p = "//" + u.Host + p
	}
	if len(p) >= 3 && p[0] == '/' && p[2] == ':' && (p[1]|0x20) >= 'a' && (p[1]|0x20) <= 'z' {
		p = p[1:]
	}
	if len(p) > 1 {
		p = strings.TrimSuffix(p, "/")
	}
	return p
}

// URIOf gives the URI of the file p below the folder top.
func URIOf(top, p string) string {
	full := strings.TrimSuffix(top, "/") + "/" + p
	host := ""
	if rest, ok := strings.CutPrefix(full, "//"); ok {
		host, full, _ = strings.Cut(rest, "/")
	}
	parts := strings.Split(strings.TrimPrefix(full, "/"), "/")
	for i, s := range parts {
		parts[i] = strings.ReplaceAll(url.PathEscape(s), ":", "%3A")
	}
	return "file://" + host + "/" + strings.Join(parts, "/")
}

// LSPCapabilities are what SE's language server can do: it takes the whole text at each change, and offers values.
const LSPCapabilities = `{"textDocumentSync":{"openClose":true,"change":1,"save":true},"completionProvider":{"triggerCharacters":[" ","/",".","["]}}`
