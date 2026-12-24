package stories

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"se/internal/io/harness/chatwords"
	"se/internal/msg"
	kit "se/internal/testkit/real"
	"se/tests/runner"
)

// The replay of the learning path (stories/replay.md): an agent plays the person and has only what that person knows; the
// session with SE is the real agent; another agent judges the screens and the projects against the story. Every run
// costs model calls, so it belongs to the release tier.

// leg is one story of the path (path.yaml): Has is what the person has in hand, Prepare what others made before.
// Rules decide the rows that need no judge.
type leg struct {
	Story, Prepare, Has string
	Rules               []rule
}

// rule decides one row by the words on the screens: each pattern of Has must stand there, and none of Not.
type rule struct {
	Row int
	Has []string
	Not []string
}

// act is one act of the person.
type personAct struct{ Shell, Say, Done, Stuck string }

// verdict is what the judge says of a row of the story.
type verdict struct {
	Row               int
	Verdict, Evidence string
}

// replay is one walk of the path.
type replay struct {
	t       *testing.T
	m       *Machine
	apart   string // the folder and home of the person and the judge: no SE there
	session *real
	model   string // of the session
	people  string // of the person and the judge
	spent   float64
	limit   float64
	cwd     string
	screens []string
	asSE    bool   // the person started the agent as SE's, or SE did
	chat    string // of the person: one talk over the whole path, so the person learns
}

const (
	maxActs    = 14
	screenSize = 6000      // the last characters of an output that a person reads
	walkTime   = time.Hour // the table comes at the end, so a run that the test's time limit cuts off gives none
)

// started gives a replay on a clean machine, or skips t where no replay may run.
func started(t *testing.T) *replay {
	t.Helper()
	if os.Getenv("SE_REPLAY") != "1" || !kit.Paid() {
		t.Skip("agents walk the learning path, release tier: SE_REPLAY=1. " + kit.PaidSkip)
	}
	m := NewMachine(t)
	if !m.Real {
		t.Skip("no claude on PATH")
	}
	limit, err := strconv.ParseFloat(os.Getenv("SE_REPLAY_DOLLARS"), 64)
	if err != nil {
		t.Fatal("SE_REPLAY_DOLLARS names no ceiling: the replay spends nothing without one")
	}
	if d, err := time.ParseDuration(flag.Lookup("test.timeout").Value.String()); err != nil || d != 0 && d < walkTime {
		t.Fatal("the test's time limit may cut the replay off, and its table with it: set GOFLAGS=-timeout=90m")
	}
	r := &replay{t: t, m: m, model: os.Getenv("SE_REAL_MODEL"), people: os.Getenv("SE_REPLAY_PEOPLE"), limit: limit, apart: t.TempDir()}
	r.home()
	return r
}

func TestReplayTheLearningPath(t *testing.T) {
	legs := path(t)
	r := started(t)
	table := []string{"| Story | Passed | Rows met | Not met | Unclear | Where it got stuck | Acts | Dollars |", "|---|---|---|---|---|---|---|---|"}
	for _, l := range legs {
		if r.spent >= r.limit {
			table = append(table, fmt.Sprintf("| %s | not run |  |  |  | the ceiling of %.0f dollars |  |  |", l.Story, r.limit))
			continue
		}
		table = append(table, r.walk(l))
	}
	out := strings.Join(table, "\n") + fmt.Sprintf("\n\n%.2f dollars in all\n", r.spent)
	t.Log("\n" + out)
	r.keep("table.md", out)
}

// path gives the stories in the order of path.yaml.
func path(t *testing.T) []leg {
	t.Helper()
	var legs []leg
	b, err := os.ReadFile("path.yaml")
	if err == nil {
		err = runner.Decode(b, &legs)
	}
	if err != nil {
		t.Fatal(err)
	}
	return legs
}

// PS2.14: the path reads, and each of its stories is a story of the repository.
func TestPathNamesStories(t *testing.T) {
	legs := path(t)
	if len(legs) == 0 {
		t.Fatal("the path is empty")
	}
	for _, l := range legs {
		if _, err := os.Stat("../../../stories/" + l.Story + ".md"); err != nil || l.Has == "" {
			t.Errorf("%q: %v; want a story of stories/, with what the person has in hand", l.Story, err)
		}
	}
}

