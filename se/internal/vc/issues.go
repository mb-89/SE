package vc

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	sio "se/internal/io"
	"se/internal/issues"
	"se/internal/msg"
)

// Package is the label of the package issues that a read with no number gives (CP1 protocol).
const Package = "se:package"

// ServeIssues answers one ask of host/issues, the JSON bytes of a request, over the issue port of the repository
// repo (owner/name): read gives one item per issue; write, label and comment give the issue after the change
// (VC3.1 D9, D10; MSG1.6 D3). A refusal is a *msg.Refusal (Q5). An ask with a newer major version, or outside
// assume, is refused and nothing is written.
func ServeIssues(o *issues.Once, repo string, ask []byte) ([]msg.Message, error) {
	m, err := msg.Decode(ask)
	if err != nil {
		return nil, err
	}
	return answerIssues(o, repo, m)
}

// Issues is the binding of host/issues on the hub (MSG1.6 D7): the instance vc answers it over Once, on the
// repository Repo (owner/name).
type Issues struct {
	Once *issues.Once
	Repo string
}

// Serve answers host/issues on the port of the instance vc until stop.
func (x *Issues) Serve(p sio.HubPort) (stop func(), err error) {
	return p.Answer("host/issues", func(ask msg.Message) ([]msg.Message, error) { return answerIssues(x.Once, x.Repo, ask) })
}

// Raw answers the JSON bytes of an ask, as ServeIssues.
func (x *Issues) Raw(ask []byte) ([]msg.Message, error) { return ServeIssues(x.Once, x.Repo, ask) }

func answerIssues(o *issues.Once, repo string, m msg.Message) ([]msg.Message, error) {
	req, ok := m.(*msg.Request)
	if !ok || req.Kind != "host/issues" {
		return nil, refuse("the ask is not a request of host/issues", "ServeIssues answers host/issues",
			"ask the element that answers it")
	}
	a, err := issueArgs(req.Args)
	if err != nil {
		return nil, err
	}
	var is []issues.Issue
	var i issues.Issue
	switch {
	case a.op == "write":
		i, err = o.Write(repo, a.number, a.body, a.hash)
		is = []issues.Issue{i}
	case a.op == "label":
		i, err = o.Label(repo, a.number, a.add, a.remove)
		is = []issues.Issue{i}
	case a.op == "comment":
		i, err = o.Comment(repo, a.number, a.body)
		is = []issues.Issue{i}
	case a.number > 0:
		i, err = o.Read(repo, a.number)
		is = []issues.Issue{i}
	default:
		is, err = o.Host.List(repo, []string{Package})
	}
	if err != nil {
		return nil, hostFailed(a.op, a.number, err)
	}
	out := make([]msg.Message, 0, len(is))
	for _, i := range is {
		labels := append([]string{}, i.Labels...)
		out = append(out, &msg.Item{Path: fmt.Sprintf("issues/%d", i.Number), Template: "issue", Hash: issues.Hash(i.Body),
			Body: i.Body, Fields: map[string]any{"number": i.Number, "title": i.Title, "state": i.State,
				"labels": labels, "blocked_by": i.BlockedBy}})
	}
	return out, nil
}

// issueRequest is an ask of host/issues after the check of assume.
type issueRequest struct {
	op, body, hash string
	number         int
	add, remove    []string
}

// opArgs gives the args each op takes besides op (contracts.cue, host/issues).
func opArgs() map[string][]string {
	return map[string][]string{
		"read":    {"number"},
		"write":   {"number", "body", "hash"},
		"label":   {"number", "add", "remove"},
		"comment": {"number", "body"},
	}
}

