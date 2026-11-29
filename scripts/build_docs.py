#!/usr/bin/env -S uv run python
# se:template se/python-script 1.0.0
"""Build se's documentation, one HTML file, from `docs.md` with the obs module.

docs/documentation.md "Documentation" owns what this builds and where it is published. Exit code 0:
built without a warning; 1: the build failed or obs warned (each warning is printed); 2: setup error.
"""

from __future__ import annotations

import argparse
import json
import os
import re
import shutil
import subprocess
import tempfile
import time
import sys
import tomllib
from collections.abc import Callable
from pathlib import Path

import process_door
import rule_book
import se_modules
import shell_door
import se_script

ROOT = Path(__file__).resolve().parents[1]
MANIFEST = ROOT / "docs.md"
MODULES = ROOT / "scripts" / "se_modules.py"
# The rule book's place in the manifest's folder; the build shows it as one table of its rules.
BOOK = Path("src", "skills", "work-model", "references", "rules.md")
# obs's core configuration for this build. Its lints run at obs's defaults; every obs warning,
# long paragraphs, broken links and missing notes included, fails the build.
CORE_CONFIG = {
    "input": {"manifestFilename": MANIFEST.name, "projectConfigFilename": "cfg.json"},
    "execution": {"commandTimeoutSeconds": 15},
}


# The obs module's directory, already at its pin: obs_dir returns it without syncing again (the
# suite's `obs` fixture sets it once it has synced, so a test's builds run no git).
OBS_VARIABLE = "SE_OBS_DIR"


def obs_dir() -> Path:
    """Bring the obs module to its pin in se.toml and return the directory it is used from."""
    if os.environ.get(OBS_VARIABLE):
        return Path(os.environ[OBS_VARIABLE])
    # obs and its adapter with its own components, each at its pin and lock (locked_components).
    for command in (["sync", "obs", ADAPTER], ["path", "obs"]):
        result = process_door.run([sys.executable, str(MODULES), *command], cwd=ROOT,
                                capture_output=True, text=True)
        if result.returncode:
            print(f"se_modules.py {' '.join(command)} failed:\n{result.stderr}{result.stdout}", file=sys.stderr)
            sys.exit(2)
    return Path(result.stdout.strip().splitlines()[-1])


#: SE's own folder for the components obs installs for it, as SE's start uses it (components/start
#: ObsFolder): one machine folder shared with another SE or project that locks other releases had
#: each reinstall the other's (SE#1991). The machine's OBS_LOCAL_FOLDER wins.
OBS_FOLDER = ROOT / ".se" / "obs-local"


def child_environment() -> dict[str, str]:
    """Run obs in its own synced project environment, not the caller's uv project context, with SE's
    own obs folder (``OBS_FOLDER``) where the machine names none."""
    environment = dict(os.environ)
    if not environment.get("OBS_LOCAL_FOLDER"):
        environment["OBS_LOCAL_FOLDER"] = str(OBS_FOLDER)
    for name in ("VIRTUAL_ENV", "UV_PROJECT_ENVIRONMENT", "UV_NO_SYNC", "UV_NO_PROJECT", "UV_PROJECT",
                 "UV_WORKING_DIR", "UV_ISOLATED", "UV_ENV_FILE"):
        environment.pop(name, None)
    if environment.pop("UV_NATIVE_TLS", None):
        environment.setdefault("UV_SYSTEM_CERTS", "1")
    return environment


#: obs's Python by obs folder, as ``obs_document_command`` read it once per process.
_PYTHON: dict[Path, str] = {}


def obs_document_command(obs: Path) -> list[str]:
    """obs-document as obs's own environment's Python runs it, that environment synced first by ``uv
    run``. Not ``uv run obs-document``: uv sets VIRTUAL_ENV for it, obs passes its environment on to
    the adapter's own ``uv run``, and uv warns there that the two environments differ."""
    if obs not in _PYTHON:
        result = process_door.run(["uv", "run", "--quiet", "--project", str(obs), "python", "-c",
                                 "import sys; print(sys.executable)"],
                                cwd=ROOT, capture_output=True, text=True, env=child_environment())
        said = result.stdout.strip().splitlines()
        if result.returncode or not said:
            return ["uv", "run", "--quiet", "--project", str(obs), "obs-document"]  # fails as obs says
        _PYTHON[obs] = said[-1]
    return [_PYTHON[obs], "-m", "obs.document"]


