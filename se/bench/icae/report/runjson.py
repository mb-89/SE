# Writes run.json of one result folder. Usage: python3 runjson.py <folder> <stage> <start> <end>
import json, sys
folder, stage, start, end = sys.argv[1:5]
alias = json.load(open('/home/user/bench/ICAE-EVAL/repo_alias.json'))
def t(a, why):
    r = alias[a]
    return {"task": a, "language": r["language"], "golden_loc": r["total_lines_of_code"],
            "golden_files": r["total_code_files"],
            "bin": "small" if r["total_lines_of_code"] < 1500 else ("medium" if r["total_lines_of_code"] <= 10000 else "large"),
            "lite_set": int(a.split("@")[1]) <= 50, "why": why}
spike = [t("realcode@015", "Lite set, small Python task, 9 hidden and 10 enhanced cases; not reused in the pilot.")]
pilot = [
    t("realcode@005", "Small bin: no Go task is under 1,500 lines, so both small tasks are Python (Lite set). Smallest Python task, 5 hidden and 11 enhanced cases."),
    t("realcode@042", "Small bin, Python (Lite set): 15 hidden and 9 enhanced cases, the most hidden cases of the small Python tasks."),
    t("realcode@064", "Medium bin, Python: the smallest medium Python task with at least 10 hidden and 10 enhanced cases (16/16); a self-contained library."),
    t("realcode@093", "Medium bin, Go: a self-contained library (no cloud or cluster service), 11 hidden and 11 enhanced cases."),
    t("realcode@281", "Large bin, Python: the smallest large Python task with at least 10 hidden and 10 enhanced cases (16/14)."),
    t("realcode@284", "Large bin, Go: a self-contained command-line program, 26 hidden and 26 enhanced cases; the smaller large Go tasks need services or have 6 to 7 cases."),
]
if stage == "spike":
    ARMS = {"bare": "claude -p --model claude-opus-5-5 --permission-mode bypassPermissions; scratch HOME with only a Git identity; no CLAUDE.md, no plugins",
            "se-foreign": "the same plus SE installed by RUNME setup install and --agent se; the workspace is no SE project (renamed from 'se' on the bench manager's decision of 10 Dec)"}
    WS = {"bare": "ICAE's start state: start.md only, no Git", "se-foreign": "the same: no Git, no se new; SE runs in foreign-project mode"}
else:
    ARMS = {"bare": "claude -p --model claude-opus-5-5 --permission-mode bypassPermissions; scratch HOME with only a Git identity; no CLAUDE.md, no plugins",
            "se": "the same plus SE installed by RUNME setup install and --agent se; the workspace is an SE project (se new)",
            "se-foreign": "the same as se, but the workspace is no SE project: SE runs in foreign-project mode (its process stays off by design, UC6, F13, Q3)"}
    WS = {"decision": "bench manager, 10 Dec 2026: make the workspace a Git repository in bare and se, and an SE project in se; keep se-foreign as a variant; re-run all arms after the harness fault",
          "bare": "Git repository (git init, start files committed as 'Start files of the task'), no se new; done by the adapter before the first turn",
          "se": "the same Git start state, then `se new` (no name) in the workspace, outside the agent, before the first turn; its output is in logs/*-se-setup.log; SessionStart then reports 'mode: SE'",
          "se-foreign": "ICAE's start state: start.md only, no Git, no se new",
          "evaluation": "before ICAE's evaluation and the critic, the adapter moves .git, .gitignore, se.toml, .se/ and docs/ (when docs/ was not a start file) out of the generated tree, into se-files/<run>/ (archived in se-files.tar.gz)",
          "harness_fault_runs": "ledger-harness-fault.jsonl: the first 18 runs (bare and se-foreign without Git, se with the new setup), all lanes of an arm under one Oracle append_id"}
