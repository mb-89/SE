// Package vc is the Version control element. It answers the requests vc/read and vc/write over the one version
// control port (VC1, DEC28); it runs no git itself.
package vc

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/vc/trail"
)

// asks gives the ops of each name and the args they take (contracts.cue, `assume`).
func asks(name string) (ops, args []string) {
	switch name {
	case "vc/read":
		return []string{"log", "head", "trailed", "show", "files", "changed", "unmerged", "remotes", "behind"}, []string{"op", "ref", "path"}
	case "vc/write":
		return []string{"init", "commit", "branch", "merge", "fetch", "push", "tag"}, []string{"op", "branch", "into", "name", "message", "expect"}
	}
	return nil, nil
}

// remote is the remote of a push and a fetch: the asks name none.
const remote = "origin"

// Serve answers one ask, the JSON bytes of a request: vc/read answers an item, vc/write an answer. A refusal is a
// *msg.Refusal (Q5). An ask with a newer major version, or outside assume, is refused and nothing is written.
func Serve(v sio.VersionControl, ask []byte) (msg.Message, error) { return ServeWith(v, nil, ask) }

// ServeWith is Serve with the forge door f for the op init (VC1.4). A nil f means no GitHub token.
func ServeWith(v sio.VersionControl, f Forge, ask []byte) (msg.Message, error) {
	m, err := msg.Decode(ask)
	if err != nil {
		return nil, err
	}
	req, ok := m.(*msg.Request)
	if !ok {
		return nil, msg.Refuse(errid.MsgType, "the ask is a "+msg.NameOf(m)+", not a request", "vc answers requests", "send a request")
	}
	ops, args := asks(req.Kind)
	if ops == nil {
		return nil, msg.Refuse(errid.VcAsk, "vc does not answer "+req.Kind, "vc answers vc/read and vc/write", "ask the element that answers "+req.Kind)
	}
	if err := assume(req, ops, args); err != nil {
		return nil, err
	}
	if req.Kind == "vc/read" {
		return read(v, req.Args)
	}
	return write(v, f, req.Args)
}

// assume checks the args of the ask against the name's `assume`: a known op, known args, each a text, and a push
// with its expected remote id.
func assume(req *msg.Request, ops, args []string) error {
	contract := "the contract of " + req.Kind
	for k, a := range req.Args {
		if !slices.Contains(args, k) {
			return msg.Refuse(errid.VcAsk, req.Kind+" takes no arg "+k, contract+" names the args "+strings.Join(args, ", "), "leave out "+k)
		}
		if s, ok := a.(string); !ok || s == "" {
			return msg.Refuse(errid.VcAsk, "the arg "+k+" is not a text", contract+" takes texts", "give "+k+" as a text")
		}
	}
	op := text(req.Args, "op")
	if !slices.Contains(ops, op) {
		return msg.Refuse(errid.VcAsk, fmt.Sprintf("%s has no op %q", req.Kind, op), contract+" names the ops "+strings.Join(ops, ", "),
			"ask one of "+strings.Join(ops, ", "))
	}
	if op == "push" && text(req.Args, "expect") == "" {
		return msg.Refuse(errid.VcAsk, "a push without the expected remote id", "a push names the id it last saw on the remote (expect)",
			"fetch, then push with expect")
	}
	return nil
}

func text(args map[string]any, k string) string {
	s, _ := args[k].(string)
	return s
}

