// faithful: a research spike. A Git remote whose objects and refs live only in the memory of a hub process, served
// with go-git's server over git's own pack protocol. "faithful hub <socket>" runs the hub. Linked as
// git-remote-memgit, it is the remote helper for "memgit::<socket>": it answers "connect" and pipes git's protocol to
// the hub. The hub adds one rule of its own: main takes no file with "broken" in it.
package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/go-git/go-git/v5/plumbing/protocol/packp"
	"github.com/go-git/go-git/v5/plumbing/transport"
	"github.com/go-git/go-git/v5/plumbing/transport/server"
	"github.com/go-git/go-git/v5/storage/memory"
)

func main() {
	if filepath.Base(os.Args[0]) == "git-remote-memgit" {
		if err := helper(os.Args[2]); err != nil {
			fmt.Fprintln(os.Stderr, "git-remote-memgit:", err)
			os.Exit(1)
		}
		return
	}
	if len(os.Args) == 3 && os.Args[1] == "hub" {
		if err := hub(os.Args[2]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	fmt.Fprintln(os.Stderr, "usage: faithful hub <socket>")
	os.Exit(2)
}

// helper answers git's "capabilities" and "connect <service>", then pipes the raw protocol to the hub.
func helper(sock string) error {
	in := bufio.NewReader(os.Stdin)
	for {
		line, err := in.ReadString('\n')
		if err != nil {
			return nil
		}
		line = strings.TrimSpace(line)
		switch {
		case line == "capabilities":
			fmt.Print("connect\n\n")
		case strings.HasPrefix(line, "connect "):
			c, err := net.Dial("unix", sock)
			if err != nil {
				return err
			}
			fmt.Fprintf(c, "%s\n", strings.TrimPrefix(line, "connect "))
			fmt.Print("\n") // connection established
			done := make(chan struct{})
			go func() { _, _ = io.Copy(os.Stdout, c); close(done) }()
			_, _ = io.Copy(c, in)
			_ = c.(*net.UnixConn).CloseWrite()
			<-done
			return nil
		case line == "":
			return nil
		default:
			fmt.Print("\n")
		}
	}
}

func hub(sock string) error {
	st := memory.NewStorage()
	if err := st.SetReference(plumbing.NewSymbolicReference(plumbing.HEAD, "refs/heads/main")); err != nil {
		return err
	}
	ep, err := transport.NewEndpoint("/hub")
	if err != nil {
		return err
	}
	srv := server.NewServer(server.MapLoader{ep.String(): st})
	_ = os.Remove(sock)
	l, err := net.Listen("unix", sock)
	if err != nil {
		return err
	}
	var mu sync.Mutex // one session at a time: the store has no transactions of its own
	for {
		c, err := l.Accept()
		if err != nil {
			return err
		}
		go func() {
			defer c.Close()
			r := bufio.NewReader(c)
			svc, _ := r.ReadString('\n')
			mu.Lock()
			defer mu.Unlock()
			var err error
			switch strings.TrimSpace(svc) {
			case "git-upload-pack":
				err = upload(srv, ep, r, c)
			case "git-receive-pack":
				err = receive(srv, ep, st, r, c)
			}
			if err != nil {
				fmt.Fprintln(os.Stderr, "hub:", err)
			}
		}()
	}
}

func upload(srv transport.Transport, ep *transport.Endpoint, r io.Reader, w io.Writer) error {
	s, err := srv.NewUploadPackSession(ep, nil)
	if err != nil {
		return err
	}
	ar, err := s.AdvertisedReferences()
	if err != nil {
		return err
	}
	if err := ar.Encode(w); err != nil {
		return err
	}
	req := packp.NewUploadPackRequest()
	if err := req.Decode(r); err != nil {
		return nil // the client wants nothing (up to date, or ls-remote)
	}
	resp, err := s.UploadPack(context.TODO(), req)
	if err != nil {
		return err
	}
	return resp.Encode(w)
}

// receive takes a push. After go-git stores it, the hub's gate reads the new main and puts main back when it fails.
func receive(srv transport.Transport, ep *transport.Endpoint, st *memory.Storage, r io.Reader, w io.Writer) error {
	s, err := srv.NewReceivePackSession(ep, nil)
	if err != nil {
		return err
	}
	ar, err := s.AdvertisedReferences()
	if err != nil {
		return err
	}
	if err := ar.Encode(w); err != nil {
		return err
	}
	req := packp.NewReferenceUpdateRequest()
	if err := req.Decode(r); err != nil {
		return nil
	}
	old := map[plumbing.ReferenceName]plumbing.Hash{}
	for _, c := range req.Commands {
		old[c.Name] = c.Old
	}
	rs, err := s.ReceivePack(context.TODO(), req)
	if rs != nil {
		for _, cs := range rs.CommandStatuses {
			if cs.Status != "ok" || cs.ReferenceName != "refs/heads/main" {
				continue
			}
			if why := gate(st, cs.ReferenceName); why != "" {
				_ = st.SetReference(plumbing.NewHashReference(cs.ReferenceName, old[cs.ReferenceName]))
				cs.Status = why
			}
		}
		if e := rs.Encode(w); e != nil {
			return e
		}
	}
	return err
}

// gate gives why the ref's tree fails the hub's check, or "".
func gate(st *memory.Storage, name plumbing.ReferenceName) string {
	ref, err := st.Reference(name)
	if err != nil {
		return ""
	}
	c, err := object.GetCommit(st, ref.Hash())
	if err != nil {
		return ""
	}
	t, err := c.Tree()
	if err != nil {
		return ""
	}
	why := ""
	_ = t.Files().ForEach(func(f *object.File) error {
		if s, e := f.Contents(); e == nil && strings.Contains(s, "broken") {
			why = "gate: check failed in " + f.Name + "; remedy: fix it, push again"
		}
		return nil
	})
	return why
}