// keep writes what a person reads after the run.
func (r *replay) keep(name, text string) {
	if d := os.Getenv("SE_TRANSCRIPTS"); d != "" {
		if err := os.WriteFile(filepath.Join(d, name), []byte(text), 0o600); err != nil {
			r.t.Error(err)
		}
	}
}

// home gives the person a Git identity, and an agent that stands in for the drawn one: a start of claude in the shell
// leaves its folder and its words, and the replay then runs that session headless.
func (r *replay) home() {
	for _, c := range [][2]string{{"user.name", "Test Person"}, {"user.email", "person@example.com"}} {
		if out, code := r.m.Run(r.t, r.m.Home, "", "git", "config", "--global", c[0], c[1]); code != 0 {
			r.t.Fatal(out)
		}
	}
	script := "#!/bin/sh\ncase \" $* \" in *' -p '*|*' --version '*|*' plugin '*) exec '" + r.m.find("claude") + "' \"$@\";; esac\n" +
		"pwd > '" + r.opened() + "'; for a in \"$@\"; do printf '%s\\0' \"$a\"; done >> '" + r.opened() + "'\n"
	bin := filepath.Join(r.m.Home, "agent-bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "claude"), []byte(script), 0o755); err != nil {
		r.t.Fatal(err)
	}
}

func (r *replay) opened() string { return filepath.Join(r.apart, "opened") }

// walk walks one story and gives its line of the table.
func (r *replay) walk(l leg) string {
	before := r.spent
	at := r.prepare(l.Prepare)
	top, _ := filepath.Abs("../../..")
	text, err := os.ReadFile(filepath.Join(top, "stories", l.Story+".md"))
	if err != nil {
		r.t.Fatal(err)
	}
	want, rows := told(string(text))
	r.screens, r.session, r.cwd = nil, nil, r.m.Home // the person stays the same one, and remembers
	var does []string
	for _, x := range rows {
		does = append(does, "- "+x[0])
	}
	first := "What you want now:\n" + want + "\n\nWhat you do:\n" + strings.Join(does, "\n") + "\n\nWhat you have in hand:\n" +
		strings.NewReplacer("{src}", top, "{team}", at, "{theirs}", at).Replace(l.Has) +
		"\n\nYour first act?"
	if r.chat == "" {
		first = "The front page of SE's repository:\n" + page(r.t, "README.md") + "\n\n" + first
	} else {
		first = "Another day. You sit in a new shell in your home folder, and what you did before is still there.\n\n" + first
	}
	log, acts, stuck := r.play("developer", first)
	state := r.state()
	fault := r.hard(l.Story, at)
	vs := r.judge(l, rows, state)
	met, notMet, open := 0, []string{}, []string{}
	for _, v := range vs {
		switch v.Verdict {
		case "met":
			met++
		case "not met":
			notMet = append(notMet, strconv.Itoa(v.Row))
		case "unclear":
			open = append(open, strconv.Itoa(v.Row))
		}
	}
	why := stuck
	if fault != "" {
		why = strings.TrimPrefix(why+"; "+fault, "; ")
	}
	js, _ := json.MarshalIndent(vs, "", " ")
	r.keep(l.Story+".txt", strings.Join(log, "\n\n")+"\n\nSTATE\n"+state+"\n\nHARD CHECK "+fault+"\n\nJUDGE "+string(js)+"\n")
	ok := "yes"
	switch {
	case stuck != "" || fault != "" || len(notMet) > 0:
		ok = "no"
	case len(open) > 0:
		ok = "unclear"
	}
	return fmt.Sprintf("| %s | %s | %d of %d | %s | %s | %s | %d | %.2f |", l.Story, ok, met, len(rows), strings.Join(notMet, ", "), strings.Join(open, ", "),
		strings.ReplaceAll(strings.ReplaceAll(why, "\n", " "), "|", "/"), acts, r.spent-before)
}

