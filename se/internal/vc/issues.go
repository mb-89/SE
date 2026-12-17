package vc

import (
	"errors"
	"fmt"
	"math"
	"strconv"

	"se/internal/issues"
	"se/internal/msg"
)

// Package is the label of the package issues that a read with no number gives (CP1 protocol).
const Package = "se:package"

// ServeIssues answers one ask of host/issues, the JSON bytes of a request, over the issue port of the repository
// repo (owner/name): read gives one item per issue, write the issue after the write (VC3.1 D9, D10). A refusal is
// a *msg.Refusal (Q5). An ask with a newer major version, or outside assume, is refused and nothing is written.
func ServeIssues(o *issues.Once, repo string, ask []byte) ([]msg.Message, error) {
	m, err := msg.Decode(ask)
	if err != nil {
		return nil, err
	}
	req, ok := m.(*msg.Request)
	if !ok || req.Kind != "host/issues" {
		return nil, refuse("the ask is not a request of host/issues", "ServeIssues answers host/issues",
			"ask the element that answers it")
	}
	op, number, body, err := issueArgs(req.Args)
	if err != nil {
		return nil, err
	}
	var is []issues.Issue
	switch {
	case op == "write":
		var i issues.Issue
		i, err = o.Write(repo, number, body)
		is = []issues.Issue{i}
	case number > 0:
		var i issues.Issue
		i, err = o.Read(repo, number)
		is = []issues.Issue{i}
	default:
		is, err = o.Host.List(repo, []string{Package})
	}
	if err != nil {
		return nil, hostFailed(op, number, err)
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

// issueArgs checks the args against assume: {op: read | write, number?: int > 0, body?: string}; a write names
// the issue and the body, a read takes no body.
func issueArgs(args map[string]any) (op string, number int, body string, err error) {
	contract := "the contract of host/issues"
	for k := range args {
		if k != "op" && k != "number" && k != "body" {
			return "", 0, "", refuse("host/issues takes no arg "+k, contract+" names the args op, number, body", "leave out "+k)
		}
	}
	op, _ = args["op"].(string)
	if op != "read" && op != "write" {
		return "", 0, "", refuse(fmt.Sprintf("host/issues has no op %q", op), contract+" names the ops read, write",
			"ask read or write")
	}
	if a, ok := args["number"]; ok {
		f, isNum := a.(float64)
		if !isNum || f != math.Trunc(f) || f < 1 || f > math.MaxInt32 {
			return "", 0, "", refuse("the number "+fmt.Sprint(a)+" is no issue number", contract+" takes a whole number above 0",
				"give the issue's number")
		}
		number = int(f)
	}
	b, hasBody := args["body"]
	if hasBody {
		s, ok := b.(string)
		if !ok || s == "" {
			return "", 0, "", refuse("the body is not a text", contract+" takes the body as a text", "give the body as a text")
		}
		body = s
	}
	switch {
	case op == "write" && (number == 0 || !hasBody):
		return "", 0, "", refuse("a write without its number or its body", "a write names the issue and its new body",
			"give number and body")
	case op == "read" && hasBody:
		return "", 0, "", refuse("a read with a body", "a read takes no body", "leave out the body")
	}
	return op, number, body, nil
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
