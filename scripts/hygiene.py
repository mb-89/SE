#!/usr/bin/env -S uv run python
# se:template se/python-script 1.0.0
"""SE's own checkout's hygiene: the checks of the repository, not of its code (AGENTS.md "Tests").

They read SE's checkout through git's real door, so they are a check of the tree (se.toml
`[tests.checks.hygiene]`, run before the suite wherever it runs), not tests;
their logic is unit-tested on the door's fake (`tests/test_repository.py`, `tests/test_references.py`).
`uv run python scripts/hygiene.py` runs them all on SE's checkout: exit code 0 passed, 1 findings,
each named with its check.

- binary: no tracked binary file (a NUL byte in its first BINARY_PEEK bytes, git's own test) outside
  BINARY_ALLOWED;
- large: no tracked file over MAX_BYTES outside LARGE_ALLOWED and LARGE_REPORTS;
- marker: no marker of unfinished work in `scripts/` or `tests/` that names no issue;
- git-door: git runs only through its door (rule book des-004): `scripts/git_door.py` runs every git
  command and `tests/fake_git.py` is its fake; a git subprocess anywhere else in scripts, tests and
  the components fails, beyond GIT_ALLOWED (kern's Go door is held in kern's own repository);
- references: the agents, the skills (the rule book among them), README.md and AGENTS.md name no
  missing file and no undefined subcommand (`scripts/references.py`);
- public: the checkout passes its public check (pub-001), with its history: SE's own line (`se_line`);
- neutral-home: no tracked text file names the owner of the checkout's origin, nor its
  `<owner>/<repository>`, which `scripts/se_home.py` reads from origin (AGENTS.md "Neutral home"),
  outside HOME_ALLOWED; a workflow or action (`.github/workflows/`, `.github/actions/`, at any depth)
  is checked even inside an allowed folder, as it calls SE's files as local copies
  (`scripts/se_workflows.py`); a checkout whose home cannot be known skips it, naming why;
- generated: every file a program writes is marked and declared in `generated.yaml`, and each
  generator's fresh run reproduces it (`scripts/generated.py`, the guidance note
  generated-files-are-marked); the commit hook runs it without the fresh runs (se.toml
  `[commit_checks]`).
- sections: every tracked text file's `<page>.md "<section>"` and `README "<section>"` name a section
  of that page (`scripts/references.py` `dangling_sections`), outside SECTIONS_SKIPPED;
- readme: README.md is one page with its one command first (`scripts/readme.py`, the guidance note
  readme-is-one-page); the commit hook runs the same check (se.toml `[commit_checks]`).
- long-files: every tracked text file over LONG_LINES lines states why it needs more, in se.toml
  `[long_files]` (its path or a glob, then the reason; rule book des-007): a file does one job on one
  abstraction level, and past the bound the reason is asked for, not a cut enforced; a generated file
  is left out, as its source carries the reason (`long_files`). It has no baseline: it fails from the
  first file without a reason, and an entry naming no such file is refused.
- skill-lines: no skill, agent or guidance note (SKILL_FILES) holds more than SKILL_LINES lines of
  body, its front matter left out (rule book doc-007): a file every role loads whole stays one read,
  and what a role needs only at one moment moves to a reference file one level below it (the
  guidance note discover-cheap-load-late). It has no baseline: it fails from the first file over.
- doors: every reach outside a door the checkout declares (its `scripts/doors/*.toml`) is refused at
  its door's level (`scripts/door_report.py`, which owns what a reach and a level are); a door at
  `warn` prints one warning line and passes; a checkout that declares none skips it, naming why; the
  commit hook runs the same check (se.toml `[commit_checks]`).
- code: no block of six lines or more written twice in the code (`scripts/*.py` and the Go files)
  and no definition there that nothing reaches, not even a test, each class at its level (`se
  overhaul check`, components/overhaul, which owns what each is; se.toml `[overhaul]`); a class at
  `warn` prints its lines and passes; the commit hook runs the same check (se.toml
  `[commit_checks]`).
- rule-of-five: each surface a person sees holds at most five visible files and five visible
  folders (rule book doc-006, `scripts/rule_of_five.py`, which owns the surfaces and the level); at
  `warn` it prints one warning line per crowded surface and passes; the commit hook runs the same
  check (se.toml `[commit_checks]`).
- template-engine: SE's template engine is the Go one (`components/template`), which a script asks
  through `scripts/template_door.py`; an import of the Python engine (`templates`, `se_templates`),
  or a load of it by name (`sibling("templates")`, TEMPLATE_LOADERS), in scripts, tests and the
  components, outside the engine's own files, is a finding, with no
  baseline. It warns at TEMPLATE_ENGINE_LEVEL "warn" while the callers move, and the landing that
  moves the last one and deletes the Python engine sets "error".
- ports: every Go package of SE's components (a folder under `components/` holding Go, the module's
  root aside) is declared in PORTS, `components/ports.toml`, with the Python originals its port
  retires; a package declared nowhere, a declaration of no such package, and one that names no
  original without saying why are findings, from the first.
- originals: each Python original PORTS names that still stands (its file, or its function or class
  at the top of that file) is a finding, with no baseline: a port retires its original, with no
  parallel fallback (work issue go-port-replaces-original). It warns at ORIGINALS_LEVEL "warn"
  while they go, and the landing that retires the last sets "error".
- spot: every known fact or decision is computed in one place (rule book gen-002): a call that
  computes a fact of KNOWN_FACTS outside its owner function, in scripts, is a finding naming the
  owner to call instead. Each fact has its own level: one declared while a second computation
  still stands starts at "warn" (a warning line, passing), and the landing that removes the last
  sets "error"; a fact whose owner function is gone is refused, so the declarations stay true.
- fixed-count: a count that is not fixed is a query (rule book tst-005): a comparison of
  `len(<registry>)`, an UPPER_CASE constant, with a whole-number literal in scripts and tests is a
  finding. Its landing found none, so it refuses from the first, with no baseline.
- enums: every enum under `templates/enums/` holds its enum note and its entry notes in their
  templates' shape, and every front matter field named like an enum holds one of its entries
  (`scripts/enums.py`, which owns the notes and the scope); it has no baseline.

- run-form: every tracked text file that tells how to run one of SE's scripts by its path, SE's root
  or a path computed in code before `/scripts/`, names the run form that runs it in SE's own
  environment, `se_script.RUN` (`uv run --no-project python`): `uv run python` before such a path
  (RUN_FORM) syncs the project of the working directory and writes its `uv.lock` and `.venv` into
  that checkout. A script's own entry line and a path relative to SE's root (`scripts/`, `tests/`),
  which runs in SE's own checkout, are not one; RUN_FORM_SKIPPED leaves out the records that keep
  the commands as a run gave them. It has no baseline: it fails from the first.

- scripts: every tracked entry directly under `scripts/` (a file, or a folder as `<name>/`) has its row
  in INVENTORY, `docs/scripts-become-components.md` "The inventory", whose last column starts with
  one of FATES; an entry without a row, a row of no tracked entry and a row of no fate are findings,
  from the first, with no baseline, so a new tracked script names what it becomes before it lands.
  A checkout without the inventory skips it.
- scripts-standing: each tracked script whose fate is one of STANDING_FATES still stands, naming
  what it becomes. It warns at SCRIPTS_STANDING_LEVEL "warn" while the ports land, and the landing
  that moves the last sets "error".

A check at the level "warn" (LEVELS) prints its findings as warnings and passes; one that finds
nothing is refused, naming the step to "error" (`warn_left_behind`, rule book tst-007).

An allow list's entry that no longer names such a file is refused, so the lists stay true.
"""

