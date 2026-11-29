package timeline_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"se/components/render/obs"
	"se/components/render/timeline"
)

// fakeObs is a door whose obs-document writes the notes it was given to its destination as JSON,
// each build recorded with its generation time; obs's module and its adapter are placed, as SE's
// suite places them.
type fakeObs struct {
	door    *obs.Door
	builds  []string // each build's SOURCE_DATE_EPOCH
	answer  obs.Result
	asked   []obs.Call
	errs    *bytes.Buffer
	sources []string
}

const python = "/obs/python"

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func newObs(t *testing.T) *fakeObs {
	t.Helper()
	f := &fakeObs{errs: &bytes.Buffer{}}
	se, machine := t.TempDir(), t.TempDir()
	const style = "obs-html-style-generic"
	versions := map[string]string{obs.Adapter: "0.6.1", style: "1.0.0"}
	var lock, listing strings.Builder
	listing.WriteString(`{"components": [`)
	for i, name := range []string{obs.Adapter, style} {
		lock.WriteString("[components." + name + "]\nversion = \"" + versions[name] + "\"\nref = \"" + strings.Repeat("a", 40) + "\"\n\n")
		kind := map[string]string{obs.Adapter: "adapter", style: "style"}[name]
		if i > 0 {
			listing.WriteString(", ")
		}
		listing.WriteString(`{"name": "` + name + `", "kind": "` + kind + `", "version": "` + versions[name] + `", "commit": "` + strings.Repeat("0", 40) + `"}`)
	}
	listing.WriteString("]}")
	write(t, filepath.Join(se, "se.lock"), lock.String())
	write(t, filepath.Join(se, ".se", "modules", obs.Adapter, "se.toml"), "[components."+style+"]\nversion = \"^1.0\"\n")
	write(t, filepath.Join(machine, "components.json"), listing.String())
	adapter := filepath.Join(machine, "components", obs.Adapter)
	write(t, filepath.Join(adapter, "adapter.json"), `{"name": "obs-html"}`)
	write(t, filepath.Join(adapter, "se.toml"), "[components."+style+"]\nversion = \"^1.0\"\n")
	f.door = &obs.Door{SE: se, Env: []string{obs.Variable + "=/obs", "OBS_LOCAL_FOLDER=" + machine}, Stderr: f.errs,
		Run: f.run, Sleep: func(time.Duration) {}}
	return f
}

func flag(argv []string, name string) string {
	for i, word := range argv {
		if word == name && i+1 < len(argv) {
			return argv[i+1]
		}
	}
	return ""
}

func (f *fakeObs) run(_ context.Context, c obs.Call) obs.Result {
	f.asked = append(f.asked, c)
	if len(c.Argv) > 1 && c.Argv[len(c.Argv)-2] == "-c" {
		return obs.Result{Stdout: python + "\n"}
	}
	if c.Argv[0] != python || c.Argv[2] != "obs.document" {
		return obs.Result{Code: 1, Stderr: "unexpected " + strings.Join(c.Argv, " ")}
	}
	for _, entry := range c.Env {
		if epoch, ok := strings.CutPrefix(entry, "SOURCE_DATE_EPOCH="); ok {
			f.builds = append(f.builds, epoch)
		}
	}
	source := flag(c.Argv, "--source")
	f.sources = append(f.sources, source)
	notes := map[string]string{}
	folder := filepath.Dir(source)
	filepath.WalkDir(folder, func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			data, _ := os.ReadFile(path)
			rel, _ := filepath.Rel(folder, path)
			notes[filepath.ToSlash(rel)] = string(data)
		}
		return nil
	})
	data, _ := json.MarshalIndent(notes, "", " ")
	if err := os.WriteFile(flag(c.Argv, "--destination"), data, 0o644); err != nil {
		return obs.Result{Code: 1, Stderr: err.Error()}
	}
	answer := f.answer
	answer.Stdout = strings.ReplaceAll(answer.Stdout, "<folder>", folder)
	return answer
}

func builtNotes(t *testing.T, path string) map[string]string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var notes map[string]string
	if err := json.Unmarshal(data, &notes); err != nil {
		t.Fatal(err)
	}
	return notes
}

// run is Main with o, the fake door, no token and post.
func run(f *fakeObs, o timeline.Options, post timeline.Poster, at time.Time) (int, string, string) {
	var out, errs bytes.Buffer
	code := timeline.Main(context.Background(), o, f.door, func(string) string { return "" }, post, at, &out, &errs)
	return code, out.String(), errs.String()
}

