package data

import (
	"fmt"
	"net/url"
	"path"

	"se/internal/pages/frame"
)

// Server is a running page server: its port on 127.0.0.1 and its token.
type Server struct {
	Port  int
	Token string
}

// Servers is the programs module's detached start of a page server (D4, D8).
type Servers interface {
	// StartVault starts `obs-html serve --live manifest` and gives its server.
	StartVault(manifest string) (Server, error)
	// StartFile starts SE's file server for one file on port, with token.
	StartFile(port int, token, file string) (Server, error)
	// Alive says whether the server answers.
	Alive(s Server) bool
}

// Sidecar is the private state of Pages in one workspace, in the hub's memory (DEC-U46). For the cockpit, one per
// machine, the key is machine-wide.
type Sidecar interface {
	Get(key string) (Server, bool)
	Put(key string, s Server) error
}

// Claims is the workspace's claim on a resource; at zero claims the hub stops it (DEC-U46).
type Claims interface{ Claim(resource string) error }

// Browser is the browser door: it opens an address in the default browser of the machine (D6).
type Browser interface{ Open(url string) error }

// OpenDoors are what pages/open reaches through the hub.
type OpenDoors struct {
	Servers     Servers
	Sidecar     Sidecar
	Claims      Claims
	Browser     Browser
	WriteVault  func(dir string, files map[string]string) error // the declared output into the state folder (D3)
	State       string                                          // the state folder
	Cloud       bool                                            // SE runs in a cloud session (D6)
	CockpitPort int                                             // the fixed port of the cockpit, from SE's settings (D8)
	Token       func() string                                   // a new random token
}

// CloudLine is the answer of pages/open in a cloud session (D6).
const CloudLine = "SE runs in a cloud session and cannot open a browser on your machine; open SE on your machine for its pages"

// Opened is the answer of pages/open: the text and the served address.
type Opened struct{ Text, Link string }

// Open serves the page name and opens it in the browser (D1 to D8). A running server is reused; a dead one is
// started again.
func Open(l *List, d OpenDoors, ask Ask, name string) (Opened, error) {
	p, ok := l.Get(name)
	if !ok {
		return Opened{}, l.unknown(name)
	}
	if d.Cloud {
		return Opened{Text: CloudLine}, nil
	}
	var link string
	switch p.Kind {
	case File:
		key := "page:" + name // one server per machine at a fixed port, so the address stays (D8)
		s, err := running(d, key, func() (Server, error) { return d.Servers.StartFile(d.CockpitPort, d.Token(), p.File) })
		if err != nil {
			return Opened{}, err
		}
		if err := d.Claims.Claim(key); err != nil {
			return Opened{}, err
		}
		link = fmt.Sprintf("http://127.0.0.1:%d/%s.html?se-page=%s", s.Port, name, url.QueryEscape(s.Token))
	default:
		content, err := p.Content(ask)
		if err != nil {
			return Opened{}, err
		}
		files, err := frame.Vault(content)
		if err != nil {
			return Opened{}, err
		}
		dir := path.Join(d.State, "pages", ask.Workspace, name)
		if err := d.WriteVault(dir, files); err != nil {
			return Opened{}, err
		}
		key := "page:" + ask.Workspace + ":" + name
		s, err := running(d, key, func() (Server, error) { return d.Servers.StartVault(path.Join(dir, "manifest.md")) })
		if err != nil {
			return Opened{}, err
		}
		if err := d.Claims.Claim(key); err != nil {
			return Opened{}, err
		}
		t := url.QueryEscape(s.Token)
		link = fmt.Sprintf("http://127.0.0.1:%d/%s.html?obs-live=%s&obs-answers=%s", s.Port, name, t, t)
	}
	if err := d.Browser.Open(link); err != nil {
		return Opened{}, err
	}
	return Opened{Text: "opened " + name, Link: link}, nil
}

// running gives the server of key from the sidecar while it answers; else it starts one and keeps it (D4).
func running(d OpenDoors, key string, start func() (Server, error)) (Server, error) {
	if s, ok := d.Sidecar.Get(key); ok && d.Servers.Alive(s) {
		return s, nil
	}
	s, err := start()
	if err != nil {
		return Server{}, err
	}
	return s, d.Sidecar.Put(key, s)
}
