package effective

import (
	"fmt"
	"strings"
	"testing"

	"se/internal/msg"
	"se/internal/settings"
)

// F11: a setting that counts for the project only is refused in a chat, with the way that works, and changes nothing. A value of it
// that a chat file has from before does not apply.
//
// serves: F11.b
func TestASettingOfTheProjectOnlyIsRefusedInAChat(t *testing.T) {
	x := owner(t, map[string]string{settings.ProjectFile: "", settings.ChatFile("s-2"): "release.branch: mine\n"})
	x.h.GivenMessages("registry/manifests", &msg.Item{Path: "m/sentinel.yaml", Template: "manifest/1", Hash: "1", Fields: map[string]any{"element": "sentinel",
		"parameters": []any{map[string]any{"key": "release.branch", "schema": `string | *"release"`, "project": true}}}})
	x.serve(t)
	_, err := x.ask("s-1", settings.SetName, session("release.branch", "live"))
	refused(t, err, "release.branch counts for the project only")
	refused(t, err, "--project")
	if got := x.file(settings.ChatFile("s-1")); got != "" {
		t.Errorf("a refused set wrote %q", got)
	}
	_, err = x.h.Ask(settings.SetName, &msg.Request{Kind: settings.SetName, Args: session("release.branch", "live"), Actor: "agent", Session: "s-1"}) // the way that the agent gives works
	refused(t, err, `ask the person to type /se:cfg set release.branch live --project --why "<why>" in this chat`)
	if ss, err := x.ask("s-2", settings.GetName, map[string]any{"query": "release.branch"}); err != nil || ss[0].Value != "release" {
		t.Errorf("the value of a chat applies: %v %v", ss, err)
	}
	if ss, err := x.ask("s-1", settings.SetName, toProject("release.branch", "live")); err != nil || ss[0].Value != "live" {
		t.Errorf("for the project: %v %v", ss, err)
	}
}

// F11.f: a set for the project answers with the value of the project, and then with the one of the chat, which hides it there.
//
// serves: F11.f
func TestAProjectSetShowsItsValueBesideTheOneOfTheChat(t *testing.T) {
	x, _ := serving(t, map[string]string{settings.ProjectFile: ""})
	if _, err := x.ask("s-1", settings.SetName, session("tests.quiet", "9")); err != nil {
		t.Fatal(err)
	}
	ss, err := x.ask("s-1", settings.SetName, toProject("tests.quiet", "7"))
	if err != nil || len(ss) != 2 || fmt.Sprint(ss[0].Value) != "7" || ss[0].Source != settings.FromProject || fmt.Sprint(ss[1].Value) != "9" || ss[1].Source != settings.FromSession {
		t.Errorf("%+v %v", ss, err)
	}
	if ss, err = x.ask("s-2", settings.SetName, toProject("tests.quiet", "6")); err != nil || len(ss) != 1 || fmt.Sprint(ss[0].Value) != "6" {
		t.Errorf("a chat with no value of its own: %+v %v", ss, err)
	}
}

// F11.f: a source is named as the help names it: chat, project or SE. A filter that finds nothing gives an empty list.
//
// serves: F11.f
func TestASourceIsNamedAsTheHelpNamesIt(t *testing.T) {
	x, _ := serving(t, map[string]string{settings.ProjectFile: "", settings.ChatFile("s-1"): "finding.level: warn\n"})
	for query, want := range map[string]string{"source: chat": "finding.level", "source: SE": "plan.deadline", "by: nobody": ""} {
		ss, err := x.ask("s-1", settings.GetName, map[string]any{"query": query})
		var keys []string
		for _, s := range ss {
			keys = append(keys, s.Key)
		}
		if got := strings.Join(keys, " "); err != nil || !strings.HasPrefix(got, want) || want == "" && got != "" {
			t.Errorf("%s: %q %v; want %q", query, got, err, want)
		}
	}
}

// F11: each component that se.yaml names has its switch, for the project: the setup reads it. A tool file has none, and neither has a
// component that nobody named.
//
// serves: F11.b
func TestAComponentOfTheProjectHasItsSwitch(t *testing.T) {
	x := owner(t, map[string]string{settings.ProjectFile: "components:\n  echo: {version: \"^1.0\"}\n  page: {source: p.html, version: 1.0.0, sha256: ab}\n"})
	x.serve(t)
	_, err := x.ask("s-1", settings.SetName, session("component.echo", "off"))
	refused(t, err, "--project")
	for _, none := range []string{"component.page", "component.nonsense"} {
		_, err := x.ask("s-1", settings.SetName, toProject(none, "off"))
		refused(t, err, "the project uses no component "+strings.TrimPrefix(none, "component.")+" that has a switch")
	}
	if ss, err := x.ask("s-1", settings.SetName, toProject("component.echo", "off")); err != nil || ss[0].Value != "off" {
		t.Fatalf("%v %v", ss, err)
	}
	es, _ := settings.ParseProject([]byte(x.file(settings.ProjectFile)))
	if es["component.echo"].Value != "off" {
		t.Errorf("the project file:\n%s", x.file(settings.ProjectFile))
	}
}