func saveJSON(t *testing.T, path string, s *timeline.Snapshot) string {
	t.Helper()
	write(t, path, string(s.JSON()))
	return path
}

func epoch(at time.Time) string { return strconv.FormatInt(at.Unix(), 10) }

// The command (requirement 5).

func TestThePageBuildsFromASnapshotWithNoNetwork(t *testing.T) {
	f := newObs(t)
	dir := t.TempDir()
	source := saveJSON(t, filepath.Join(dir, "snapshot.json"), only(issue(1, "in-progress")))
	destination := filepath.Join(dir, "site", "timeline.html")
	code, out, errs := run(f, timeline.Options{Snapshot: source, Destination: destination}, nil, time.Time{})
	if code != 0 {
		t.Fatalf("%d: %s", code, errs)
	}
	if _, ok := builtNotes(t, destination)["entries/a-1.md"]; !ok {
		t.Error("the build lacks the row's note")
	}
	same(t, "builds", f.builds, []string{epoch(now)})
	same(t, "said", out, "timeline: wrote "+destination+" (1 rows)\n")
}

func config(t *testing.T, lines ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "se.toml")
	write(t, path, strings.Join(lines, "\n")+"\n")
	return path
}

// absoluteConfig is a se.toml naming its repositories as <owner>/<repo>, which needs no origin.
func absoluteConfig(t *testing.T) string {
	return config(t, "[work]", `repositories = ["alice/SE", "alice/obs"]`)
}

func readyRepositories(names ...string) map[string]map[string]any {
	found := map[string]map[string]any{}
	for _, name := range names {
		found[name] = map[string]any{"issues": []any{node(1, map[string]any{"labels": labelled("ready")})}, "tags": []any{}}
	}
	return found
}

func TestAReadSavesItsSnapshotAndRebuildsTheSameNotes(t *testing.T) {
	f := newObs(t)
	github := newGitHub(readyRepositories("alice/SE", "alice/obs"))
	dir := t.TempDir()
	saved, first, second := filepath.Join(dir, "snap.json"), filepath.Join(dir, "a.html"), filepath.Join(dir, "b.html")
	if code, _, errs := run(f, timeline.Options{Config: absoluteConfig(t), Destination: first, SaveSnapshot: saved}, github.post, now); code != 0 {
		t.Fatalf("%d: %s", code, errs)
	}
	same(t, "calls", len(github.calls), 2)
	if code, _, errs := run(f, timeline.Options{Snapshot: saved, Destination: second}, nil, time.Time{}); code != 0 {
		t.Fatalf("%d: %s", code, errs)
	}
	one, _ := os.ReadFile(first)
	two, _ := os.ReadFile(second)
	if !bytes.Equal(one, two) {
		t.Error("the rebuild differs from the build")
	}
	same(t, "builds", f.builds, []string{epoch(now), epoch(now)})
}

func TestAReadWithoutATokenIsASetupError(t *testing.T) {
	f := newObs(t)
	code, _, errs := run(f, timeline.Options{Config: absoluteConfig(t), Destination: filepath.Join(t.TempDir(), "t.html")}, nil, now)
	if code != 2 || errs != "timeline: GitHub's GraphQL API needs a token; set GITHUB_TOKEN (or build from --snapshot)\n" {
		t.Fatalf("%d: %s", code, errs)
	}
}

func TestATokenFromTheEnvironmentLetsTheReadRun(t *testing.T) {
	f := newObs(t)
	var errs bytes.Buffer
	asked := []string{}
	env := func(name string) string { asked = append(asked, name); return map[string]string{"GH_TOKEN": "x"}[name] }
	destination := filepath.Join(t.TempDir(), "t.html")
	github := newGitHub(readyRepositories("alice/SE", "alice/obs"))
	code := timeline.Main(context.Background(), timeline.Options{Config: absoluteConfig(t), Destination: destination},
		f.door, env, github.post, now, &bytes.Buffer{}, &errs)
	if code != 0 {
		t.Fatalf("%d: %s", code, errs.String())
	}
	same(t, "asked", asked, []string{"GITHUB_TOKEN", "GH_TOKEN"})
}

