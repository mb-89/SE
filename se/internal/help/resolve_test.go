package help

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"se/internal/io/files"
	"se/internal/msg"
	"se/internal/sedoc"
	"se/internal/testkit/hubkit"
	"se/std"
)

// setting is one effective setting as ST1.1 writes it.
func setting(key string, value any, source, by, why string) *msg.Settings {
	return &msg.Settings{Type: "settings", V: msg.Version("settings"), Key: key, Value: value,
		Source: source, By: by, Why: why}
}

// effective is a small value of settings/effective: one key from each source.
func effective() []*msg.Settings {
	return []*msg.Settings{
		setting("guard.git.force-push", "off", "session", "agent", "the rebase of WP-12"),
		setting("workers.cap", 2, "project", "person", "a small machine"),
		setting("workers.idle", 300, "default", "se", ""),
	}
}

// R-2: each source is one short label; the answer is one line and links the help entry of the key.
func TestSettingSources(t *testing.T) {
	for _, c := range []struct{ key, want string }{
		{"guard.git.force-push", "guard.git.force-push: off, source: chat"},
		{"workers.cap", "workers.cap: 2, source: se.yaml"},
		{"workers.idle", "workers.idle: 300, source: default"},
	} {
		a, ok := Resolve(effective(), sample(t), set(t), "where does "+c.key+" come from?")
		if !ok || a == nil {
			t.Errorf("%s: no resolve answer", c.key)
			continue
		}
		if a.Text != c.want || strings.Contains(a.Text, "\n") {
			t.Errorf("%s: %q; want %q", c.key, a.Text, c.want)
		}
		if a.Link != "se help "+c.key {
			t.Errorf("%s: the link %q", c.key, a.Link)
		}
		if strings.Contains(a.Text, "agent") || strings.Contains(a.Text, "rebase") {
			t.Errorf("%s: who and why are in the answer line: %q", c.key, a.Text)
		}
	}
}

// R-1 (EX1.3 bless): a bare key resolves, and so does a question that holds it; a question with no known dotted
// name keeps EX1.1's search.
func TestWhichQuestionsResolve(t *testing.T) {
	for _, q := range []string{"workers.cap", "source of workers.cap", "what is the value of workers.cap?",
		"who set `workers.cap`?", "workers.cap: where from"} {
		if a, ok := Resolve(effective(), sample(t), set(t), q); !ok || a.Text != "workers.cap: 2, source: se.yaml" {
			t.Errorf("%q: %+v %v", q, a, ok)
		}
	}
	for _, q := range []string{"how do workers start", "what is a worker?", "", "work.rule", "e.g. a zebra"} {
		if a, ok := Resolve(effective(), sample(t), set(t), q); ok {
			t.Errorf("%q resolves: %+v; want EX1.1's search", q, a)
		}
	}
}

