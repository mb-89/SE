package sentinel_test

import (
	"encoding/json"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/doorset"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/sentinel/line"
)

// The sentinel refuses each act of the person with the flow tool, in a project, in a project of others, and in a folder that is no
// repository, such as the one above several projects; through each way to run the tool, and for any repository.
func TestAnAgentDoesNoActOfThePerson(t *testing.T) {
	folder := fakefiles.NewFake(filerules.Rules{NoRepo: true, Home: "/home/p"})
	places := map[string]doorset.IO{"a project": door(t, nil), "a project of the flow": flowProject(t, "work", "project:\n", true),
		"the folder above": {Files: folder, VCS: vcs.NewFake(folder), Harness: harness.NewFake(nil), Env: map[string]string{"HOME": "/home/p"}, Dir: "/w"}}
	other := door(t, nil)
	other.Files.(*fakefiles.Fake).Delete("se.yaml")
	places["a project of others"] = other
	bash := func(x doorset.IO, text string) cli.Answer {
		args, _ := json.Marshal(map[string]string{"command": text})
		return Guard(t, x, sio.Event{Kind: "pre-tool", Name: "Bash", Cwd: x.Dir, Args: string(args)})
	}
	for name, x := range places {
		for _, act := range line.PersonActs() {
			for _, text := range []string{"node .flow/flow.html " + act + " 12", "node SE/.flow/flow.html " + act + " 12 --text x", "cd SE && node .flow/flow.html --json " + act + " 12",
				"node /w/se-flow/dist/flow.html " + act + " 12 --repo=acme/app", "node --no-warnings copy.HTML " + act + " 12", "node .flow/flow.html --repo acme/app --json " + act + " 12", "npx se-flow " + act + " 12", "npx --yes github:acme/se-flow " + act + " 12",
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
		for _, text := range []string{"node .flow/flow.html how dispatcher", "node SE/.flow/flow.html waiting --now --json", "node .flow/flow.html push 12 out.md --as agent", "node build.js park", "grep -n bless .flow/flow.html", "ls park",
			"node .flow/flow.html help bless", "node .flow/flow.html new bug a.md --title urgent", "npm --prefix /w/se-flow run build park"} {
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

// One source: the manifest in the flow tool says who runs each command. The sentinel's list and the deny list of this project hold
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
		t.Errorf("the sentinel knows %v; the flow tool gives the person %v", got, want)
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

// The marks of a bless on GitHub are the word of the person: the hidden record of an answer, and the labels that only a bless
// gives. The sentinel refuses each written by hand through gh, curl or a GitHub tool, in a project and outside one.
func TestAnAgentWritesNoMarkOfABless(t *testing.T) {
	const record = `<!-- se:answer {"v":1} -->`
	x := door(t, nil)
	for name, text := range map[string]string{"a.md": record + "\nyes\n", "b.json": `{"body": "` + "\\u003c" + `!-- se:answer {} -->"}`, "c.json": `{"labels": ["bug", "se:output-blessed"]}`,
		"d.json": `["se:input-blessed"]`, "ok.md": "About the label se:input-blessed.\n"} {
		if err := x.Files.(*fakefiles.Fake).Seed(name, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	folder := fakefiles.NewFake(filerules.Rules{NoRepo: true, Home: "/home/p"})
	above := doorset.IO{Files: folder, VCS: vcs.NewFake(folder), Harness: harness.NewFake(nil), Env: map[string]string{"HOME": "/home/p"}, Dir: "/w"}
	call := func(x doorset.IO, tool string, args any) cli.Answer {
		b, _ := json.Marshal(args)
		return Guard(t, x, sio.Event{Kind: "pre-tool", Name: tool, Cwd: x.Dir, Args: string(b)})
	}
	type of = map[string]any
	for _, c := range []struct {
		tool    string
		args    of
		refused bool
		file    bool // it needs a file of the project
	}{
		{"Bash", of{"command": "gh issue comment 12 --body '" + record + "'"}, true, false},
		{"Bash", of{"command": "gh issue comment 12 --body-file a.md"}, true, true},
		{"Bash", of{"command": "gh issue comment 12 -F - <<'E'\n" + record + "\nE"}, true, false},
		{"Bash", of{"command": "gh api repos/a/b/issues/12/comments -f body='" + record + "'"}, true, false},
		{"Bash", of{"command": "gh api repos/a/b/issues/12/comments -F body=@a.md"}, true, true},
		{"Bash", of{"command": "gh api repos/a/b/issues/12/comments --input b.json"}, true, true},
		{"Bash", of{"command": "curl -d @b.json https://api.github.com/repos/a/b/issues/12/comments"}, true, true},
		{"Bash", of{"command": "gh issue edit 12 --add-label se:input-blessed"}, true, false},
		{"Bash", of{"command": "gh issue edit 12 --add-label=bug,se:output-blessed"}, true, false},
		{"Bash", of{"command": "gh issue create -t x -l se:input-blessed -b y"}, true, false},
		{"Bash", of{"command": "gh api repos/a/b/issues/12/labels -f 'labels[]=se:input-blessed'"}, true, false},
		{"Bash", of{"command": "gh api -X PATCH repos/a/b/issues/12 --input c.json"}, true, true},
		{"Bash", of{"command": "gh api repos/a/b/issues/12/labels --input d.json"}, true, true},
		{"mcp__gh__add_issue_comment", of{"issue_number": 12, "body": record}, true, false},
		{"mcp__gh__issue_write", of{"issue_number": 12, "labels": []string{"bug", "se:output-blessed"}}, true, false},
		{"Bash", of{"command": "gh issue comment 12 --body-file ok.md"}, false, true},
		{"Bash", of{"command": "gh issue comment 12 --body 'the label se:input-blessed is there'"}, false, false},
		{"Bash", of{"command": "gh issue list --label se:input-blessed"}, false, false},
		{"Bash", of{"command": "gh api -X GET repos/a/b/issues -f labels=se:input-blessed"}, false, false},
		{"Bash", of{"command": "gh api 'repos/a/b/issues?labels=se:input-blessed'"}, false, false},
		{"Bash", of{"command": "gh issue edit 12 --remove-label se:input-blessed"}, false, false},
		{"Bash", of{"command": "grep -rn 'se:answer' ."}, false, false},
		{"mcp__gh__list_issues", of{"labels": []string{"se:input-blessed"}}, false, false},
		{"mcp__gh__add_issue_comment", of{"issue_number": 12, "body": "the label se:input-blessed is there"}, false, false},
	} {
		for name, x := range map[string]doorset.IO{"a project": x, "the folder above": above} {
			if c.file && name != "a project" {
				continue
			}
			a := call(x, c.tool, c.args)
			if got := a.Kind == cli.Refusal && strings.HasPrefix(a.Note.Cause, "acts.flow: "); got != c.refused {
				t.Errorf("in %s, %s %v: %+v; want refused %v", name, c.tool, c.args, a, c.refused)
			}
		}
	}
}
