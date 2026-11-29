"""The MCP door's launcher, scripts/se_mcp.sh and its PowerShell twin se_mcp.ps1 (docs/start.md "The MCP door"):
it finds the binary and hands over to `se mcp-launch`, whose decisions are tested in-process in
components/cmd/se/mcp_launch_test.go; here each launcher keeps its one entry test, its answer at once
where no binary is in place, and the generated configs that run it."""
from __future__ import annotations

import json
import shutil
import subprocess
import sys
from pathlib import Path

import pytest
from child_environment import environment
from shell_paths import BASH, WINDOWS, sh

ROOT = Path(__file__).resolve().parents[1]
SCRIPT = ROOT / "scripts" / "se_mcp.sh"
TWIN = ROOT / "scripts" / "se_mcp.ps1"
POWERSHELL = shutil.which("pwsh") or shutil.which("powershell")
# What a host sends first: initialize, its notification, the tool list, a call, a method no door has.
SESSION = [
    {"jsonrpc": "2.0", "id": 1, "method": "initialize",
     "params": {"protocolVersion": "2025-06-18", "capabilities": {}, "clientInfo": {"name": "host", "version": "1"}}},
    {"jsonrpc": "2.0", "method": "notifications/initialized"},
    {"jsonrpc": "2.0", "id": 2, "method": "tools/list"},
    {"jsonrpc": "2.0", "id": "c", "method": "tools/call", "params": {"name": "status", "arguments": {}}},
    {"jsonrpc": "2.0", "id": 4, "method": "resources/list"},
]
needs_bash = pytest.mark.skipif(BASH is None, reason="se_mcp.sh runs in bash")
# The host variables a plugin install reads; the entry test passes none of the runner's on.
PLUGIN_VARIABLES = ("CLAUDE_PROJECT_DIR", "COPILOT_PROJECT_DIR", "COPILOT_SESSION_CWD", "SE_SESSION_CWD",
                    "PLUGIN_ROOT", "CLAUDE_PLUGIN_ROOT", "SE_MCP_PLUGIN_PROJECT", "SE_MCP_PLUGIN_FOLDER")


def launch(kind: str, home: Path, project: Path, stdin: str) -> subprocess.CompletedProcess:
    """Run the launcher with an empty home, so no binary is in place."""
    variables = {}
    if WINDOWS and kind == "powershell":
        for name, folder in (("LOCALAPPDATA", "Local"), ("APPDATA", "Roaming")):
            path = home / "AppData" / folder
            path.mkdir(parents=True, exist_ok=True)
            variables[name] = str(path)
    env = environment(variables, home=home, unset=("SE_MCP_BIN", *PLUGIN_VARIABLES))
    if kind == "bash":
        command = [BASH, sh(SCRIPT), "--root", sh(project)]
    else:
        command = [POWERSHELL, "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", str(TWIN), "--root", str(project)]
    return subprocess.run(command, input=stdin, capture_output=True, text=True, encoding="utf-8", env=env,
                          timeout=60, check=False)


def answers(result: subprocess.CompletedProcess) -> dict:
    """Each answer on standard output by its id; every line must be one JSON-RPC message."""
    found = {}
    for line in result.stdout.splitlines():
        message = json.loads(line)
        assert message["jsonrpc"] == "2.0", line
        found[message["id"]] = message
    return found


@pytest.mark.parametrize("kind", [
    pytest.param("bash", marks=(needs_bash, pytest.mark.spawns("entry: scripts/se_mcp.sh"))),
    pytest.param("powershell", marks=(pytest.mark.skipif(POWERSHELL is None, reason="no PowerShell here"),
                                     pytest.mark.spawns("entry: scripts/se_mcp.ps1"))),
])
def test_without_the_binary_the_launcher_answers_at_once_naming_the_setup(tmp_path, kind):
    home, project = tmp_path / "home", tmp_path / "project"
    home.mkdir()
    project.mkdir()
    if not WINDOWS:  # a version in place from before `mcp-launch` refuses the verb, so it is not run
        old = home / ".se" / "bin" / "se"
        old.parent.mkdir(parents=True)
        old.write_text("#!/bin/sh\n[ \"$1\" = help ] && exit 2\necho ran >&2\nexit 2\n", encoding="utf-8")
        old.chmod(0o755)
    result = launch(kind, home, project, "".join(json.dumps(m) + "\n" for m in SESSION))
    assert "ran" not in result.stderr
    assert result.returncode == 0, result.stderr
    if WINDOWS and kind == "powershell":
        assert (home / "AppData" / "Local").is_dir()
    got = answers(result)
    assert sorted(got, key=str) == sorted([1, 2, "c", 4], key=str), "the notification has no answer"
    assert got[1]["result"]["serverInfo"]["name"] == "se"
    assert got[1]["result"]["protocolVersion"] == "2025-06-18"
    assert [tool["name"] for tool in got[2]["result"]["tools"]] == ["status"]
    call = got["c"]["result"]
    assert call["isError"] is True and call["structuredContent"]["error"] == "not-installed"
    assert "is not in place at" in call["structuredContent"]["message"]
    assert "scripts/bootstrap.sh" in call["structuredContent"]["remedy"]
    assert call["content"][0]["text"].startswith("not-installed: ")
    assert got[4]["error"]["code"] == -32601
    log = (project / ".se" / ".runtime" / "mcp.log").read_text(encoding="utf-8")
    assert "not installed: se " in log