// R-3: the answer names se cfg get <key> for who and why; help runs nothing.
func TestNamesCommandRunsNone(t *testing.T) {
	a, ok := Resolve(effective(), sample(t), set(t), "where does guard.git.force-push come from?")
	if !ok || len(a.Lines) == 0 || !strings.Contains(a.Lines[0], "se cfg get guard.git.force-push") {
		t.Fatalf("the answer: %+v; want a line with se cfg get guard.git.force-push", a)
	}
	h := hubkit.New(t, instance)
	h.GivenMessages(SettingsName, toMessages(effective())...)
	stop, err := Serve(h.Port(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	if a := whereFrom(t, h, "guard.git.force-push"); a.Text != "guard.git.force-push: off, source: chat" {
		t.Errorf("through the hub: %q", a.Text)
	}
	if m := h.Made(); len(m) != 0 {
		t.Errorf("help made calls: %+v", m)
	}
	h.Done()
}

// R-4: an unknown key gives the closest keys.
func TestUnknownKeyGivesClosest(t *testing.T) {
	a, ok := Resolve(effective(), sample(t), set(t), "where does workers.caps come from?")
	if !ok || !strings.Contains(a.Text, "no setting workers.caps") || !reflect.DeepEqual(a.Lines, []string{"workers.cap"}) {
		t.Errorf("the answer: %+v %v; want no setting workers.caps and the closest workers.cap", a, ok)
	}
	a, ok = Resolve(effective(), sample(t), set(t), "where does guard.force-push come from?")
	if !ok || !reflect.DeepEqual(a.Lines, []string{"guard.git.force-push"}) {
		t.Errorf("the answer: %+v %v; want the closest guard.git.force-push", a, ok)
	}
	a, ok = Resolve(effective(), sample(t), set(t), "where does guard.something.else come from?")
	if !ok || a.Text != "no setting guard.something.else, and no name is close to it" || len(a.Lines) != 0 {
		t.Errorf("the answer: %+v %v; want no guess", a, ok)
	}
}

// R-6 (DEC-U46): Help keeps nothing between asks. The same question with Help restarted gives an equal answer; an
// ask for another workspace sees only that workspace's settings.
func TestSameAnswersAfterRestart(t *testing.T) {
	ask := func(ss []*msg.Settings) *msg.Answer {
		h := hubkit.New(t, instance)
		if ss != nil {
			h.GivenMessages(SettingsName, toMessages(ss)...)
		}
		stop, err := Serve(h.Port(), nil)
		if err != nil {
			t.Fatal(err)
		}
		defer stop()
		defer h.Done()
		return whereFrom(t, h, "guard.git.force-push")
	}
	first := ask(effective())
	other := ask(nil)
	again := ask(effective())
	if !reflect.DeepEqual(first, again) {
		t.Errorf("after a restart: %+v; before: %+v", again, first)
	}
	if other.Text != "guard.git.force-push: block, source: default" {
		t.Errorf("the other workspace: %q; want its own default", other.Text)
	}
}

func toMessages(ss []*msg.Settings) []msg.Message {
	var out []msg.Message
	for _, s := range ss {
		out = append(out, s)
	}
	return out
}

// set gives the templates that an item can name, as help gets them.
func set(t *testing.T) Templates {
	t.Helper()
	return of(t, nil)
}

// of gives the templates of se-std with those of the project that has the files tree (path -> text).
func of(t *testing.T, tree map[string]string) Templates {
	t.Helper()
	f := files.NewFake(files.Rules{})
	for p, text := range tree {
		if err := f.Seed(p, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	ts := (&sedoc.Service{Std: std.FS, Files: f}).ItemTemplates()
	if len(ts) < 7 {
		t.Fatalf("%d templates: %v", len(ts), Templates(ts).Names())
	}
	return ts
}

// resolved asks Resolve and fails the test when it gives no answer.
func resolved(t *testing.T, ts Templates, q string) *msg.Answer {
	t.Helper()
	a, ok := Resolve(effective(), sample(t), ts, q)
	if !ok || a == nil {
		t.Fatalf("%q: no resolve answer", q)
	}
	return a
}

// E-1 (the card): a value from a parent template names the template in the link; a field the template sets itself
// links its own template.
func TestValueFromParentTemplateNamesIt(t *testing.T) {
	ts := set(t)
	for _, c := range []struct{ q, text, link string }{
		{"requirement.title", `requirement.title: !="", source: template`, "se help item template"},
		{"requirement.status", `requirement.status: "review" | "done", source: template`, "se help requirement template"},
		{"where does Requirement.title come from?", `requirement.title: !="", source: template`, "se help item template"},
	} {
		a := resolved(t, ts, c.q)
		if a.Text != c.text || a.Link != c.link {
			t.Errorf("%q: %q, link %q; want %q, link %q", c.q, a.Text, a.Link, c.text, c.link)
		}
	}
}

// E-2 (the card): a mistyped first part of a key is answered with the closest key, for settings and fields alike.
func TestMistypedFirstPartGivesClosest(t *testing.T) {
	ts := set(t)
	for q, want := range map[string]string{
		"gaurd.git.force-push": "guard.git.force-push",
		"requirment.status":    "requirement.status",
		"requirement.statu":    "requirement.status",
	} {
		a := resolved(t, ts, q)
		if !slices.Contains(a.Lines, want) || !strings.Contains(a.Text, q) {
			t.Errorf("%q: %+v; want the closest %s", q, a, want)
		}
	}
}

// E-3: each template of the set has a help entry, with its parents, its version and its fields.
func TestTemplateEntryIsFound(t *testing.T) {
	ts := set(t)
	es := append(sample(t), TemplateEntries(ts)...)
	for _, n := range ts.Names() {
		tm := ts.Get(n)
		q := strings.ToLower(n) + " template"
		a := Answer(es, q)
		if a.Link != "se help "+q || !strings.Contains(a.Text, tm.Ref()) || !strings.Contains(a.Text, "Fields:") {
			t.Errorf("se help %s: %+v; want its entry with the version %s and the fields", q, a, tm.Ref())
		}
	}
	a := Answer(es, "requirement template")
	for _, w := range []string{"Parents: Item.", "title (from Item)", "facets", "states what SE must do"} {
		if !strings.Contains(a.Text, w) {
			t.Errorf("se help requirement template: %q; want %q", a.Text, w)
		}
	}
}

// SET1.5 (F44.d): the help reads the templates of the gate: each one that moved to se-std has the text, the parents and
// the fields with their sources that it had before, and the version of its template. The card has its entry again.
func TestHelpReadsTheGate(t *testing.T) {
	es := TemplateEntries(set(t))
	const item = "id%s, title (from Item), status%s, template (from Item), tags (from Item), "
	for name, c := range map[string][2]string{
		"item":         {"is the base template. Each item a person reviews has these fields.", "id, title, status, template, tags"},
		"requirement":  {"is an item that states what SE must do: one file per requirement (F44.c). Parents: Item.", fmt.Sprintf(item, "", "") + "statement, kind, qualities, phases, facets, why, traces, state, adds"},
		"stepitem":     {"is an item that describes a step, with a SIPOC nested in it. Parents: Item.", fmt.Sprintf(item, "", " (from Item)") + "sipoc, role"},
		"sipoc":        {"is a nested template: it appears inside a step.", "suppliers, inputs, process, outputs, customers"},
		"part":         {"is a piece of a Markdown body: the text before its first heading, its headings in order, and one part per\nheading.", "lead, outline, sections"},
		"designinput":  {"is the design input of a work package, with its design output once it is built. Parents: Item.", fmt.Sprintf(item, " (from Item)", " (from Item)") + "group, serves, in, where, estimate_min, body"},
		"designoutput": {"is the design output part of a work package, written after the build.", "lead, outline, sections"},
	} {
		i := slices.IndexFunc(es, func(e Entry) bool { return e.Topic == name+" template" })
		if i < 0 {
			t.Errorf("no entry %s template", name)
			continue
		}
		ref := "se-std/item/" + name + "@1.0.0"
		if name == "item" {
			ref = "se-std/item@1.0.1"
		}
		text := es[i].Text
		says, parents, _ := strings.Cut(c[0], " Parents: ")
		if parents != "" {
			parents = " Parents: " + parents
		}
		if !strings.HasPrefix(text, "The template ") || !strings.Contains(text, " "+says) || !strings.Contains(text, " A step, a command or a form of SE makes such an item; se doc create makes documents only."+parents) || !strings.Contains(text, "Version: "+ref+". Fields: "+c[1]+". ") {
			t.Errorf("%s: %q\nwant %q\nand the version %s\nand the fields %s", name, text, c[0], ref, c[1])
		}
	}
	if a := Answer(es, "raid template"); !strings.Contains(a.Text, "Fields: type, id, template, body, probability, ") {
		t.Errorf("se help raid template: %q", a.Text) // it closes its fields, and it has rules between them
	}
	if a := Answer(append(sample(t), es...), "card template"); !strings.Contains(a.Text, "estimate_min") || !strings.Contains(a.Text, "Parents: Item.") {
		t.Errorf("se help card template: %q", a.Text)
	}
}

// Story 3.1: a search offers the documents that se doc create makes, each with its command, and no template that it refuses.
func TestASearchOffersWhatSEMakes(t *testing.T) {
	docs := DocumentEntries()
	es := append(slices.Clone(docs), TemplateEntries(set(t))...)
	a := Answer(es, "where do I write a design with its options")
	if len(a.Lines) == 0 {
		t.Fatalf("%+v; want documents", a)
	}
	for _, l := range a.Lines {
		if !strings.Contains(l, "(document)") {
			t.Errorf("the search offers %s", l)
		}
	}
	if a := Answer(es, "pugh document"); !strings.Contains(a.Text, "se doc create se-std/pugh <file.md> --instance '{}'") {
		t.Errorf("%+v", a)
	}
	for _, e := range docs {
		ref := strings.Fields(e.Text[strings.Index(e.Text, "se doc create ")+len("se doc create "):])[0]
		name, whole := strings.CutPrefix(ref, "se-std/") // a name with a folder needs its module, else the folder is read as one
		if _, err := sedoc.Load(std.FS, name); err != nil || !whole {
			t.Errorf("%s: %s %v", e.Topic, ref, err)
		}
	}
}

// E-4: a nested field takes the value at its path and the source of its top field.
func TestNestedFieldTakesOuterSource(t *testing.T) {
	a := resolved(t, set(t), "stepitem.sipoc.process")
	if a.Text != `stepitem.sipoc.process: !="", source: template` || a.Link != "se help stepitem template" {
		t.Errorf("the answer: %+v", a)
	}
	if a := resolved(t, set(t), "stepitem.sipoc"); a.Text != "stepitem.sipoc: {…}, source: template" {
		t.Errorf("a struct: %q; want it cut to {…}", a.Text)
	}
}

// E-5: a first part that names a template makes a field, also when a setting key starts with it. An exact setting
// key stays a setting.
func TestTemplateBeatsSettingFirstPart(t *testing.T) {
	ts := of(t, map[string]string{"templates/module.yaml": "templates:\n  data: [guard]\n",
		"templates/guard/content.cue": "template: {name: \"guard\", version: \"1.0.0\", ancestry: []}\n\n// A guard item.\n" +
			"#Guard: {\n\t// Its level.\n\tlevel: \"on\" | \"off\"\n}\n",
		"templates/guard/layout.cue": "layout: #Document & {node: \"document\", title: \"/level\", children: []}\n"})
	if ts.Get("guard") == nil {
		t.Fatalf("the test set: %v", ts.Names())
	}
	if a := resolved(t, ts, "guard.level"); a.Text != `guard.level: "on" | "off", source: template` {
		t.Errorf("guard.level: %q; want the field", a.Text)
	}
	if a := resolved(t, ts, "guard.git.force-push"); a.Text != "guard.git.force-push: off, source: chat" {
		t.Errorf("guard.git.force-push: %q; want the setting", a.Text)
	}
}

// E-8 (bless): se help <name> resolves the name; a setting's answer holds its help entry, so its link leads to it.
func TestBareNameResolves(t *testing.T) {
	ts := set(t)
	if a := resolved(t, ts, "requirement.status"); !strings.HasSuffix(a.Text, "source: template") {
		t.Errorf("se help requirement.status: %q", a.Text)
	}
	a := resolved(t, ts, "workers.cap")
	if a.Text != "workers.cap: 2, source: se.yaml" || a.Link != "se help workers.cap" ||
		!slices.ContainsFunc(a.Lines, func(l string) bool { return strings.Contains(l, "the most workers") }) {
		t.Errorf("se help workers.cap: %+v; want the value line and the entry text", a)
	}
}

// SET1.5 (Q17.a): the help shows the project's own requirement: its new field with its source, and the narrower value.
func TestHelpShowsTheProjectsTemplate(t *testing.T) {
	ts := of(t, map[string]string{"templates/module.yaml": "templates:\n  data: [requirement]\n",
		"templates/requirement/content.cue": "template: {name: \"requirement\", version: \"1.0.0\", extends: \"se-std/item/requirement\"}\n\n" +
			"#Requirement: open & {\n\tkind: \"functional\"\n\t// Who answers for it.\n\towner!: string\n}\n"})
	if a := resolved(t, ts, "requirement.kind"); a.Text != `requirement.kind: "functional", source: template` {
		t.Errorf("requirement.kind: %q", a.Text)
	}
	a := Answer(TemplateEntries(ts), "requirement template")
	for _, w := range []string{"Version: project/requirement@1.0.0.", "Parents: Requirement, Item.", "title (from Item)", "owner"} {
		if !strings.Contains(a.Text, w) {
			t.Errorf("se help requirement template: %q; want %q", a.Text, w)
		}
	}
}
