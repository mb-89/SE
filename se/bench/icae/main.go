// Command icae is the pilot adapter between ICAE-Bench (github.com/ALEX-nlp/ICAE-EVAL) and Claude Code.
//
// ICAE's own runner drives Claude Code through the Claude Agent SDK. It cannot start the agent `se` (no --agent),
// and the SDK replaces Claude Code's system prompt. This adapter runs `claude -p` headless instead, for both arms,
// and keeps ICAE's tasks, Oracle, containers and tests (it calls ICAE's Python harness for them).
//
// Subcommands:
//
//	icae shim -addr 127.0.0.1:50100 -log calls.jsonl
//	    A minimal Anthropic Messages API on localhost. Each call runs `claude -p` with no tools. ICAE's Oracle and
//	    critic call it: in this cloud container only Claude Code reaches the model.
//	icae run -icae DIR -task realcode@NNN -arm bare|se -append-id ID -out DIR [...]
//	    One task in one arm: provision (ICAE), the agent loop (claude -p), the evaluation (ICAE), one ledger line.
//
// This is pilot code (bench brief, 10 Dec 2026). The integrator merges common parts later.
package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: icae shim|run|check-sandbox [flags]")
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "shim":
		err = shim(os.Args[2:])
	case "run":
		err = run(os.Args[2:])
	case "check-sandbox":
		err = checkSandbox(os.Args[2:])
	case "steps": // debug: icae steps <.se/step.log> <transcript.jsonl>
		b, _ := json.MarshalIndent(map[string]any{"from_step_log": seSteps(os.Args[2], os.Args[3]),
			"from_transcript": transcriptSteps(os.Args[3]), "se_refusals": countRefusals(os.Args[3])}, "", "  ")
		fmt.Println(string(b))
	case "docker-filter": // debug: icae docker-filter <socket> <container id> <container name>
		var stop func()
		if stop, err = dockerFilter(os.Args[2], os.Args[3], os.Args[4]); err == nil {
			defer stop()
			select {}
		}
	default:
		err = fmt.Errorf("unknown subcommand %q", os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "icae:", err)
		os.Exit(1)
	}
}

// modelVars are the host variables a headless Claude Code needs to reach the model (as in se/tests/judged_test.go).
var modelVars = []string{"ANTHROPIC_API_KEY", "CLAUDE_CODE_OAUTH_TOKEN", "ANTHROPIC_BASE_URL", "HTTPS_PROXY",
	"https_proxy", "NO_PROXY", "no_proxy", "NODE_EXTRA_CA_CERTS", "SSL_CERT_FILE"}

// claudeEnv is the whole environment of a claude process: HOME, PATH, the model variables and extra.
func claudeEnv(home string, extra ...string) []string {
	env := []string{"HOME=" + home, "PATH=" + os.Getenv("PATH"), "IS_SANDBOX=1", "TERM=dumb"}
	for _, k := range modelVars {
		if v, ok := os.LookupEnv(k); ok {
			env = append(env, k+"="+v)
		}
	}
	return append(env, extra...)
}
