package forms

import (
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"se/internal/io/programs"
	"se/internal/msg"
	"se/internal/pages/data"
	"se/tests/pages"
)

// retro is a page of decisions as a module hands it in: it keeps the answers in memory.
type retro struct {
	ds  []data.Decision
	did []data.Answer
}

func newRetro() *retro {
	all := []string{data.ActBless, data.ActDecline, data.ActAsk, data.ActPick}
	return &retro{ds: []data.Decision{
		{ID: "decision-01", Title: "Keep the results of a test run", Says: "Three sessions ran the same tests twice. SE keeps the results of a run, and the next run skips what did not change.",
			Options: []data.Option{{ID: "a", Text: "For the changed files"}, {ID: "b", Text: "For the whole project, which costs more space"}}, Suggest: "a", Acts: all, Version: "v1"},
		{ID: "decision-02", Title: "One place for the notes", Says: "The notes stand in two files today.", Acts: all[:3], Version: "v1"},
		{ID: "decision-03", Title: "A shorter start", Says: "A new session reads one page.", Acts: all[:3], Version: "v1",
			Answer: &data.Answer{ID: "decision-03", Act: data.ActBless, By: "Ana Example"}, Off: "it is decided"},
		{ID: "anything-else", Title: "Anything else?", Says: "What the retro missed.", Button: "Nothing more", Acts: all[:1], Version: "v1"},
	}}
}

func (r *retro) page() data.Page {
	return data.Page{Name: "retro", Title: "Retro 4", Lead: "Say what SE does with each proposal.",
		Decisions: func(data.Ask) ([]data.Decision, error) { return slices.Clone(r.ds), nil },
		Decide: func(w data.Who, as []data.Answer) (out []data.Outcome, err error) {
			if no := w.Refused(); no != nil {
				return nil, no
			}
			for _, a := range as {
				a.By, a.At = w.Name, w.At
				r.did = append(r.did, a)
				for i := range r.ds {
					if r.ds[i].ID == a.ID {
						r.ds[i].Answer = &a
						if a.Closes() {
							r.ds[i].Off = "it is decided"
						}
					}
				}
				out = append(out, data.Outcome{ID: a.ID})
			}
			return out, nil
		}}
}

// release is a page with one act and no panel; it refuses the first press.
func release() (data.Page, *int) {
	n := new(int)
	return data.Page{Name: "release", Title: "Release 0.4.0", Lead: "Every check is green.",
		Decisions: func(data.Ask) ([]data.Decision, error) {
			return []data.Decision{{ID: "release", Title: "Version 0.4.0", Says: "SE pushes the release branch and tags it.", Button: "Release 0.4.0", Acts: []string{data.ActBless}, Press: true, Direct: true, Version: "0.4.0"}}, nil
		},
		Decide: func(data.Who, []data.Answer) ([]data.Outcome, error) {
			if *n++; *n == 1 {
				return []data.Outcome{{ID: "release", Refusal: &msg.Refusal{Cause: "one warning is open", Expectation: "no open warning", Remedy: "mend it first"}}}, nil
			}
			return []data.Outcome{{ID: "release", Text: "released 0.4.0"}}, nil
		}}, n
}

// PG4: a snapshot of a page of decisions has its buttons off, names the command that opens it, and holds no address of SE.
func TestButtonsAreOffInAFile(t *testing.T) {
	w := newWorld(t, nil, newRetro().page())
	b, err := w.tree.Read(w.ask(data.SnapshotName, map[string]any{"page": "retro"}).Link)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, want := range []string{`id="se-act" data-se-action="page/decide" disabled>`, "To act, open this page with SE: <code>se open retro</code>", "Blessed", "3 decisions wait for you."} {
		if !strings.Contains(s, want) {
			t.Errorf("no %s", want)
		}
	}
	if strings.Contains(s, "127.0.0.1") {
		t.Error("the address of SE is in the file")
	}
	for _, x := range strings.Split(s, "<input ")[1:] {
		if x, _, _ = strings.Cut(x, ">"); strings.Contains(x, "radio") && !strings.Contains(x, " disabled") {
			t.Errorf("a choice is on: %s", x)
		}
	}
}

// PG4: only the script of the page, with its token, sends a press.
func TestPressNeedsThePageToken(t *testing.T) {
	r := newRetro()
	w := newWorld(t, nil, r.page())
	link := w.ask(ShowName, map[string]any{"page": "retro"}).Link
	defer w.pages.serve.Close()
	bare, token, _ := strings.Cut(link, "?")
	for at, want := range map[string]int{bare + "/arm": 401, bare + "/arm?t=x": 401, bare + "/arm?" + token: 200, bare + "/send?" + token: 404, bare + "/other?" + token: 405,
		strings.Replace(bare, "/page/retro", "/page/form-requirement", 1) + "/arm?" + token: 404} {
		a, err := http.Post(at, "application/json", strings.NewReader(`{"answers": [{"id": "decision-02", "act": "bless", "version": "v1"}]}`))
		if err != nil {
			t.Fatal(err)
		}
		if _ = a.Body.Close(); a.StatusCode != want {
			t.Errorf("%s: %d; want %d", at, a.StatusCode, want)
		}
	}
	if len(r.did) != 0 {
		t.Error("a press without its confirm did something")
	}
}

func row(id string) string { return `[data-id="` + id + `"] ` }