// issueArgs checks the args against assume: {op: read | write | label | comment, number?: int > 0, body?: string,
// hash?: text, add?: [text], remove?: [text]}. A write and a comment name the issue and the body; a label names the
// issue and at least one label; each op takes only its own args.
func issueArgs(args map[string]any) (a issueRequest, err error) {
	contract := "the contract of host/issues"
	for k := range args {
		if !slices.Contains([]string{"op", "number", "body", "hash", "add", "remove"}, k) {
			return a, refuse("host/issues takes no arg "+k, contract+" names the args op, number, body, hash, add, remove", "leave out "+k)
		}
	}
	a.op, _ = args["op"].(string)
	takes, ok := opArgs()[a.op]
	if !ok {
		return a, refuse(fmt.Sprintf("host/issues has no op %q", a.op), contract+" names the ops read, write, label, comment",
			"ask read, write, label or comment")
	}
	for k := range args {
		if k != "op" && !slices.Contains(takes, k) {
			return a, refuse("host/issues "+a.op+" takes no arg "+k, contract+": "+a.op+" takes "+strings.Join(takes, ", "), "leave out "+k)
		}
	}
	if v, ok := args["number"]; ok {
		f, isNum := v.(float64)
		if !isNum || f != math.Trunc(f) || f < 1 || f > math.MaxInt32 {
			return a, refuse("the number "+fmt.Sprint(v)+" is no issue number", contract+" takes a whole number above 0",
				"give the issue's number")
		}
		a.number = int(f)
	}
	b, hasBody := args["body"]
	if hasBody {
		s, ok := b.(string)
		if !ok || s == "" {
			return a, refuse("the body is not a text", contract+" takes the body as a text", "give the body as a text")
		}
		a.body = s
	}
	if h, ok := args["hash"]; ok {
		s, isText := h.(string)
		if !isText || s == "" {
			return a, refuse("the hash is not a text", contract+" takes the hash of the body that was read",
				"give the item's hash from the read, or leave out hash")
		}
		a.hash = s
	}
	if a.add, err = labelList(args, "add"); err != nil {
		return a, err
	}
	if a.remove, err = labelList(args, "remove"); err != nil {
		return a, err
	}
	switch {
	case a.op == "read":
	case a.number == 0:
		return a, refuse("a "+a.op+" without its number", "a "+a.op+" names the issue", "give number")
	case (a.op == "write" || a.op == "comment") && !hasBody:
		return a, refuse("a "+a.op+" without its body", "a "+a.op+" names the issue and its text", "give body")
	case a.op == "label" && len(a.add)+len(a.remove) == 0:
		return a, refuse("a label ask without labels", "a label ask adds or removes at least one label",
			"give add or remove")
	}
	return a, nil
}

// labelList reads the arg k as a list of labels, each a text.
func labelList(args map[string]any, k string) ([]string, error) {
	v, ok := args[k]
	if !ok {
		return nil, nil
	}
	list, isList := v.([]any)
	var out []string
	for _, l := range list {
		s, isText := l.(string)
		if !isText || s == "" {
			isList = false
			break
		}
		out = append(out, s)
	}
	if !isList || len(out) == 0 {
		return nil, refuse("the arg "+k+" is not a list of labels", "the contract of host/issues takes "+k+" as a list of label names",
			"give "+k+" as a list of label names, or leave it out")
	}
	return out, nil
}

// hostFailed gives the refusal of a failed call of the issue port.
func hostFailed(op string, number int, err error) error {
	var changed *issues.Changed
	var long *issues.TooLong
	var limited *issues.RateLimited
	var r *msg.Refusal
	switch {
	case errors.As(err, &changed):
		return &msg.Refusal{Cause: changed.Error(), Expectation: "a write replaces the body that was last read",
			Remedy: "read the issue again, merge, write", Detail: map[string]any{"number": number}}
	case errors.As(err, &long):
		return &msg.Refusal{Cause: long.Error(), Expectation: "a package fits one issue body (DEC-U43)",
			Remedy: "split the package", Detail: map[string]any{"length": long.Chars}}
	case errors.As(err, &limited):
		return &msg.Refusal{Cause: "the rate limit of the forge is used up", Expectation: "a call within the rate limit",
			Remedy: "ask again in " + limited.Wait.String(), Detail: map[string]any{"wait_s": int(limited.Wait.Seconds())}}
	case errors.Is(err, issues.ErrNotFound):
		return refuse("no issue "+strconv.Itoa(number), "an issue of the repository", "name an issue that exists")
	case errors.As(err, &r):
		return r
	}
	return refuse("host/issues "+op+" failed: "+err.Error(), "the forge answers", "check the token and the network, then ask again")
}
