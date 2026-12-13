package main

import (
	"bufio"
	"bytes"
	"container/heap"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"
)

// Kept keeps one "git cat-file --batch-command" process open and asks it for every object read: Head, Log, Show
// and Files. Git has no kept process for the working tree, the refs list or writes, so those calls start a process
// as Exec does.
type Kept struct {
	Exec
	cmd *exec.Cmd
	in  io.WriteCloser
	out *bufio.Reader
}

// OpenKept starts the kept process.
func OpenKept(dir string) (*Kept, error) {
	procs++
	k := &Kept{Exec: Exec{Dir: dir}}
	k.cmd = exec.Command("git", "-C", dir, "cat-file", "--batch-command")
	k.cmd.Env = append(k.cmd.Environ(), authorEnv...)
	var err error
	if k.in, err = k.cmd.StdinPipe(); err != nil {
		return nil, err
	}
	o, err := k.cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	k.out = bufio.NewReaderSize(o, 1<<16)
	return k, k.cmd.Start()
}

func (k *Kept) Name() string { return "one kept process" }

func (k *Kept) Close() error { k.in.Close(); return k.cmd.Wait() }

// Pid is the kept process, for its memory.
func (k *Kept) Pid() int { return k.cmd.Process.Pid }

// ask sends one command and reads its header; with contents it reads the object too.
func (k *Kept) ask(verb, obj string) (id, typ string, body []byte, err error) {
	if _, err = fmt.Fprintf(k.in, "%s %s\n", verb, obj); err != nil {
		return
	}
	h, err := k.out.ReadString('\n')
	if err != nil {
		return
	}
	f := strings.Fields(h)
	if len(f) != 3 {
		return "", "", nil, fmt.Errorf("cat-file %s: %s", obj, strings.TrimSpace(h))
	}
	id, typ = f[0], f[1]
	if verb == "contents" {
		n, _ := strconv.Atoi(f[2])
		body = make([]byte, n+1)
		if _, err = io.ReadFull(k.out, body); err != nil {
			return
		}
		body = body[:n]
	}
	return
}

func (k *Kept) Head(ref string) (string, error) {
	id, _, _, err := k.ask("info", ref+"^{commit}")
	return id, err
}

func (k *Kept) Show(ref, path string) ([]byte, error) {
	_, _, b, err := k.ask("contents", ref+":"+path)
	return b, err
}

func (k *Kept) Files(ref string) ([]string, error) {
	var out []string
	var walk func(tree, prefix string) error
	walk = func(tree, prefix string) error {
		_, _, b, err := k.ask("contents", tree)
		if err != nil {
			return err
		}
		for len(b) > 0 {
			sp := bytes.IndexByte(b, ' ')
			nul := bytes.IndexByte(b, 0)
			mode, name := string(b[:sp]), string(b[sp+1:nul])
			id := fmt.Sprintf("%x", b[nul+1:nul+21])
			b = b[nul+21:]
			if mode == "40000" {
				if err := walk(id, prefix+name+"/"); err != nil {
					return err
				}
			} else {
				out = append(out, prefix+name)
			}
		}
		return nil
	}
	err := walk(ref+"^{tree}", "")
	return sorted(out), err
}

// Log walks the commits newest first by committer time, as git log does.
func (k *Kept) Log(ref string) ([]string, error) {
	start, err := k.Head(ref)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{start: true}
	q := &commitQ{}
	push := func(id string) error {
		_, _, b, err := k.ask("contents", id)
		if err != nil {
			return err
		}
		c := qc{id: id}
		for _, l := range strings.Split(string(b), "\n") {
			if l == "" {
				break
			}
			if p, ok := strings.CutPrefix(l, "parent "); ok {
				c.parents = append(c.parents, p)
			}
			if p, ok := strings.CutPrefix(l, "committer "); ok {
				f := strings.Fields(p)
				c.time, _ = strconv.ParseInt(f[len(f)-2], 10, 64)
			}
		}
		heap.Push(q, c)
		return nil
	}
	if err := push(start); err != nil {
		return nil, err
	}
	var out []string
	for q.Len() > 0 {
		c := heap.Pop(q).(qc)
		out = append(out, c.id)
		for _, p := range c.parents {
			if !seen[p] {
				seen[p] = true
				if err := push(p); err != nil {
					return nil, err
				}
			}
		}
	}
	return out, nil
}

type qc struct {
	id      string
	time    int64
	parents []string
}
type commitQ []qc

func (q commitQ) Len() int           { return len(q) }
func (q commitQ) Less(i, j int) bool { return q[i].time > q[j].time }
func (q commitQ) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *commitQ) Push(x any)        { *q = append(*q, x.(qc)) }
func (q *commitQ) Pop() any          { o := *q; x := o[len(o)-1]; *q = o[:len(o)-1]; return x }