from __future__ import annotations

import argparse
import ast
from dataclasses import dataclass
from typing import Callable
import fnmatch
import json
import re
import sys
import tomllib
from pathlib import Path

import door_report
import enums
import generated
import git_door
import go_door
import process_door
import readme
import references
import rule_of_five
import se_home
import se_script

ROOT = Path(__file__).resolve().parents[1]

# The most bytes a tracked file holds outside LARGE_ALLOWED: source stays well under it, a build
# output, a data dump or a vendored bundle does not.
MAX_BYTES = 200_000

# The most lines a tracked text file holds without a stated reason, and se.toml's table of the
# reasons, by path or glob (the check long-files).
LONG_LINES = 1_000
LONG_TABLE = "long_files"

# The most lines of body a skill, an agent or a guidance note holds (the check skill-lines):
# Anthropic's skill authoring best practices keep a SKILL.md body under 500 lines.
SKILL_LINES = 500
SKILL_FILES = ("src/skills/*/SKILL.md", "src/agents/*.md", "guidance/*.md")

# Tracked binary files, each with the reason it is tracked.
BINARY_ALLOWED: dict[str, str] = {}

# Tracked files over MAX_BYTES, each with the reason it is tracked.
LARGE_ALLOWED: dict[str, str] = {
    "scripts/templates.py": "the template engine, its two source forms one code path; its split is a "
                            "package of its own",
    "scripts/work_tickets.py": "the work model's one command; its split is a package of its own",
    "tests/test_work_ticket_issues.py": "the issue tests of work_tickets.py, which follow its size",
}

# Dated reports that only list what one run found, kept whole however large (the owner's decision,
# 2026-11-24): a retro drops nothing to fit the bound. Documentation that stays is not one of them.
LARGE_REPORTS = ("docs/retro-*.md",)

BINARY_PEEK = 8000

# The markers are spelled in two halves, so this file does not break its own rule.
MARKER = re.compile(r"\b(?:" + "TO" + "DO" + "|" + "FIX" + "ME" + r")\b")
# An issue a marker names: `#<n>`, `<repo>#<n>` or an issue URL.
ISSUE = re.compile(r"#\d+|/issues/\d+")
MARKED_DIRS = ("scripts/", "tests/")

GIT_DOOR = ("scripts/git_door.py", "tests/fake_git.py")
GIT_SCANNED = ("scripts", "tests", "components")
GO_GIT = re.compile(r'exec\.Command(?:Context)?\((?:\w+, )?"git"')
SUBPROCESS_CALLS = {"run", "Popen", "check_output", "check_call", "call"}
# Git subprocesses outside the door, each with how many its file holds and why it may: none is left.
# The list may only shrink: a file with more fails, and one with fewer fails until its count is lowered.
GIT_ALLOWED: dict[str, tuple[int, str]] = {}

# Tracked paths (a folder ends in `/`) that may name the home's owner, each with why: none is left,
# as the Go components, their release.toml and the wiring derive it from origin (kern's home).
# The list may only shrink: an entry that names no such file is refused.
HOME_ALLOWED: dict[str, str] = {}
# Workflows and actions, which no allowed folder covers: they name no home (scripts/se_workflows.py).
WORKFLOWS = re.compile(r"(?:^|/)\.github/(?:workflows|actions)/")

# Tracked files the sections check reads no reference in, each with why. An entry that names no
# tracked file is refused.
SECTIONS_SKIPPED: dict[str, str] = {
    "docs/retro-2026-11-13-to-24.md": "a dated record: it quotes sections as they stood in its window",
    "docs/retro-2026-11-24-to-25.md": "a dated record: it quotes sections as they stood in its window",
    "tests/test_references.py": "plants dangling section references, the cases the check must find",
    "tests/test_repository.py": "plants dangling section references in fixture checkouts",
}

