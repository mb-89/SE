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
	"sort"
	"strings"
	"time"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/vcport"
	"se/internal/msg"
)

// The ops of each name and the args they take (contracts.cue, `assume`).
func readOps() []string {
	return []string{"log", "head", "trailed", "show", "files", "changed", "unmerged", "remotes", "behind"}
}
func writeOps() []string {
	return []string{"init", "commit", "branch", "merge", "fetch", "push", "tag"}
}
func readArgs() []string { return []string{"op", "ref", "path"} }
func writeArg() []string { return []string{"op", "branch", "into", "name", "message", "expect"} }

// remote is the remote of a push and a fetch: the asks name none.
const remote = "origin"

// Serve answers one ask, the JSON bytes of a request: vc/read answers an item, vc/write an answer. A refusal is a
// *msg.Refusal (Q5). An ask with a newer major version, or outside assume, is refused and nothing is written.
func Serve(v vcport.VersionControl, ask []byte) (msg.Message, error) { return ServeWith(v, nil, ask) }

// ServeWith is Serve with the forge door f for the op init (VC1.4). A nil f means no GitHub token.
func ServeWith(v vcport.VersionControl, f Forge, ask []byte) (msg.Message, error) {
	m, err := msg.Decode(ask)
	if err != nil {
		return nil, err
	}
	req, ok := m.(*msg.Request)
	if !ok {
		return nil, refuse(errid.MsgType, "the ask is a "+msg.NameOf(m)+", not a request", "vc answers requests", "send a request")
	}
	switch req.Kind {
	case "vc/read":
		if err := assume(req, readOps(), readArgs()); err != nil {
			return nil, err
		}
		return read(v, req.Args)
	case "vc/write":
		if err := assume(req, writeOps(), writeArg()); err != nil {
			return nil, err
		}
		return write(v, f, req.Args)
	}
	return nil, refuse(errid.VcAsk, "vc does not answer "+req.Kind, "vc answers vc/read and vc/write", "ask the element that answers "+req.Kind)
}

func refuse(id errid.ID, cause, expectation, remedy string) *msg.Refusal {
	return msg.Refuse(id, cause, expectation, remedy)
}

