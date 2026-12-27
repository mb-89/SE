package real

import (
	"os"
	"os/exec"
	"testing"
)

// PaidEnv is the variable that lets a test start the real agent with a prompt. Each such start is a session that somebody
// pays for, so SE_REAL=1, which runs the tests on the real machine, does not start one.
const PaidEnv = "SE_PAID"

// PaidSkip is what a test says that did not start the agent. It does not name SE_REAL with its value: the job "real" of
// battery.yml fails on a skipped test whose reason asks for that.
const PaidSkip = "it starts the real agent, and each start is paid: " + PaidEnv + "=1 runs it in a run of the real tests"

// Paid says whether a test may start the real agent with a prompt.
func Paid() bool { return os.Getenv("SE_REAL") == "1" && os.Getenv(PaidEnv) == "1" }

// PaidAgent gives the program of the real agent for a test that starts a session with it, or skips t. No other code of a
// test looks for that program (tests/paid_test.go).
func PaidAgent(t testing.TB) string {
	t.Helper()
	if !Paid() {
		t.Skip(PaidSkip)
	}
	return agent(t)
}

// NoModelEnv is the address of the model for a start of the agent that asks none: nothing listens there.
const NoModelEnv = "ANTHROPIC_BASE_URL=http://127.0.0.1:9"

// FreeAgent gives the program of the real agent and its environment for a test that asks no model, such as a check of a
// plugin, or skips t. The environment has more last, and no way to a model: a start with a prompt by mistake costs nothing.
func FreeAgent(t testing.TB, more ...string) (program string, env []string) {
	t.Helper()
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the real agent, with no model: SE_REAL=1")
	}
	return agent(t), append(append(os.Environ(), more...), NoModelEnv, "ANTHROPIC_API_KEY=", "ANTHROPIC_AUTH_TOKEN=",
		"CLAUDE_CODE_OAUTH_TOKEN=", "CLAUDE_CODE_USE_BEDROCK=", "CLAUDE_CODE_USE_VERTEX=")
}

func agent(t testing.TB) string {
	t.Helper()
	p, err := exec.LookPath("claude")
	if err != nil {
		t.Skip("no claude on the PATH")
	}
	return p
}
