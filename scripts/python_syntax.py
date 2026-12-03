#!/usr/bin/env -S uv run python
# se:template se/python-script 1.0.0
"""Python's own parser for SE's Go checks (`components/checks`): the syntax facts of Python files,
as JSON, for Go, which holds no Python parser.

`python_syntax.py --root ROOT` reads the paths (relative to ROOT, one a line) on its stdin and
prints `{"files": {<path>: {"features": [...]} | {"error": <reason>}}}`: each file's facts, or why
it was not read or parsed. It decides nothing: every rule over the facts is Go's (the checks
`doors`, `git-door`, `template-engine`, `spot`, `fixed-count` and `originals` of `se hygiene`,
and `se doors`, whose docstrings own what a reach and a finding are).

A fact is `[kind, line, value, extra]`, from one walk of the file's syntax tree:

- `name`: a dotted reference (`os.environ`) that is no call's callee and no attribute's inner part;
- `head`: the first element of a list or tuple literal, a string, unless it is an argument of a
  call named `reading`;
- `run`: the first argument, a constant, of a call named `run`, `Popen`, `check_output`,
  `check_call` or `call`;
- `call`: a called dotted name, else its last name;
- `import`: an imported module (`import x`, `from x import`); `extra` is the from-import's level,
  `0` for an absolute one;
- `string`: a string constant;
- `arg0`: a call whose first argument is a string constant: `value` the called name, `extra` the
  string;
- `dcall`: a call as `<module>.<function>` (`sibling("m").f` as `m.f`), `extra` the outermost
  function that holds it, `""` at module level;
- `def`: a function or class, `extra` `function`, `class`, `top-function` or `top-class` (one at
  the top of the file);
- `len`: a comparison of `len(<name or attribute>)` with a whole number, `value` the name.

It reads files only: no git, no network, no subprocess; what it parsed it keeps in a cache under
`.se/.runtime/python-syntax/` keyed on each file's path and bytes and on this parser's own code, so
a later run parses only what changed. Exit code 0.
"""

from __future__ import annotations

import ast
import hashlib
import json
import os
import sys
from pathlib import Path

import se_script

SUBPROCESS_CALLS = frozenset({"run", "Popen", "check_output", "check_call", "call"})


def called_name(call: ast.Call) -> str:
    function = call.func
    return function.id if isinstance(function, ast.Name) else getattr(function, "attr", "")


def dotted(node: ast.AST) -> str:
    """The dotted name of a chain of names and attributes (`os.environ`), else its last attribute."""
    parts = []
    while isinstance(node, ast.Attribute):
        parts.append(node.attr)
        node = node.value
    if isinstance(node, ast.Name):
        parts.append(node.id)
    return ".".join(reversed(parts))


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
    if (isinstance(receiver, ast.Call) and called_name(receiver) == "sibling" and receiver.args
            and isinstance(receiver.args[0], ast.Constant) and isinstance(receiver.args[0].value, str)):
        return f"{receiver.args[0].value}.{function.attr}"
    return ""


def number(node: ast.AST) -> bool:
    return isinstance(node, ast.Constant) and isinstance(node.value, int) and not isinstance(node.value, bool)


def length_of(node: ast.AST) -> str:
    """The name `len(<name>)` or `len(<x>.<attribute>)` measures, else ""."""
    if not (isinstance(node, ast.Call) and isinstance(node.func, ast.Name) and node.func.id == "len"
            and len(node.args) == 1):
        return ""
    argument = node.args[0]
    return argument.id if isinstance(argument, ast.Name) else argument.attr if isinstance(argument, ast.Attribute) else ""


def features(tree: ast.Module) -> list[list[object]]:
    """The facts of a parsed file (the module's docstring names each kind)."""
    nodes = list(ast.walk(tree))
    announced = {id(argument) for node in nodes
                 if isinstance(node, ast.Call) and called_name(node) == "reading" for argument in node.args}
    callees = {id(node.func) for node in nodes if isinstance(node, ast.Call)}
    inner = {id(node.value) for node in nodes if isinstance(node, ast.Attribute)}
    top = {id(node) for node in tree.body}
    found: list[list[object]] = []
    for node in nodes:
        if isinstance(node, (ast.Attribute, ast.Name)) and id(node) not in callees and id(node) not in inner:
            found.append(["name", node.lineno, dotted(node), ""])
        if isinstance(node, (ast.List, ast.Tuple)) and node.elts and isinstance(node.elts[0], ast.Constant) \
                and isinstance(node.elts[0].value, str) and id(node) not in announced:
            found.append(["head", node.lineno, node.elts[0].value, ""])
        elif isinstance(node, ast.Call):
            name = called_name(node)
            if name in SUBPROCESS_CALLS and node.args and isinstance(node.args[0], ast.Constant):
                found.append(["run", node.lineno, str(node.args[0].value), ""])
            found.append(["call", node.lineno, dotted(node.func) or name, ""])
            if node.args and isinstance(node.args[0], ast.Constant) and isinstance(node.args[0].value, str):
                found.append(["arg0", node.lineno, name, node.args[0].value])
        elif isinstance(node, ast.Import):
            found += [["import", node.lineno, alias.name, 0] for alias in node.names]
        elif isinstance(node, ast.ImportFrom) and node.module:
            found.append(["import", node.lineno, node.module, node.level])
        elif isinstance(node, (ast.FunctionDef, ast.AsyncFunctionDef, ast.ClassDef)):
            kind = "class" if isinstance(node, ast.ClassDef) else "function"
            found.append(["def", node.lineno, node.name, f"top-{kind}" if id(node) in top else kind])
        elif isinstance(node, ast.Compare):
            sides = [node.left, *node.comparators]
            if any(number(side) for side in sides):
                found += [["len", node.lineno, name, ""] for name in dict.fromkeys(map(length_of, sides)) if name]
        if isinstance(node, ast.Constant) and isinstance(node.value, str):
            found.append(["string", node.lineno, node.value, ""])
    found +=[["dcall", line, name, function] for name, line, function in calls_by_function(tree)]
    return found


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