#: What an obs build may print that names no note to fix, so it fails no build: obs-html cannot
#: name the commit it was installed at, as it reads it only from obs's own tree (its
#: src/obs_html/render.py `_editable_source_commit`), and SE builds from a copy without Git.
KNOWN_WARNINGS = ("generation provenance: cannot resolve the generator commit",)


def obs_warnings(output: str, allowed: tuple[str, ...] = ()) -> list[str]:
    """The lines of ``output`` that warn, except those ``KNOWN_WARNINGS`` or ``allowed`` names."""
    return [line for line in output.splitlines()
            if "warning" in line.casefold() and not any(known in line for known in (*KNOWN_WARNINGS, *allowed))]


#: The warnings a build of text it quotes rather than authors passes as ``allowed``: a retro's deck,
#: which quotes the committed retro doc that the public check already passed. obs's long-paragraph lint
#: (its input-model, Long paragraphs), which never changes the Document, and obs-html's provenance
#: finding of an absolute path (its architecture.md, Provenance check), there a path a field report
#: names; a timestamp (the deck writes times as `22 Nov 20:16`), a session id or a local term still warns.
QUOTED = (": long paragraph (", "carries provenance (absolute-path)")


def obs_document(obs: Path, arguments: list[str], tool: str, adapter: bool = True,
                 renamed: tuple[Path, Path] | None = None, allowed: tuple[str, ...] = ()) -> int:
    """Run obs-document with ``arguments`` through the adapter component ``ADAPTER``, installed first
    where it is missing (``ready_adapter``; without it, unless ``adapter``: a parse into ``--document``
    only); 1 on a failure or any warning, and where no ``ADAPTER`` can be installed, naming
    ``ADAPTER_REMEDY``.

    Each warning is printed to stderr under ``tool``'s name; scripts/deck.py shares this run. With
    ``renamed`` (a copy's folder, its source's folder), obs's output names the source's files. A
    warning ``allowed`` names (such as ``QUOTED``) fails nothing and is not printed.
    """
    if adapter:
        found, refusal = ready_adapter(obs)
        if found is None:
            print(f"{tool}: {refusal}", file=sys.stderr)
            return 1
    result = process_door.run(
        [*obs_document_command(obs), *(["--adapter", ADAPTER] if adapter else []), *arguments],
        cwd=ROOT, capture_output=True, text=True, env=child_environment(),
    )
    output = result.stdout + result.stderr
    if renamed:
        output = output.replace(str(renamed[0]), str(renamed[1]))
    warnings = obs_warnings(output, allowed)
    for line in warnings:
        print(line, file=sys.stderr)
    if result.returncode:
        print(f"{tool}: obs-document failed with exit code {result.returncode}:\n{output}", file=sys.stderr)
        return 1
    if warnings:
        print(f"{tool}: {len(warnings)} obs warning(s); fix the notes named above", file=sys.stderr)
        return 1
    return 0


# The adapter component every build here runs through, docs, decks and the Timeline (obs's
# spec/design_input/components.md, Choosing), and the command that installs it; obs builds with
# no other, so a build installs it where it is missing.
ADAPTER = "obs-html"
ADAPTER_REMEDY = f"obs-components install {ADAPTER}"
ADAPTER_INSTALL = tuple(ADAPTER_REMEDY.split())