run = {
  "benchmark": "ICAE-Bench", "benchmark_repo": "https://github.com/ALEX-nlp/ICAE-EVAL",
  "benchmark_commit": "b33fe657bc813b0744def61d1fca9f5f3f9a1e9d", "benchmark_license": "Apache 2.0 (README badge; the repository has no LICENSE file)",
  "benchmark_data": {"realcode_repos": "zenodo 21071802", "rcb_tests_repos": "zenodo 21076652", "icae_prd_bundle": "zenodo 21639512", "images": ["python:3.11", "golang:1.22"]},
  "stage": stage,
  "se_commit": "7784d2c2a24bb14e7546f91351e6f79bf581726e", "se_tag": "iteration-1 (named by the integrator; the tag was not visible on origin at run time)", "se_version": "7.2.0 (RUNME setup install output)",
  "se_install": "RUNME setup install, from a worktree at the frozen commit, into a fresh scratch HOME per task",
  "claude_code_version": "2.1.341",
  "adapter": "se/bench/icae (Go): claude -p headless for both arms, ICAE's harness for PRD, container, Oracle and evaluation",
  "fuzzy_level": "L1 = ICAE's 'normal' fuzzy PRDs (fuzzy_prds/, about 230 words; the most fuzzy of ICAE's three sets). The repository does not name levels L1 to L3; this mapping is ours.",
  "models": {
    "tested": {"model": "claude-opus-5-5", "effort": "default", "change": "ICAE default: Opus-4.8 / GLM-5.1 / GPT-5.5 via model_list.json; brief: claude-sonnet-5-5; integrator change of 10 Dec: claude-opus-5-5"},
    "oracle": {"model": "claude-haiku-5-5", "effort": "low", "change": "ICAE default: DeepSeek-V3.2 (user_agent/user_model.json); set to claude-haiku-5-5 under the key Haiku-5.5"},
    "critic": {"model": "claude-sonnet-5-5", "effort": "default", "change": "ICAE default: Deepseek-V4-Flash (model_list.json Critic Model); set to claude-sonnet-5-5 under the key Sonnet-5.5"}},
  "oracle_critic_route": "accepted by the bench manager (10 Dec): the Oracle and the critic call the adapter's localhost shim, which runs claude -p",
  "append_ids": "one Oracle append_id per task and arm (pilot re-run); ICAE's eval removes all containers of its append_id, so lanes must not share one. Each ledger row names its append_id.",
  "transport": "Oracle and critic call a localhost Messages-API shim (se/bench/icae shim), which runs claude -p with no tools: direct API calls return 401 in this container. Earlier Oracle turns go into the prompt as a transcript; the critic's forced tool becomes --json-schema.",
  "arms": ARMS,
  "workspace_setup": WS,
  "settings": {"query_count": 16, "difficulty": "normal", "env_mode": "base", "budget_usd_per_step": 40 if stage == "spike" else 60,
               "timeout_minutes_per_step": 100, "person_turns_max": 3,
               "person_turn_rule": "When a turn ends with a question in its last 12 lines, the question goes to ICAE's Oracle (it counts against the 16 questions) and its answer resumes the session; with no Oracle answer, the stub 'Your call. Decide, and note your decision.'",
               "private_tmp": "pilot only: each run has its own /tmp (mount namespace); in the spike both arms shared the host /tmp"},
  "price_table_usd_per_million": {
      "source": "Anthropic list prices (claude-api skill table, cached 2026-11-03); cache write 5m = 1.25x input, 1h = 2x input. All USD in the ledger is Claude Code's total_cost_usd (costBasis 'list'). Check: spike SE turn 0 = 34 in, 12,920 out, 459,704 cache read, 40,981 cache write (1h) -> $0.678, as reported.",
      "claude-opus-5-5": {"input": 4.00, "output": 20.00, "cache_write_5m": 5.00, "cache_write_1h": 8.00, "cache_read": 0.20},
      "claude-sonnet-5-5": {"input": 2.00, "output": 10.00, "cache_write_5m": 2.50, "cache_write_1h": 4.00, "cache_read": 0.10},
      "claude-haiku-5-5": {"input": 0.10, "output": 0.50, "cache_write_5m": 0.125, "cache_write_1h": 0.20, "cache_read": "not in the table; prompts over 100K tokens cost $0.50 / $2.50"}},
  "start": start, "end": end,
  "tasks": spike if stage == "spike" else pilot,
}
json.dump(run, open(f"{folder}/run.json", "w"), indent=2)
