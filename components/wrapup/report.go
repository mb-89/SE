package wrapup

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	publiccheck "se/components/public-check"
	"strconv"
	"strings"

	"kern/v4/home"
	"se/components/template"
)

// Python is the argv that runs one of SE's scripts, as the start runs them (start.Finder).
func (e Env) Python(script string, args ...string) []string {
	return append([]string{"uv", "run", "--no-project", "--python", ">=3.11", "python",
		filepath.ToSlash(filepath.Join(e.SE, "scripts", script))}, args...)
}

// catalog is SE's templates, from SE's checkout's working tree.
func (e Env) catalog() (template.Catalog, error) {
	return template.LoadFolder(filepath.Join(e.SE, "templates"), template.SERepository)
}

// Text is the session's report: the template session-report filled with its kind, session,
// date and notes.
func (e Env) Text(kind string) (string, error) {
	notes, err := e.Notes()
	if err != nil {
		return "", err
	}
	if len(notes) == 0 {
		notes = []string{"Nothing to bring to the retro."}
	}
	c, err := e.catalog()
	if err != nil {
		return "", err
	}
	t, ok := c["session-report"]
	if !ok {
		return "", fmt.Errorf("SE's checkout %s holds no template session-report", e.SE)
	}
	var rows []any
	for _, note := range notes {
		var row template.Object
		row.Set("note", note)
		rows = append(rows, row)
	}
	var values template.Object
	values.Set("kind", kind)
	values.Set("session", e.Session)
	values.Set("date", e.Now().UTC().Format("2006-01-02"))
	values.Set("notes", rows)
	return template.RenderFields(t, values)
}

// Checked runs the public check on text, as on a pull request's description, and answers the
// file that holds it; a refusal names the check's locations and labels, never the text.
func (e Env) Checked(ctx context.Context, text string) (string, error) {
	if err := os.MkdirAll(e.Dir(), 0o755); err != nil {
		return "", err
	}
	file := filepath.Join(e.Dir(), "report.md")
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		return "", err
	}
	check := e.PublicCheck
	if check == nil {
		check = publiccheck.Main
	}
	var out strings.Builder
	switch code := check(&publiccheck.Options{Repo: e.Root, SE: e.SE, Built: file}, &out); code {
	case 0:
	case 1:
		return "", fmt.Errorf("the public check refuses the report, so nothing was posted: %s",
			strings.TrimSpace(out.String()))
	default:
		return "", fmt.Errorf("the public check could not run: %s", strings.TrimSpace(out.String()))
	}
	return file, nil
}

// ErrNoTarget is a report with no issue to go on: the session closed, filed and commented on
// none, or (an integrator) closed none.
var ErrNoTarget = errors.New("no issue to attach the report to")

// Target is the issue a report of kind goes on: the one given, else the last the session closed,
// else, for se, retro and reviewer, the last it filed or commented on.
func Target(kind string, given int, repo string, r Record) (Ref, error) {
	if given > 0 {
		return Ref{Repo: repo, Number: given}, nil
	}
	if last, ok := r.Last(Closed); ok {
		return last, nil
	}
	if kind != "integrator" {
		if last, ok := r.Last(Filed, Commented); ok {
			return last, nil
		}
		return Ref{}, fmt.Errorf("%w: the %s session closed, filed and commented on none; pass --issue N", ErrNoTarget, kind)
	}
	return Ref{}, fmt.Errorf("%w: the integrator session closed none; pass --issue N", ErrNoTarget)
}

// Report writes the session's field report. A worker's is its pull request's description, which
// `work_tickets.py deliver` writes and checks; every other kind's is posted on its Target after
// the public check. It answers the line saying where it went.
func (e Env) Report(ctx context.Context, given int, repo string) (string, error) {
	kind, err := e.KindOf()
	if err != nil {
		return "", err
	}
	if err := e.remember(); err != nil {
		return "", err
	}
	if kind == "worker" {
		out, errs, code, err := e.Run(ctx, e.Root, e.Python("work_tickets.py", "deliver", "--worktree", e.Root))
		if err != nil || code != 0 {
			return "", fmt.Errorf("a worker's report is its pull request's description, and deliver refused: %s",
				strings.TrimSpace(out+"\n"+errs+errText(err)))
		}
		fmt.Fprint(e.Out, out)
		return "Field report: the pull request's description, which deliver wrote", nil
	}
	if repo == "" {
		if h, err := home.Of(ctx, e.Root); err == nil {
			repo = h.Tracker()
		}
	}
	r, err := e.Load()
	if err != nil {
		return "", err
	}
	target, err := Target(kind, given, repo, r)
	if err != nil {
		return "", err
	}
	if target.Repo == "" {
		target.Repo = repo
	}
	text, err := e.Text(kind)
	if err != nil {
		return "", err
	}
	file, err := e.Checked(ctx, text)
	if err != nil {
		return "", err
	}
	return e.Post(ctx, target, text, file)
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return " " + err.Error()
}

// Post comments text on target through gh where it is usable; else it prints the step for the
// session's GitHub tools, add_issue_comment, and says so.
func (e Env) Post(ctx context.Context, target Ref, text, file string) (string, error) {
	if _, _, code, err := e.Run(ctx, e.Root, []string{"gh", "auth", "status"}); err == nil && code == 0 {
		out, errs, code, err := e.Run(ctx, e.Root, []string{"gh", "issue", "comment",
			strconv.Itoa(target.Number), "--repo", target.Repo, "--body-file", file})
		if err != nil || code != 0 {
			return "", fmt.Errorf("gh could not post the report on %s: %s", target, strings.TrimSpace(errs+errText(err)))
		}
		return fmt.Sprintf("Field report posted on %s: %s", target, strings.TrimSpace(out)), nil
	}
	owner, name, _ := strings.Cut(target.Repo, "/")
	step, _ := json.Marshal(map[string]any{"tool": "add_issue_comment", "input": map[string]any{
		"owner": owner, "repo": name, "issue_number": target.Number, "body": text}})
	fmt.Fprintln(e.Out, string(step))
	return fmt.Sprintf("Field report checked; gh is not usable, so post it on %s with the step above", target), nil
}