# The Python template engine's own files, which the check template-engine reads no import in.
TEMPLATE_ENGINE = ("scripts/templates.py", "scripts/se_templates.py")
TEMPLATE_MODULES = {"templates", "se_templates"}
# The calls that load a sibling script by its name, as an import does: `sibling("templates")`.
TEMPLATE_LOADERS = {"sibling", "_sibling", "_load", "import_module"}
TEMPLATE_SCANNED = ("scripts", "tests", "components")
# "warn" while the callers move to the Go engine; the landing that moves the last sets "error".
TEMPLATE_ENGINE_LEVEL = "warn"
# The declaration of every Go package and the Python originals its port retires.
PORTS = "components/ports.toml"
# "warn" while the originals go; the landing that retires the last sets "error".
ORIGINALS_LEVEL = "warn"
# The inventory of SE's tracked scripts, each with its fate (docs/scripts-become-components.md).
INVENTORY = "docs/scripts-become-components.md"
INVENTORY_SECTION = "The inventory"
# The fates a row's last column starts with; STANDING_FATES are work that still stands.
FATES = ("Go", "Python", "ad hoc", "door", "launcher", "data")
STANDING_FATES = {"Go", "Python", "ad hoc"}
INVENTORY_ROW = re.compile(r"^\|\s*`(scripts/[^`]+)`\s*\|(?:[^|]*\|)*\s*([^|]*?)\s*\|\s*$")
# "warn" while the ports land; the landing that moves the last standing script sets "error".
SCRIPTS_STANDING_LEVEL = "warn"
# Each check's level where it is not "error" (refuse): its findings print as warnings and pass.
LEVELS = {"template-engine": TEMPLATE_ENGINE_LEVEL, "originals": ORIGINALS_LEVEL,
          "scripts-standing": SCRIPTS_STANDING_LEVEL}



@dataclass(frozen=True)
class Fact:
    """A fact or decision computed in one place (rule book gen-002): `owner` is
    `<path>:<function>`, `computes` the calls that compute it (`<module>.<function>`, a module
    read through `sibling("<module>")` counting as `<module>`), and `level` "warn" while a second
    computation still stands, else "error"."""

    owner: str
    computes: tuple[str, ...]
    level: str
    what: str


# The known facts, by name. A fact joins at "warn" where a second computation stands, and its
# landing that removes the last sets "error".
KNOWN_FACTS: dict[str, Fact] = {
    "acceptance": Fact("scripts/work_tickets.py:acceptance", ("verdicts.refusal",), "error",
                       "whether a tree is acceptable on the integration branch (work model "
                       "\"One acceptance\")"),
}
SPOT_SCANNED = ("scripts",)

# The check fixed-count (rule book tst-005): a registry's length compared with a fixed number.
REGISTRY_NAME = re.compile(r"[A-Z][A-Z0-9_]*")
FIXED_COUNT_SCANNED = ("scripts", "tests")

# The check run-form: `uv run python` before a path that is not relative to SE's root, nor a bare file
# name or an option: SE's root as a placeholder (`<se>`, `{se}`, `%s`), an absolute or home path, a
# pattern, or a value a string literal ends before. A script's entry line (`env -S`) is not one.
RUN_FORM = re.compile(r"""(?<!-S )uv run python (?=[<{%/~.*$"']|$)""", re.M)
# The tracked files the check leaves out, by glob, each with its reason.
RUN_FORM_SKIPPED: dict[str, str] = {
    "docs/retro-*.md": "a retro's report records the commands as its run gave them",
}

# The file whose presence in a commit's tree marks SE's own line (`se_line`).
SE_LINE_MARKER = "scripts/public_check.py"


class HygieneError(Exception):
    """A check that could not run, naming why."""


def tracked(repo: Path) -> list[str]:
    """The files git tracks in `repo` that exist in its working tree."""
    listed = git_door.run("ls-files", "-z", root=repo)
    if listed.returncode != 0:
        raise HygieneError(f"git ls-files in {repo}: {listed.stderr.strip()}")
    return [p for p in listed.stdout.split("\0") if p and (repo / p).is_file()]


def binary_findings(repo: Path, allowed: dict[str, str]) -> list[str]:
    """Tracked binary files outside `allowed`, and entries of `allowed` that name none."""
    binaries = set()
    for p in tracked(repo):
        with open(repo / p, "rb") as f:
            if b"\0" in f.read(BINARY_PEEK):
                binaries.add(p)
    return [
        f"{p}: a tracked binary file; git rm --cached it and ignore it, or allow it with a reason"
        for p in sorted(binaries - set(allowed))
    ] + [
        f"{p}: allowed as binary but no tracked binary file; remove the entry"
        for p in sorted(set(allowed) - binaries)
    ]


def large_findings(repo: Path, allowed: dict[str, str], limit: int = MAX_BYTES,
                   reports: tuple[str, ...] = LARGE_REPORTS) -> list[str]:
    """Tracked files over `limit` bytes outside `allowed` and the `reports` patterns, and entries of
    `allowed` naming none."""
    sizes = {p: (repo / p).stat().st_size for p in tracked(repo)
             if not any(fnmatch.fnmatchcase(p, pattern) for pattern in reports)}
    large = {p for p, size in sizes.items() if size > limit}
    return [
        f"{p}: {sizes[p]} bytes, over {limit}; git rm --cached it and ignore it, split it, "
        "or allow it with a reason"
        for p in sorted(large - set(allowed))
    ] + [
        f"{p}: allowed as large but no tracked file over {limit} bytes; remove the entry"
        for p in sorted(set(allowed) - large)
    ]


def marker_findings(repo: Path) -> list[str]:
    """Lines in `scripts/` and `tests/` whose marker of unfinished work names no issue."""
    found = []
    for p in tracked(repo):
        if not p.startswith(MARKED_DIRS):
            continue
        data = (repo / p).read_bytes()
        if b"\0" in data[:BINARY_PEEK]:
            continue
        for number, line in enumerate(data.decode(errors="replace").splitlines(), 1):
            if MARKER.search(line) and not ISSUE.search(line):
                found.append(f"{p}:{number}: names no issue; write the issue that owns it, #<n>")
    return found


def git_subprocess_lines(path: Path) -> list[int]:
    """The lines of `path` (Python or Go) that start a git subprocess: a command list that starts
    with "git" (not one announced with `.reading`), a command string that does, or Go's
    exec.Command of "git"."""
    text = path.read_text(encoding="utf-8")
    if path.suffix == ".go":
        return [number for number, line in enumerate(text.splitlines(), 1) if GO_GIT.search(line)]
    tree = ast.parse(text, str(path))
    announced = {id(argument) for node in ast.walk(tree)
                 if isinstance(node, ast.Call) and door_report.called_name(node) == "reading" for argument in node.args}
    lines = []
    for node in ast.walk(tree):
        if isinstance(node, (ast.List, ast.Tuple)) and node.elts and isinstance(node.elts[0], ast.Constant) \
                and node.elts[0].value == "git" and id(node) not in announced:
            lines.append(node.lineno)
        elif isinstance(node, ast.Call) and door_report.called_name(node) in SUBPROCESS_CALLS and node.args \
                and isinstance(node.args[0], ast.Constant) and str(node.args[0].value).startswith("git "):
            lines.append(node.lineno)
    return sorted(lines)


