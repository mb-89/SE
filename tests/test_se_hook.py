"""se_hook.sh, the launcher of every session hook: it finds the project's se binary and execs it as
`se session-hook <event>`, else answers a stop with stop-check (docs/start.md "Kern"). Every
decision the binary makes is held by components/hook's Go tests, in-process; this file keeps the
launcher's one entry-point test, run as the host runs it, through the plugin's hook lines too."""
from pathlib import Path
import json
import os
import shutil
import subprocess

import pytest

import go_door
from child_environment import environment
from shell_paths import BASH, sh

ROOT = Path(__file__).resolve().parents[1]
SCRIPTS = ROOT / "scripts"
pytestmark = pytest.mark.skipif(BASH is None, reason="se_hook.sh runs in bash")
# A fake se binary: logs its arguments and its stdin, and answers as told by $HOME/answer and $HOME/code.
FAKE_SE = """#!/bin/sh
echo "$* <<$(cat)" >> "$HOME/calls"
[ -f "$HOME/answer" ] && cat "$HOME/answer"
echo "said on stderr" >&2
[ -f "$HOME/code" ] && exit "$(cat "$HOME/code")"
exit 0
"""
# A fake uv where bootstrap.sh installs it: logs its arguments and stdin, and answers as stop-check.
FAKE_UV = """#!/bin/sh
echo "$* <<$(cat)" >> "$HOME/fallback"
echo '{"decision": "block", "reason": "from the fallback"}'
"""
EVENT = '{"session_id":"s1","hook_event_name":"PreToolUse","tool_name":"Bash"}'
STOP = '{"session_id":"s1","hook_event_name":"Stop","cwd":"/w"}'
# The plugin's hook lines (.github/plugin/hooks.json, scripts/se_plugin.py PLUGIN_HOOKS_FILE).
PLUGIN_HOOKS = ROOT / ".github" / "plugin" / "hooks.json"
POWERSHELL = shutil.which("pwsh") or shutil.which("powershell")
# The host's variables a runner may carry, which the hook reads.
HOST_VARIABLES = ["CLAUDE_PROJECT_DIR", "PLUGIN_ROOT", "SE_HOOK_HOST", "SE_HOOK_CORE", "SE_TEMPLATES_GATE"]


def executable(path: Path, text: str) -> Path:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(text, encoding="utf-8", newline="\n")
    path.chmod(0o755)
    return path


def read(path: Path) -> str | None:
    return path.read_text(encoding="utf-8") if path.exists() else None