// read answers vc/read: an item whose fields hold the log, the files, the changed paths or the remotes; show gives
// the file in the body.
func read(v sio.VersionControl, args map[string]any) (msg.Message, error) {
	op, ref, p := text(args, "op"), text(args, "ref"), text(args, "path")
	if ref == "" {
		ref = "HEAD"
	}
	fields, body, where := map[string]any{}, "", "git:"+op+" "+ref
	var err error
	switch op {
	case "log":
		var cs []sio.Commit
		cs, err = v.Log(ref)
		log := []any{}
		for _, c := range cs {
			e := commitFields(c)
			e["files"] = orEmpty(c.Files)
			log = append(log, e)
		}
		fields["log"] = log
	case "head": // the newest commit of ref, with no files, and where the history is cut: one cost for any history (VC1.5)
		var c sio.Commit
		if c, err = v.Head(ref); errors.Is(err, sio.ErrNotFound) {
			return nil, msg.Refuse(errid.VcRefUnknown, ref+" has no commit", "head reads the newest commit of a ref that has one",
				"give a branch, a tag or a commit ID that exists; vc/read log lists the commits")
		}
		fields["head"] = commitFields(c)
		if err == nil {
			fields["cut"], err = v.Cut()
		}
	case "trailed": // the commits with a checkpoint's trailer, and where the ref begins: no file list
		var cs []sio.Commit
		var from []string
		cs, from, err = v.Trailed(ref, trail.TrailerStep)
		log := []any{}
		for _, c := range cs {
			log = append(log, map[string]any{"id": c.ID, "date": dateField(c.Date), "trailers": trailerFields(c.Trailers)})
		}
		fields["trailed"], fields["from"] = log, orEmpty(from)
	case "show":
		if p == "" {
			return nil, msg.Refuse(errid.VcAsk, "show names no path", "show reads one file at a ref", "give the path")
		}
		var b []byte
		if b, err = v.Show(ref, p); errors.Is(err, sio.ErrNotFound) {
			return nil, unheld(ref + ":" + p)
		}
		fields["ref"], fields["path"], body, where = ref, p, string(b), where+":"+p
	case "files":
		var ps []string
		if ps, err = v.Files(ref); errors.Is(err, sio.ErrNotFound) {
			return nil, unheld(ref)
		}
		fields[op] = orEmpty(ps)
	case "changed":
		var ps []string
		ps, err = differs(v, ref)
		fields[op] = orEmpty(ps)
	case "unmerged":
		var ps []string
		ps, err = v.Unmerged()
		fields[op], where = orEmpty(ps), "git:"+op
	case "behind": // what the remote's default branch had more at the last fetch, in words
		fields[op], err = trail.Behind(v)
		where = "git:" + op
	case "remotes":
		var rs []sio.Remote
		rs, err = v.Remotes()
		m := map[string]any{}
		for _, r := range rs {
			m[r.Name] = r.URL
		}
		fields[op], where = m, "git:"+op
	}
	if err != nil {
		return nil, failed(op, err)
	}
	return &msg.Item{Path: where, Template: "vc/" + op, Hash: hash(fields, body), Fields: fields, Body: body}, nil
}

// differs gives the paths where the working tree differs from ref. In a repository with no commit yet every file is new.
func differs(v sio.VersionControl, ref string) ([]string, error) {
	ps, err := v.Changed(ref)
	if err != nil && ref == "HEAD" {
		if _, none := v.Head(ref); errors.Is(none, sio.ErrNotFound) {
			return v.Untracked()
		}
	}
	return ps, err
}

// commitFields gives the fields of a commit, without its files.
func commitFields(c sio.Commit) map[string]any {
	e := map[string]any{"id": c.ID, "date": dateField(c.Date), "author": c.Author,
		"message": c.Message}
	if len(c.Trailers) > 0 {
		e["trailers"] = trailerFields(c.Trailers)
	}
	return e
}

func dateField(d time.Time) string { return d.UTC().Format("2006-01-02T15:04:05Z") }

func trailerFields(ts sio.Trailers) []any {
	out := []any{}
	for _, t := range ts {
		out = append(out, map[string]any{"key": t.Key, "value": t.Value})
	}
	return out
}

func orEmpty(s []string) []string {
	if s == nil {
		return []string{}
	}
	slices.Sort(s)
	return s
}

// hash is the first 12 hex digits of the SHA-256 of the fields and the body.
func hash(fields map[string]any, body string) string {
	b, _ := json.Marshal(fields)
	h := sha256.Sum256(append(b, body...))
	return hex.EncodeToString(h[:])[:12]
}