def git_door_findings(root: Path, allowed: dict[str, tuple[int, str]]) -> list[str]:
    """Each file under `root` that starts more git subprocesses outside the door than `allowed` lets it,
    and each entry of `allowed` whose file now starts fewer."""
    found, counts = [], {}
    for folder in GIT_SCANNED:
        for path in sorted((root / folder).rglob("*")):
            name = path.relative_to(root).as_posix()
            if path.suffix in (".py", ".go") and path.is_file() and name not in GIT_DOOR \
                    and not {".venv", "testdata", "__pycache__"} & set(path.parts):
                if lines := git_subprocess_lines(path):
                    counts[name] = lines
    for name, lines in counts.items():
        limit = allowed.get(name, (0, ""))[0]
        if len(lines) > limit:
            found.append(f"{name}:{lines[0]}: {len(lines)} git subprocess(es) outside the door, {limit} allowed; "
                         f"run git through scripts/git_door.py (tests: the fake_git_door fixture)")
    for name, (limit, _) in allowed.items():
        if len(counts.get(name, [])) < limit:
            found.append(f"{name}: {len(counts.get(name, []))} git subprocess(es) outside the door, the allow "
                         f"list says {limit}; lower its entry (it may only shrink)")
    return found


def scanned_texts(root: Path) -> list[Path]:
    """The texts the references check scans: agents, skills (the rule book among them), README.md
    and AGENTS.md, those `root` has."""
    sources = [path for folder in ("src/agents", "src/skills")
               for path in sorted((root / folder).rglob("*.md"))]
    return [*sources, *(path for path in (root / "README.md", root / "AGENTS.md") if path.is_file())]


def reference_findings(root: Path) -> list[str]:
    """Each dangling reference of the scanned texts, named by its file."""
    return [f"{path.relative_to(root).as_posix()} {finding}"
            for path in scanned_texts(root)
            for finding in references.dangling(path.read_text(encoding="utf-8"), root, path)]


def se_line(root: Path) -> str:
    """The history revisions of SE's own line in `root`: every commit reachable from HEAD whose
    tree carries the public check itself (SE_LINE_MARKER), stopping at the parents that do not.

    main keeps the old Go line below SE's switch commit, by the owner's decision. That line never
    carried the public check, was published before it existed, and publishes an address this
    check refuses; blessing it with an allow entry would bless a real address (pub-002). So SE's
    own check covers SE's line only, and the CI gate on main checks every new commit. The rule is
    structural, so it holds on the rewritten se branch (no Go line), on GitHub's merge ref of a
    pull request into main (a merge of the Go line's tip and the switch commits on top of it) and
    on main after the squash merge (the Go line, then squash commits)."""
    listed = git_door.run("rev-list", "--parents", "HEAD", root=root)
    if listed.returncode != 0:
        raise HygieneError(f"git rev-list in {root}: {listed.stderr.strip()}")
    parents = {line.split()[0]: line.split()[1:] for line in listed.stdout.splitlines()}
    query = "".join(f"{sha}:{SE_LINE_MARKER}\n" for sha in parents)
    found = git_door.run("cat-file", "--batch-check", root=root, stdin=query.encode()).stdout.splitlines()
    own = {sha for sha, line in zip(parents, found) if not line.endswith(" missing")}
    tips = sorted({parent for sha in own for parent in parents[sha] if parent not in own})
    return " ".join(["HEAD", "--not", *tips]) if tips else "HEAD"


def public_findings(root: Path) -> list[str]:
    """The public check's verdict on `root` with SE's own line of history, where it refuses: its
    lines, which name locations and pattern labels, never the matched text."""
    done = process_door.run(
        [sys.executable, str(ROOT / "scripts" / "public_check.py"), "--repo", str(root),
         "--history", se_line(root)], capture_output=True, text=True, check=False)
    if done.returncode == 0:
        return []
    return [line for line in (done.stdout + done.stderr).splitlines() if line.strip()] or [
        f"public_check.py exited with {done.returncode}"]


def home_pattern(home: se_home.Home) -> re.Pattern[str]:
    """The owner of `home` as a name of its own, in any case: `<owner>/<repository>`, the owner's
    Pages host and its noreply address all contain it."""
    return re.compile(r"(?<![\w.-])" + re.escape(home.owner) + r"(?![\w-])", re.IGNORECASE)


def _home_allowed(path: str, allowed: dict[str, str]) -> str | None:
    return next((entry for entry in allowed
                 if path == entry or entry.endswith("/") and path.startswith(entry)), None)


def home_findings(root: Path, allowed: dict[str, str], home: se_home.Home) -> list[str]:
    """Each line of a tracked text file outside `allowed` that names `home`'s owner, by file and
    line, never the matched text; an entry of `allowed` that names no such file is refused."""
    pattern, findings, used = home_pattern(home), [], set()
    for path in tracked(root):
        data = (root / path).read_bytes()
        if b"\0" in data[:BINARY_PEEK]:
            continue
        hits = [number for number, line in enumerate(data.decode("utf-8", "replace").splitlines(), 1)
                if pattern.search(line)]
        if not hits:
            continue
        entry = None if WORKFLOWS.search(path) else _home_allowed(path, allowed)
        if entry is not None:
            used.add(entry)
            continue
        remedy = ("call SE's workflows and actions as local copies, uses: ./.github/... "
                  "(scripts/se_workflows.py)" if WORKFLOWS.search(path)
                  else "derive it from origin (scripts/se_home.py) or write a placeholder")
        findings += [f"{path}:{number}: names the origin's owner; {remedy}" for number in hits]
    findings += [f"{entry}: allowed to name the origin's owner but names it nowhere; remove the entry"
                 for entry in allowed if entry not in used]
    return findings


