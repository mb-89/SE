# Spike SP13: HTTP hooks as the bridgehead

## Bottom line

- Claude Code (2.1.351, run here): an HTTP hook reaches a local server, and every answer shape comes back. With no server, a refused connection or an HTTP 500, the call passes. It held.
- Claude Code does not run HTTP hooks on `SessionStart` (and `Setup`). One entry cannot catch every event. The URL takes no variables, so the port is written into the settings file.
- A call costs 0.7 ms by HTTP, 4.9 ms through a thin Go process forwarder, and 16.4 ms through today's `se-hook` (median wall time on this machine).
- A slow server stalls each event up to the hook `timeout`. The default is 600 s, so SE must set its own, for example 2 s.
- GitHub Copilot CLI (documentation only, not run): it has HTTP hooks, but a `preToolUse` hook must use `https://`. Plain `http://127.*` needs `COPILOT_HOOK_ALLOW_LOCALHOST=1` in Copilot's environment.
- Recommendation: both, by harness. Claude Code: HTTP hooks for every event but `SessionStart`, which keeps a thin process forwarder. Copilot CLI: the thin process forwarder for every event.

## What was run

- `server/`: a Go server on `127.0.0.1:18431`. It logs each event and answers by the path: `/pass`, `/deny`, `/context`, `/modify`, `/slow` (sleeps 20 s), `/fail` (HTTP 500).
- `mk.py MODE`: writes a settings file with one HTTP hook on eleven events, `timeout: 5`, and a header `Authorization: Bearer $SE_TOKEN`.
- `run.sh MODE SETTINGS`: one `claude -p` run with `--debug hooks`, in a throw-away Git folder (`PROJ`). The prompt asks the model to run `echo hello-sp13`.
- `forwarder/`: the thin process hook. It posts stdin to the server and prints the answer. With no answer it prints nothing and exits 0.
- `bench.mjs`: the cost per call, made from Node as the harness makes it.

Machine: Linux cloud container, 4 cores. Claude Code 2.1.351. Copilot CLI is not installed here, and it needs a GitHub sign-in for a model.

## Answers, per question

### 1. Is there an HTTP hook type, and can one entry catch every event?

| | Claude Code | Copilot CLI |
|---|---|---|
| HTTP type | Held (run). `type: http`. | Yes (docs). `type: http`. |
| Events | Held for `UserPromptSubmit`, `PreToolUse`, `PostToolUse`, `Stop`, `SessionEnd` (run). Failed for `SessionStart`: the debug log says "Skipping HTTP hook — HTTP hooks are not supported for SessionStart". | The docs name HTTP for `sessionStart`, `userPromptSubmitted`, `preToolUse`, `postToolUse`, `agentStop`, `subagentStop`. |
| One entry for all | Failed (run). The key `"*"` is refused: "Unknown hook event "*" was ignored". One entry per event; the tool matcher `"*"` works inside an event. | No catch-all event in the docs. |

Claude Code docs, section "SessionStart": "Only `type: "command"` and `type: "mcp_tool"` hooks are supported." The same holds for `Setup`. Link: <https://code.claude.com/docs/en/hooks>.

Copilot docs, section "HTTP hooks": "HTTP hooks send the input payload as a JSON `POST` to a URL." Link: <https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-hooks-reference>.

### 2. With a server up, does the event arrive and the answer come back?

Claude Code, held for each shape (run):

| Answer | What the server sent | What happened |
|---|---|---|
| allow (pass) | `{}` | The tool ran. |
| deny with a reason | `permissionDecision: deny`, reason "SE says no: SP13 deny test" | The tool did not run. The model saw "PreToolUse:Bash hook error: SE says no: SP13 deny test". |
| added context | `additionalContext` on `UserPromptSubmit` | The model quoted the secret word from the context. |
| changed input | `updatedInput: {command: "echo CHANGED-BY-SE"}` | The tool printed "CHANGED-BY-SE" in place of "hello-sp13". |

- The body is the same JSON a command hook gets on stdin: `session_id`, `cwd`, `transcript_path`, `hook_event_name`, `tool_name`, `tool_input` and more. `Content-Type` is `application/json`.
- The header token arrived: `Authorization: Bearer tok123`, from `$SE_TOKEN` through `allowedEnvVars`.
- Claude Code docs: "To block a tool call or deny a permission, return a 2xx response with a JSON body containing the appropriate decision fields." A status code alone does not block.

Copilot CLI (docs, not run): `preToolUse` reads `permissionDecision` (allow, deny, ask), `permissionDecisionReason` and `modifiedArgs`. `sessionStart` reads only `additionalContext`. The docs do not say in words that the HTTP body uses the same fields as stdout. They say "Hook output (stdout for command hooks, the response body for HTTP hooks) is bounded at 10 MiB".

### 3. With no server, or a slow one: pass, block or fail?