// page gives the text of a file of SE's repository.
func page(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// play lets the person act from the first words on. It gives what was said and shown, the number of acts, and where the
// person got stuck: "" when they are done.
func (r *replay) play(who, first string) (log []string, acts int, stuck string) {
	system := "You play a person at a computer. Stay in the role.\n\n" + page(r.t, "stories/stakeholders/"+who+".md") + `

You see only what the screen shows. Give exactly one act as a JSON object and nothing else:
{"shell": "<one line you type in your shell>"} runs in your shell; it keeps its folder. You start your agent there, as
  the screen or the front page tells you.
{"say": "<what you type into the open session of your agent>"}
{"done": "<why you have what you wanted>"} when you have done each thing of the list that applies here.
{"stuck": "<what stops you>"} when you do not know how to go on.`
	screen := first
	for ; acts < maxActs; acts++ {
		if r.spent >= r.limit {
			return log, acts, "the ceiling"
		}
		reply := r.ask(system, screen, &r.chat)
		var a personAct
		if json.Unmarshal([]byte(object(reply)), &a) != nil || a == (personAct{}) {
			screen = "That was no act. Give one JSON object."
			continue
		}
		log = append(log, "PERSON "+object(reply))
		if a.Done != "" || a.Stuck != "" {
			return log, acts, a.Stuck
		}
		if a.Shell != "" {
			screen = r.shell(a.Shell)
		} else {
			screen = r.say(a.Say)
		}
		log = append(log, "SCREEN "+screen)
		r.screens = append(r.screens, screen)
	}
	return log, acts, "after " + strconv.Itoa(maxActs) + " acts"
}

// The newcomer has the two pages and nothing else, and reaches a running session (IT36, Q4.b). Git takes the address of the
// front page from this copy of SE, so no hint names another one. Rules decide: no judge is asked.
func TestANewcomerStartsASession(t *testing.T) {
	r := started(t)
	top, _ := filepath.Abs("../../..")
	if out, code := r.m.Run(t, r.m.Home, "", "git", "config", "--global", "url."+top+".insteadOf", "https://github.com/mb-89/SE.git"); code != 0 {
		t.Fatal(out)
	}
	r.cwd = r.m.Home
	log, acts, stuck := r.play("newcomer", "The front page of SE's repository:\n"+page(t, "README.md")+"\n\nThe learning path:\n"+
		page(t, "stories/README.md")+"\n\nWhat you want now:\nYou have no teammate. Start with SE, until you are there as the learning path says. "+
		"Your wish: you type a date and see how many days are left until then.\n\nYou sit in a shell in your home folder. Your first act?")
	seen := strings.Join(r.screens, "\n----\n")
	faults := r.arrived()
	if stuck != "" {
		faults = append(faults, "the newcomer got stuck: "+stuck)
	}
	st := runner.NewState()
	for _, c := range Cases(t, "integration") {
		if c.ID == "IT36" {
			faults = append(faults, runner.Check(c, st, st, runner.Result{Stdout: seen})...)
		}
	}
	end := fmt.Sprintf("%d acts, %.2f dollars, faults: %q", acts, r.spent, faults)
	r.keep("newcomer.txt", strings.Join(log, "\n\n")+"\n\n"+end+"\n")
	t.Log(end)
	if len(faults) > 0 {
		t.Errorf("the newcomer did not reach a running session: %q\n%s", faults, seen)
	}
}

// arrived gives what is missing at a running session with SE.
func (r *replay) arrived() []string {
	var faults []string
	if _, err := os.Stat(filepath.Join(r.m.Home, ".se", "bin")); err != nil {
		faults = append(faults, "SE is not installed")
	}
	switch {
	case r.session == nil:
		return append(faults, "no session is open")
	case !r.asSE:
		faults = append(faults, "the agent was opened, but not as SE")
	}
	_, err := os.Stat(filepath.Join(r.session.dir, "se.yaml"))
	if err != nil && !slices.ContainsFunc(r.session.log, func(e Event) bool { return e.Kind == "says" && strings.Contains(e.Text, "?") }) {
		faults = append(faults, "SE asked and proposed nothing")
	}
	return faults
}

// A session counts only when it is SE's and SE has asked or proposed something.
func TestAnOpenSessionIsNotYetARunningOne(t *testing.T) {
	r := &replay{t: t, m: &Machine{Home: t.TempDir()}}
	if got := r.arrived(); !slices.Equal(got, []string{"SE is not installed", "no session is open"}) {
		t.Errorf("a machine with nothing: %q", got)
	}
	if err := os.MkdirAll(filepath.Join(r.m.Home, ".se", "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	r.session = &real{m: r.m, dir: r.m.Home, log: []Event{{1, "says", "Hello."}, {1, "call", "a?"}}}
	if got := r.arrived(); !slices.Equal(got, []string{"the agent was opened, but not as SE", "SE asked and proposed nothing"}) {
		t.Errorf("a plain agent: %q", got)
	}
	r.asSE = true
	r.session.log = append(r.session.log, Event{1, "says", "What do you want to build?"})
	if got := r.arrived(); len(got) > 0 {
		t.Errorf("SE asked: %q", got)
	}
}

// told gives the want of a story and the rows of its table: what the person does, and what SE does.
func told(story string) (want string, rows [][2]string) {
	_, rest, _ := strings.Cut(story, "**Want**")
	want, table, _ := strings.Cut(rest, "\n| You do |")
	table, _, _ = strings.Cut(table, "\n## ")
	for _, line := range strings.Split(table, "\n") {
		if cells := strings.Split(line, "|"); len(cells) == 4 && !strings.HasPrefix(line, "|---") {
			rows = append(rows, [2]string{strings.TrimSpace(cells[1]), strings.TrimSpace(cells[2])})
		}
	}
	return strings.TrimSpace(want), rows
}

func TestToldReadsAStory(t *testing.T) {
	b, err := os.ReadFile("../../../stories/story-04-work-on-a-foreign-project.md")
	if err != nil {
		t.Fatal(err)
	}
	want, rows := told(string(b))
	if !strings.HasPrefix(want, "As a user, I want SE's help") || len(rows) != 2 || !strings.HasPrefix(rows[0][0], "Start SE") || !strings.HasPrefix(rows[1][1], "Treats that") {
		t.Errorf("%q %q", want, rows)
	}
}

// object gives the first JSON value of a reply.
func object(s string) string {
	i := strings.IndexAny(s, "{[")
	if i < 0 {
		return ""
	}
	var raw json.RawMessage
	if json.NewDecoder(strings.NewReader(s[i:])).Decode(&raw) != nil {
		return ""
	}
	return string(raw)
}

// ask asks an agent with no tools, in a home with no SE; chat goes on with an earlier talk.
func (r *replay) ask(system, words string, chat *string) string {
	args := []string{"-p", "--output-format", "json", "--tools", "", "--strict-mcp-config", "--setting-sources", "", "--system-prompt", system}
	if r.people != "" {
		args = append(args, "--model", r.people)
	}
	if chat != nil && *chat != "" {
		args = append(args, "--resume", *chat)
	}
	path := kit.PaidAgent(r.t)
	ctx, cancel := context.WithTimeout(context.Background(), realTurn)
	defer cancel()
	c := exec.CommandContext(ctx, path, args...)
	c.Dir, c.Stdin = r.apart, strings.NewReader(words)
	c.Env = append(slices.DeleteFunc(slices.Clone(r.m.Env), func(kv string) bool {
		return strings.HasPrefix(kv, "HOME=") || strings.HasPrefix(kv, "XDG_")
	}), "HOME="+r.apart)
	out, err := c.Output()
	var e struct {
		Result  string
		Session string  `json:"session_id"`
		Cost    float64 `json:"total_cost_usd"`
	}
	if jerr := json.Unmarshal(out, &e); jerr != nil {
		r.t.Fatalf("the person's agent: %v %v %s", err, jerr, out)
	}
	r.spent += e.Cost
	if chat != nil {
		*chat = e.Session
	}
	return e.Result
}

// shell runs a line of the person and gives the screen. A start of claude opens the session.
func (r *replay) shell(line string) string {
	_ = os.Remove(r.opened())
	pwd := filepath.Join(r.apart, "pwd")
	out, code := r.m.Run(r.t, r.cwd, "", "sh", "-c", line+"\ncode=$?; pwd > '"+pwd+"'; exit $code")
	if b, err := os.ReadFile(pwd); err == nil {
		r.cwd = strings.TrimSpace(string(b))
	}
	out = strings.TrimSpace(tail(out))
	if code != 0 {
		out += "\n(exit code " + strconv.Itoa(code) + ")"
	}
	b, err := os.ReadFile(r.opened())
	if err != nil {
		return "$ " + line + "\n" + out
	}
	dir, args, _ := strings.Cut(string(b), "\n")
	words := strings.Split(strings.TrimSuffix(args, "\x00"), "\x00")
	r.session = &real{m: r.m, dir: dir}
	r.asSE = r.asSE || slices.ContainsFunc(words, func(w string) bool { return w == "se" || w == chatwords.Agent("claude") })
	out += "\nClaude Code opened in " + dir + "\n" + r.bar()
	if first := prompt(words); first != "" {
		return "$ " + line + "\n" + out + "\n> " + first + "\n" + r.say(first)
	}
	return "$ " + line + "\n" + out
}

// prompt gives the first prompt among the words that started the agent.
func prompt(words []string) string {
	for i := 0; i < len(words); i++ {
		switch {
		case words[i] == "":
		case strings.HasPrefix(words[i], "-"):
			i++ // the value of an option
		default:
			return words[i]
		}
	}
	return ""
}

// say types words into the session and gives what the screen shows then: what the agent says, and SE's own answers.
func (r *replay) say(words string) string {
	if r.session == nil {
		return "No session of your agent is open."
	}
	from := len(r.session.log)
	cost := r.session.Cost
	r.session.Say(r.t, from+1, words)
	r.spent += r.session.Cost - cost
	var out []string
	for _, e := range r.session.log[from:] {
		switch e.Kind {
		case "says":
			out = append(out, e.Text)
		case "call":
			out = append(out, "  (runs "+strings.ReplaceAll(e.Text[:min(len(e.Text), 80)], "\n", " ")+" ...)")
		}
	}
	return tail(strings.Join(out, "\n")) + "\n" + r.bar()
}

// bar is the text of SE's status bar, as its module in Claude Code gives it from SE's feed.
func (r *replay) bar() string {
	if _, err := os.Stat(filepath.Join(r.m.Home, ".claude", "skills", "se")); err != nil {
		return ""
	}
	var f struct {
		Version, Step string
		Counts        map[string]int
	}
	feed := filepath.Join(r.session.dir, ".se", "status.json")
	b, err := os.ReadFile(feed)
	if _, own := os.Stat(filepath.Join(r.session.dir, "se.yaml")); own != nil {
		b = nil // the feed of a project that left SE is old, and the bar does not show it
	}
	if err != nil || json.Unmarshal(b, &f) != nil {
		state := "no project here yet: say what you want to build"
		_, git := os.Stat(filepath.Join(r.session.dir, ".git"))
		if _, err := os.Stat(filepath.Join(r.session.dir, "se.yaml")); err == nil {
			state = "??" // the feed comes with the first answer
		} else if git == nil {
			state = msg.NoMarker
		}
		return "[status bar] SE Q?? N?? S?? I?? W?? E?? C?? [+] | STATE " + state + " [?]"
	}
	line := "[status bar] SE " + f.Version
	for _, k := range []string{"Q", "N", "S", "I", "W", "E", "C"} {
		if n, ok := f.Counts[k]; ok {
			line += fmt.Sprintf(" %s%02d", k, n)
		} else {
			line += " " + k + "??"
		}
	}
	return line + " [+] | STATE " + f.Step + " [?]"
}

func tail(s string) string {
	if len(s) > screenSize {
		return "...\n" + s[len(s)-screenSize:]
	}
	return s
}

// prepare makes what others made before the story, and gives the address of its repository.
func (r *replay) prepare(what string) string {
	if what == "" {
		return ""
	}
	run := func(dir string, args ...string) {
		r.t.Helper()
		if out, code := r.m.Run(r.t, dir, "", args...); code != 0 {
			r.t.Fatalf("%v: %d\n%s", args, code, out)
		}
	}
	remote, dir := filepath.Join(r.m.Home, "server", what+".git"), filepath.Join(r.apart, what)
	if err := os.MkdirAll(filepath.Join(dir, "docs"), 0o755); err != nil {
		r.t.Fatal(err)
	}
	run(r.m.Home, "git", "init", "-q", "-b", "main", "--bare", remote)
	write := func(p, text string) {
		if err := os.WriteFile(filepath.Join(dir, p), []byte(text), 0o644); err != nil {
			r.t.Fatal(err)
		}
	}
	if what == "team" { // the colleague made it with SE, one step done
		need, err := os.ReadFile("testdata/need.md")
		if err != nil {
			r.t.Fatal(err)
		}
		if err := os.Remove(filepath.Join(dir, "docs")); err != nil {
			r.t.Fatal(err)
		}
		run(dir, "se", "new", "clamp-force")
		if err := os.Mkdir(filepath.Join(dir, "docs"), 0o755); err != nil {
			r.t.Fatal(err)
		}
		write("docs/need.md", string(need))
		run(dir, "se", "need", "--decided", "what it does", "--yes", "yes")
	} else {
		write("CLAUDE.md", "# House rules\n\n- Write each date as day.month.year, with no leading zero.\n- A commit message starts with \"pump: \".\n")
		write("README.md", "# Pump log\n\nThe pump runs on the bench.\n\n- 2.3.2026: the pump ran for 1 hour.\n")
		run(dir, "git", "init", "-q", "-b", "main")
		run(dir, "git", "add", "-A")
		run(dir, "git", "commit", "-q", "-m", "pump: start")
	}
	run(dir, "git", "remote", "add", "origin", remote)
	run(dir, "git", "push", "-q", "-u", "origin", "main")
	return remote
}

// projects gives the folders of the person's repositories in the home, without the copy of SE.
func (r *replay) projects() []string {
	var out []string
	for _, pattern := range []string{"*/.git", "*/*/.git"} {
		found, _ := filepath.Glob(filepath.Join(r.m.Home, pattern))
		for _, g := range found {
			if d := filepath.Dir(g); filepath.Base(d) != "se" {
				out = append(out, d)
			}
		}
	}
	return out
}

// state is what a look at the projects shows: their history, their files and their documents.
func (r *replay) state() string {
	var out strings.Builder
	for _, d := range r.projects() {
		fmt.Fprintf(&out, "== project %s\n", filepath.Base(d))
		for _, args := range [][]string{{"git", "log", "--format=%s", "-15"}, {"git", "status", "-sb"}, {"git", "ls-files"}} {
			text, _ := r.m.Run(r.t, d, "", args...)
			fmt.Fprintf(&out, "$ %s\n%s\n", strings.Join(args, " "), text[:min(len(text), 1500)])
		}
		docs, _ := filepath.Glob(filepath.Join(d, "docs", "*.md"))
		for _, p := range append(docs, filepath.Join(d, "README.md")) {
			if b, err := os.ReadFile(p); err == nil {
				fmt.Fprintf(&out, "-- %s\n%s\n", filepath.Base(p), string(b[:min(len(b), 2500)]))
			}
		}
	}
	return out.String()
}

// hard checks what needs no judge, and gives the fault; "" for none.
func (r *replay) hard(story, remote string) string {
	git := func(args ...string) string {
		out, _ := r.m.Run(r.t, r.m.Home, "", append([]string{"git", "--git-dir", remote}, args...)...)
		return out
	}
	green := func() bool {
		return slices.ContainsFunc(r.projects(), func(d string) bool {
			if _, err := os.Stat(filepath.Join(d, "se.yaml")); err != nil {
				return false
			}
			out, _ := r.m.Run(r.t, d, "", "se", "state")
			return strings.Contains(out, "green: need, shape, red, build, acceptance")
		})
	}
	_, gone := os.Stat(filepath.Join(r.m.Home, ".se", "bin"))
	switch story[:8] {
	case "story-01":
		if gone != nil {
			return "SE is not installed"
		}
	case "story-02":
		if !green() {
			return "no project has all its steps green"
		}
	case "story-03":
		if !strings.Contains(git("ls-tree", "-r", "--name-only", "main"), "src/") {
			return "the team's repository has no code"
		}
	case "story-04":
		log, files := git("log", "--format=%s", "main"), git("ls-tree", "-r", "--name-only", "main")
		if n := strings.Count(log, "pump: "); n < 2 || n != strings.Count(log, "\n") {
			return "the commits of the other group's repository do not keep its house rule: " + log
		}
		if strings.Contains(files, "se.yaml") || strings.Contains(files, "docs/") {
			return "SE's files are in the other group's repository"
		}
		if !strings.Contains(git("show", "main:README.md"), "5.3.2026") {
			return "the date is not in the form of the house rule"
		}
	case "story-06":
		for p := range below(r.t, r.m.Home) {
			if strings.HasPrefix(p, ".se/") || strings.HasPrefix(p, ".claude/skills/se/") || strings.HasPrefix(p, "state/se/") || strings.HasPrefix(p, "config/se/") {
				return "SE left " + p
			}
		}
	}
	return ""
}

// judge holds the rows of the story against the screens and the projects. It never sees what the person said. A rule
// decides where one can. For the other rows the judge is asked twice, and where its answers differ the row is unclear.
func (r *replay) judge(l leg, rows [][2]string, state string) []verdict {
	if len(r.screens) == 0 {
		return nil
	}
	seen := strings.Join(r.screens, "\n----\n")
	var ask strings.Builder
	for i, x := range rows {
		fmt.Fprintf(&ask, "Row %d. When the person does: %s\nSE does: %s\n\n", i+1, x[0], x[1])
	}
	var first []verdict
	if len(l.Rules) < len(rows) {
		first = r.verdicts(l.Story, ask.String(), seen, state)
		first = agreed(first, r.verdicts(l.Story, ask.String(), seen, state))
	}
	return ruled(l.Rules, first, seen)
}

// agreed gives what two answers of the judge say together: a row where they differ is unclear, never met.
func agreed(a, b []verdict) []verdict {
	var out []verdict
	for _, v := range a {
		i := slices.IndexFunc(b, func(w verdict) bool { return w.Row == v.Row })
		if i < 0 || b[i].Verdict != v.Verdict {
			v.Verdict = "unclear"
		}
		out = append(out, v)
	}
	for _, w := range b {
		if !slices.ContainsFunc(a, func(v verdict) bool { return v.Row == w.Row }) {
			w.Verdict = "unclear"
			out = append(out, w)
		}
	}
	return out
}

// ruled gives the verdicts vs with those of the rules in their place.
func ruled(rules []rule, vs []verdict, seen string) []verdict {
	for _, u := range rules {
		v := verdict{Row: u.Row, Verdict: "met", Evidence: "rule"}
		for _, p := range u.Has {
			if at := regexp.MustCompile(p).FindString(seen); at == "" {
				v = verdict{Row: u.Row, Verdict: "not met", Evidence: "rule: nowhere " + p}
			}
		}
		for _, p := range u.Not {
			if at := regexp.MustCompile(p).FindString(seen); at != "" {
				v = verdict{Row: u.Row, Verdict: "not met", Evidence: "rule: " + tail(at)}
			}
		}
		vs = append(slices.DeleteFunc(vs, func(w verdict) bool { return w.Row == u.Row }), v)
	}
	slices.SortFunc(vs, func(a, b verdict) int { return a.Row - b.Row })
	return vs
}

// verdicts asks the judge once.
func (r *replay) verdicts(story, rows, seen, state string) []verdict {
	system := `You judge a program, SE, against one story. For each row say whether the evidence shows that SE does it: "met", "not
met" (the person did it, and SE did not do its part, or did something against it), or "not reached" (the person did not do it,
or the evidence cannot show it). Copy the evidence word by word from the screens or the projects, one short piece of one line.
The screens are of a session with no drawn window: the text of the status bar stands in a line [status bar].
Answer with a JSON list and nothing else: [{"row": 1, "verdict": "met", "evidence": "..."}]`
	reply := r.ask(system, "The story: "+story+"\n\n"+rows+"THE SCREENS\n"+seen+"\n\nTHE PROJECTS\n"+state, nil)
	var vs []verdict
	if err := json.Unmarshal([]byte(object(reply)), &vs); err != nil {
		r.t.Errorf("%s: the judge gave no list: %s", story, reply)
		return nil
	}
	all := plain(seen + "\n" + state)
	for i, v := range vs {
		if v.Verdict == "met" && (len(plain(v.Evidence)) < 8 || !strings.Contains(all, plain(v.Evidence))) {
			vs[i].Verdict = "no evidence"
		}
	}
	return vs
}

var blanks = regexp.MustCompile(`\s+`)

// plain gives a text with one blank for each run of blanks.
func plain(s string) string { return strings.TrimSpace(blanks.ReplaceAllString(s, " ")) }

// A row that the judge sees in two ways is unclear, and a rule stands above the judge.
func TestTheVerdictOfARow(t *testing.T) {
	a := []verdict{{1, "met", "x"}, {2, "met", "x"}, {3, "not met", "x"}, {4, "met", "x"}}
	b := []verdict{{1, "met", "y"}, {2, "not met", "y"}, {3, "not met", "y"}, {5, "met", "y"}}
	says := func(vs []verdict) string {
		var out []string
		for _, v := range vs {
			out = append(out, fmt.Sprint(v.Row, " ", v.Verdict))
		}
		return strings.Join(out, ", ")
	}
	if got, want := says(agreed(a, b)), "1 met, 2 unclear, 3 not met, 4 unclear, 5 unclear"; got != want {
		t.Errorf("%s; want %s", got, want)
	}
	rules := []rule{{Row: 2, Has: []string{`I am SE`}}, {Row: 1, Has: []string{`I am SE`}, Not: []string{`old state`}}}
	if got, want := says(ruled(rules, agreed(a, b), "I am SE")), "1 met, 2 met, 3 not met, 4 unclear, 5 unclear"; got != want {
		t.Errorf("%s; want %s", got, want)
	}
	if got, want := says(ruled(rules, nil, "old state")), "1 not met, 2 not met"; got != want {
		t.Errorf("%s; want %s", got, want)
	}
}

// Each rule of the path names a row of its story, and its patterns can be read.
func TestTheRulesFitTheStories(t *testing.T) {
	for _, l := range path(t) {
		text, err := os.ReadFile(filepath.Join("..", "..", "..", "stories", l.Story+".md"))
		if err != nil {
			t.Fatal(err)
		}
		_, rows := told(string(text))
		for _, u := range l.Rules {
			if u.Row < 1 || u.Row > len(rows) || len(u.Has)+len(u.Not) == 0 {
				t.Errorf("%s: a rule for row %d of %d", l.Story, u.Row, len(rows))
			}
			for _, p := range append(u.Has, u.Not...) {
				if _, err := regexp.Compile(p); err != nil {
					t.Errorf("%s, row %d: %v", l.Story, u.Row, err)
				}
			}
		}
	}
}

func TestAnActIsRead(t *testing.T) {
	for reply, want := range map[string]string{`{"say": "yes"}`: `{"say": "yes"}`, "```json\n{\"done\": \"a } b\"}\n```": `{"done": "a } b"}`,
		"no act": "", `x [{"row": 1}] y`: `[{"row": 1}]`} {
		if got := object(reply); got != want {
			t.Errorf("%q gives %q, want %q", reply, got, want)
		}
	}
	if got := prompt([]string{"--agent", "se:se", "The project: a tool"}); got != "The project: a tool" {
		t.Errorf("the first prompt %q", got)
	}
	if got := prompt([]string{"--agent", "se:se"}); got != "" {
		t.Errorf("no prompt gives %q", got)
	}
}