def home_skip(root: Path) -> str:
    """Why the neutral-home check cannot run on `root`, or "" where it can."""
    try:
        se_home.home(root)
    except se_home.NoHome as error:
        return str(error)
    return ""


def generated_findings(root: Path) -> list[str]:
    """What the generated-files check finds in `root`, its fresh runs included."""
    try:
        return generated.findings(root)
    except generated.DeclarationError as error:
        raise HygieneError(str(error)) from error


def section_findings(root: Path, skipped: dict[str, str]) -> list[str]:
    """Each section reference of a tracked text file that names no section of its page."""
    files = tracked(root)
    found = [f"SECTIONS_SKIPPED {name}: no such tracked file" for name in skipped if name not in files]
    for name in files:
        path = root / name
        if name in skipped or not path.is_file():
            continue
        try:
            text = path.read_text(encoding="utf-8")
        except (UnicodeDecodeError, OSError):
            continue
        found += [f"{name} {finding}" for finding in references.dangling_sections(text, root, path)]
    return found


def readme_findings(root: Path) -> list[str]:
    """What keeps `root`'s README.md from the one-page shape (`scripts/readme.py`)."""
    path = root / "README.md"
    if not path.is_file():
        return ["README.md: missing; every project opens with its one-page README"]
    return [f"README.md: {finding}" for finding in readme.findings(path.read_text(encoding="utf-8"))]


def long_files(root: Path, limit: int | None = None) -> dict[str, int]:
    """Each tracked text file of `root` over `limit` lines (default LONG_LINES) with its line
    count; the outputs `generated.yaml` declares are left out, as their source states the reason."""
    limit = LONG_LINES if limit is None else limit
    try:
        outputs = [generated.glob(output) for generator in generated.load(root) for output in generator.outputs]
    except generated.DeclarationError as error:
        raise HygieneError(str(error)) from error
    found = {}
    for name in tracked(root):
        if any(pattern.match(name) for pattern in outputs):
            continue
        try:
            text = (root / name).read_text(encoding="utf-8")
        except (UnicodeDecodeError, OSError):
            continue
        if "\0" not in text and (count := len(text.splitlines())) > limit:
            found[name] = count
    return found


def long_reasons(root: Path) -> dict[str, str]:
    """se.toml's `[long_files]` of `root`: each path or glob with the reason its files need more
    than LONG_LINES lines."""
    settings = root / "se.toml"
    if not settings.is_file():
        return {}
    try:
        table = tomllib.loads(settings.read_text(encoding="utf-8")).get(LONG_TABLE, {})
    except tomllib.TOMLDecodeError as error:
        raise HygieneError(f"{settings}: {error}") from error
    if not isinstance(table, dict) or not all(isinstance(reason, str) for reason in table.values()):
        raise HygieneError(f"{settings} [{LONG_TABLE}]: each entry is a path or glob and its reason, a string")
    return table


def long_reason(path: str, reasons: dict[str, str]) -> str:
    """The reason `reasons` states for `path`, by its path or the first glob that matches it; ""
    where none does."""
    if path in reasons:
        return reasons[path].strip()
    return next((reason.strip() for key, reason in reasons.items() if fnmatch.fnmatchcase(path, key)), "")


def long_findings(root: Path, reasons: dict[str, str], limit: int | None = None) -> list[str]:
    """Each tracked text file over `limit` lines (default LONG_LINES) without a reason in
    `reasons`, and each entry of `reasons` that names no such file."""
    limit = LONG_LINES if limit is None else limit
    long = long_files(root, limit)
    return [
        f"{path}: {count} lines, over {limit}; split it by job, or state in se.toml [{LONG_TABLE}] why it "
        f"needs more (\"{path}\" = \"<its jobs and why they stay together>\")"
        for path, count in sorted(long.items()) if not long_reason(path, reasons)
    ] + [
        f"se.toml [{LONG_TABLE}] {key}: names no tracked file over {limit} lines; remove the entry"
        for key in sorted(reasons) if not any(key == path or fnmatch.fnmatchcase(path, key) for path in long)
    ]


def body_lines(text: str) -> int:
    """The lines of a Markdown file's body: its text after a leading `---` front matter block."""
    lines = text.splitlines()
    if lines and lines[0] == "---" and "---" in lines[1:]:
        lines = lines[lines.index("---", 1) + 1:]
    return len(lines)


def skill_line_findings(root: Path, limit: int | None = None) -> list[str]:
    """Each tracked skill, agent or guidance note of `root` (SKILL_FILES) whose body is over
    `limit` lines (default SKILL_LINES)."""
    limit = SKILL_LINES if limit is None else limit
    found = []
    for name in tracked(root):
        if not any(fnmatch.fnmatchcase(name, pattern) for pattern in SKILL_FILES):
            continue
        if (count := body_lines((root / name).read_text(encoding="utf-8"))) > limit:
            found.append(f"{name}: {count} lines of body, over {limit}; keep the core every role reads "
                         "and move each part read at one moment to a reference file one level below it "
                         "(the guidance note discover-cheap-load-late)")
    return found


def doors_skip(root: Path) -> str:
    """Why the door check cannot run on `root`, or "" where it can."""
    folder = root / "scripts" / "doors"
    return "" if any(folder.glob("*.toml")) else "the checkout declares no door in scripts/doors"


def door_findings(root: Path) -> list[str]:
    """What the door check refuses in `root`, by its own declarations; its warnings are printed."""
    if doors_skip(root):
        return []
    try:
        declarations = door_report.load_all(root / "scripts" / "doors")
    except door_report.DeclarationError as error:
        raise HygieneError(f"doors: {error}") from error
    texts, unread = door_report.read(root)
    lines, refused = door_report.check(texts, unread, declarations)
    for line in lines:
        if line.startswith("door_report: warning: "):
            print(f"hygiene: doors: {line.removeprefix('door_report: ')}")
    return refused