Claude Code (run, `timeout: 5`):

| Case | Result | Time |
|---|---|---|
| No server | Passed. Debug: "HTTP hook error: the request failed (ECONNREFUSED)". | about 1 ms per event; whole run 2.7 s |
| HTTP 500 | Passed. Debug: "HTTP 500 from the hook's server". | about 1 ms per event; whole run 3.2 s |
| Server sleeps 20 s | Passed after the timeout. Debug: "Slow PreToolUse hooks: 5004ms", "Hook cancelled". | 5 s per event; whole run 27.6 s for five events |
| Server sleeps 20 s, no `timeout` set | Passed after 20 s, when the server answered. | 20 s for one event |

- Default timeout, docs section "Timeouts": "By default, a `command`, `http`, or `mcp_tool` hook can run for 600 seconds". `UserPromptSubmit` has 30 s. `SessionEnd` hooks "share a 1.5-second budget".
- A failed hook prints one line to the person in `-p` mode, for example "SessionEnd hook [http hook] failed: the request failed (ECONNREFUSED)". In a session with SE down, this is noise on each turn.
- An option `onFailure: "block"` exists (v2.1.295 or later). DEC-U84 wants a pass, so SE keeps the default.
- Risk seen: an invalid HTTP entry on `PreToolUse` disables the whole settings source. Debug: "nothing it sits in is applied until the entry is fixed or removed".

Copilot CLI (docs): "HTTP `preToolUse` hooks are **fail-open**." "Timeouts are fail-open for every event". Default `timeoutSec` is 30. This is the R3.10 risk: a guard passes in silence when SE is down. DEC-U84 accepts that. The daemon must report it in another way, for example as a finding at the next answer.

### 4. Cost per call

Wall time, this machine, one `PreToolUse` event, sequential calls from Node (`bench.mjs`):

| Path | n | Median | p90 |
|---|---|---|---|
| HTTP POST (Node `fetch`) to the Go server | 300 | 0.72 ms | 0.97 ms |
| Process forwarder (Go, 8 MB), posts to the same server | 200 | 4.89 ms | 5.68 ms |
| `se-hook` today, hub running | 100 | 16.42 ms | 19.71 ms |
| `se-hook` today, `SE_HUB_OFF=1` | 30 | 13.39 ms | 15.47 ms |

- Inside Claude Code, the debug log shows about 1 ms from "HTTP hook POST" to "response status 200".
- The `se-hook` rows did a full round trip, but no element answered `guard/check` in the throw-away folder. The guard's own work is not in these numbers.
- The step from 16.4 ms to 4.9 ms comes from the process doing less: no NATS connect, no hub open, a smaller binary. The step from 4.9 ms to 0.7 ms is the process start.

### 5. How does the hook find the port and a token?

- Claude Code takes no variable in the URL. `http://127.0.0.1:${SE_PORT}/` gave "Invalid URL" and the entry was dropped. The port must be a literal in the settings file. Copilot docs also name variables only for headers.
- So SE writes the URL when it writes the harness files (R3.22, R3.25). Two choices: a port per project, written into the project's local settings, or one port per user with a listener that routes by the `cwd` in the body.
- Several sessions in one project need nothing more. Each body has its `session_id` and `cwd` (two parallel runs gave two `session_id` values on one server).
- Token: a header with `$VAR` and `allowedEnvVars` works (seen). The variable must be in the harness's environment, which SE does not set when the person starts the agent. Else the token is a literal in a settings file that is not committed (`.claude/settings.local.json`). A token in a file the person's user can read protects only against other users on the machine.
- Copilot: `allowedEnvVars` forces `https://`. A local token header over plain HTTP is therefore not possible there.

## Recommendation

- **Claude Code: HTTP hooks** for every event SE takes, except `SessionStart`. Set `timeout` per entry to the wait of the client (2 s today). `SessionStart` keeps the thin process forwarder.
- **Copilot CLI: the thin process forwarder** for every event. Its HTTP `preToolUse` needs `https://` or an environment variable in Copilot's process. Not run here; check on a machine with Copilot.
- **The forwarder replaces the heavy path of `se-hook`** (DEC-U84). It posts the event and prints the answer, and holds no rule. It costs 4.9 ms against 16.4 ms.
- **Open for the person:** the hub block says "no TCP listener" (row 3, open question 1). Both paths need SE to listen on a local port, or the forwarder needs another local socket. No record answers this.

## Run it again

1. `cd server && go build -o /tmp/sp13srv . && /tmp/sp13srv 18431 /tmp/log.txt &`
2. `python3 mk.py deny > /tmp/deny.json`
3. `PROJ=<a git folder> ./run.sh deny /tmp/deny.json`
4. `cd forwarder && go build -o <dir>/fwd .`, build `se-hook` to the same `<dir>`, then `node bench.mjs <dir> <a git folder>`
