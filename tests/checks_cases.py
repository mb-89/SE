"""The fixture SE's Go checks (`components/checks`) are held to, and Python's facts of it.

`uv run python tests/checks_cases.py` writes `components/checks/testdata/fixture.json`: a small
checkout (FILES) that plants a finding of each check `se hygiene` computes in Go and of `se doors`,
with the syntax facts Python's own parser gives each of its Python files
(`scripts/python_syntax.py`), which the Go checks read in place of starting Python.
`tests/test_checks_cases.py` fails where the committed fixture lags FILES or the parser.

`components/checks/testdata/python-findings.json` holds what the Python originals,
`scripts/hygiene.py` and `scripts/door_report.py`, found on this fixture, recorded once before the
port deleted them (`components/checks/parity_test.go` holds Go to every finding); no run
reproduces it.

The fixture's parameters, the same in both languages, are PARAMETERS.
"""

from __future__ import annotations

import base64
import json
import sys
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "scripts"))

import python_syntax  # noqa: E402

FIXTURE = ROOT / "components" / "checks" / "testdata" / "fixture.json"
GENERATOR = "tests/checks_cases.py"

# The fixture's words that SE's own checks would read as findings in SE's tree are spelled in
# halves: the marker, git, and the module of the Python template engine.
MARK = "TO" + "DO"
GIT = "gi" + "t"
ENGINE = "templ" + "ates"

FILES: dict[str, str] = {
    "README.md": "# fixture\n\nalice wrote it.\n",
    ".github/workflows/ci.yml": "name: ci\n# alice/fixture\n",
    "docs/notes.md": "alice is allowed here\n",
    "docs/big.md": "x" * 150 + "\n",
    "docs/allowed.md": "y" * 150 + "\n",
    "docs/retro-2026.md": "z" * 150 + "\n",
    "docs/long.md": "".join(f"line {n}\n" for n in range(8)),
    "docs/unreasoned.md": "".join(f"line {n}\n" for n in range(9)),
    "docs/gen.md": "".join(f"generated {n}\n" for n in range(9)),
    "generated.yaml": "generators:\n  - generator: gen\n    source: nothing\n    outputs:\n      - docs/gen.md\n"
                      "    unchecked: \"a fixture\"\n",
    "se.toml": '[long_files]\n"docs/long.md" = "a fixture\'s long page"\n"docs/none.md" = "names nothing"\n',
    "src/skills/x/SKILL.md": "---\nname: x\n---\none\ntwo\nthree\nfour\n",
    "src/agents/a.md": "---\nname: a\n---\none\ntwo\n",
    "scripts/tool.py": (
        "import subprocess\n"
        "import time\n"
        f"import {ENGINE}\n"
        "from pathlib import Path\n"
        "\n"
        f"# {MARK}: names no issue\n"
        f"# {MARK} #12 names one\n"
        "REGISTRY = {'a': 1}\n"
        "\n"
        "\n"
        "def owner():\n"
        "    return verdicts.refusal()\n"
        "\n"
        "\n"
        "def other():\n"
        f"    subprocess.run(['{GIT}', 'status'])\n"
        f"    subprocess.run('{GIT} log', shell=True)\n"
        "    verdicts.refusal()\n"
        "    sibling('verdicts').refusal()\n"
        "    time.time()\n"
        f"    reading(['{GIT}', 'announced'])\n"
        f"    sibling('{ENGINE}')\n"
        "    return len(REGISTRY) == 1\n"
        "\n"
        "\n"
        "def old_function():\n"
        "    return Path('.')\n"
        "\n"
        "\n"
        "class Old:\n"
        "    def inner(self):\n"
        "        pass\n"
    ),
    "scripts/extra.py": "print('no row')\n",
    "scripts/broken.py": "def broken(:\n",
    "scripts/doors/process.toml": 'door = "process"\nlevel = "error"\nfiles = ["scripts/door.py"]\n'
                                  'calls = ["subprocess.run"]\ncommands = ["' + GIT + '"]\n',
    "scripts/doors/clock.toml": 'door = "clock"\nlevel = "warn"\ncalls = ["time.time"]\n',
    "scripts/doors/environment.toml": 'door = "environment"\nlevel = "warn"\nnames = ["os.environ"]\n',
    "scripts/door.py": f"import subprocess\nsubprocess.run(['{GIT}', 'push'])\n",
    "tests/test_tool.py": f"import hygiene\n\n\ndef test_x():\n    assert len(hygiene.CHECKS) == 3\n    # {MARK} #7\n",
    "components/go.mod": "module fixture\n",
    "components/alpha/alpha.go": f'package alpha\n\nimport "os/exec"\n\nvar c = exec.Command("{GIT}", "status")\n',
    "components/beta/beta.go": "package beta\n",
    "components/delta/delta.go": "package delta\n",
    "components/testdata/skip.go": "package skip\n",
    "components/ports.toml": '[ports.alpha]\noriginal = ["scripts/tool.py:old_function", "scripts/tool.py:inner", '
                             '"scripts/tool.py:Old", "scripts/gone.py", "scripts/extra.py"]\n\n'
                             '[ports.delta]\noriginal = []\n\n[ports.gamma]\noriginal = []\nwhy = "no package"\n',
    "docs/scripts-become-components.md": (
        "# Scripts\n\n## The inventory\n\n"
        "| script | reads | writes | fate |\n|---|---|---|---|\n"
        "| `scripts/tool.py` | a | b | Go `checks`: the tool |\n"
        "| `scripts/broken.py` | a | b | nothing yet |\n"
        "| `scripts/door.py` | a | b | door: the process door |\n"
        "| `scripts/doors/` | | | data: the doors |\n"
        "| `scripts/gone.py` | a | b | ad hoc: gone |\n"
        "\n## After\n\n| `scripts/extra.py` | a | b | Go |\n"
    ),
}