def locked_components(lock: dict[str, tuple[str, str]], manifest: Callable[[str], str | None],
                      name: str = ADAPTER) -> list[tuple[str, str]]:
    """``name`` and the components it requires, its se.toml's ``[components]`` but the optional ones and
    theirs in turn, each at the version se.lock locks, requirements first: the set an install takes,
    so a build never runs on a release SE's lock has not taken (docs/modules.md "Lock-only installs").
    ``manifest`` answers a component's se.toml text, None where it has none. Raises ``ValueError``
    naming the component se.lock locks no release of."""
    order: list[tuple[str, str]] = []

    def visit(component: str, chain: tuple[str, ...]) -> None:
        if component in (seen for seen, _ in order) or component in chain:
            return
        text = manifest(component)
        table = tomllib.loads(text).get("components", {}) if text else {}
        for required, entry in table.items():
            if not (isinstance(entry, dict) and entry.get("optional") is True):
                visit(required.lower(), (*chain, component))
        if component not in lock:
            raise ValueError(f"se.lock locks no release of {' -> '.join((*chain, component))}: run "
                             f"se_modules.py sync and commit se.lock")
        order.append((component, lock[component][0]))

    visit(name, ())
    return order


def lock_set() -> list[tuple[str, str]]:
    """``locked_components`` of SE's own lock and clones (``.se/modules/<name>/se.toml``)."""
    def manifest(name: str) -> str | None:
        path = ROOT / ".se" / "modules" / name / "se.toml"
        return path.read_text(encoding="utf-8") if path.is_file() else None

    return locked_components(se_modules.read_lock(ROOT), manifest)


def installed_adapter(obs: Path) -> tuple[dict | None, str]:
    """``ADAPTER`` as obs finds it among the machine's installed components: its manifest with the
    folder its commands run from (``folder``), the components it requires that are not installed
    (``missing``, such as its default style) and the version of each installed component
    (``versions``), and ""; or None and obs's refusal, which names ``ADAPTER_REMEDY``."""
    code = ("import json; from obs.adapter import adapter_location, load_adapter; "
            "from obs.components import installed, requirements; "
            f"folder = adapter_location({ADAPTER!r}).folder; "
            f"print(json.dumps({{**load_adapter({ADAPTER!r}), 'folder': str(folder), "
            f"'missing': sorted(set(requirements(folder, {ADAPTER!r})) - set(installed())), "
            "'versions': {name: entry.get('version', '') for name, entry in installed().items()}}))")
    result = process_door.run(["uv", "run", "--quiet", "--project", str(obs), "python", "-c", code],
                            cwd=ROOT, capture_output=True, text=True, env=child_environment())
    said = result.stdout.strip().splitlines()
    if result.returncode or not said:
        refusal = (result.stderr.strip().splitlines() or [f"exit code {result.returncode}"])[-1]
        return None, refusal
    return json.loads(said[-1]), ""


#: The seconds ``install_adapter`` waits before each retry of an install github.com refused: its
#: rate limits on listing an owner's repositories lift within a minute.
INSTALL_WAITS = (20, 60)
#: An HTTP answer obs warns of when github.com refuses to list its components' repositories.
REFUSED = re.compile(r"\bHTTP (403|429)\b")
sleep = time.sleep


def install_adapter(obs: Path, components: list[tuple[str, str]] | None = None) -> tuple[int, str]:
    """Install ``components`` from ``obs`` in their order, each at its version
    (``obs-components install <name> <version>``), default ``lock_set``: ``ADAPTER`` with the
    components it requires at the versions se.lock locks. Its exit code and the last line obs said,
    stopping at the first install that fails; a se.lock that locks one of them not is exit code 1."""
    try:
        components = lock_set() if components is None else components
    except ValueError as error:
        return 1, str(error)
    code, last = 0, "nothing to install"
    for name, version in components:
        code, last = install_one(obs, ["obs-components", "install", name, version])
        if code:
            break
    return code, last


def install_one(obs: Path, command: list[str]) -> tuple[int, str]:
    """Run one obs-components ``command`` from ``obs``: its exit code and the last line it said. Where
    obs warned that github.com refused it (HTTP 403 or 429, a rate limit), it is tried again after
    each of ``INSTALL_WAITS``; a lasting refusal's last line names that HTTP answer."""
    for attempt, wait in enumerate((*INSTALL_WAITS, None), start=1):
        result = process_door.run(["uv", "run", "--quiet", "--project", str(obs), *command], cwd=ROOT,
                                  capture_output=True, text=True, env=child_environment())
        said = (result.stdout + result.stderr).strip().splitlines()
        last = said[-1] if said else f"exit code {result.returncode}"
        refused = [line.strip() for line in said if REFUSED.search(line)]
        if result.returncode == 0 or not refused:
            return result.returncode, last
        if not REFUSED.search(last):
            last = f"{last}; github.com refused it: {refused[-1]}"
        if wait is None:
            return result.returncode, last
        print(f"build_docs: `{' '.join(command)}` failed, github.com refused it ({refused[-1]}); trying again "
              f"in {wait} s (attempt {attempt + 1} of {len(INSTALL_WAITS) + 1})", file=sys.stderr)
        sleep(wait)
    raise AssertionError("unreachable: the last attempt returns")


