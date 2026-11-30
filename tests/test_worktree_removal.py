"""SE's worktree clean-up forces no removal it does not name.

Holds the bullet "Removal happens only after integration" of `guidance/work/worktrees/01-worktrees.md`
"Worktrees", and its words "never `git worktree remove --force` (it follows links into other
checkouts)", for SE's own forced removals: every forced worktree removal in SE's scripts and Go
components is one of `FORCED_REMOVALS`, each with its reason. The two steps before `git worktree remove`, which change
nothing outside the worktree through a link, are `se queue close --remove`'s, held by the queue's Go
tests (components/queue tickets_test.go).

It runs no git: it reads the scripts' source.
"""

from __future__ import annotations

import ast
import re
from pathlib import Path

PROJECT = Path(__file__).resolve().parents[1]
SCRIPTS = PROJECT / "scripts"
COMPONENTS = PROJECT / "components"
GO_FUNCTION = re.compile(r"^func (?:\([^)]*\) )?(\w+)")

# Each forced worktree removal SE's scripts and Go components may make, keyed by file and
# enclosing function.
FORCED_REMOVALS = {
    ("components/delegation/start.go", "startWorktree"): (
        "the worktree `se starts start` made a moment before for a worker whose claim then failed: "
        "empty but for the checkout at the newest main, removed so a failed start leaves nothing behind"
    ),
    ("components/start/refresh.go", "inTrial"): (
        "the trial worktree a refresh checks a commit out in, made by SE under a temporary folder and "
        "removed, deferred, once the trial's verification ran"
    ),
    ("scripts/work_tickets.py", "ref_checkout"): (
        "the temporary worktree of `suite --compare`, made by SE in a temporary folder beside the "
        "checkout and "
        "removed in a `finally`"
    ),
    ("scripts/work_tickets.py", "starting_tree"): (
        "a landing's starting tree, a detached worktree SE made under a temporary folder for the "
        "landing's own code, removed in a `finally` once its link to the checkout's .se is gone"
    ),
}


def forced_removals(source: str, name: str) -> list[tuple[str, str, int]]:
    """Each call in `source` (the file `name`) whose string arguments, directly or inside a list or
    tuple argument, hold "worktree", "remove" and "--force" or "-f": (file, enclosing function, line)."""
    found: list[tuple[str, str, int]] = []

    def strings(node: ast.expr) -> list[str]:
        if isinstance(node, ast.Constant) and isinstance(node.value, str):
            return [node.value]
        if isinstance(node, (ast.List, ast.Tuple)):
            return [s for element in node.elts for s in strings(element)]
        if isinstance(node, ast.Starred):
            return strings(node.value)
        return []

    def visit(node: ast.AST, function: str) -> None:
        if isinstance(node, (ast.FunctionDef, ast.AsyncFunctionDef)):
            function = node.name
        if isinstance(node, ast.Call):
            held = {s for argument in node.args for s in strings(argument)}
            if {"worktree", "remove"} <= held and held & {"--force", "-f"}:
                found.append((name, function, node.lineno))
        for child in ast.iter_child_nodes(node):
            visit(child, function)

    visit(ast.parse(source, filename=name), "<module>")
    return found


def go_forced_removals(source: str, name: str) -> list[tuple[str, str, int]]:
    """Each line of Go `source` (the file `name`) whose string literals hold "worktree", "remove"
    and "--force" or "-f": (file, enclosing function, line), its function the last `func` above."""
    found, function = [], "<file>"
    for number, line in enumerate(source.splitlines(), 1):
        if declared := GO_FUNCTION.match(line):
            function = declared.group(1)
        held = set(re.findall(r'"([^"]*)"', line))
        if {"worktree", "remove"} <= held and held & {"--force", "-f"}:
            found.append((name, function, number))
    return found


def test_every_forced_worktree_removal_is_listed_with_its_reason() -> None:
    found = [
        hit
        for path in sorted(SCRIPTS.rglob("*.py"))
        for hit in forced_removals(path.read_text(encoding="utf-8"), path.relative_to(PROJECT).as_posix())
    ] + [
        hit
        for path in sorted(COMPONENTS.rglob("*.go")) if not path.name.endswith("_test.go")
        for hit in go_forced_removals(path.read_text(encoding="utf-8"), path.relative_to(PROJECT).as_posix())
    ]
    unlisted = [f"{file}:{line} ({function})" for file, function, line in found if (file, function) not in FORCED_REMOVALS]
    assert not unlisted, f"forced worktree removals not in FORCED_REMOVALS: {unlisted}"
    stale = sorted(set(FORCED_REMOVALS) - {(file, function) for file, function, _ in found})
    assert not stale, f"FORCED_REMOVALS entries that match no call: {stale}"
    assert all(reason.strip() for reason in FORCED_REMOVALS.values())
    shell = [
        f"{path.relative_to(PROJECT).as_posix()}:{number}"
        for pattern in ("*.sh", "*.ps1")
        for path in sorted(SCRIPTS.glob(pattern))
        for number, line in enumerate(path.read_text(encoding="utf-8").splitlines(), 1)
        if "worktree remove" in line and {"--force", "-f"} & set(line.split())
    ]
    assert not shell, f"forced worktree removals in SE's shell scripts: {shell}"


def test_a_third_forced_removal_is_named_with_its_file_and_line() -> None:
    source = (
        "def ref_checkout(root, path):\n"
        "    run_git(root, 'worktree', 'remove', '--force', str(path))\n"
        "\n"
        "def tidy(root, path):\n"
        "    git_door.run(['worktree', 'remove', '-f', str(path)], cwd=root)\n"
    )
    found = forced_removals(source, "scripts/work_tickets.py")
    assert found == [
        ("scripts/work_tickets.py", "ref_checkout", 2),
        ("scripts/work_tickets.py", "tidy", 5),
    ]
    assert [(f, fn, line) for f, fn, line in found if (f, fn) not in FORCED_REMOVALS] == [
        ("scripts/work_tickets.py", "tidy", 5)
    ]


def test_a_forced_removal_in_go_is_named_with_its_function_and_line() -> None:
    source = (
        "func (env Env) startWorktree(ctx context.Context) {\n"
        "\tenv.git(ctx, env.Root, \"worktree\", \"remove\", \"--force\", path)\n"
        "}\n"
        "func tidy() {\n"
        "\tgit.Run(ctx, repo, \"worktree\", \"remove\", at)\n"
        "}\n"
    )
    assert go_forced_removals(source, "components/delegation/start.go") == [
        ("components/delegation/start.go", "startWorktree", 2)]