def code_findings(root: Path) -> list[str]:
    """What the code check refuses in `root` (`se overhaul check`, components/overhaul, through
    scripts/go_door.py): the lines of each class at level error; those of a class at warn are
    printed."""
    try:
        done = go_door.completed(["overhaul", "check", "--repo", str(root)])
    except go_door.GoDoorError as error:
        raise HygieneError(f"code: {error}") from error
    if done.returncode not in (0, 1):
        raise HygieneError(f"code: {(done.stderr or done.stdout).strip()}")
    refused, level = [], ""
    for line in (done.stdout + done.stderr).splitlines():
        if not line.startswith("  "):  # a class's line, or the pass line, or go run's own exit line
            level = line.split(":", 1)[0]
        if level == "error":
            refused.append(line)
        elif level == "warn":
            print(f"hygiene: code: {line}")
    return refused


def five_findings(root: Path) -> list[str]:
    """What the rule of five refuses in `root` at its level; its warnings are printed."""
    try:
        found = rule_of_five.settings(root)
    except rule_of_five.SettingError as error:
        raise HygieneError(f"rule-of-five: {error}") from error
    warnings, refused = rule_of_five.check(root, found)
    for line in warnings:
        print(f"hygiene: rule-of-five: {line}")
    return refused
def dotted_call(call: ast.Call) -> str:
    """A call's name as `<module>.<function>`: `verdicts.refusal(...)` and
    `sibling("verdicts").refusal(...)` alike; a bare function is its name, anything else ""."""
    function = call.func
    if isinstance(function, ast.Name):
        return function.id
    if not isinstance(function, ast.Attribute):
        return ""
    receiver = function.value
    if isinstance(receiver, ast.Name):
        return f"{receiver.id}.{function.attr}"
    if (isinstance(receiver, ast.Call) and door_report.called_name(receiver) == "sibling" and receiver.args
            and isinstance(receiver.args[0], ast.Constant) and isinstance(receiver.args[0].value, str)):
        return f"{receiver.args[0].value}.{function.attr}"
    return ""


def calls_by_function(tree: ast.AST) -> list[tuple[str, int, str]]:
    """Each call in `tree` as (its dotted name, its line, the outermost function that holds it,
    "" at module level)."""
    found = []

    def visit(node: ast.AST, function: str) -> None:
        for child in ast.iter_child_nodes(node):
            inner = function or (child.name if isinstance(child, (ast.FunctionDef, ast.AsyncFunctionDef))
                                 else "")
            if isinstance(child, ast.Call) and (name := dotted_call(child)):
                found.append((name, child.lineno, function))
            visit(child, inner)

    visit(tree, "")
    return found


def spot_findings(root: Path, facts: dict[str, Fact] | None = None) -> list[str]:
    """What the check spot refuses in `root`: each second computation of a fact at "error", and
    each fact whose owner function is gone; the findings of a fact at "warn" are printed, and a
    fact at "warn" with none left is refused, naming the step to "error" (rule book tst-007)."""
    facts = KNOWN_FACTS if facts is None else facts
    refused, owners, warned = [], set(), set()
    by_call = {call: name for name, fact in facts.items() for call in fact.computes}
    for folder in SPOT_SCANNED:
        for path in sorted((root / folder).rglob("*.py")):
            if {".venv", "testdata", "__pycache__"} & set(path.parts):
                continue
            name = path.relative_to(root).as_posix()
            tree = ast.parse(path.read_text(encoding="utf-8"), str(path))
            owners |= {f"{name}:{node.name}" for node in ast.walk(tree)
                       if isinstance(node, (ast.FunctionDef, ast.AsyncFunctionDef))}
            for call, line, function in calls_by_function(tree):
                fact_name = by_call.get(call)
                if fact_name is None or f"{name}:{function}" == facts[fact_name].owner:
                    continue
                fact = facts[fact_name]
                finding = (f"{name}:{line}: computes {fact_name}, {fact.what}, a second time "
                           f"({call}); call its owner {fact.owner} instead (rule book gen-002)")
                if fact.level == "warn":
                    print(f"hygiene: spot: warning: {finding}")
                    warned.add(fact_name)
                else:
                    refused.append(finding)
    for fact_name, fact in facts.items():
        if fact.level == "warn" and fact_name not in warned:
            refused.append(f"{fact_name}: no second computation left at level warn: set its level "
                           "to \"error\" in KNOWN_FACTS (scripts/hygiene.py; rule book tst-007)")
        if fact.owner not in owners:
            refused.append(f"{fact_name}: its owner {fact.owner} is gone; name the function that "
                           "computes it now in KNOWN_FACTS (scripts/hygiene.py)")
    return refused


def registry_count_lines(path: Path) -> list[int]:
    """The lines of the Python file `path` that compare `len(<registry>)` with a whole-number
    literal: a registry is a module-level constant, an UPPER_CASE name or attribute
    (`len(KNOWN_FACTS) == 1`, `14 == len(hygiene.CHECKS)`)."""
    def registry_length(node: ast.AST) -> bool:
        if not (isinstance(node, ast.Call) and isinstance(node.func, ast.Name)
                and node.func.id == "len" and len(node.args) == 1):
            return False
        argument = node.args[0]
        name = (argument.id if isinstance(argument, ast.Name)
                else argument.attr if isinstance(argument, ast.Attribute) else "")
        return bool(REGISTRY_NAME.fullmatch(name))

    def number(node: ast.AST) -> bool:
        return (isinstance(node, ast.Constant) and isinstance(node.value, int)
                and not isinstance(node.value, bool))

    tree = ast.parse(path.read_text(encoding="utf-8"), str(path))
    lines = []
    for node in ast.walk(tree):
        if isinstance(node, ast.Compare):
            sides = [node.left, *node.comparators]
            if any(registry_length(side) for side in sides) and any(number(side) for side in sides):
                lines.append(node.lineno)
    return sorted(set(lines))


def fixed_count_findings(root: Path) -> list[str]:
    """Each comparison of a registry's length with a fixed number in scripts and tests."""
    found = []
    for folder in FIXED_COUNT_SCANNED:
        for path in sorted((root / folder).rglob("*.py")):
            if {".venv", "testdata", "__pycache__"} & set(path.parts):
                continue
            name = path.relative_to(root).as_posix()
            for line in registry_count_lines(path):
                found.append(f"{name}:{line}: compares the length of a registry with a fixed number; "
                             "derive the count from the registry itself (rule book tst-005)")
    return found