#: The adapters ``ready_adapter`` found in this process, by obs folder: a build asks obs once.
_READY: dict[Path, dict] = {}


def ready_adapter(obs: Path) -> tuple[dict | None, str]:
    """``ADAPTER`` with every component it requires, as obs finds them, installed first
    (``ADAPTER_REMEDY``) where one is missing: its manifest with ``folder``, and ""; or None and why,
    naming the command and obs's refusal, before any build."""
    if obs in _READY:
        return _READY[obs], ""
    adapter, refusal = installed_adapter(obs)
    try:
        locked = lock_set()
    except ValueError as error:
        return None, str(error)
    if adapter is None or adapter.get("missing") or off_lock(adapter, locked):
        _, said = install_adapter(obs, locked)
        before = adapter
        adapter, refusal = installed_adapter(obs)
        if adapter is None:
            return None, (f"obs finds no adapter component {ADAPTER} ({refusal}), and `{ADAPTER_REMEDY}` "
                          f"from {obs} installed none ({said}). "
                          "Install it there, where obs's remotes reach a repository that offers it")
        if moved := off_lock(adapter, locked):
            return None, (f"obs finds {', '.join(moved)} after `obs-components install` of the versions se.lock "
                          f"locks from {obs} ({said}). Run it there, where obs's remotes reach those releases")
        if adapter.get("missing"):
            missing = adapter["missing"]
            commands = ", ".join(f"`obs-components install {name}`" for name in missing)
            return None, (f"obs finds {ADAPTER} without the components it requires, {', '.join(missing)}, "
                          f"and `{ADAPTER_REMEDY}` from {obs} installed none ({said}). Run {commands} there, "
                          "where obs's remotes reach a repository that offers it")
        if before is None:
            print(f"build_docs: installed obs's adapter component {ADAPTER} at {adapter['folder']}", file=sys.stderr)
        elif moved := off_lock(before, locked):
            print(f"build_docs: installed the versions se.lock locks in place of {', '.join(moved)}", file=sys.stderr)
        else:
            print(f"build_docs: installed the components {ADAPTER} requires, {', '.join(before['missing'])}",
                  file=sys.stderr)
    _READY[obs] = adapter
    return adapter, ""


def off_lock(adapter: dict, locked: list[tuple[str, str]]) -> list[str]:
    """Each locked component the machine holds at another version than se.lock's, as
    ``<name> <installed> (locked <version>)``; one not installed is ``missing``'s."""
    versions = adapter.get("versions", {})
    return [f"{name} {versions[name]} (locked {version})" for name, version in locked
            if name in versions and versions[name] != version]


def install_html(obs: Path) -> int:
    """Install ``ADAPTER`` where it is missing (``ready_adapter``): 0 once obs finds it, saying where; 1
    where none can be installed, naming the command."""
    adapter, refusal = ready_adapter(obs)
    if adapter is None:
        print(f"build_docs: {refusal}", file=sys.stderr)
        return 1
    print(f"build_docs: obs builds with {ADAPTER} at {adapter['folder']}")
    return 0


def _inside(path: Path, folder: Path) -> bool:
    return path == folder or folder in path.parents


