package main

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"
)

// The shim answers POST /v1/messages like the Anthropic Messages API, with only what ICAE's Oracle
// (user_agent/user_agent.py) and critic (harness/agentic.py) use: system, messages of text, and one tool forced by
// tool_choice. Each call is one `claude -p` with no tools, no settings and no session on disk. Earlier turns of a
// conversation go into the prompt as a transcript, since `claude -p` cannot take assistant turns as input.

type shimReq struct {
	Model      string          `json:"model"`
	MaxTokens  int             `json:"max_tokens"`
	System     json.RawMessage `json:"system"`
	Messages   []shimMsg       `json:"messages"`
	Tools      []shimTool      `json:"tools"`
	ToolChoice *struct {
		Type string `json:"type"`
		Name string `json:"name"`
	} `json:"tool_choice"`
}

var aliasRe = regexp.MustCompile(`Repo id: (realcode@\d+)`)

func alias(s string) string {
	if m := aliasRe.FindStringSubmatch(s); m != nil {
		return m[1]
	}
	return ""
}

type shimMsg struct {
	Role    string          `json:"role"`
	Content json.RawMessage `json:"content"`
}

type shimTool struct {
	Name        string          `json:"name"`
	InputSchema json.RawMessage `json:"input_schema"`
}

// text gives the text of a content field: a string, or the text blocks of a list.
func text(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var blocks []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	_ = json.Unmarshal(raw, &blocks)
	var b strings.Builder
	for _, x := range blocks {
		if x.Type == "text" {
			b.WriteString(x.Text)
		}
	}
	return b.String()
}

// prompt gives the prompt of a conversation: the last user message, after a transcript of the earlier turns.
func (r shimReq) prompt() string {
	n := len(r.Messages)
	if n == 0 {
		return ""
	}
	last := text(r.Messages[n-1].Content)
	if n == 1 {
		return last
	}
	var b strings.Builder
	b.WriteString("<earlier_turns>\n")
	for _, m := range r.Messages[:n-1] {
		who := "Developer"
		if m.Role == "assistant" {
			who = "You"
		}
		fmt.Fprintf(&b, "[%s]:\n%s\n\n", who, text(m.Content))
	}
	b.WriteString("</earlier_turns>\n\nNew message from the Developer. Answer it now, in the same output format as before:\n\n")
	b.WriteString(last)
	return b.String()
}

type cliResult struct {
	Result           string          `json:"result"`
	StructuredOutput json.RawMessage `json:"structured_output"`
	IsError          bool            `json:"is_error"`
	TotalCostUSD     float64         `json:"total_cost_usd"`
	Usage            struct {
		InputTokens              int `json:"input_tokens"`
		OutputTokens             int `json:"output_tokens"`
		CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
		CacheReadInputTokens     int `json:"cache_read_input_tokens"`
	} `json:"usage"`
}

