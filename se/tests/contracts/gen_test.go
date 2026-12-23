package contracts

import (
	"bytes"
	"errors"
	"sort"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/msg"
	"se/internal/msg/contract"
)

// repo is the repository, from se/tests/contracts.
var repo = files.Real{Root: "../../.."}

func load(t *testing.T) Source {
	t.Helper()
	s, err := Load(repo)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// A-1: the generated list equals the list of contracts63.py, line for line ("Contract tests per instance" of
// ch6/i2/contracts.md, which the script wrote). MOD1.4: a reader of the family findings/* owes the cases of the
// family in place of those of its four members; the list compares the rest, and TestFamilyReaderCases those.
func TestListEqualsContracts63(t *testing.T) {
	s := load(t)
	md, err := repo.Read(ContractsMD)
	if err != nil {
		t.Fatal(err)
	}
	want := section(string(md))
	if want == "" {
		t.Fatalf("%s has no section %q", ContractsMD, sectionHead)
	}
	got := Markdown(s, Generate(s))
	readers := map[string]bool{}
	for _, p := range s.Wiring.Followers("findings/*") {
		readers[p.Instance] = true
	}
	// a reader of the family that writes a member keeps that member's lines (work writes findings/work, WQ5.2)
	want = without(want, func(inst, name string) bool {
		lead, ok := s.Wiring.Lead(name)
		return readers[inst] && msg.Family(name) == "findings/*" && !(ok && lead.Instance == inst)
	})
	got = without(got, func(inst, name string) bool { return name == "findings/*" })
	// an instance that reads the family since then (checks, CK6.1) has more cases than the script counted
	want, got = uncounted(want, readers), uncounted(got, readers)
	// MOD1.2: the instances come in the order of the modules, not of wiring.yaml: compare them in one order
	want, got = byInstance(want), byInstance(got)
	wl, gl := strings.Split(want, "\n"), strings.Split(got, "\n")
	bad := 0
	for i := 0; i < len(wl) || i < len(gl); i++ {
		var w, g string
		if i < len(wl) {
			w = wl[i]
		}
		if i < len(gl) {
			g = gl[i]
		}
		if w != g {
			t.Errorf("line %d:\n got  %q\n want %q", i+1, g, w)
			if bad++; bad == 5 {
				t.Fatal("more differences follow")
			}
		}
	}
	n := 0
	for _, c := range Generate(s) {
		if !c.Always {
			n++
		}
	}
	if n < 500 {
		t.Errorf("%d contract test cases; contracts.md counts 558", n)
	}
}

// uncounted gives the list md without the count in the heading of each instance of in.
func uncounted(md string, in map[string]bool) string {
	lines := strings.Split(md, "\n")
	for i, l := range lines {
		if inst, _, _ := strings.Cut(strings.TrimPrefix(l, "### "), " "); strings.HasPrefix(l, "### ") && in[inst] {
			lines[i], _, _ = strings.Cut(l, ":")
		}
	}
	return strings.Join(lines, "\n")
}

// byInstance gives the list md with its instance blocks sorted by the instance's name.
func byInstance(md string) string {
	head, rest, _ := strings.Cut(md, "\n### ")
	blocks := strings.Split("### "+rest, "\n### ")
	for i := 1; i < len(blocks); i++ {
		blocks[i] = "### " + blocks[i]
	}
	for i, b := range blocks {
		blocks[i] = strings.TrimRight(b, "\n")
	}
	sort.Strings(blocks)
	return head + "\n" + strings.Join(blocks, "\n") + "\n"
}

// without gives the list md without the cases of the names drop selects. An instance that loses cases loses the
// count in its heading too.
func without(md string, drop func(inst, name string) bool) string {
	var out []string
	inst, skip := "", false
	heads := map[int]string{} // index in out -> instance, for the headings
	dropped := map[string]bool{}
	for _, l := range strings.Split(md, "\n") {
		switch {
		case strings.HasPrefix(l, "### "):
			inst, _, _ = strings.Cut(strings.TrimPrefix(l, "### "), " ")
			skip = false
			heads[len(out)] = inst
		case strings.HasPrefix(l, "- `"):
			name := strings.TrimSuffix(strings.TrimPrefix(l, "- `"), "`")
			skip = drop(inst, name)
			if skip {
				dropped[inst] = true
				continue
			}
		case strings.HasPrefix(l, "  ") && skip:
			continue
		default:
			skip = false
		}
		out = append(out, l)
	}
	for i, in := range heads {
		if dropped[in] {
			h, _, _ := strings.Cut(out[i], ": ")
			out[i] = h
		}
	}
	return strings.Join(out, "\n")
}

// T4 of MOD1.4 (the card, the generator's half): each reader of findings/* owes the family's cases: its default,
// each writer's example, and the newer major version. Each writer owes the cases of its own member only.
func TestFamilyReaderCases(t *testing.T) {
	s := load(t)
	got := map[string][]string{}
	for _, c := range Generate(s) {
		if !c.Always && msg.Family(c.Name) == "findings/*" || c.Name == "findings/*" {
			got[c.Instance+" "+c.Name] = append(got[c.Instance+" "+c.Name], c.Text)
		}
	}
	reads := []string{
		"Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail",
		`Reads example "a link that names no item" (MSG1 ` + "`Expects`)",
		`Reads example "the port of the local door is taken" (MSG1 ` + "`Expects`)",
		`Reads example "the project needs SE 0.10" (MSG1 ` + "`Expects`)",
		`Reads example "bad YAML in F12" (MSG1 ` + "`Expects`)",
		`Reads example "an output of step 6.3 is missing" (MSG1 ` + "`Expects`)",
		`Reads example "a waiting item with two state labels" (MSG1 ` + "`Expects`)",
		"Refuses a newer major version: the example message with v: 2; a refusal with Q5",
	}
	for _, r := range []string{"agent", "pages", "work"} {
		if g := got[r+" findings/*"]; strings.Join(g, "\n") != strings.Join(reads, "\n") {
			t.Errorf("%s reads findings/*: %q\nwant %q", r, g, reads)
		}
	}
	for w, ex := range map[string]string{"checks": "a link that names no item", "items": "bad YAML in F12",
		"process": "an output of step 6.3 is missing", "install": "the project needs SE 0.10"} {
		g := got[w+" findings/"+w]
		if len(g) != 2 || !strings.Contains(g[0], `"`+ex+`"`) {
			t.Errorf("%s writes findings/%s: %q; want its own example and the default", w, w, g)
		}
	}
}

// section gives the part of contracts.md from "## Contract tests per instance" to the next section.
func section(md string) string {
	_, rest, ok := strings.Cut(md, "\n"+sectionHead+"\n")
	if !ok {
		return ""
	}
	body, _, _ := strings.Cut(rest, "\n## ")
	return sectionHead + "\n" + body
}

const sectionHead = "## Contract tests per instance"

// seed is a small set of contracts: items writes item/changed; pages reads it and relies on fields.
const seedJSON = `{
 "values": {"item/changed": {"type": "finding", "commands": [], "actions": [], "default": {},
   "examples": {"one": {"fields": ["rule", "severity"]}, "two": {"fields": ["rule"]}}}},
 "requests": {}
}`

// seedModules are the two modules of the seed: items writes item/changed; pages reads it and relies on fields.
func seedModules(relies string) []contract.File {
	return []contract.File{
		{Name: "se/internal/items/module.yaml", Src: "template: manifest/1\nelement: items\nshort: itm\ntitle: Items\nports:\n  out: {port: out finding, name: item/changed}\n"},
		{Name: "se/internal/pages/module.yaml", Src: "template: manifest/1\nelement: pages\nshort: pag\ntitle: Pages\nports:\n  in: {port: in finding, name: item/changed, relies: [" + relies + "]}\n"},
	}
}

func seed(t *testing.T, relies string) Source {
	t.Helper()
	s, err := Parse([]byte(seedJSON), seedModules(relies))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// A-2: a reader that relies on a field no example holds gives one failing case that names the field (Q11.c).
func TestUnmetRelianceFailsOneCase(t *testing.T) {
	if got := Relies(seed(t, "rule, severity")); len(got) != 0 {
		t.Fatalf("met reliance gives cases: %+v", got)
	}
	got := Relies(seed(t, "rule, cause"))
	if len(got) != 1 {
		t.Fatalf("%d cases for one unmet field; want 1: %+v", len(got), got)
	}
	c := got[0]
	if c.ID != "CT.relies.pages.in.cause" {
		t.Errorf("id %q", c.ID)
	}
	want := "unmet: pages.in relies on cause of item/changed, which no example carries"
	if c.Unmet != want {
		t.Errorf("unmet %q; want %q", c.Unmet, want)
	}
	r := Status(got, Claims{})
	if len(r) != 1 || r[0].State != Error || r[0].Msg != want {
		t.Errorf("status %+v; want one error %q", r, want)
	}
	// the real contracts: every relied field is in an example
	for _, c := range Relies(load(t)) {
		t.Errorf("%s: %s", c.ID, c.Unmet)
	}
}

// the claims of a seeded tree
func claims(t *testing.T, srcs map[string]string) Claims {
	t.Helper()
	f := files.NewFake(files.Rules{})
	for p, s := range srcs {
		if err := f.Seed(p, []byte(s)); err != nil {
			t.Fatal(err)
		}
	}
	c, err := ScanClaims(f, "se/internal")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

const claimOne = `package settings

import (
	"testing"

	"se/internal/testkit/fakehub"
)

// TestRead reads.
//
// Contract: CT.pages.item/changed.1
func TestRead(t *testing.T) { _ = fakehub.New }
`

// A-3: a case claimed by one Go test passes; claimed by two it is an error that names both.
func TestClaimedOncePassesTwiceIsError(t *testing.T) {
	cs := Generate(seed(t, "rule"))
	var id string
	for _, c := range cs {
		if c.Instance == "pages" && !c.Always {
			id = c.ID
			break
		}
	}
	if id != "CT.pages.item/changed.1" {
		t.Fatalf("first reader case %q", id)
	}
	one := claims(t, map[string]string{"se/internal/settings/read_test.go": claimOne})
	if st := state(Status(cs, one), id); st.State != Pass {
		t.Errorf("claimed once: %+v", st)
	}
	two := claims(t, map[string]string{"se/internal/settings/read_test.go": claimOne,
		"se/internal/pages/x/more_test.go": strings.Replace(claimOne, "TestRead", "TestAgain", 2)})
	st := state(Status(cs, two), id)
	if st.State != Error || !strings.Contains(st.Msg, "TestRead") || !strings.Contains(st.Msg, "TestAgain") {
		t.Errorf("claimed twice: %+v", st)
	}
	// an id that names no case is an error too
	bad := claims(t, map[string]string{"se/internal/settings/read_test.go": strings.Replace(claimOne, ".1", ".9", 1)})
	if f := Unknown(cs, bad); len(f) != 1 || !strings.Contains(f[0], "CT.pages.item/changed.9") {
		t.Errorf("unknown claim: %v", f)
	}
}

// A-4: a case no Go test claims is pending, red "not built yet".
func TestUnclaimedIsPending(t *testing.T) {
	cs := Generate(seed(t, "rule"))
	rs := Status(cs, Claims{})
	if len(rs) != 7 {
		t.Fatalf("%d results; want 7 (writer: 2 examples and the default; reader: the default, 2 examples, a newer version)", len(rs))
	}
	for _, r := range rs {
		if r.State != Pending || !strings.HasPrefix(r.Msg, "not built yet") {
			t.Errorf("%s: %+v", r.ID, r)
		}
	}
	for _, c := range cs {
		if c.Always && c.ID != "" {
			t.Errorf("an always-on check is a case: %+v", c)
		}
	}
}

func state(rs []Result, id string) Result {
	for _, r := range rs {
		if r.ID == id {
			return r
		}
	}
	return Result{ID: id, State: "missing"}
}

// A-5: the table in se/tests/contracts is what the generator gives from the contracts now.
func TestTableIsCurrent(t *testing.T) {
	s := load(t)
	old, err := repo.Read(TablePath)
	if errors.Is(err, sio.ErrNotFound) {
		t.Fatalf("%s: missing; run go run ./tests/contracts/write in se/", TablePath)
	}
	if err != nil {
		t.Fatal(err)
	}
	want, err := Table(Generate(s), old)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(old, want) {
		t.Errorf("%s: not current; run go run ./tests/contracts/write in se/", TablePath)
	}
}

// A-6: a test file that claims a contract case imports no other element's package and not the real hub; it
// uses the stand-ins (msg, kit, fakehub) and doors (Q11.b).
func TestElementTestsImportNoOtherElement(t *testing.T) {
	elems := Elements(load(t))
	if elems["settings"] != "se/internal/settings" {
		t.Fatalf("element packages: %v", elems)
	}
	ok := claims(t, map[string]string{"se/internal/settings/read_test.go": claimOne})
	if f := ImportFaults(ok, elems); len(f) != 0 {
		t.Errorf("stand-ins only: %v", f)
	}
	badSrc := strings.Replace(claimOne, `"se/internal/testkit/fakehub"`, `"se/internal/hub/fakehub"
	"se/internal/items"
	"se/internal/hub"`, 1)
	bad := claims(t, map[string]string{"se/internal/settings/read_test.go": badSrc})
	f := ImportFaults(bad, elems)
	if len(f) != 2 || !strings.Contains(f[0]+f[1], "se/internal/items") || !strings.Contains(f[0]+f[1], `"se/internal/hub"`) {
		t.Errorf("faults %v; want the element items and the real hub", f)
	}
	real, err := ScanClaims(repo, "se/internal")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range ImportFaults(real, elems) {
		t.Error(f)
	}
}

// TestContractCases gives each generated contract case as a case of the suite: claimed once it passes, not
// claimed it is skipped "not built yet" (counted), claimed twice or an unmet reliance fails.
func TestContractCases(t *testing.T) {
	s := load(t)
	cl, err := ScanClaims(repo, "se/internal")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range Unknown(Generate(s), cl) {
		t.Error(f)
	}
	var cases []Case
	for _, c := range append(Generate(s), Relies(s)...) {
		if !c.Always {
			cases = append(cases, c)
		}
	}
	n := map[State]int{}
	for _, r := range Status(cases, cl) {
		n[r.State]++
		t.Run(r.ID, func(t *testing.T) {
			switch r.State {
			case Pending:
				t.Skip(r.Msg)
			case Error:
				t.Error(r.Msg)
			}
		})
	}
	t.Logf("contract cases: pass %d; not built yet %d; error %d", n[Pass], n[Pending], n[Error])
}
