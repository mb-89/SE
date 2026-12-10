"""SCB adapter agent: SlopCodeBench's Claude Code agent, with SE's Go adapter (se/bench/scb) as the program.

One agent integration for both arms of the benchmark pilot (ch8/bench-brief.md). The adapter takes the same
arguments as `claude`. It runs `claude -p`, lets a stub person answer when a turn ends without the done marker, and
resumes the session. The se arm installs SE from the frozen copy first and starts each turn with `--agent se`.

Install: copy this folder to src/slop_code/agent_runner/agents/scb_adapter in a SlopCodeBench checkout, then import
it (run_scb.py does both).
"""

from __future__ import annotations

import os
import typing as tp
from pathlib import Path

from slop_code.agent_runner.agents.claude_code.agent import ClaudeCodeAgent
from slop_code.agent_runner.agents.claude_code.agent import ClaudeCodeConfig
from slop_code.agent_runner.registry import register_agent

# The host variables a headless harness needs to reach the model (modelVars in se/tests/judged_test.go). No key is
# passed: the session's proxy adds the credentials.
MODEL_VARS = (
    "ANTHROPIC_API_KEY",
    "CLAUDE_CODE_OAUTH_TOKEN",
    "ANTHROPIC_BASE_URL",
    "HTTPS_PROXY",
    "https_proxy",
    "NO_PROXY",
    "no_proxy",
)


class ScbAdapterConfig(ClaudeCodeConfig, agent_type="scb_adapter"):
    type: tp.Literal["scb_adapter"] = "scb_adapter"  # type: ignore[assignment]
    arm: tp.Literal["bare", "se"] = "bare"
    adapter_dir: str  # host folder that holds the adapter program `scb`
    se_dir: str | None = None  # host folder of the frozen SE copy (bin/runme, bin/se)
    ca_bundle: str = "/root/.ccr/ca-bundle.crt"
    done_marker: str = "SCB-DONE"
    stub: str = "Your call. Decide, and note your decision."
    max_stub: int = 8
    budget_usd: float = 10.0
    time_limit_s: int = 2400
    git_init: bool = True  # both arms: the workspace is a Git repository
    se_new: bool = True  # se arm: the workspace is an SE project (se new), as a person starts one
    se_on_path: bool = False  # diagnostic se-process: ~/.se/bin first on the agent's PATH
    clean_path: bool = False  # diagnostic se-process: the harness's own virtual environment off the agent's PATH
    own_tmp: bool = False  # diagnostic se-process: TMPDIR is a folder of this lane
    git_identity: tp.Literal["file", "installer"] = "file"  # installer: the se arm's RUNME gets --git-name/--git-email
    home_root: str | None = None  # stage 2: the job's HOME lives here and is kept (session logs, SE files)
    lane_tmp: str | None = None  # stage 2: claude runs in a private mount namespace with this folder as /tmp
    lane_claude: str = "/home/user/SE/se/bench/scb/lane-claude.sh"
    docker_template: Path = Path(__file__).parent / "docker.j2"
    binary: str = "/opt/scb/scb"


