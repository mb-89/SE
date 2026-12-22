package trace

// The adapter of the parity test (D7): it reads the inputs of the script tools/trace.py, which Git keeps, as the
// script read them, and gives the nodes of the trace. It also reads the script's printed lines as marks. The rules
// themselves are SE's.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

type pyReq struct {
	From []string `json:"from"`
}

type pyFunc struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Reqs    []string `json:"reqs"`
	Out     []string `json:"out"`
	Cluster string   `json:"cluster"`
}

type pyOption struct {
	ID, Cluster, Name, Does, Flows string
}

// pyNodes reads the five inputs in dir and gives the nodes.
func pyNodes(t *testing.T, dir string) []Node {
	t.Helper()
	read := func(name string, v any) {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err == nil {
			err = json.Unmarshal(b, v)
		}
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	var ch3 struct {
		Reqs map[string]pyReq           `json:"reqs"`
		Raid map[string]json.RawMessage `json:"raid"`
	}
	var fs struct {
		Functions []pyFunc `json:"functions"`
		Clusters  map[string]struct {
			Functions []string `json:"functions"`
		} `json:"clusters"`
	}
	var ol struct {
		Options []pyOption                   `json:"options"`
		Lines   map[string][]string          `json:"lines"`
		Absent  map[string]map[string]string `json:"absent"`
	}
	var hand map[string]struct{ Add, Drop []string }
	var criteria []struct {
		Name string   `json:"name"`
		Reqs []string `json:"reqs"`
	}
	read("ch3.json", &ch3)
	read("functions.json", &fs)
	read("step44.out.json", &ol)
	read("option_functions.json", &hand)
	read("criteria.json", &criteria)

	var out []Node
	for _, s := range []string{"Guidance", "Tools", "Guardrails", "Speed", "Lean output", "Modularity", "Without an agent"} {
		out = append(out, Node{ID: s, Kind: "source", Need: true})
	}
	for i := 1; i <= 11; i++ {
		out = append(out, Node{ID: "UC" + itoa(i), Kind: "source", Need: true})
	}
	for _, id := range sortedKeys(ch3.Raid) {
		out = append(out, Node{ID: id, Kind: "raid"})
	}
	for _, id := range sortedKeys(ch3.Reqs) {
		out = append(out, Node{ID: id, Kind: "requirement", Traces: ch3.Reqs[id].From, Need: strings.HasPrefix(id, "F")})
	}
	fns := map[string]pyFunc{}
	for _, f := range fs.Functions {
		fns[f.ID] = f
		out = append(out, Node{ID: f.ID, Kind: "function", Traces: f.Reqs, Need: true})
	}
	// An option covers a function by id, by an output flow in the function's cluster, or by the hand map.
	fid := regexp.MustCompile(`\bf\d\d\b`)
	word := regexp.MustCompile(`[a-z]+(?:-[a-z]+)*`)
	for _, o := range ol.Options {
		cover := map[string]bool{}
		for _, id := range fid.FindAllString(o.Name+" "+o.Does+" "+o.Flows, -1) {
			if _, ok := fns[id]; ok {
				cover[id] = true
			}
		}
		outs := map[string]bool{}
		for _, part := range strings.Split(o.Flows, ";") {
			if _, b, ok := strings.Cut(part, "→"); ok {
				for _, w := range word.FindAllString(b, -1) {
					outs[w] = true
				}
			}
		}
		for _, f := range fs.Clusters[o.Cluster].Functions {
			if slices.ContainsFunc(fns[f].Out, func(w string) bool { return outs[w] }) {
				cover[f] = true
			}
		}
		for _, f := range hand[o.ID].Add {
			cover[f] = true
		}
		for _, f := range hand[o.ID].Drop {
			delete(cover, f)
		}
		for f := range cover { // the script never checks a cover; the hand map names f04, no longer a function
			if _, ok := fns[f]; !ok {
				delete(cover, f)
			}
		}
		out = append(out, Node{ID: o.ID, Kind: "option", Traces: sortedKeys(cover)})
	}
	for _, l := range sortedKeys(ol.Lines) {
		out = append(out, Node{ID: l, Kind: "candidate", Parts: ol.Lines[l], Covers: "function", Absent: ol.Absent[l]})
	}
	for _, c := range criteria {
		var rq []string // the script reads only the ids that are requirements
		for _, q := range c.Reqs {
			if _, ok := ch3.Reqs[q]; ok {
				rq = append(rq, q)
			}
		}
		out = append(out, Node{ID: c.Name, Kind: "criterion", Traces: rq, Up: true})
	}
	return out
}

// pyMarks reads the printed lines of tools/trace.py as marks, one per id a line names.
func pyMarks(t *testing.T, file string) []string {
	t.Helper()
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	fid := regexp.MustCompile(`\bf\d\d\b`)
	type form struct {
		re   *regexp.Regexp
		rule string
	}
	forms := []form{
		{regexp.MustCompile(`^source (.+): no requirement traces to it$`), "unserved"},
		{regexp.MustCompile(`^requirement (\S+): traces to (.+), not a value proposition, use case or RAID entry$`), "unknown"},
		{regexp.MustCompile(`^requirement (\S+): no function serves it$`), "unserved"},
		{regexp.MustCompile(`^function (\S+): serves (\S+), which is not a requirement$`), "unknown"},
		{regexp.MustCompile(`^function (\S+): no option covers it$`), "unserved"},
		{regexp.MustCompile(`^candidate (.+): no option for (.+)$`), "incomplete"},
		{regexp.MustCompile(`^candidate (.+): (f\d\d) marked absent but an option covers it$`), "absent-covered"},
		{regexp.MustCompile(`^absent by decision: (.+): (f\d\d) \(`), "absent"},
		{regexp.MustCompile(`^criterion (.+): no requirement$`), "orphan"},
	}
	var out []string
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		if strings.HasPrefix(l, "-- ") {
			continue
		}
		i := slices.IndexFunc(forms, func(f form) bool { return f.re.MatchString(l) })
		if i < 0 {
			t.Fatalf("%s: a line of no known form: %q", file, l)
		}
		m := forms[i].re.FindStringSubmatch(l)
		switch {
		case len(m) == 2:
			out = append(out, forms[i].rule+"|"+m[1]+"|")
		case forms[i].rule == "incomplete":
			for _, f := range fid.FindAllString(m[2], -1) {
				out = append(out, "incomplete|"+m[1]+"|"+f)
			}
		default:
			for _, to := range strings.Split(m[2], ", ") {
				out = append(out, forms[i].rule+"|"+m[1]+"|"+to)
			}
		}
	}
	slices.Sort(out)
	return out
}

// marks gives SE's marks in the form of pyMarks.
func marks(r Result) []string {
	out := []string{}
	for _, m := range r.Marks {
		out = append(out, m.Rule+"|"+m.ID+"|"+m.To)
	}
	slices.Sort(out)
	return out
}

func sortedKeys[V any](m map[string]V) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	slices.Sort(ks)
	return ks
}

func itoa(i int) string {
	if i < 10 {
		return string(rune('0' + i))
	}
	return itoa(i/10) + string(rune('0'+i%10))
}

// diff fails the test with the marks only SE gives and those only the script gives.
func diff(t *testing.T, got, want []string) {
	t.Helper()
	count := map[string]int{}
	for _, m := range want {
		count[m]++
	}
	for _, m := range got {
		count[m]--
	}
	var extra, missing []string
	for _, m := range sortedKeys(count) {
		for ; count[m] < 0; count[m]++ {
			extra = append(extra, m)
		}
		for ; count[m] > 0; count[m]-- {
			missing = append(missing, m)
		}
	}
	if len(extra)+len(missing) > 0 {
		t.Errorf("marks differ from tools/trace.py:\nonly SE: %q\nonly the script: %q", extra, missing)
	}
}