def test_the_launcher_reads_nothing_of_se_but_the_release_pin():
    """Standalone (docs/start.md "The MCP door"): no other script of SE is sourced or run, in either twin;
    each hands over to the binary's `mcp-launch`."""
    for path in (SCRIPT, TWIN):
        text = path.read_text(encoding="utf-8")
        named = {word for word in text.replace("'", " ").replace('"', " ").split()
                 if word.endswith((".py", ".sh", ".ps1", ".toml")) and "/" in word}
        assert named <= {"$se_root/components/release.toml", "$se_root/scripts/bootstrap.sh",
                         "$seRoot/scripts/bootstrap.sh"}, (path.name, named)
        assert "release.toml" in text and "mcp-launch" in text


def declared_server(path: Path) -> dict:
    """The se server as a generated MCP config declares it."""
    return json.loads(path.read_text(encoding="utf-8"))["mcpServers"]["se"]


def test_the_plugin_config_runs_the_launcher_with_the_session_folder():
    """The generated Copilot plugin runs the launcher from the plugin folder with --root . and the session's
    folder as SE_SESSION_CWD; the launch's choice from them is
    components/cmd/se/mcp_launch_test.go's TestThePluginConfigServesTheSessionCheckout."""
    server = declared_server(ROOT / ".github" / "plugin" / "plugin.json")
    assert server["command"] == "bash" and server["args"] == ["${PLUGIN_ROOT}/scripts/se_mcp.sh", "--root", "."]
    assert server["env"] == {"SE_SESSION_CWD": "${COPILOT_SESSION_CWD}"}


def test_the_checkouts_own_config_runs_its_own_launcher():
    """.github/mcp.json runs the checkout's own launcher with no PLUGIN_ROOT, so the gate stays shut
    (TestTheCheckoutsOwnConfigKeepsItsRootWhateverTheSessionFolder)."""
    server = declared_server(ROOT / ".github" / "mcp.json")
    assert server["command"] == "bash" and server["args"] == ["scripts/se_mcp.sh", "--root", "."]
    assert "SE_SESSION_CWD" in server["env"]


def test_the_claude_manifest_runs_the_launcher_from_the_plugin_root(tmp_path):
    """The server a build with [plugin] claude_mcp on declares; Claude Code starts it in the project with
    CLAUDE_PLUGIN_ROOT and CLAUDE_PROJECT_DIR set (TestTheClaudeManifestsDoorAsClaudeCodeStartsItServesTheProject)."""
    server = se_plugin_server(tmp_path)
    assert server == {"type": "stdio", "command": "bash", "args": ["${CLAUDE_PLUGIN_ROOT}/scripts/se_mcp.sh", "--root", "."]}


def se_plugin_server(tmp_path: Path) -> dict:
    """The se server of .claude-plugin/plugin.json, built from SE's sources with claude_mcp on."""
    import importlib.util
    spec = importlib.util.spec_from_file_location("se_plugin_for_mcp", ROOT / "scripts" / "se_plugin.py")
    module = importlib.util.module_from_spec(spec)
    sys.modules[spec.name] = module
    spec.loader.exec_module(module)
    root = tmp_path / "built"
    shutil.copytree(ROOT / "src", root / "src")
    (root / "se.toml").write_text('[project]\nversion = "1.0.0"\n[plugin]\nclaude_mcp = true\n', encoding="utf-8")
    return declared_server_of(module.expected(root))


def declared_server_of(files: dict) -> dict:
    return json.loads(files[next(path for path in files if str(path) == ".claude-plugin/plugin.json")])["mcpServers"]["se"]