#: Where the facts of files already parsed are kept, one file per version of this parser (`cache_path`),
#: keyed on each file's bytes, so a check that asks again parses only what changed.
CACHE_FOLDER = Path(__file__).resolve().parents[1] / ".se" / ".runtime" / "python-syntax"
#: Past this many answers the cache keeps only the files of the run that grew it.
CACHE_LIMIT = 5000


def cache_path() -> Path:
    """The cache of this parser's version: its own code and the Python that runs it."""
    digest = hashlib.sha256(Path(__file__).read_bytes() + sys.version.encode()).hexdigest()[:16]
    return CACHE_FOLDER / f"{digest}.json"


def load_cache(path: Path) -> dict[str, dict[str, object]]:
    try:
        return json.loads(path.read_text(encoding="utf-8"))
    except (OSError, ValueError):
        return {}


def save_cache(path: Path, cache: dict[str, dict[str, object]]) -> None:
    """Write `cache` whole through a part file, so a concurrent reader sees the old or the new one;
    a cache that cannot be written is only slower."""
    part = path.with_name(f"part{os.getpid()}-{path.name}")
    try:
        path.parent.mkdir(parents=True, exist_ok=True)
        part.write_text(json.dumps(cache, ensure_ascii=False), encoding="utf-8")
        os.replace(part, path)
    except OSError:
        part.unlink(missing_ok=True)


def facts(root: Path, paths: list[str], cache: dict[str, dict[str, object]] | None = None
          ) -> dict[str, dict[str, object]]:
    """Each path's facts, or why it was not read or parsed; `cache` (a file's digest -> its
    answer) answers a file parsed before and takes each new answer."""
    cache = {} if cache is None else cache
    found: dict[str, dict[str, object]] = {}
    for path in paths:
        try:
            data = (root / path).read_bytes()
        except OSError as error:
            found[path] = {"error": f"{type(error).__name__}: {error}"}
            continue
        key = hashlib.sha256(path.encode() + b"\0" + data).hexdigest()
        if key not in cache:
            try:
                text = data.decode("utf-8").replace("\r\n", "\n").replace("\r", "\n")  # as read_text reads it
                # The file's name alone: a SyntaxError names it as Linux's Python does on every host,
                # where Windows' would keep a path whose separator is `/`.
                cache[key] = {"features": features(ast.parse(text, path.rsplit("/", 1)[-1]))}
            except (UnicodeDecodeError, SyntaxError, ValueError) as error:
                cache[key] = {"error": f"{type(error).__name__}: {error}"}
        found[path] = cache[key]
    return found


def main(argv: list[str] | None = None) -> int:
    parser = se_script.parser(prog="python_syntax.py", description=__doc__.split("\n\n")[0])
    parser.add_argument("--root", type=Path, default=Path.cwd(), help="the folder the paths are relative to")
    args = parser.parse_args(argv)
    # The Go caller speaks UTF-8; Windows' console default (cp1252) cannot carry every source character.
    for stream in (sys.stdin, sys.stdout):
        if hasattr(stream, "reconfigure"):  # a text stream a caller hands in is already decoded
            stream.reconfigure(encoding="utf-8")
    paths = [line for line in sys.stdin.read().splitlines() if line.strip()]
    path = cache_path()
    cache = load_cache(path)
    known = len(cache)
    found = facts(args.root, paths, cache)
    if len(cache) != known:
        used = {id(answer) for answer in found.values()}
        save_cache(path, cache if len(cache) <= CACHE_LIMIT else
                   {key: answer for key, answer in cache.items() if id(answer) in used})
    json.dump({"files": found}, sys.stdout, ensure_ascii=False)
    return 0


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
