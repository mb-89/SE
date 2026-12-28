package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// SE_REAL=1: the prompt of a reserved act opens to the person alone. An agent gives se a terminal with script and takes the marks of its session
// away, and is refused, for its own shell stands above. The person answers in a terminal that no session started, also while a
// session runs beside it.
//
// serves: F64.a, F64.b
func TestRealThePromptOpensToThePersonAlone(t *testing.T) {
	for _, p := range []string{"script", "setsid", "env"} {
		if _, err := exec.LookPath(p); err != nil {
			t.Skip("no program " + p + " here")
		}
	}
	r := newFaultRig(t)
	said, ask := filepath.Join(r.proj, "..", "said"), filepath.Join(r.proj, "..", "ask.sh")
	if err := os.WriteFile(ask, []byte("cd '"+r.proj+"'\nprintf 'y\\n' | script -qec \"'"+r.se+"' cfg set guard.git.force-push warn --project --why test\" /dev/null > '"+said+".tmp' 2>&1\nmv '"+said+".tmp' '"+said+"'\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	const unmarked = "env -u CLAUDE_CODE_SESSION_ID -u CLAUDE_CODE_CHILD_SESSION "
	for _, c := range []struct {
		who, line string
		opens     bool
	}{
		{"an agent", unmarked + "sh '" + ask + "'", false},
		// a shell that replaced itself takes its marks along: Claude Code stands above, with none
		{"an agent whose shell is gone", "cp \"$(command -v sh)\" '" + filepath.Join(r.proj, "..", "claude") + "' && (" + unmarked + "setsid '" + filepath.Join(r.proj, "..", "claude") + "' -c \"sh '" + ask + "'; true\" &)", false},
		{"the person, a session beside", "sleep 20 & (" + unmarked + "TERM_PROGRAM=vscode setsid sh '" + ask + "' &)", true}, // its shell is gone, so nothing stands above
	} {
		_ = os.Remove(said)
		cmd := exec.Command("sh", "-c", c.line)
		cmd.Env = append(r.env, "CLAUDECODE=1", "CLAUDE_CODE_SESSION_ID=s-1", "CLAUDE_CODE_CHILD_SESSION=1")
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		r.until("the prompt has an answer", 20*time.Second, func() bool { _, err := os.Stat(said); return err == nil })
		_ = cmd.Wait()
		out, _ := os.ReadFile(said)
		set, _ := os.ReadFile(filepath.Join(r.proj, "se.yaml"))
		if strings.Contains(string(set), "guard.git.force-push") != c.opens || strings.Contains(string(out), "a session of an agent started this command") == c.opens {
			t.Errorf("%s: %s\nse.yaml: %s", c.who, out, set)
		}
	}
}