def build(source: Path, destination: Path, document: Path | None = None) -> int:
    """Build the manifest ``source`` into ``destination`` from a copy of its folder (``reading_copy``),
    and, with ``document``, write there the obs Document the page was built from."""
    source, destination = source.resolve(), destination.resolve()
    folder = source.parent
    if _inside(destination, folder):
        print(f"build_docs: --destination {destination} is inside the manifest's folder {folder}: the page "
              f"would become a file of the notes it is built from. Name a --destination outside {folder}.",
              file=sys.stderr)
        return 2
    obs = obs_dir()
    with tempfile.TemporaryDirectory() as scratch:
        vault = reading_copy(folder, Path(scratch) / folder.name)
        try:
            rule_table(vault)
        except FileExistsError as error:
            print(f"build_docs: {error}", file=sys.stderr)
            return 1
        if runme(vault, folder):
            return 2
        config = Path(scratch) / "obs-config.json"
        config.write_text(json.dumps(CORE_CONFIG), encoding="utf-8", newline="\n")
        written = ["--document", str(document.resolve())] if document else []
        code = obs_document(obs, ["--config", str(config), "--source", str(vault / source.name), *written,
                                  "--destination", str(destination), "--execute-commands"], "build_docs",
                            renamed=(vault, folder))
    if code == 0:
        print(f"build_docs: built {destination}")
    return code


def runme(vault: Path, folder: Path) -> int:
    """Run ``sh RUNME.sh --help`` once in the copy's root, where it holds a RUNME.sh, so what RUNME
    installs lands in the home and in the copy before obs, and the command fence's run of it there
    only hands ``--help`` on, within obs's command timeout. Its stdout is discarded, its stderr passed
    on with the copy's folder named as ``folder``; no timeout. 1 where it fails, else 0."""
    if not (vault / "RUNME.sh").is_file():
        return 0
    result = shell_door.run(["sh", "RUNME.sh", "--help"], cwd=vault, stdout=subprocess.DEVNULL,
                            stderr=subprocess.PIPE, text=True, env=child_environment())
    if result.stderr:
        print(result.stderr.replace(str(vault), str(folder)), end="", file=sys.stderr)
    if result.returncode:
        print(f"build_docs: sh RUNME.sh --help in the build's copy of {folder} failed with exit code "
              f"{result.returncode}; the pinned se must be in ~/.se/bin: run bash scripts/bootstrap.sh "
              "--binary in the checkout first (docs/documentation.md \"Documentation\")", file=sys.stderr)
        return 1
    return 0


def reading_copy(folder: Path, copy: Path) -> Path:
    """Copy ``folder`` to ``copy`` as obs reads it (no dot entries, no ``__pycache__``), with no note
    asking for a verdict (``without_verdict``), and return ``copy``. Each later step of the build that
    adjusts the notes it reads adjusts this copy."""
    shutil.copytree(folder, copy, symlinks=True, ignore=shutil.ignore_patterns(".*", "__pycache__"))
    for note in copy.rglob("*.md"):
        if note.is_symlink() or not note.is_file():
            continue
        text = note.read_text(encoding="utf-8")
        changed = without_verdict(text)
        if changed != text:
            note.write_text(changed, encoding="utf-8", newline="\n")
    return copy


# A Markdown link's target: its path and its anchor.
LINK = re.compile(r"(\]\()([^)\s#]*rules\.md)#([^)\s]+)(\))")


def rule_table(vault: Path) -> None:
    """Show the copy's rule book as one table of its rules: its page and a note per rule beside it
    (``rule_book.documentation``), and every link to a rule's heading pointed at that rule's note by
    its path from the copy's root, the one form obs-html opens a note by. A vault without the book is
    left as it is; a rule note that would overwrite a file raises ``FileExistsError``, naming it."""
    book = vault / BOOK
    if not book.is_file():
        return
    shown = rule_book.documentation(book.read_text(encoding="utf-8"))
    for name in shown.notes:
        if (book.parent / name).exists():
            raise FileExistsError(f"the rule note {(BOOK.parent / name).as_posix()} would overwrite the file "
                                  "of that name beside the rule book; rename that file")
    book.write_text(shown.page, encoding="utf-8", newline="\n")
    for name, text in shown.notes.items():
        (book.parent / name).write_text(text, encoding="utf-8", newline="\n")

    def pointed(match: re.Match) -> str:
        rule = shown.anchors.get(match[3])
        if rule is None:
            return match[0]
        return f"{match[1]}{(BOOK.parent / f'{rule}.md').as_posix()}{match[4]}"

    for note in vault.rglob("*.md"):
        if note.is_symlink() or not note.is_file():
            continue
        text = note.read_text(encoding="utf-8")
        changed = LINK.sub(pointed, text)
        if changed != text:
            note.write_text(changed, encoding="utf-8", newline="\n")