// assume checks the args of the ask against the name's `assume`: a known op, known args, each a text, and a push
// with its expected remote id.
func assume(req *msg.Request, ops, args []string) error {
	contract := "the contract of " + req.Kind
	for k, a := range req.Args {
		if !slices.Contains(args, k) {
			return refuse(errid.VcAsk, req.Kind+" takes no arg "+k, contract+" names the args "+strings.Join(args, ", "), "leave out "+k)
		}
		if s, ok := a.(string); !ok || s == "" {
			return refuse(errid.VcAsk, "the arg "+k+" is not a text", contract+" takes texts", "give "+k+" as a text")
		}
	}
	op := text(req.Args, "op")
	if !slices.Contains(ops, op) {
		return refuse(errid.VcAsk, req.Kind+" has no op "+fmt.Sprintf("%q", op), contract+" names the ops "+strings.Join(ops, ", "),
			"ask one of "+strings.Join(ops, ", "))
	}
	if op == "push" && text(req.Args, "expect") == "" {
		return refuse(errid.VcAsk, "a push without the expected remote id", "a push names the id it last saw on the remote (expect)",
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
func read(v vcport.VersionControl, args map[string]any) (msg.Message, error) {
	op, ref, p := text(args, "op"), text(args, "ref"), text(args, "path")
	if ref == "" {
		ref = "HEAD"
	}
	fields, body, where := map[string]any{}, "", "git:"+op
	switch op {
	case "log":
		cs, err := v.Log(ref)
		if err != nil {
			return nil, failed(op, err)
		}
		log := []any{}
		for _, c := range cs {
			e := commitFields(c)
			e["files"] = orEmpty(c.Files)
			log = append(log, e)
		}
		fields["log"], where = log, where+" "+ref
	case "head": // the newest commit of ref, with no files, and where the history is cut: one cost for any history (VC1.5)
		c, err := v.Head(ref)
		if errors.Is(err, sio.ErrNotFound) {
			return nil, refuse(errid.VcRefUnknown, ref+" has no commit", "head reads the newest commit of a ref that has one",
				"give a branch, a tag or a commit ID that exists; vc/read log lists the commits")
		}
		if err != nil {
			return nil, failed(op, err)
		}
		cut, err := v.Cut()
		if err != nil {
			return nil, failed(op, err)
		}
		fields["head"], fields["cut"], where = commitFields(c), cut, where+" "+ref
	case "trailed": // the commits with a checkpoint's trailer, and where the ref begins: no file list
		cs, from, err := v.Trailed(ref, TrailerStep)
		if err != nil {
			return nil, failed(op, err)
		}
		log := []any{}
		for _, c := range cs {
			log = append(log, map[string]any{"id": c.ID, "date": dateField(c.Date), "trailers": trailerFields(c.Trailers)})
		}
		fields["trailed"], fields["from"], where = log, orEmpty(from), where+" "+ref
	case "show":
		if p == "" {
			return nil, refuse(errid.VcAsk, "show names no path", "show reads one file at a ref", "give the path")
		}
		b, err := v.Show(ref, p)
		if errors.Is(err, sio.ErrNotFound) {
			return nil, unheld(ref + ":" + p)
		}
		if err != nil {
			return nil, failed(op, err)
		}
		fields["ref"], fields["path"], body, where = ref, p, string(b), where+" "+ref+":"+p
	case "files", "changed":
		paths := v.Files
		if op == "changed" {
			paths = v.Changed
		}
		fs, err := paths(ref)
		if err != nil && op == "changed" && ref == "HEAD" {
			if _, none := v.Head(ref); errors.Is(none, sio.ErrNotFound) {
				fs, err = v.Untracked() // no commit yet: every file is a change
			}
		}
		if op == "files" && errors.Is(err, sio.ErrNotFound) {
			return nil, unheld(ref)
		}
		if err != nil {
			return nil, failed(op, err)
		}
		fields[op], where = orEmpty(fs), where+" "+ref
	case "unmerged":
		fs, err := v.Unmerged()
		if err != nil {
			return nil, failed(op, err)
		}
		fields[op] = orEmpty(fs)
	case "behind": // what the remote's default branch had more at the last fetch, in words
		says, err := Behind(v)
		if err != nil {
			return nil, failed(op, err)
		}
		fields[op] = says
	case "remotes":
		rs, err := v.Remotes()
		if err != nil {
			return nil, failed(op, err)
		}
		m := map[string]any{}
		for _, r := range rs {
			m[r.Name] = r.URL
		}
		fields["remotes"] = m
	}
	return &msg.Item{Path: where, Template: "vc/" + op, Hash: hash(fields, body), Fields: fields, Body: body}, nil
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
	sort.Strings(s)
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
		return refuse(errid.VcOwner, op+" failed: "+firstLine(err), "the repository belongs to the person who runs SE",
			"if you trust its owner: git config --global --add safe.directory"+dir+", then ask again")
	}
	return refuse(errid.VcGit, op+" failed: "+firstLine(err), op+" works on this repository", "fix the cause, then ask again")
}

func firstLine(err error) string {
	l, _, _ := strings.Cut(strings.TrimSpace(err.Error()), "\n")
	return l
}

// write answers vc/write. The answer's text is the new commit's id for commit and merge, else empty.
func write(v vcport.VersionControl, f Forge, args map[string]any) (msg.Message, error) {
	op, branch, into, name, message := text(args, "op"), text(args, "branch"), text(args, "into"), text(args, "name"), text(args, "message")
	id := ""
	switch op {
	case "init":
		a, err := Create(v, f, name)
		if err != nil {
			return nil, err
		}
		return a, nil
	case "commit":
		if message == "" {
			return nil, refuse(errid.VcAsk, "a commit without a message", "a commit names its message", "give the message")
		}
		c, err := v.Commit(message, nil, []string{"."})
		if err != nil {
			return nil, failed(op, err)
		}
		id = c
	case "branch":
		if name == "" {
			return nil, refuse(errid.VcAsk, "branch names no branch", "branch makes the branch name at HEAD", "give the name")
		}
		if err := v.CheckoutNew(name); err != nil {
			return nil, failed(op, err)
		}
	case "merge":
		if branch == "" || into == "" {
			return nil, refuse(errid.VcAsk, "merge names no branch or no target", "merge takes branch onto into", "give branch and into")
		}
		if err := v.Checkout(into); err != nil {
			return nil, failed(op, err)
		}
		if message == "" {
			message = "Merge " + branch + " onto " + into
		}
		c, conflicts, err := v.Merge(branch, message, nil)
		if len(conflicts) > 0 {
			r := refuse(errid.VcConflict, "the merge of "+branch+" onto "+into+" conflicts", into+" takes "+branch+" without a conflict",
				"merge "+into+" into "+branch+", solve the conflicts, then merge again")
			r.Detail = map[string]any{"conflicts": conflicts}
			return nil, r
		}
		if err != nil {
			return nil, failed(op, err)
		}
		id = c
	case "fetch": // one branch by name (DEC-U60): the named one, else the branch checked out
		if branch == "" {
			b, err := v.Branch()
			if err != nil {
				return nil, refuse(errid.VcAsk, "fetch names no branch and none is checked out", "fetch takes a branch",
					"give the branch")
			}
			branch = b
		}
		if err := v.Fetch(remote, branch); err != nil {
			return nil, failed(op, err)
		}
	case "push":
		if branch == "" {
			return nil, refuse(errid.VcAsk, "push names no branch", "push takes a branch", "give the branch")
		}
		expect := text(args, "expect")
		err := v.PushWithLease(remote, branch, expect)
		var moved *vcport.Moved
		if errors.As(err, &moved) {
			r := refuse(errid.VcMoved, "the remote moved", branch+" is at "+expect+" on "+remote, "fetch, merge, retest")
			r.Detail = map[string]any{"remote": moved.Remote, "branch": moved.Branch, "now": moved.Now}
			return nil, r
		}
		if err != nil {
			return nil, failed(op, err)
		}
	case "tag":
		if name == "" {
			return nil, refuse(errid.VcAsk, "tag names no tag", "tag makes the tag name on HEAD", "give the name")
		}
		if message == "" {
			message = name
		}
		if err := v.Tag(name, message); err != nil {
			return nil, failed(op, err)
		}
	}
	return &msg.Answer{Text: id}, nil
}

// unheld is the refusal of "<ref>:<path>" for a path that the ref does not hold.
func unheld(at string) *msg.Refusal {
	ref, p, _ := strings.Cut(at, ":")
	return refuse(errid.VcPathUnknown, p+" is not at "+ref, "the ref holds the path", "ask vc/read files for the paths at "+ref)
}