# Python texts the Go checks' unit tests plant, each with Python's facts of it (`planted`).
SUBPROCESS = "sub" + "process"
GH = "g" + "h"
PLANTED: dict[str, str] = {
    "widget": (
        f"import {SUBPROCESS}\n"
        "from widget.part import piece\n"
        f"{SUBPROCESS}.run(['tool', 'x'])\n"
        f"{SUBPROCESS}.run('tool status', shell=True)\n"
        "helper.reach_out(1)\n"
        "URL = 'https://example.com/endpoint/v1'\n"
        "feedback.reading('the tool', ['tool', 'y'])\n"
        "import widgetry\n"
        "when = my.clock.read()\n"
        "token = vault.secrets['key']\n"
        "read()\n"
        "secrets = 1\n"
    ),
    "git-status": f"import {SUBPROCESS}\n{SUBPROCESS}.run(['{GIT}', 'status'])\n",
    "go-build": f"import {SUBPROCESS}\n{SUBPROCESS}.run(['go', 'build'])\n",
    "process-door": "import process_door\nprocess_door.run(['go', 'build'])\n",
    "tool-twice": "x = ['tool']\ny = ['tool']\n",
    "tool-once": "z = ['tool']\n",
    "nothing": "x = 1\n",
    "needle": "x = 'needle'\n",
    "retro-countdown": "def f(retro):\n    return retro.retro_countdown([], [], [])\n",
    "retro-outcome": "def g(retro):\n    return retro.outcome_comment(1, 'issue', '2')\n",
    "git-push": f"import {SUBPROCESS}\n{SUBPROCESS}.run(['{GIT}', 'push'])\n",
    "gh-merge": f"import {SUBPROCESS}\n{SUBPROCESS}.run(['{GH}', 'pr', 'merge', '5'])\n",
    "gh-api": f"import {SUBPROCESS}\n{SUBPROCESS}.run(['{GH}', 'api', '-X', 'PUT', 'repos/o/r/pulls/5/merge'])\n",
    "git-lines": (
        f"import {SUBPROCESS}\n"
        f"feedback.reading('the remote', ['{GIT}', 'fetch'])\n"
        f"{SUBPROCESS}.run(['{GIT}', '-C', root, 'status'])\n"
        f"{SUBPROCESS}.run('{GIT} status', shell=True)\n"
        "git_door.run('status', root=root)\n"
    ),
    "broken": "def (:\n",
}

# Binary files, as base64.
BINARY: dict[str, str] = {
    "bin/data.bin": base64.b64encode(b"\x00\x01\x02binary").decode(),
}

# The parameters both languages run the fixture's checks with.
PARAMETERS = {
    "binary_allowed": ["bin/gone.bin"],
    "large_allowed": ["docs/allowed.md", "docs/gone.md"],
    "large_limit": 100,
    "git_allowed": {"scripts/stale.py": 1},
    "home_owner": "alice",
    "home_allowed": ["docs/", "gone/"],
    "long_limit": 5,
    "skill_limit": 3,
    "facts": {
        "acceptance": {"owner": "scripts/tool.py:owner", "computes": ["verdicts.refusal"], "level": "error",
                       "what": "a fixture's fact"},
        "tally": {"owner": "scripts/tool.py:gone", "computes": ["tally.count"], "level": "warn",
                  "what": "a fact whose owner is gone"},
    },
}


def python_files() -> list[str]:
    return sorted(path for path in FILES if path.endswith(".py"))


def fixture() -> dict:
    """The fixture as fixture.json holds it: its files, its parameters and Python's facts."""
    with tempfile.TemporaryDirectory() as folder:
        root = Path(folder)
        for path, text in FILES.items():
            (root / path).parent.mkdir(parents=True, exist_ok=True)
            (root / path).write_text(text, encoding="utf-8")
        facts = python_syntax.facts(root, python_files())
        for name, source in PLANTED.items():
            (root / "planted" / f"{name}.py").parent.mkdir(parents=True, exist_ok=True)
            (root / "planted" / f"{name}.py").write_text(source, encoding="utf-8")
        planted = python_syntax.facts(root, [f"planted/{name}.py" for name in PLANTED])
    return {
        "generated": f"by {GENERATOR} from its FILES and scripts/python_syntax.py; do not edit, write it "
                     f"anew with `uv run python tests/checks_cases.py`",
        "files": FILES,
        "binary": BINARY,
        "parameters": PARAMETERS,
        "facts": facts,
        "planted": {name: {"text": text, **planted[f"planted/{name}.py"]} for name, text in PLANTED.items()},
    }


def text() -> str:
    return json.dumps(fixture(), indent=1, sort_keys=True, ensure_ascii=False) + "\n"


def main() -> int:
    FIXTURE.parent.mkdir(parents=True, exist_ok=True)
    FIXTURE.write_text(text(), encoding="utf-8")
    print(f"wrote {FIXTURE.relative_to(ROOT).as_posix()}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