def without_verdict(text: str) -> str:
    """A note's ``text`` whose frontmatter asks for no verdict: the ``bless`` key leaves its ``obs`` mapping,
    an ``obs`` mapping left empty leaves the frontmatter, and a frontmatter left empty leaves the note.

    By text, with the standard library alone (the docs workflow's ``python3`` has no YAML), as
    scripts/deck.py edits a manifest's frontmatter; everything else stays as it is."""
    lines = text.split("\n")
    if lines[0].rstrip("\r").strip() != "---":
        return text
    end = next((n for n in range(1, len(lines)) if lines[n].rstrip("\r").strip() == "---"), None)
    if end is None:
        return text
    start = next((n for n in range(1, end) if re.match(r"obs\s*:", lines[n])), None)
    if start is None:
        return text
    head, value = lines[start].split(":", 1)
    if value.strip().startswith("{"):
        entries = _flow_entries(value.strip())
        if entries is None:
            return text
        kept = [entry for entry in entries if not re.match(r"['\"]?bless['\"]?\s*:", entry)]
        if len(kept) == len(entries):
            return text
        replaced = [f"{head}: {{{', '.join(kept)}}}"] if kept else []
        lines[start:start + 1] = replaced
        end += len(replaced) - 1
    elif not value.strip():
        block = start + 1
        while block < end and (not lines[block].strip() or lines[block][:1] in (" ", "\t")):
            block += 1
        children = list(range(start + 1, block))
        bless = next((n for n in children if re.match(r"\s+['\"]?bless['\"]?\s*:", lines[n])), None)
        if bless is None:
            return text
        indent = len(lines[bless]) - len(lines[bless].lstrip())
        stop = bless + 1
        while stop < block and (not lines[stop].strip() or len(lines[stop]) - len(lines[stop].lstrip()) > indent):
            stop += 1
        del lines[bless:stop]
        block -= stop - bless
        end -= stop - bless
        if not any(lines[n].strip() for n in range(start + 1, block)):
            del lines[start:block]
            end -= block - start
    else:
        return text
    if not any(lines[n].strip() for n in range(1, end)):
        del lines[:end + 1]
    return "\n".join(lines)


def _flow_entries(value: str) -> list[str] | None:
    """The top-level entries of a YAML flow mapping ``{a: 1, b: {c: 2}}``; ``None`` where it is not one
    this reader splits (unbalanced, or text after its closing brace)."""
    depth, quote, entries, current = 0, "", [], ""
    for index, character in enumerate(value):
        if quote:
            current += character
            if character == quote:
                quote = ""
            continue
        if character in "'\"":
            quote = character
        elif character in "{[":
            depth += 1
            if depth == 1:
                continue
        elif character in "}]":
            depth -= 1
            if depth == 0:
                if value[index + 1:].strip() and not value[index + 1:].strip().startswith("#"):
                    return None
                entries.append(current.strip())
                return [entry for entry in entries if entry]
        elif character == "," and depth == 1:
            entries.append(current.strip())
            current = ""
            continue
        current += character
    return None


def main(argv: list[str] | None = None) -> int:
    parser = se_script.parser(description=__doc__.splitlines()[0])
    parser.add_argument("--source", type=Path, default=MANIFEST,
                        help="the manifest note to build (default: docs.md); its folder is the vault")
    parser.add_argument("--destination", type=Path,
                        help="the HTML file to write, outside the vault")
    parser.add_argument("--document", type=Path,
                        help="also write the obs Document the page was built from to this JSON file")
    parser.add_argument("--install-html", action="store_true",
                        help="install obs's adapter component obs-html with the components it requires, its default style "
                             "among them, where one is missing (obs-components install obs-html), and stop")
    arguments = parser.parse_args(argv)
    if arguments.install_html:
        return install_html(obs_dir())
    if arguments.destination is None:
        parser.error("--destination is required, unless --install-html")
    return build(arguments.source, arguments.destination, arguments.document)


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