func TestARefusedReadWritesNothing(t *testing.T) {
	f := newObs(t)
	refuse := func(context.Context, string, map[string]any) (map[string]any, error) {
		return nil, &timeline.ReadError{Reason: "GitHub answered 502 to the GraphQL read"}
	}
	destination := filepath.Join(t.TempDir(), "t.html")
	code, _, errs := run(f, timeline.Options{Config: absoluteConfig(t), Destination: destination}, refuse, now)
	if code != 1 || errs != "timeline: alice/SE: GitHub answered 502 to the GraphQL read; alice/obs: GitHub answered 502 to the GraphQL read\n" {
		t.Fatalf("%d: %s", code, errs)
	}
	if _, err := os.Stat(destination); err == nil || len(f.builds) != 0 {
		t.Error("a refused read built a page")
	}
}

func TestAnUnreadableSnapshotIsASetupError(t *testing.T) {
	f := newObs(t)
	path := filepath.Join(t.TempDir(), "snap.json")
	write(t, path, `{"read_at": "2026-11-11T15:00:00+00:00"}`)
	code, _, errs := run(f, timeline.Options{Snapshot: path, Destination: filepath.Join(t.TempDir(), "t.html")}, nil, now)
	if code != 2 || errs != "timeline: cannot read the snapshot "+path+": the snapshot has no object repositories\n" {
		t.Fatalf("%d: %s", code, errs)
	}
}

func TestADestinationIsRequired(t *testing.T) {
	code, _, errs := run(newObs(t), timeline.Options{}, nil, now)
	if code != 2 || !strings.Contains(errs, "--destination") {
		t.Fatalf("%d: %s", code, errs)
	}
}

// The build through obs's door.

func TestObsWarningsArePrintedAndAFailedBuildFails(t *testing.T) {
	f := newObs(t)
	dir := t.TempDir()
	source := saveJSON(t, filepath.Join(dir, "snapshot.json"), only(issue(1, "ready")))
	f.answer = obs.Result{Stdout: "WARNING: <folder>/entries/a-1.md: something\n" +
		"warning: generation provenance: cannot resolve the generator commit\n"}
	code, _, errs := run(f, timeline.Options{Snapshot: source, Destination: filepath.Join(dir, "t.html")}, nil, now)
	if code != 0 || errs != "timeline: obs WARNING: <timeline notes>/entries/a-1.md: something\n" {
		t.Fatalf("%d: %q", code, errs)
	}
	f.answer = obs.Result{Stdout: "broke in <folder>\n", Code: 3}
	code, _, errs = run(f, timeline.Options{Snapshot: source, Destination: filepath.Join(dir, "t.html")}, nil, now)
	if code != 1 || errs != "timeline: obs-document failed with exit code 3:\nbroke in <timeline notes>\n\n" {
		t.Fatalf("%d: %q", code, errs)
	}
}

func TestTheBuildHandsObsTheNotesTheConfigAndTheAdapter(t *testing.T) {
	f := newObs(t)
	dir := t.TempDir()
	destination := filepath.Join(dir, "out", "t.html")
	files := map[string]string{"manifest.md": "m", "entries/a-1.md": "n"}
	if code := timeline.Build(context.Background(), f.door, files, destination, readAt, &bytes.Buffer{}); code != 0 {
		t.Fatal(code)
	}
	call := f.asked[len(f.asked)-1]
	same(t, "adapter", flag(call.Argv, "--adapter"), obs.Adapter)
	same(t, "destination", flag(call.Argv, "--destination"), destination)
	same(t, "source", filepath.Base(flag(call.Argv, "--source")), "manifest.md")
	same(t, "notes", builtNotes(t, destination), files)
	if _, err := os.Stat(filepath.Dir(f.sources[0])); err == nil {
		t.Error("the notes outlive the build")
	}
}

func TestADoorWithoutObsOrItsAdapterStopsTheBuild(t *testing.T) {
	f := newObs(t)
	f.door.Env = []string{"OBS_LOCAL_FOLDER=" + t.TempDir()}
	var errs bytes.Buffer
	if code := timeline.Build(context.Background(), f.door, map[string]string{}, filepath.Join(t.TempDir(), "t.html"), readAt, &errs); code != 2 ||
		!strings.HasPrefix(errs.String(), "timeline: se_modules.py sync obs obs-html failed:") {
		t.Fatalf("%d: %s", code, errs.String())
	}
	f = newObs(t)
	f.door.Env[1] = "OBS_LOCAL_FOLDER=" + t.TempDir()
	errs.Reset()
	if code := timeline.Build(context.Background(), f.door, map[string]string{}, filepath.Join(t.TempDir(), "t.html"), readAt, &errs); code != 1 ||
		!strings.HasPrefix(errs.String(), "timeline: obs finds no adapter component obs-html") {
		t.Fatalf("%d: %s", code, errs.String())
	}
}