@pytest.mark.spawns("entry: scripts/se_hook.sh")
def test_the_launcher_execs_the_projects_binary_with_the_event_else_answers_a_stop_with_stop_check(tmp_path):
    home, project = tmp_path / "home", tmp_path / "project"
    project.mkdir()
    executable(home / ".local" / "bin" / "uv", FAKE_UV)

    def env(path: list[str], **variables: str) -> dict[str, str]:
        return environment(variables, home=sh(home), path=path,
                           unset=[name for name in HOST_VARIABLES if name not in variables])

    def hook(event: str, payload: str, **variables: str) -> subprocess.CompletedProcess:
        return subprocess.run([BASH, sh(SCRIPTS / "se_hook.sh"), event], env=env(["/usr/bin", "/bin"], **variables),
                              input=payload, capture_output=True, text=True, timeout=30, cwd=project)

    # Without a binary: every event but a stop passes, and a stop goes to stop-check with its JSON.
    result = hook("PostToolUse", EVENT, CLAUDE_PROJECT_DIR=sh(project))
    assert (result.returncode, result.stdout, result.stderr) == (0, "", "")
    result = hook("Stop", STOP, CLAUDE_PROJECT_DIR=sh(project))
    assert (result.returncode, result.stdout) == (0, '{"decision": "block", "reason": "from the fallback"}\n')
    assert read(home / "fallback") == (f"run --no-project --python >=3.11 python {sh(SCRIPTS)}/work_tickets.py "
                                       f"stop-check <<{STOP}\n")

    # The binary the session's start named for the project takes the event, its stdin and its
    # answer as they are: stdout, stderr and the exit code.
    binary = executable(home / ".se" / "bin" / "se-0.0.0", FAKE_SE)
    named = go_door.session_file(project)
    named.parent.mkdir(parents=True)
    named.write_text(f"{sh(binary)}\n", encoding="utf-8", newline="\n")
    (home / "answer").write_text('{"decision": "block"}\n', encoding="utf-8", newline="\n")
    (home / "code").write_text("2", encoding="utf-8")
    result = hook("PreToolUse", EVENT, CLAUDE_PROJECT_DIR=sh(project))
    assert (result.returncode, result.stdout, result.stderr) == (2, '{"decision": "block"}\n', "said on stderr\n")
    assert read(home / "calls") == f"session-hook PreToolUse --scripts {sh(SCRIPTS)} <<{EVENT}\n"
    # Without a project variable the project is the working directory; where it names no binary,
    # the hook takes the one bootstrap.sh links, ~/.se/bin/se.
    (home / "calls").unlink()
    (home / "code").unlink()
    assert hook("Stop", STOP).returncode == 0
    assert read(home / "calls") == f"session-hook Stop --scripts {sh(SCRIPTS)} <<{STOP}\n"
    named.unlink()
    executable(home / ".se" / "bin" / "se", FAKE_SE)
    assert hook("Stop", STOP).stdout == '{"decision": "block"}\n'
    assert read(home / "calls").count("session-hook Stop") == 2
    assert read(home / "fallback").count("stop-check") == 1

    # The plugin's hook lines run the plugin's own launcher, never the folder's, nor one in SE's
    # own checkout, whose repository hooks run its copy; Copilot's Stop passes exit code 2, the
    # advice Copilot shows, and fails open on every other.
    plugin, repository = tmp_path / "plugin", tmp_path / "repository"
    for script in ("se_hook.sh", "hosts.sh"):
        (plugin / "scripts").mkdir(parents=True, exist_ok=True)
        shutil.copyfile(SCRIPTS / script, plugin / "scripts" / script)
    executable(repository / "scripts" / "se_hook.sh", 'echo "local-ran $*"\n')
    hooks = json.loads(PLUGIN_HOOKS.read_text(encoding="utf-8"))["hooks"]
    forms = [("bash", lambda line: [BASH, "-c", line], sh(plugin))]
    if POWERSHELL is not None:
        forms.append(("powershell", lambda line: [POWERSHELL, "-NoProfile", "-NonInteractive", "-Command", line],
                      str(plugin)))
    for kind, command, root in forms:
        # PowerShell's line runs the bash first on PATH, the one the scripts run in.
        path = ["/usr/bin", "/bin"] if kind == "bash" else [str(Path(BASH).parent), *os.get_exec_path()]

        def line(event: str, payload: str, **variables: str) -> subprocess.CompletedProcess:
            [entry] = hooks[event]
            return subprocess.run(command(entry[kind]), cwd=repository, input=payload, capture_output=True,
                                  text=True, timeout=60, env=env(path, **variables))

        (home / "calls").unlink(missing_ok=True)
        for code, passed in ((2, 2), (1, 0), (0, 0)):
            (home / "code").write_text(str(code), encoding="utf-8")
            result = line("Stop", STOP, PLUGIN_ROOT=root)
            assert result.returncode == passed and "said on stderr" in result.stderr, (kind, code, result.stderr)
        assert line("PreToolUse", EVENT, PLUGIN_ROOT=root).returncode == 0
        calls = read(home / "calls").splitlines()
        assert len(calls) == 4 and calls[-1].startswith("session-hook PreToolUse --scripts "), (kind, calls)
        assert "local-ran" not in "".join(calls)
        (home / "calls").unlink()
        for variables in ({}, {"PLUGIN_ROOT": ""}):
            result = line("Stop", STOP, **variables)
            assert (result.returncode, result.stdout.strip()) == (0, ""), (kind, result.stderr)
        (repository / ".github" / "hooks").mkdir(parents=True, exist_ok=True)
        (repository / ".github" / "hooks" / "se.json").write_text("{}\n", encoding="utf-8")
        result = line("Stop", STOP, PLUGIN_ROOT=root)
        assert (result.returncode, result.stdout.strip()) == (0, ""), (kind, result.stderr)
        (repository / ".github" / "hooks" / "se.json").unlink()
        assert not (home / "calls").exists(), kind
