package process

import (
	"strings"
	"testing"

	"se/internal/io/files"
)

func withPlaces(t *testing.T, size, set string) *files.Fake {
	t.Helper()
	f := files.NewFake(files.Rules{})
	if err := f.Seed("se.yaml", []byte("project: {}\nprocess:\n  size: "+size+"\n  outputs: "+set+"\n")); err != nil {
		t.Fatal(err)
	}
	return f
}

// Each step of the full process with one place can get another; what reads its output follows, and no definition changes.
func TestEveryOutputCanMove(t *testing.T) {
	before, _ := Installed(Full)
	moved, set := map[string]string{}, []string{}
	for _, u := range before.Uses() {
		if len(u.Owns) == 1 {
			moved[u.Owns[0]] = "out/" + strings.ReplaceAll(u.ID, ".", "-") + "/"
			set = append(set, u.ID+" = "+strings.TrimSuffix(moved[u.Owns[0]], "/"))
		}
	}
	after, fs := InstalledFor(withPlaces(t, Full, strings.Join(set, ", ")), nil)
	if len(fs) > 0 || len(moved) < 45 {
		t.Fatalf("%d moved, %v", len(moved), fs)
	}
	now := func(p string) string {
		if to, ok := moved[p]; ok {
			return to
		}
		return p
	}
	was := before.Uses()
	for i, u := range after.Uses() {
		if u.DefHash != was[i].DefHash {
			t.Errorf("%s: its definition changed", u.ID)
		}
		for j := range u.Owns {
			if u.Owns[j] != now(was[i].Owns[j]) {
				t.Errorf("%s owns %s", u.ID, u.Owns[j])
			}
		}
		for j, h := range u.Holds {
			old := was[i].Holds[j]
			if h.In != now(old.In) || h.Command != now(old.Command) {
				t.Errorf("%s: a hold of %s has %s and %s", u.ID, old.In, h.In, h.Command)
			}
			for k := range h.Names {
				if h.Names[k].From != now(old.Names[k].From) {
					t.Errorf("%s: names of %s", u.ID, h.Names[k].From)
				}
			}
		}
	}
	if again, _ := Installed(Full); again.uses[0].Owns[0] != before.uses[0].Owns[0] || again.uses[1].Holds[0].In != was[1].Holds[0].In {
		t.Error("the installed process itself changed")
	}
}

// A place that cannot be is a finding at se.yaml that says why.
func TestAPlaceThatCannotBe(t *testing.T) {
	for set, want := range map[string]string{
		"2.1":                             "names no step with a place",
		"2.1 =":                           "names no step with a place",
		"9.9 = a/":                        "no step 9.9",
		"need = a/":                       "no step need",
		"{2.1: a/}":                       "names no step with a place",
		"{\"2\": {\"1\": a/}}":            "names no step with a place",
		"{need: a/}":                      "names no step with a place",
		"[2.1 = a/]":                      "no step [2.1",
		"\"2.1 = a\\tb/\"":                "no path in the project",
		"2.1 = ~/a/":                      "no path in the project",
		"2.1 = .GIT/a/":                   "belongs to SE",
		"2.1 = a/.git/b/":                 "belongs to SE",
		"2.1 = Process/a/":                "belongs to SE",
		"2.1 = SE.yaml":                   "belongs to SE",
		"2.1 = AGENTS.md":                 "belongs to SE",
		"2.1 = .github/a/":                "belongs to SE",
		"2.1 = node_modules/":             "belongs to SE",
		"2.1 = docs/manifest.md":          "SE keeps its records",
		"7.2 = a/":                        "more than one place",
		"2.1 = a/, 2.1 = b/":              "twice",
		"2.1 = a/, 2.3 = a/":              "one place",
		"2.1 = a/, 2.3 = A/b/":            "one place",
		"2.1 = ch1/vision/x.md":           "one place",
		"2.1 = ch1/":                      "one place",
		"2.1 = src/stories/":              "one place",
		"2.1 = main.go":                   "one place",
		"2.1 = /tmp/a/":                   "no path in the project",
		"2.1 = C:/a/":                     "no path in the project",
		"2.1 = 'a*'":                      "no path in the project",
		"2.1 = ../a/":                     "not below",
		"2.1 = a/../../b/":                "not below",
		"2.1 = ./":                        "not below",
		"2.1 = .se/a/":                    "belongs to SE",
		"2.1 = .git/a/":                   "belongs to SE",
		"2.1 = process/a.md":              "belongs to SE",
		"2.1 = se.yaml":                   "belongs to SE",
		"2.1 = docs/":                     "SE keeps its records",
		"2.1 = docs/decisions/stories.md": "SE keeps its records",
	} {
		_, fs := InstalledFor(withPlaces(t, Full, set), nil)
		if len(fs) != 1 || fs[0].Path != "se.yaml" || !strings.Contains(fs[0].Cause, want) || fs[0].Remedy == "" {
			t.Errorf("%s: %+v; want %q", set, fs, want)
		}
		if steps, _ := ProjectSteps(withPlaces(t, Full, set), nil); len(steps) > 0 {
			t.Errorf("%s: %d steps", set, len(steps))
		}
	}
	for set, want := range map[string]string{
		"2.1 = stories": "stories/",
		"|\n    2.1 = stories/\n    2.3 = cases/": "stories/", // two lines
		"2.1 = docs/stories.md, ":                 "docs/stories.md",
		" 2.1=docs//user stories/ ":               "docs/user stories/",
		"2.1 = ch2/context/, 2.2 = ctx/":          "ch2/context/", // the old place of another step that moved too
	} {
		m, fs := InstalledFor(withPlaces(t, Full, set), nil)
		for _, u := range m.Uses() {
			if u.ID == "2.1" && u.Owns[0] != want {
				t.Errorf("%s: %s", set, u.Owns[0])
			}
		}
		if len(fs) > 0 {
			t.Errorf("%s: %+v", set, fs)
		}
	}
}

// A step of the other size: SE names the size, not a step with a like name.
func TestAPlaceForAStepOfTheOtherSize(t *testing.T) {
	_, fs := InstalledFor(withPlaces(t, Small, "2.1 = stories/"), nil)
	if len(fs) != 1 || !strings.Contains(fs[0].Cause, "the small process") || !strings.Contains(fs[0].Remedy, "process.size to full") {
		t.Errorf("%+v", fs)
	}
}

// A project with its own process names the places there: the setting moves nothing in it, and SE says so.
func TestPlacesOfAProjectsOwnProcess(t *testing.T) {
	f := withPlaces(t, Full, "2.1 = stories/")
	_ = f.Seed("process/a.cue", []byte("package model\nuses: g: #Step & {owns: [\"g/\"]}\n"))
	steps, fs := ProjectSteps(f, nil)
	if len(steps) != 0 || len(fs) != 1 || !strings.Contains(fs[0].Cause, "its own process") {
		t.Errorf("%d steps, %+v", len(steps), fs)
	}
}
