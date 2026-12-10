// memremote: a research spike. A Git remote whose state lives only in the memory of a hub process.
// "memremote hub <socket>" runs the hub. Linked as git-remote-mem, it is the remote helper git starts for a
// "mem::<socket>" URL: it speaks git's remote-helper protocol (import and export, fast-import streams) and asks
// the hub over net/rpc. Nothing of the remote is a file.
package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"net/rpc"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// Snap is a ref's state: its files and the message of its last change.
type Snap struct {
	Files map[string]string
	Msg   string
	Seq   int
}

type PushArgs struct {
	Ref  string
	Snap Snap
}

type Hub struct {
	mu       sync.Mutex
	refs     map[string]Snap
	refusals []string
	seq      int
}

// List gives the ref names, the computed ones included.
func (h *Hub) List(_ int, out *[]string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	for r := range h.refs {
		*out = append(*out, r)
	}
	*out = append(*out, "refs/heads/findings") // computed on each read, never stored
	sort.Strings(*out)
	return nil
}

// Get gives a ref's state. refs/heads/findings is computed from the hub's memory when it is read.
func (h *Hub) Get(ref string, out *Snap) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if ref == "refs/heads/findings" {
		text := fmt.Sprintf("%d refused pushes\n", len(h.refusals))
		for _, r := range h.refusals {
			text += r + "\n"
		}
		*out = Snap{Files: map[string]string{"open.txt": text}, Msg: "findings, computed by the hub", Seq: len(h.refusals)}
		return nil
	}
	s, ok := h.refs[ref]
	if !ok {
		return fmt.Errorf("no ref %s", ref)
	}
	*out = s
	return nil
}

// Push applies a ref's new state, or refuses it with the cause (an empty reply is ok). The hub's rules: a claim
// is created once; main takes no file with "broken" in it.
func (h *Hub) Push(a PushArgs, reply *string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if strings.HasPrefix(a.Ref, "refs/heads/se-claims/") {
		if old, ok := h.refs[a.Ref]; ok {
			*reply = "claimed already: " + strings.TrimSpace(old.Msg)
			h.refusals = append(h.refusals, a.Ref+": "+*reply)
			return nil
		}
	}
	if a.Ref == "refs/heads/main" {
		for p, c := range a.Snap.Files {
			if strings.Contains(c, "broken") {
				*reply = "gate: check failed in " + p + "; remedy: fix it, push again"
				h.refusals = append(h.refusals, a.Ref+": "+*reply)
				return nil
			}
		}
	}
	h.seq++
	a.Snap.Seq = h.seq
	h.refs[a.Ref] = a.Snap
	return nil
}

func main() {
	if filepath.Base(os.Args[0]) == "git-remote-mem" {
		if err := helper(os.Args[2]); err != nil {
			fmt.Fprintln(os.Stderr, "git-remote-mem:", err)
			os.Exit(1)
		}
		return
	}
	if len(os.Args) == 3 && os.Args[1] == "hub" {
		h := &Hub{refs: map[string]Snap{"refs/heads/main": {Files: map[string]string{"README.md": "Kept in memory.\n"}, Msg: "start", Seq: 0}}}
		_ = rpc.Register(h)
		_ = os.Remove(os.Args[2])
		l, err := net.Listen("unix", os.Args[2])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		rpc.Accept(l)
	}
	fmt.Fprintln(os.Stderr, "usage: memremote hub <socket>")
	os.Exit(2)
}

// helper speaks git's remote-helper protocol on stdin and stdout (gitremote-helpers(7)).
func helper(sock string) error {
	c, err := rpc.Dial("unix", sock)
	if err != nil {
		return err
	}
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	const private = "refs/mem/"
	for {
		line, err := in.ReadString('\n')
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		line = strings.TrimRight(line, "\n")
		switch {
		case line == "":
			return nil
		case line == "capabilities":
			fmt.Fprint(out, "import\nexport\nrefspec refs/heads/*:"+private+"heads/*\n\n")
		case strings.HasPrefix(line, "option "):
			fmt.Fprint(out, "unsupported\n")
		case line == "list" || line == "list for-push":
			var refs []string
			if err := c.Call("Hub.List", 0, &refs); err != nil {
				return err
			}
			for _, r := range refs {
				fmt.Fprintf(out, "? %s\n", r)
			}
			fmt.Fprint(out, "@refs/heads/main HEAD\n\n")
		case strings.HasPrefix(line, "import "):
			refs := []string{strings.TrimPrefix(line, "import ")}
			for { // a batch of import lines ends with a blank line
				l, _ := in.ReadString('\n')
				l = strings.TrimRight(l, "\n")
				if l == "" {
					break
				}
				refs = append(refs, strings.TrimPrefix(l, "import "))
			}
			fmt.Fprint(out, "feature done\n")
			for _, r := range refs {
				var s Snap
				if err := c.Call("Hub.Get", r, &s); err != nil {
					return err
				}
				target := private + strings.TrimPrefix(r, "refs/")
				have, ok := local(target)
				if ok && same(have, s.Files) { // the clone has this state already (its own push): keep its commit
					fmt.Fprintf(out, "reset %s\nfrom %s^0\n\n", target, target)
					continue
				}
				fmt.Fprintf(out, "commit %s\ncommitter hub <hub@memory> %d +0000\ndata %d\n%s\n", target, s.Seq, len(s.Msg), s.Msg)
				if ok {
					fmt.Fprintf(out, "from %s^0\n", target)
				}
				fmt.Fprint(out, "deleteall\n")
				paths := make([]string, 0, len(s.Files))
				for p := range s.Files {
					paths = append(paths, p)
				}
				sort.Strings(paths)
				for _, p := range paths {
					fmt.Fprintf(out, "M 100644 inline %s\ndata %d\n%s\n", p, len(s.Files[p]), s.Files[p])
				}
				fmt.Fprint(out, "\n")
			}
			fmt.Fprint(out, "done\n")
			if err := out.Flush(); err != nil {
				return err
			}
		case line == "export":
			if err := export(c, in, out); err != nil {
				return err
			}
		default:
			return fmt.Errorf("unknown command %q", line)
		}
		if err := out.Flush(); err != nil {
			return err
		}
	}
}