def template_engine_lines(path: Path) -> list[int]:
    """The lines of the Python file `path` that import the Python template engine (TEMPLATE_MODULES)."""
    tree = ast.parse(path.read_text(encoding="utf-8"), str(path))
    lines = []
    for node in ast.walk(tree):
        if isinstance(node, ast.Import) and any(alias.name in TEMPLATE_MODULES for alias in node.names):
            lines.append(node.lineno)
        elif isinstance(node, ast.ImportFrom) and node.level == 0 and node.module in TEMPLATE_MODULES:
            lines.append(node.lineno)
        elif (isinstance(node, ast.Call) and node.args and isinstance(node.args[0], ast.Constant)
              and node.args[0].value in TEMPLATE_MODULES
              and (node.func.id if isinstance(node.func, ast.Name) else getattr(node.func, "attr", ""))
              in TEMPLATE_LOADERS):
            lines.append(node.lineno)
    return sorted(set(lines))


def template_engine_findings(root: Path) -> list[str]:
    """Each import of the Python template engine under `root`, outside the engine's own files."""
    found = []
    for folder in TEMPLATE_SCANNED:
        for path in sorted((root / folder).rglob("*.py")):
            name = path.relative_to(root).as_posix()
            if name in TEMPLATE_ENGINE or {".venv", "testdata", "__pycache__"} & set(path.parts):
                continue
            for line in template_engine_lines(path):
                found.append(f"{name}:{line}: imports the Python template engine; ask the Go engine through "
                             "scripts/template_door.py")
    return found


def ports(root: Path) -> dict[str, dict]:
    """PORTS of `root` by package, {} where it declares none; HygieneError where it cannot be read."""
    path = root / PORTS
    if not path.is_file():
        return {}
    try:
        found = tomllib.loads(path.read_text(encoding="utf-8")).get("ports", {})
    except (OSError, tomllib.TOMLDecodeError) as error:
        raise HygieneError(f"ports: {PORTS}: {error}") from error
    return found if isinstance(found, dict) else {}


def go_packages(root: Path) -> list[str]:
    """Every folder under `components/` that holds Go, relative to it, the module's root aside."""
    folder = root / "components"
    found = {path.parent.relative_to(folder).as_posix() for path in folder.rglob("*.go")
             if "testdata" not in path.parts and path.parent != folder}
    return sorted(found)


def port_findings(root: Path) -> list[str]:
    """Each Go package PORTS declares nowhere, each declaration of no such package, and each that
    names no original and says not why."""
    if not (root / "components" / "go.mod").is_file():
        return []
    declared = ports(root)
    packages = go_packages(root)
    found = [f"components/{name}: a Go package {PORTS} does not declare; add [ports.\"{name}\"] with "
             "the Python originals its port retires, or original = [] and why" for name in packages if name not in declared]
    for name, entry in declared.items():
        if name not in packages:
            found.append(f"{PORTS} [ports.\"{name}\"]: components/{name} holds no Go package; remove it")
        elif not isinstance(entry, dict) or not isinstance(entry.get("original"), list):
            found.append(f"{PORTS} [ports.\"{name}\"]: original is no list of Python originals")
        elif not entry["original"] and not str(entry.get("why") or "").strip():
            found.append(f"{PORTS} [ports.\"{name}\"]: names no original and says not why")
    return found


def standing(root: Path, original: str) -> bool:
    """Whether the Python original `<path>` or `<path>:<name>` still stands under `root`."""
    path, _, name = original.partition(":")
    file = root / path
    if not file.is_file():
        return False
    if not name:
        return True
    tree = ast.parse(file.read_text(encoding="utf-8"), str(file))
    return any(isinstance(node, (ast.FunctionDef, ast.AsyncFunctionDef, ast.ClassDef)) and node.name == name
               for node in tree.body)


def original_findings(root: Path) -> list[str]:
    """Each Python original PORTS names that still stands, with the Go package that retires it."""
    found = []
    for name, entry in sorted(ports(root).items()):
        for original in (entry.get("original") or []) if isinstance(entry, dict) else []:
            if isinstance(original, str) and standing(root, original):
                found.append(f"{original}: the Python original of components/{name}; route its callers "
                             "through the Go port (scripts/go_door.py) and delete it, with no fallback")
    return found


def inventory(root: Path) -> dict[str, str] | None:
    """INVENTORY's rows of `root`, each entry with its fate column, None where it has no inventory."""
    path = root / INVENTORY
    if not path.is_file():
        return None
    rows, inside = {}, False
    for line in path.read_text(encoding="utf-8").splitlines():
        if line.startswith("## "):
            inside = line[3:].strip() == INVENTORY_SECTION
        elif inside and (row := INVENTORY_ROW.match(line)):
            rows[row[1]] = row[2]
    return rows


def fate(column: str) -> str | None:
    """The fate a row's last column starts with, None for none of FATES."""
    return next((name for name in FATES if column == name or column.startswith(name + " ")
                 or column.startswith(name + ":")), None)


def script_entries(root: Path) -> set[str]:
    """Each tracked entry directly under `scripts/`: a file, or a folder as `scripts/<name>/`."""
    entries = set()
    for name in tracked(root):
        parts = name.split("/")
        if parts[0] == "scripts" and len(parts) > 1:
            entries.add(name if len(parts) == 2 else f"scripts/{parts[1]}/")
    return entries


def script_findings(root: Path) -> list[str]:
    """Each tracked script INVENTORY does not list, each row of no tracked entry, each row of no fate."""
    rows = inventory(root)
    if rows is None:
        return []
    entries = script_entries(root)
    found = [f"{entry}: a tracked script {INVENTORY} \"{INVENTORY_SECTION}\" does not list; add its row with "
             f"what it reads and writes and what it becomes ({', '.join(FATES)}), or keep an ad hoc script "
             "untracked" for entry in sorted(entries - rows.keys())]
    found += [f"{INVENTORY}: the row of {entry} names no tracked entry; remove it" for entry in sorted(rows.keys() - entries)]
    found += [f"{INVENTORY}: the row of {entry} names no fate; start its last column with one of {', '.join(FATES)}"
              for entry, column in sorted(rows.items()) if entry in entries and fate(column) is None]
    return found