// failed is the refusal of a port call that failed: git's line is the cause. For a folder of another user git also names
// the command that lets it in, and only the person can say that this is right.
func failed(op string, err error) *msg.Refusal {
	if _, add, ok := strings.Cut(err.Error(), "git config --global --add safe.directory"); ok {
		dir, _, _ := strings.Cut(add, "\n")
		return msg.Refuse(errid.VcOwner, op+" failed: "+firstLine(err), "the repository belongs to the person who runs SE",
			"if you trust its owner: git config --global --add safe.directory"+dir+", then ask again")
	}
	return msg.Refuse(errid.VcGit, op+" failed: "+firstLine(err), op+" works on this repository", "fix the cause, then ask again")
}

func firstLine(err error) string {
	l, _, _ := strings.Cut(strings.TrimSpace(err.Error()), "\n")
	return l
}

// write answers vc/write. The answer's text is the new commit's id for commit and merge, else empty.
func write(v sio.VersionControl, f Forge, args map[string]any) (msg.Message, error) {
	op, branch, into, name, message := text(args, "op"), text(args, "branch"), text(args, "into"), text(args, "name"), text(args, "message")
	lacks := func(cause, expectation, remedy string) (msg.Message, error) {
		return nil, msg.Refuse(errid.VcAsk, cause, expectation, remedy)
	}
	id := ""
	var err error
	switch op {
	case "init":
		return Create(v, f, name)
	case "commit":
		if message == "" {
			return lacks("a commit without a message", "a commit names its message", "give the message")
		}
		id, err = v.Commit(message, nil, []string{"."})
	case "branch":
		if name == "" {
			return lacks("branch names no branch", "branch makes the branch name at HEAD", "give the name")
		}
		err = v.CheckoutNew(name)
	case "merge":
		if branch == "" || into == "" {
			return lacks("merge names no branch or no target", "merge takes branch onto into", "give branch and into")
		}
		if err := v.Checkout(into); err != nil {
			return nil, failed(op, err)
		}
		if message == "" {
			message = "Merge " + branch + " onto " + into
		}
		var conflicts []string
		id, conflicts, err = v.Merge(branch, message, nil)
		if len(conflicts) > 0 {
			r := msg.Refuse(errid.VcConflict, "the merge of "+branch+" onto "+into+" conflicts", into+" takes "+branch+" without a conflict",
				"merge "+into+" into "+branch+", solve the conflicts, then merge again")
			r.Detail = map[string]any{"conflicts": conflicts}
			return nil, r
		}
	case "fetch": // one branch by name (DEC-U60): the named one, else the branch checked out
		if branch == "" {
			if branch, err = v.Branch(); err != nil {
				return lacks("fetch names no branch and none is checked out", "fetch takes a branch", "give the branch")
			}
		}
		err = v.Fetch(remote, branch)
	case "push":
		if branch == "" {
			return lacks("push names no branch", "push takes a branch", "give the branch")
		}
		expect := text(args, "expect")
		err = v.PushWithLease(remote, branch, expect)
		var moved *sio.Moved
		if errors.As(err, &moved) {
			r := msg.Refuse(errid.VcMoved, "the remote moved", branch+" is at "+expect+" on "+remote, "fetch, merge, retest")
			r.Detail = map[string]any{"remote": moved.Remote, "branch": moved.Branch, "now": moved.Now}
			return nil, r
		}
	case "tag":
		if name == "" {
			return lacks("tag names no tag", "tag makes the tag name on HEAD", "give the name")
		}
		if message == "" {
			message = name
		}
		err = v.Tag(name, message)
	}
	if err != nil {
		return nil, failed(op, err)
	}
	return &msg.Answer{Text: id}, nil
}

// unheld is the refusal of "<ref>:<path>" for a path that the ref does not hold.
func unheld(at string) *msg.Refusal {
	ref, p, _ := strings.Cut(at, ":")
	return msg.Refuse(errid.VcPathUnknown, p+" is not at "+ref, "the ref holds the path", "ask vc/read files for the paths at "+ref)
}
