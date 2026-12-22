// Package browser is the browser door (AT1.5 merge port): what SE gives the browser over HTTP on 127.0.0.1. It
// holds the protocol of a served page: the addresses the browser opens.
// Starting a server on a port stays the programs door's detached start; opening an address stays the Browser port
// of the pages module.
package browser

import (
	"fmt"
	"net/url"
)

// LiveLink is the address of the page name on obs-html's live server at port: the token opens the live view and
// the answers (PG1.2 D4).
func LiveLink(port int, name, token string) string {
	t := url.QueryEscape(token)
	return fmt.Sprintf("http://127.0.0.1:%d/%s.html?obs-live=%s&obs-answers=%s", port, name, t, t)
}