// PG4 (Q20) in a real browser, by keyboard too: the panel names each answer, Cancel sends nothing, Confirm does them all,
// and the page shows who and when. A changed decision is refused by itself, with what was typed. A release has no panel.
func TestRealConfirmPanel(t *testing.T) {
	needNode(t)
	r := newRetro()
	rel, pressed := release()
	w := newWorld(t, nil, r.page(), rel)
	link := func(name string) string { return w.ask(ShowName, map[string]any{"page": name}).Link }
	defer func() { w.pages.serve.Close() }()
	choose := []step{{"check", row("decision-01") + `[data-option="b"]`, ""}, {"check", row("decision-02") + `[data-act="ask"]`, ""}, {"fill", row("decision-02") + "textarea", "Which two files?"}}
	got := drive(t,
		job{URL: link("retro"), Steps: append(slices.Clone(choose), step{"text", row("decision-02") + ".text > span", ""}, step{"says", "", "2 answers to send"}, step{"shot", "", shot(t, "retro.png")},
			step{"click", "#se-act", ""}, step{"text", "#se-panel[open] ul", ""}, step{"view", "", shot(t, "panel.png")}, step{"press", "", "Escape"}, step{"says", "", "Nothing sent."},
			step{"focus", "#se-act", ""}, step{"press", "", "Enter"}, step{"focus", "#se-panel[open] #se-yes", ""}, step{"press", "", "Enter"}, step{"says", "", "2 answers taken."},
			step{"text", row("decision-01") + ".said", ""}, step{"count", row("decision-01") + "input", ""}, step{"count", row("decision-02") + "input", ""}, step{"count", ".dictate", ""}, step{"shot", "", shot(t, "done.png")})},
		job{URL: link("release"), Steps: []step{{"click", ".one", ""}, {"says", "", "1 answer is refused"}, {"text", ".refused", ""}, {"shot", "", shot(t, "refused.png")}, {"click", ".one", ""}, {"says", "", "released 0.4.0."}}},
	)
	c := got[0].Count
	if len(c) != 6 || c[5] == 0.0 || c[0] != "Your question" || c[1] != "Keep the results of a test run – Picked: For the whole project, which costs more spaceOne place for the notes – Asked" ||
		!strings.Contains(c[2].(string), "Ana Example · 22 Dec 2026, 09:00") || c[3] != 0.0 || c[4] == 0.0 {
		t.Errorf("%q", c)
	}
	if len(r.did) != 2 || r.did[0].Option != "b" || r.did[1].Text != "Which two files?" {
		t.Errorf("%+v", r.did)
	}
	if *pressed != 2 || got[1].Count[0] != "One warning is open.Expected: no open warning.Mend it first." {
		t.Errorf("%d presses; %q", *pressed, got[1].Count)
	}
	again := link("retro") // a no without its why stands at its decision, and no panel opens
	got = drive(t, job{URL: again, Steps: []step{{"check", row("decision-02") + `[data-act="decline"]`, ""}, {"text", row("decision-02") + ".text > span", ""}, {"click", "#se-act", ""}, {"text", row("decision-02") + ".refused", ""}, {"count", "#se-panel[open]", ""}, {"text", "#se-says", ""}}})
	if n := len(r.did); n != 2 || got[0].Count[0] != "Why not" || got[0].Count[2] != 0.0 || !strings.Contains(got[0].Count[3].(string), "Nothing sent") {
		t.Errorf("%d answers, %v", n, got[0].Count)
	}
}

// PG4: the page passes the page test kit at 412 and 1280 pixels, light and dark.
func TestRealDecisionsKit(t *testing.T) {
	needNode(t)
	w := newWorld(t, nil, newRetro().page())
	kit := pages.Kit{Programs: programs.Real{}}
	b, err := w.tree.Read(w.ask(data.SnapshotName, map[string]any{"page": "retro"}).Link)
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "retro.html")
	if err := os.WriteFile(p, b, 0o600); err != nil {
		t.Fatal(err)
	}
	if r := kit.Check(p, b, func(string) (bool, string) { return true, "" }, nil); len(r.Findings) > 0 {
		t.Error(r)
	}
}

// PG4 (F64): the address of a page of decisions has the key of its buttons, so an agent, and anybody inside a session, never
// gets it. Where a browser opens, the person sees the page.
func TestAnAgentGetsNoAddressOfDecisions(t *testing.T) {
	w := newWorld(t, nil, newRetro().page())
	defer func() { w.pages.serve.Close() }()
	for _, browser := range []bool{false, true} {
		w.pages.Browse = func(string) bool { return browser }
		for _, r := range []msg.Request{{Actor: "agent"}, {Actor: "person", Session: "c1"}, {Actor: "person", Within: true}} {
			r.Args = map[string]any{"page": "retro"}
			a, err := w.pages.show(&r)
			if (err == nil) != browser || a != nil && strings.Contains(a.Text+a.Link, "127.0.0.1") {
				t.Errorf("%s, a browser %v: %+v, %v", r.Actor, browser, a, err)
			}
			if r, ok := err.(*msg.Refusal); err != nil && (!ok || strings.Contains(r.Error(), "127.0.0.1") || !strings.Contains(r.Remedy, "terminal of their own")) {
				t.Error(err)
			}
		}
	}
	if a, err := w.pages.show(&msg.Request{Actor: "person", Args: map[string]any{"page": "retro"}}); err != nil || !strings.Contains(a.Link, "/page/retro") {
		t.Errorf("a person: %+v, %v", a, err)
	}
	if a, err := w.pages.show(&msg.Request{Actor: "agent", Args: map[string]any{"page": "form-requirement"}}); err != nil || a.Link == "" {
		t.Errorf("a form: %+v, %v", a, err)
	}
}