// How long "needs you" has waited, [timeline] ages.

func agesConfig(t *testing.T, ages string) string {
	lines := []string{"[work]", `repositories = ["o/a", "o/b"]`}
	if ages != "" {
		lines = append(lines, "[timeline]", "ages = "+ages)
	}
	return config(t, lines...)
}

func event(name, at string) any {
	return map[string]any{"createdAt": at, "label": map[string]any{"name": name}}
}

func personNode(number int, labels []string, events ...any) any {
	if labels == nil {
		labels = []string{"se-person"}
	}
	return node(number, map[string]any{"labels": labelled(labels...), "timelineItems": map[string]any{"nodes": events}})
}

func agesRepositories() map[string]map[string]any {
	return map[string]map[string]any{
		"o/a": {"issues": []any{
			personNode(1, nil, event("se-person", "2026-10-29T23:59:00Z")),
			personNode(2, nil, event("se-person", "2026-10-01T10:00:00Z"), event("work", "2026-11-11T09:00:00Z"),
				event("se-person", "2026-11-11T00:01:00Z")),
			personNode(3, nil),
			personNode(4, []string{"ready", "se-person"}, event("se-person", "2026-11-10T10:00:00Z")),
		}, "tags": []any{}},
		"o/b": {"issues": []any{}, "tags": []any{}},
	}
}

func TestTheQueryWithoutAgesAsksForNoLabelEvents(t *testing.T) {
	if strings.Contains(timeline.Query(false), "timelineItems") {
		t.Fatal(timeline.Query(false))
	}
}

func TestAgesAbsentOrFalseKeepTheQueryTheSnapshotAndTheMarks(t *testing.T) {
	for _, ages := range []string{"", "false"} {
		f := newObs(t)
		github := newGitHub(agesRepositories())
		dir := t.TempDir()
		saved, page := filepath.Join(dir, "snap.json"), filepath.Join(dir, "t.html")
		if code, _, errs := run(f, timeline.Options{Config: agesConfig(t, ages), Destination: page, SaveSnapshot: saved}, github.post, now); code != 0 {
			t.Fatalf("%d: %s", code, errs)
		}
		same(t, "queries", github.queries, []string{timeline.Query(false), timeline.Query(false)})
		data, _ := os.ReadFile(saved)
		if strings.Contains(string(data), "person_since") {
			t.Error("the snapshot keeps an age")
		}
		s, err := timeline.LoadSnapshot(data)
		if err != nil {
			t.Fatal(err)
		}
		same(t, "notes", builtNotes(t, page), timeline.Vault(s, false))
		var marks []string
		for _, row := range timeline.Rows(s, false) {
			marks = append(marks, row.Mark)
		}
		same(t, "marks", marks, []string{"", "", "", ""})
	}
}

func TestAgesOnReadTheLabelEventsInTheSameRequestAndSavePersonSince(t *testing.T) {
	f := newObs(t)
	github := newGitHub(agesRepositories())
	dir := t.TempDir()
	saved := filepath.Join(dir, "snap.json")
	if code, _, errs := run(f, timeline.Options{Config: agesConfig(t, "true"), Destination: filepath.Join(dir, "t.html"),
		SaveSnapshot: saved}, github.post, now); code != 0 {
		t.Fatalf("%d: %s", code, errs)
	}
	same(t, "queries", github.queries, []string{timeline.Query(true), timeline.Query(true)})
	var asked []string
	for _, call := range github.calls {
		asked = append(asked, call["owner"].(string)+"/"+call["name"].(string))
	}
	same(t, "calls", asked, []string{"o/a", "o/b"})
	for _, part := range []string{"timelineItems(itemTypes: [LABELED_EVENT], last: 10)", "createdAt label { name }"} {
		if !strings.Contains(timeline.Query(true), part) {
			t.Errorf("the query lacks %s", part)
		}
	}
	var snap struct {
		Repositories map[string]struct {
			Issues []map[string]any `json:"issues"`
		} `json:"repositories"`
	}
	data, _ := os.ReadFile(saved)
	json.Unmarshal(data, &snap)
	var since []any
	for _, i := range snap.Repositories["o/a"].Issues {
		since = append(since, i["person_since"])
	}
	same(t, "since", since, []any{"2026-10-29T23:59:00Z", "2026-11-11T00:01:00Z", nil, "2026-11-10T10:00:00Z"})
}

