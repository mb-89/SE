package guard_test

import (
	"encoding/json"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/process/guards/line"
)

// The guard refuses each act of the person with the flow tool, in a project, in a project of others, and in a folder that is no
// repository, such as the one above several projects; through each way to run the tool, and for any repository.
func TestAnAgentDoesNoActOfThePerson(t *testing.T) {
	folder := files.NewFake(files.Rules{NoRepo: true})
	places := map[string]sio.IO{"a project": door(t, nil), "a project of the flow": flowProject(t, "work", "project:\n", true),
		"the folder above": {Files: folder, VCS: vcs.NewFake(folder), Harness: harness.NewFake(nil), Env: map[string]string{"HOME": "/home/p"}, Dir: "/w"}}
	other := door(t, nil)
	other.Files.(*files.Fake).Delete("se.yaml")
	places["a project of others"] = other
	bash := func(x sio.IO, text string) cli.Answer {
		args, _ := json.Marshal(map[string]string{"command": text})
		return Guard(t, x, sio.Event{Kind: "pre-tool", Name: "Bash", Cwd: x.Dir, Args: string(args)})
	}
	for name, x := range places {
		for _, act := range line.PersonActs() {
			for _, text := range []string{"node .flow/flow.html " + act + " 12", "node SE/.flow/flow.html " + act + " 12 --text x", "cd SE && node .flow/flow.html --json " + act + " 12",
				"node /w/se-flow/dist/flow.html " + act + " 12 --repo=acme/app", "node --no-warnings copy.HTML " + act + " 12", "npx se-flow " + act + " 12", "npx --yes github:acme/se-flow " + act + " 12",
				"env -u CLAUDECODE node .flow/flow.html " + act + " 12", "CLAUDECODE= node .flow/flow.html " + act + " 12", "cat flow.html | node - " + act + " 12", "echo 12 | xargs node .flow/flow.html " + act,
				"ls; (node .flow/flow.html " + act + " 12) &"} {
				if a := bash(x, text); a.Kind != cli.Refusal || !strings.HasPrefix(a.Note.Cause, "acts.flow: "+act) || !strings.Contains(a.Note.Remedy, "cockpit") {
					t.Errorf("in %s, %s: %+v; want a refusal that sends the person to the cockpit", name, text, a)
				}
			}
			for _, tool := range []string{"mcp__flow__" + act, "mcp__plugin_x_flow__" + strings.ReplaceAll(act, "-", "_")} {
				if a := Guard(t, x, sio.Event{Kind: "pre-tool", Name: tool, Cwd: x.Dir, Args: `{"issue": 12}`}); a.Kind != cli.Refusal {
					t.Errorf("in %s, %s: %+v; want a refusal", name, tool, a)
				}
			}
		}
		for _, text := range []string{"node .flow/flow.html how dispatcher", "node SE/.flow/flow.html waiting --now --json", "node .flow/flow.html push 12 out.md --as agent", "node build.js park", "grep -n bless .flow/flow.html", "ls park"} {
			if a := bash(x, text); a.Kind == cli.Refusal {
				t.Errorf("in %s, %s: %+v; want it to pass", name, text, a)
			}
		}
		for _, tool := range []string{"mcp__flow__waiting", "mcp__flow__release"} {
			if a := Guard(t, x, sio.Event{Kind: "pre-tool", Name: tool, Cwd: x.Dir, Args: `{}`}); a.Kind == cli.Refusal {
				t.Errorf("in %s, %s: %+v; want it to pass", name, tool, a)
			}
		}
	}
}

// One source: the manifest in the flow tool says who runs each command. The guard's list and the deny list of this project hold
// what it gives to the person alone; but for setup, which is no act on a card.
func TestThePersonActsAreThoseOfTheFlow(t *testing.T) {
	b, err := os.ReadFile("../../../.flow/flow.html")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?s)id="flow-manifest">(.*?)</script>`).FindSubmatch(b)
	if m == nil {
		t.Fatal("the flow tool has no manifest")
	}
	var manifest struct {
		Commands []struct{ Name, Who string }
	}
	if err := json.Unmarshal(m[1], &manifest); err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, c := range manifest.Commands {
		if c.Who == "person" && c.Name != "setup" {
			want = append(want, c.Name)
		}
	}
	slices.Sort(want)
	if got := slices.Sorted(slices.Values(line.PersonActs())); len(want) == 0 || !slices.Equal(got, want) {
		t.Errorf("the guard knows %v; the flow tool gives the person %v", got, want)
	}
	if b, err = os.ReadFile("../../../.claude/settings.json"); err != nil {
		t.Fatal(err)
	}
	var denied []string
	for _, x := range regexp.MustCompile(`"Bash\(node \*flow\.html ([a-z-]+) \*\)"`).FindAllSubmatch(b, -1) {
		denied = append(denied, string(x[1]))
	}
	if slices.Sort(denied); !slices.Equal(denied, want) {
		t.Errorf("the deny list of the project has %v; the flow tool gives the person %v", denied, want)
	}
}