// export reads git's fast-export stream of a push, builds each ref's new state from the hub's current one, and
// gives the hub's answer per ref: "ok <ref>" or "error <ref> <cause>".
func export(c *rpc.Client, in *bufio.Reader, out *bufio.Writer) error {
	blobs := map[string]string{}
	commits := map[string]Snap{}
	var order []string
	updates := map[string]Snap{}
	var cur *Snap
	var curRef, curMark string
	data := func(header string) (string, error) {
		n, err := strconv.Atoi(strings.TrimPrefix(header, "data "))
		if err != nil {
			return "", err
		}
		b := make([]byte, n)
		if _, err := io.ReadFull(in, b); err != nil {
			return "", err
		}
		return string(b), nil
	}
	finish := func() {
		if cur != nil {
			if curMark != "" {
				commits[curMark] = *cur
			}
			if _, seen := updates[curRef]; !seen {
				order = append(order, curRef)
			}
			updates[curRef] = *cur
			cur = nil
		}
	}
	base := func(ref string) Snap {
		var s Snap
		if c.Call("Hub.Get", ref, &s) != nil || s.Files == nil {
			s = Snap{Files: map[string]string{}}
		}
		files := map[string]string{}
		for k, v := range s.Files {
			files[k] = v
		}
		return Snap{Files: files}
	}
	var lastMark string
	for {
		line, err := in.ReadString('\n')
		if err != nil {
			return err
		}
		line = strings.TrimRight(line, "\n")
		switch {
		case line == "done":
			finish()
			for _, r := range order {
				var reply string
				if err := c.Call("Hub.Push", PushArgs{Ref: r, Snap: updates[r]}, &reply); err != nil {
					return err
				}
				if reply == "" {
					fmt.Fprintf(out, "ok %s\n", r)
				} else {
					fmt.Fprintf(out, "error %s %s\n", r, reply)
				}
			}
			fmt.Fprint(out, "\n")
			return nil
		case line == "" || strings.HasPrefix(line, "feature ") || strings.HasPrefix(line, "author ") ||
			strings.HasPrefix(line, "committer ") || strings.HasPrefix(line, "merge "):
		case line == "blob":
			finish()
			lastMark = ""
		case strings.HasPrefix(line, "mark "):
			if cur != nil {
				curMark = strings.TrimPrefix(line, "mark ")
			} else {
				lastMark = strings.TrimPrefix(line, "mark ")
			}
		case strings.HasPrefix(line, "data "):
			d, err := data(line)
			if err != nil {
				return err
			}
			if cur != nil {
				cur.Msg = d
			} else if lastMark != "" {
				blobs[lastMark] = d
			}
		case strings.HasPrefix(line, "commit ") || strings.HasPrefix(line, "reset "):
			finish()
			curRef = strings.Fields(line)[1]
			curMark = ""
			s := base(curRef)
			cur = &s
		case strings.HasPrefix(line, "from "):
			if s, ok := commits[strings.TrimPrefix(line, "from ")]; ok && cur != nil {
				files := map[string]string{}
				for k, v := range s.Files {
					files[k] = v
				}
				cur.Files, cur.Msg = files, s.Msg
			}
		case line == "deleteall":
			cur.Files = map[string]string{}
		case strings.HasPrefix(line, "M "):
			f := strings.SplitN(line, " ", 4)
			cur.Files[f[3]] = blobs[f[2]]
		case strings.HasPrefix(line, "D "):
			delete(cur.Files, strings.TrimPrefix(line, "D "))
		default:
			return fmt.Errorf("unknown stream line %q", line)
		}
	}
}

// local gives the files of a ref in the clone git runs the helper for (GIT_DIR is set), if the ref exists.
func local(ref string) (map[string]string, bool) {
	names, err := exec.Command("git", "ls-tree", "-r", "--name-only", ref).Output()
	if err != nil {
		return nil, false
	}
	files := map[string]string{}
	for _, n := range strings.Fields(string(names)) {
		b, err := exec.Command("git", "show", ref+":"+n).Output()
		if err != nil {
			return nil, false
		}
		files[n] = string(b)
	}
	return files, true
}

func same(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}