def standing_script_findings(root: Path) -> list[str]:
    """Each tracked script whose fate is one of STANDING_FATES, with what it becomes."""
    rows = inventory(root) or {}
    entries = script_entries(root)
    return [f"{entry}: still a script; it becomes {column.partition(':')[0]} ({INVENTORY})"
            for entry, column in sorted(rows.items()) if entry in entries and fate(column) in STANDING_FATES]


def run_form_findings(root: Path, skipped: dict[str, str]) -> list[str]:
    """Each line of a tracked text file outside `skipped` that runs one of SE's scripts in the
    project's environment (RUN_FORM), by file and line, naming the form to write."""
    found = []
    for path in tracked(root):
        if any(fnmatch.fnmatchcase(path, glob) for glob in skipped):
            continue
        data = (root / path).read_bytes()
        if b"\0" in data[:BINARY_PEEK]:
            continue
        found += [f"{path}:{number}: `uv run python` runs SE's script in the project's environment, which "
                  f"it syncs and writes into; write `{se_script.RUN}` (scripts/se_script.py RUN)"
                  for number, line in enumerate(data.decode("utf-8", "replace").splitlines(), 1)
                  if RUN_FORM.search(line)]
    return found


def neutral_home_findings(root: Path) -> list[str]:
    """The check neutral-home, where the checkout's home can be known (home_skip says why not)."""
    home = se_home.find(root)
    return [] if home is None else home_findings(root, HOME_ALLOWED, home)


# The checks by name, in the order the module's docstring names them: the one registry a count of
# them is read from (rule book tst-005). Each looks its function and allow list up when it runs.
CHECKS: dict[str, Callable[[Path], list[str]]] = {
    "binary": lambda root: binary_findings(root, BINARY_ALLOWED),
    "large": lambda root: large_findings(root, LARGE_ALLOWED, MAX_BYTES),
    "marker": lambda root: marker_findings(root),
    "git-door": lambda root: git_door_findings(root, GIT_ALLOWED),
    "references": lambda root: reference_findings(root),
    "public": lambda root: public_findings(root),
    "neutral-home": lambda root: neutral_home_findings(root),
    "generated": lambda root: generated_findings(root),
    "sections": lambda root: section_findings(root, SECTIONS_SKIPPED),
    "readme": lambda root: readme_findings(root),
    "long-files": lambda root: long_findings(root, long_reasons(root)),
    "skill-lines": lambda root: skill_line_findings(root),
    "doors": lambda root: door_findings(root),
    "code": lambda root: code_findings(root),
    "rule-of-five": lambda root: five_findings(root),
    "template-engine": lambda root: template_engine_findings(root),
    "spot": lambda root: spot_findings(root),
    "fixed-count": lambda root: fixed_count_findings(root),
    "ports": lambda root: port_findings(root),
    "originals": lambda root: original_findings(root),
    "scripts": lambda root: script_findings(root),
    "scripts-standing": lambda root: standing_script_findings(root),
    "enums": lambda root: enums.findings(root),
    "run-form": lambda root: run_form_findings(root, RUN_FORM_SKIPPED),
}


def checks(root: Path) -> dict[str, list[str]]:
    """Each check's findings on `root`, in CHECKS' order."""
    return {name: check(root) for name, check in CHECKS.items()}


def warn_left_behind(found: dict[str, list[str]], levels: dict[str, str] | None = None) -> dict[str, str]:
    """Each check at the level "warn" that found nothing, with its refusal: a warning level is the
    rule's day-one path while the cases are fixed, never a resting place (rule book tst-007), so
    once none is left the step to "error" is due and named."""
    levels = LEVELS if levels is None else levels
    return {name: f"no finding left at level warn: set its level to \"error\" in LEVELS "
                  "(scripts/hygiene.py; rule book tst-007)"
            for name, level in levels.items() if level == "warn" and not found.get(name)}


def main(argv: list[str] | None = None) -> int:
    parser = se_script.parser(
        prog="hygiene.py", description="SE's own checkout's hygiene: the checks of the repository, "
        "not of its code, through git's real door. Exit code 0 passed, 1 findings, 2 a check could not run.")
    parser.add_argument("--repo", type=Path, default=ROOT, help="the checkout checked (default: SE's own)")
    parser.add_argument("--long-files", action="store_true",
                        help="print, as JSON, each tracked text file over the bound with its lines and the reason "
                             "se.toml [long_files] states, and the bound, then exit: what se overhaul facts reads")
    args = parser.parse_args(argv)
    root = args.repo.resolve()
    try:
        if args.long_files:  # what se overhaul facts reads: each long file with its stated reason
            reasons = long_reasons(root)
            print(json.dumps({"bound": LONG_LINES, "files": [
                {"at": path, "lines": count, "reason": long_reason(path, reasons)}
                for path, count in sorted(long_files(root).items())]}, indent=2))
            return 0
        found = checks(root)
    except HygieneError as error:
        print(f"hygiene: could not run: {error}")
        return 2
    if skipped := home_skip(root):
        print(f"hygiene: neutral-home: skipped: {skipped}")
    if skipped := doors_skip(root):
        print(f"hygiene: doors: skipped: {skipped}")
    for name, findings in found.items():
        for finding in findings:
            print(f"hygiene: {name}: {'warning: ' if LEVELS.get(name) == 'warn' else ''}{finding}")
    # The levels are SE's own migrations, so only SE's own checkout can have left one behind.
    behind = warn_left_behind(found) if root == ROOT.resolve() else {}
    for name, refusal in behind.items():
        print(f"hygiene: {name}: {refusal}")
    failed = [name for name, findings in found.items()
              if (findings and LEVELS.get(name, "error") == "error") or name in behind]
    if failed:
        refused = sum(len(found[name]) for name in failed)
        print(f"hygiene: refused by {', '.join(failed)} ({refused} finding(s)) in {root}")
        return 1
    warned = sum(len(findings) for name, findings in found.items() if name not in failed)
    print(f"hygiene: passed ({len(found)} checks{f', {warned} warning(s)' if warned else ''}) in {root}")
    return 0


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