func TestAgesOnMarkHowLongEachNeedsYouIssueHasWaited(t *testing.T) {
	f := newObs(t)
	destination := filepath.Join(t.TempDir(), "t.html")
	if code, _, errs := run(f, timeline.Options{Config: agesConfig(t, "true"), Destination: destination},
		newGitHub(agesRepositories()).post, now); code != 0 {
		t.Fatalf("%d: %s", code, errs)
	}
	marks := map[float64]any{}
	for path, note := range builtNotes(t, destination) {
		if strings.HasPrefix(path, "entries/a-") {
			fm := front(t, note)
			marks[fm["number"].(float64)] = fm["mark"]
		}
	}
	same(t, "marks", marks, map[float64]any{1: "needs you, 13 days", 2: "needs you, today", 3: nil, 4: "needs you, 1 day"})
}

func TestAnAgesValueOtherThanTrueOrFalseIsRefused(t *testing.T) {
	for _, value := range []string{`"yes"`, "1", "[true]"} {
		f := newObs(t)
		path := agesConfig(t, value)
		destination := filepath.Join(t.TempDir(), "t.html")
		code, _, errs := run(f, timeline.Options{Config: path, Destination: destination}, newGitHub(agesRepositories()).post, now)
		if code != 2 || errs != "timeline: [timeline] ages in "+path+" must be true or false\n" {
			t.Errorf("%s: %d %s", value, code, errs)
		}
		if _, err := os.Stat(destination); err == nil {
			t.Error("a refused setting built a page")
		}
	}
}

// A repository that cannot be read (work issue "timeline-shows-kern").

func TestARepositoryThatCannotBeReadIsNamedAndThePageStillBuilds(t *testing.T) {
	for _, refusal := range []string{"refused", "no repository"} {
		f := newObs(t)
		github := newGitHub(readyRepositories("alice/SE", "alice/obs"))
		if refusal == "refused" {
			github.refuse = map[string]error{"alice/kern": &timeline.ReadError{
				Reason: "GitHub refused the read: Could not resolve to a Repository with the name 'alice/kern'."}}
		}
		dir := t.TempDir()
		destination, saved := filepath.Join(dir, "t.html"), filepath.Join(dir, "snap.json")
		path := config(t, "[work]", `repositories = ["alice/SE", "alice/obs", "alice/kern"]`)
		code, _, errs := run(f, timeline.Options{Config: path, Destination: destination, SaveSnapshot: saved}, github.post, now)
		if code != 0 {
			t.Fatalf("%d: %s", code, errs)
		}
		files := builtNotes(t, destination)
		var paths []string
		for p := range files {
			paths = append(paths, p)
		}
		if len(paths) != 3 || files["entries/SE-1.md"] == "" || files["entries/obs-1.md"] == "" {
			t.Errorf("notes %v", paths)
		}
		if !strings.Contains(files["manifest.md"], "\nNot shown: alice\\/kern could not be read (GitHub ") {
			t.Error(files["manifest.md"])
		}
		if !strings.Contains(errs, "timeline: warning: alice/kern could not be read, so the page names it as a gap: GitHub ") {
			t.Error(errs)
		}
		data, _ := os.ReadFile(saved)
		s, err := timeline.LoadSnapshot(data)
		if err != nil {
			t.Fatal(err)
		}
		if len(s.Repositories) != 2 || s.Repositories[1].Name != "alice/obs" || s.Unreadable[0].Name != "alice/kern" {
			t.Errorf("snapshot %+v", s)
		}
		rebuilt := filepath.Join(dir, "rebuilt.html")
		if code, _, errs := run(f, timeline.Options{Snapshot: saved, Destination: rebuilt}, nil, time.Time{}); code != 0 {
			t.Fatalf("%d: %s", code, errs)
		}
		one, _ := os.ReadFile(destination)
		two, _ := os.ReadFile(rebuilt)
		if !bytes.Equal(one, two) {
			t.Error("the rebuild differs")
		}
	}
}