class ScbAdapterAgent(ClaudeCodeAgent):
    @classmethod
    def _from_config(cls, config, model, credential, problem_name, verbose, image,
                     thinking_preset=None, thinking_max_tokens=None):
        agent = super()._from_config(config, model, credential, problem_name, verbose, image,
                                     thinking_preset, thinking_max_tokens)
        agent.scb = config  # type: ignore[attr-defined]
        return agent

    # The agent runs on the host, in the checkpoint's workspace folder: the session's credential stays where it is
    # (a container cannot hold it). Evaluation still runs in SlopCodeBench's Docker environment.
    def setup(self, session):
        import tempfile

        from slop_code.execution.local_streaming import LocalEnvironmentSpec
        from slop_code.execution.local_streaming import LocalStreamingRuntime

        self._session = session
        self._environment = session.spec
        self._workspace = session.working_dir
        if self.scb.home_root:  # kept after the run; a plain object stands in for the temporary directory
            Path(self.scb.home_root).mkdir(parents=True, exist_ok=True)
            self._tmp_dir = type("Kept", (), {"name": tempfile.mkdtemp(prefix=f"{self.problem_name}-", dir=self.scb.home_root),
                                              "cleanup": lambda _self: None})()
        else:
            self._tmp_dir = tempfile.TemporaryDirectory(prefix="scb-home-", ignore_cleanup_errors=True)
        self._saved_trace_paths = set()
        home = Path(self._tmp_dir.name) / "home"
        (home / ".claude").mkdir(parents=True)
        self.home = home
        self._trace_dir = home / ".claude"
        # A person's machine has a Git identity; SE commits from its first step. The same for both arms.
        if self.scb.git_identity == "file" or self.scb.arm != "se":
            (home / ".gitconfig").write_text("[user]\n\tname = SCB Agent\n\temail = agent@scb.invalid\n")
        spec = LocalEnvironmentSpec(name="host", environment={"include_os_env": False, "env": {}})
        self._runtime = LocalStreamingRuntime(spec, Path(session.working_dir))

    def _relax_claude_home_permissions(self) -> None:
        return

    def _prepare_runtime_execution(self, task, *, resume=False):
        import shlex

        args = self._build_cli_args(resume=resume)
        args[0] = self.scb.adapter_dir + "/scb"
        command = " ".join(shlex.quote(a) for a in args) + " " + shlex.quote(task)
        return command, self._build_runtime_auth_env()

    def _build_runtime_auth_env(self) -> dict[str, str]:
        c = self.scb
        env = {k: os.environ[k] for k in MODEL_VARS if k in os.environ}
        ca = c.ca_bundle
        env.update({
            "PATH": self._agent_path(),
            "HOME": str(self.home),
            "NODE_EXTRA_CA_CERTS": ca,
            "SSL_CERT_FILE": ca,
            "UV_CACHE_DIR": str(self.home / ".uv-cache"),
            "DISABLE_AUTOUPDATER": "1",
            "SCB_CLAUDE": "claude",
            "SCB_ARM": c.arm,
            "SCB_SE_DIR": c.se_dir or "",
            "SCB_DONE_MARKER": c.done_marker,
            "SCB_STUB": c.stub,
            "SCB_MAX_STUB": str(c.max_stub),
            "SCB_BUDGET_USD": str(c.budget_usd),
            "SCB_TIME_LIMIT_S": str(c.time_limit_s),
            "SCB_GIT_INIT": "1" if c.git_init else "",
            "SCB_SE_NEW": "1" if c.se_new else "",
            "SCB_PATH_CHECK": "1",
            **({"SCB_GIT_NAME": "SCB Agent", "SCB_GIT_EMAIL": "agent@scb.invalid"}
               if c.git_identity == "installer" and c.arm == "se" else {}),
        })
        if c.lane_tmp:
            env.update({"SCB_CLAUDE": c.lane_claude, "SCB_LANE_TMP": c.lane_tmp,
                        "TMPDIR": "/tmp", "TMP": "/tmp", "TEMP": "/tmp"})
        elif c.own_tmp:
            tmp = self.home.parent / "tmp"
            tmp.mkdir(exist_ok=True)
            env.update({"TMPDIR": str(tmp), "TMP": str(tmp), "TEMP": str(tmp)})
        return env

    def _agent_path(self) -> str:
        parts = os.environ["PATH"].split(os.pathsep)
        if self.scb.clean_path:
            venv = os.environ.get("VIRTUAL_ENV")
            parts = [p for p in parts if not (venv and p.startswith(venv)) and "/slop-code-bench/.venv" not in p]
        if self.scb.se_on_path:
            parts = [str(self.home / ".se" / "bin")] + parts
        return os.pathsep.join(parts)


register_agent("scb_adapter", ScbAdapterAgent)