func shim(args []string) error {
	fs := flag.NewFlagSet("shim", flag.ExitOnError)
	addr := fs.String("addr", "127.0.0.1:50100", "listen address")
	logPath := fs.String("log", "shim-calls.jsonl", "one JSON line per call: role, model, tokens, USD")
	home := fs.String("home", "", "HOME of the claude processes (an empty folder)")
	effort := fs.String("effort", "claude-haiku-5-5=low", "model=effort pairs, comma-separated")
	_ = fs.Parse(args)
	if *home == "" {
		return fmt.Errorf("-home is required")
	}
	if err := os.MkdirAll(*home, 0o755); err != nil {
		return err
	}
	efforts := map[string]string{}
	for _, p := range strings.Split(*effort, ",") {
		if k, v, ok := strings.Cut(p, "="); ok {
			efforts[k] = v
		}
	}
	logf, err := os.OpenFile(*logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	var mu sync.Mutex
	sem := make(chan struct{}, 8)

	http.HandleFunc("/v1/messages", func(w http.ResponseWriter, req *http.Request) {
		var r shimReq
		if err := json.NewDecoder(req.Body).Decode(&r); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		sem <- struct{}{}
		defer func() { <-sem }()
		role := "oracle"
		// The prompt goes in on stdin and the system prompt in a file: one argument may not pass 128 KB.
		sp, err := os.CreateTemp("", "shim-system-*.txt")
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		defer os.Remove(sp.Name())
		_, _ = sp.WriteString(text(r.System))
		sp.Close()
		cmdArgs := []string{"-p", "--model", r.Model, "--tools", "", "--setting-sources", "",
			"--strict-mcp-config", "--no-session-persistence", "--disable-slash-commands", "--output-format", "json",
			"--system-prompt-file", sp.Name()}
		var tool string
		if r.ToolChoice != nil && r.ToolChoice.Type == "tool" {
			role, tool = "critic", r.ToolChoice.Name
			for _, t := range r.Tools {
				if t.Name == tool {
					cmdArgs = append(cmdArgs, "--json-schema", string(t.InputSchema))
				}
			}
		}
		if e, ok := efforts[r.Model]; ok {
			cmdArgs = append(cmdArgs, "--effort", e)
		}
		ctx, cancel := context.WithTimeout(req.Context(), 10*time.Minute)
		defer cancel()
		cmd := exec.CommandContext(ctx, "claude", cmdArgs...)
		cmd.Dir = *home
		cmd.Env = claudeEnv(*home)
		var out, errb bytes.Buffer
		cmd.Stdin = strings.NewReader(r.prompt())
		cmd.Stdout, cmd.Stderr = &out, &errb
		t0 := time.Now()
		runErr := cmd.Run()
		var res cliResult
		jerr := json.Unmarshal(out.Bytes(), &res)
		// q_sha joins an Oracle call to the question in ICAE's Oracle log; alias names the critic's task.
		last := ""
		if n := len(r.Messages); n > 0 {
			last = text(r.Messages[n-1].Content)
		}
		h := sha1.Sum([]byte(last))
		line, _ := json.Marshal(map[string]any{"ts": t0.UTC().Format(time.RFC3339), "unix": t0.Unix(),
			"q_sha": hex.EncodeToString(h[:]), "alias": alias(last), "role": role, "model": r.Model,
			"seconds": time.Since(t0).Seconds(), "usd": res.TotalCostUSD, "tokens_in": res.Usage.InputTokens,
			"tokens_out": res.Usage.OutputTokens, "tokens_cache_write": res.Usage.CacheCreationInputTokens,
			"tokens_cache_read": res.Usage.CacheReadInputTokens, "is_error": res.IsError || runErr != nil || jerr != nil,
			"err": strings.TrimSpace(errb.String())})
		mu.Lock()
		logf.Write(append(line, '\n'))
		mu.Unlock()
		if runErr != nil || jerr != nil || res.IsError {
			http.Error(w, fmt.Sprintf(`{"type":"error","error":{"type":"api_error","message":%q}}`,
				fmt.Sprint(runErr, jerr, res.Result, errb.String())), 500)
			return
		}
		var content []map[string]any
		stop := "end_turn"
		if tool != "" {
			if len(res.StructuredOutput) == 0 {
				http.Error(w, `{"type":"error","error":{"type":"api_error","message":"no structured output"}}`, 500)
				return
			}
			content = []map[string]any{{"type": "tool_use", "id": "toolu_shim", "name": tool,
				"input": res.StructuredOutput}}
			stop = "tool_use"
		} else {
			content = []map[string]any{{"type": "text", "text": res.Result}}
		}
		w.Header().Set("content-type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "msg_shim", "type": "message", "role": "assistant",
			"model": r.Model, "content": content, "stop_reason": stop, "stop_sequence": nil,
			"usage": map[string]int{"input_tokens": res.Usage.InputTokens, "output_tokens": res.Usage.OutputTokens}})
	})
	fmt.Fprintln(os.Stderr, "icae shim listening on", *addr)
	return http.ListenAndServe(*addr, nil)
}
