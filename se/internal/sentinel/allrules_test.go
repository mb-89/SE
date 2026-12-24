package sentinel

import (
	"slices"
	"strings"
	"testing"

	"se/internal/msg"
	"se/internal/msg/kit"
)

const twoRules = `bash -c "ls" ; python -c "print(1)"`

// T1 (SH1.3, card): a line that breaks shell.nested and shell.inline-code gives two finding lines; the verdict
// names the first.
func TestTwoRulesBothInTheLog(t *testing.T) {
	h := served(t, "")
	v := verdict(t, h, action("agent", "hook", "bash", twoRules))
	if v.Allow || v.Rule != "shell.nested" {
		t.Errorf("the verdict: %+v; want refused by shell.nested", v)
	}
	var lines []string
	for _, l := range logs(t, h) {
		if l.Kind == "finding" {
			lines = append(lines, strings.Fields(l.Text)[0])
		}
	}
	if strings.Join(lines, " ") != "shell.nested shell.inline-code" {
		t.Errorf("finding lines %v; want shell.nested and shell.inline-code", lines)
	}
}

// T2 (SH1.3, card): with shell.nested off, the same line is still refused by shell.inline-code.
func TestOffRuleDoesNotHideTheNext(t *testing.T) {
	h := served(t, "")
	h.GivenMessages(SettingsName, &msg.Settings{Key: "rule.prc-027.level", Value: "off", Source: "session",
		By: "person", Why: "a test"})
	v := verdict(t, h, action("agent", "hook", "bash", twoRules))
	if v.Allow || v.Rule != "shell.inline-code" {
		t.Errorf("the verdict: %+v; want refused by shell.inline-code", v)
	}
	var kinds []string
	for _, l := range logs(t, h) {
		kinds = append(kinds, l.Kind+" "+strings.Fields(l.Text)[0])
	}
	if strings.Join(kinds, ", ") != "finding shell.inline-code, override shell.nested" {
		t.Errorf("the log %v; want the finding of shell.inline-code and the override of shell.nested", kinds)
	}
}

// T3 (SH1.3, card): the value of a sudo option is skipped: sudo -u me git push -f is a force push.
func TestSudoValueSkipped(t *testing.T) {
	h := served(t, "")
	if v := verdict(t, h, action("agent", "hook", "bash", "sudo -u me git push -f origin main")); v.Allow || v.Rule != "git.force-push" {
		t.Errorf("the verdict: %+v; want refused by git.force-push", v)
	}
}

// T4 (SH1.3, card): core.hooksPath through GIT_CONFIG_KEY_<n> or GIT_CONFIG_PARAMETERS is refused.
func TestHooksPathThroughGitConfig(t *testing.T) {
	h := served(t, "")
	for _, line := range []string{"GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=core.hooksPath GIT_CONFIG_VALUE_0=x git push",
		`GIT_CONFIG_PARAMETERS="'core.hooksPath'='x'" git push`} {
		if v := verdict(t, h, action("agent", "hook", "bash", line)); v.Allow || v.Rule != "git.hooks-path" {
			t.Errorf("%s: %+v; want refused by git.hooks-path", line, v)
		}
	}
}

// Each refusal of a form of the shell, and of a card, has the texts that the manifest registers for its rule, the remedy of a form names the
// file route, and the verdict meets its type and the recorded one of sentinel/check. No rule of the shell is left out, and none lacks a text.
func TestAFormHasTheTextsOfItsManifest(t *testing.T) {
	var left []string
	for _, m := range manifests(t) {
		for _, r := range m.Rules {
			if strings.HasPrefix(r.Name, "shell.") || r.Name == "card.direct-write" {
				left = append(left, r.Name)
			}
		}
	}
	for _, c := range [][3]string{{"shell.nested", "bash", `bash -c "ls"`}, {"shell.inline-code", "bash", "python3 -c 'print(1)'"},
		{"shell.ps-expanding", "pwsh", `Write-Output "the price is $5"`}, {"shell.here-string", "pwsh", "$s = @\"\nline $x\n\"@"},
		{"shell.long-text", "bash", "git commit -m 'one\n\ntwo'"}, {"shell.wrong-shell", "bash", "echo $env:PATH"}, {"shell.old-shell", "cmd", "dir"},
		{"shell.unparsed", "bash", `echo "open`}, {"card.direct-write", "bash", "gh issue edit 7 --body 'template: work-item'"}} {
		v, g := verdict(t, served(t, ""), action("agent", "hook", c[1], c[2])), registered(t, c[0])
		if v.Allow || v.Rule != c[0] || slices.Contains([]string{v.Cause, v.Expectation, v.Remedy, v.Reason, v.Override}, "") ||
			v.Expectation != g.Expects || v.Remedy != g.Remedy || v.Reason != g.Description ||
			strings.HasPrefix(c[0], "shell.") && !strings.Contains(v.Remedy, "scratch folder") {
			t.Errorf("%s %q: %+v; want a refusal of %s with the texts of its manifest", c[1], c[2], v, c[0])
		}
		kit.Sends(t, v, "verdict/a-force-push-refused.yaml")
		left = slices.DeleteFunc(left, func(name string) bool { return name == c[0] })
	}
	if len(left) > 0 {
		t.Errorf("no form here meets %v: give each a line", left)
	}
}
