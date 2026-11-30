# se:template se/python-module 1.0.0
"""`se new app <name> --path <dir>`: a new application on kern, from kern's template at SE's kern pin;
`se new repo <owner>/<name> --kind <kind>`: an existing, empty GitHub repository filled from the
code templates `software` and `software-<kind>`, with its settings (below `create`).

The design is docs/go-core.md "A bare application, and `se new app`"; docs/applications.md "New application" owns
what the command does. The template comes from the clone of kern se.toml [components.kern] pins
(scripts/se_modules.py `kern_dir`), at its tag `v<version>`. The application pins the kern SE pins:
its go.mod requires kern at that version as Go spells it (`se_modules.go_version`, `+incompatible`
above major 1) and replaces the module by `./.se/modules/kern`, its se.lock locks the commit SE's
se.lock locks, and SE's clone at that commit is copied there, ignored, so the application builds
before it has an origin; `se_modules.py sync kern` keeps it there afterwards.
"""

from __future__ import annotations

import io
import re
import sys
import tarfile
import tempfile
from pathlib import Path, PurePosixPath

import git_door
import se_script

SE_ROOT = Path(__file__).resolve().parents[1]
NAME_RE = re.compile(r"[a-z][a-z0-9-]*")
# The template names its application `app`: every word `app` in a path or a text file is the name,
# except in the command's own name, `se new app`.
TEMPLATE_NAME = re.compile(r"(?<!se new )\bapp\b")
# The generic installer every application has (des-016): executable wherever it is unpacked, even
# where the archive lost its mode.
RUNME = "RUNME.sh"
TEMPLATE_IDENTITY = 'identity = "<name> <name>"'
# The application's pin of kern in se.toml: se 6 lists it under [components], found by its name, so
# a template that still writes [modules.kern] with its url gets [components.kern] with its go alone.
KERN_TABLE = "[components.kern]"
TEMPLATE_KERN_TABLE = re.compile(r"(?m)^\[modules\.kern\][ \t]*\n(?:url[ \t]*=.*\n)?")
# go.mod's replace of kern, with the comment lines above it, as the template writes it: the one
# replace of the template, by kern's source one folder up.
KERN_REPLACE = re.compile(r"(?m)(?:^//.*\n)*^replace (?P<module>\S+) => \.\./?[ \t]*\n?")
# go.mod's require of kern, whose version the application gets as the pin.
KERN_REQUIRE = re.compile(r"(?m)^(?P<lead>(?:require[ \t]+|[ \t]+)(?P<path>kern(?:/v\d+)?)[ \t]+)v\S+")
# The folder of kern's repository that is the application.
TEMPLATE = "template"
# Where the application's kern is: its clone at the pin (se_modules.py `kern_dir`), which git ignores.
KERN_PLACE = ".se/modules/kern"
IGNORED = ".se/modules/"


def app_replace(match: re.Match) -> str:
    """The application's replace of kern's module, by its clone at the pin."""
    module = match["module"]
    return (f"// kern at the version required above, in its clone that `se_modules.py sync kern` places\n"
            f"// there (se.toml [components.kern]).\nreplace {module} => ./{KERN_PLACE}\n")


class NewError(Exception):
    """A refusal that names its remedy."""


_sibling = se_script.loader(__file__)


def _git(cwd: Path, *args: str, env: dict[str, str] | None = None, binary: bool = False):
    done = git_door.run(*args, cwd=cwd, env=env, binary=True)
    if done.returncode != 0:
        raise NewError(f"git {' '.join(args)} failed in {cwd}: {done.stderr.decode(errors='replace').strip()}")
    return done.stdout if binary else done.stdout.decode().strip()


def _has_ref(root: Path, ref: str) -> bool:
    return git_door.run("rev-parse", "-q", "--verify", f"{ref}^{{commit}}", cwd=root).returncode == 0


def source_ref(kern: Path, tag: str) -> str:
    """The ref kern's template is read at in the pinned clone `kern`: the pin's tag, fetched from
    its origin where the clone lacks it."""
    if not _has_ref(kern, f"refs/tags/{tag}"):
        git_door.run("fetch", "-q", "origin", f"refs/tags/{tag}:refs/tags/{tag}", cwd=kern, no_prompt=True)
    if not _has_ref(kern, f"refs/tags/{tag}"):
        raise NewError(f"kern's clone {kern} has no tag {tag}: run uv run python scripts/se_modules.py "
                       "sync kern, or release kern at the version components/go.mod requires")
    return f"refs/tags/{tag}"


def unpack(kern: Path, ref: str, path: Path, name: str) -> None:
    """kern's template at `ref` of the clone `kern` into `path`, the name filled in: the template
    alone, none of kern's own source."""
    archive = _git(kern, "archive", "--format=tar", ref, TEMPLATE, binary=True)
    with tarfile.open(fileobj=io.BytesIO(archive)) as tar:
        for member in tar.getmembers():
            parts = PurePosixPath(member.name).parts
            if not member.isfile() or parts[0] != TEMPLATE:
                continue
            relative = [TEMPLATE_NAME.sub(name, part) for part in parts[1:]]
            data = tar.extractfile(member).read()
            try:
                data = TEMPLATE_NAME.sub(name, data.decode("utf-8")).encode("utf-8")
            except UnicodeDecodeError:
                pass
            target = path.joinpath(*relative)
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_bytes(data)
            if member.mode & 0o111 or relative[-1:] == [RUNME]:
                target.chmod(0o755)


def kern_lock(se_root: Path, version: str, kern: Path, ref: str) -> str:
    """The commit SE's se.lock locks for kern `version`, the commit of the tag `ref` in the clone
    `kern`; refused, naming the sync, where the lock is missing, off the pin or off the tag."""
    modules = _sibling("se_modules")
    try:
        locked = modules.read_lock(se_root).get(modules.KERN)
    except modules.ModuleError as error:
        raise NewError(str(error)) from error
    sync = f"run uv run python scripts/se_modules.py sync kern in {se_root}"
    if locked is None or locked[0] != version:
        found = f"locks kern {locked[0]}" if locked else "locks no kern"
        raise NewError(f"{se_root / modules.LOCK} {found}, but the pin is kern {version}: {sync}")
    tagged = _git(kern, "rev-parse", f"{ref}^{{commit}}")
    if tagged != locked[1]:
        raise NewError(f"{se_root / modules.LOCK} locks kern {version} at {locked[1][:12]}, but its tag "
                       f"{ref.removeprefix('refs/tags/')} is {tagged[:12]} in {kern}: {sync}")
    return locked[1]


def place_kern(kern: Path, commit: str, path: Path) -> None:
    """SE's clone of kern, at `commit`, into the application's `.se/modules/kern`, ignored by git:
    the application builds on it before it has an origin, and `se_modules.py sync` there later
    points its origin at kern beside the application."""
    place = path / KERN_PLACE
    place.parent.mkdir(parents=True, exist_ok=True)
    _git(place.parent, "clone", "--quiet", "--no-checkout", str(kern), str(place))
    _git(place, "-c", "advice.detachedHead=false", "checkout", "--quiet", "--detach", commit)
    ignore = path / ".gitignore"
    text = ignore.read_text(encoding="utf-8") if ignore.is_file() else ""
    if not {IGNORED, f"/{IGNORED}", ".se/", "/.se/"} & {line.strip() for line in text.splitlines()}:
        ignore.write_text(text + ("" if not text or text.endswith("\n") else "\n") + IGNORED + "\n",
                          encoding="utf-8", newline="\n")


def _fill(path: Path, old: re.Pattern | str, new, tag: str) -> None:
    text = path.read_text(encoding="utf-8")
    filled = old.sub(new, text, count=1) if isinstance(old, re.Pattern) else text.replace(old, new, 1)
    if not (old.search(text) if isinstance(old, re.Pattern) else old in text):
        what = old.pattern if isinstance(old, re.Pattern) else old
        raise NewError(f"kern's template at {tag} has no {what!r} in {path.name}: se_new.py no longer "
                       "matches the template; update the one with the other")
    path.write_text(filled, encoding="utf-8", newline="\n")


# The workflow the template's CI calls, and the action the battery calls, copied beside it once as
# the application's own plain files (scripts/se_workflows.py).
APP_WORKFLOWS = (".github/workflows/kern-battery.yml", ".github/actions/kern-at-pin/action.yml")


def write_workflows(se_root: Path, path: Path) -> None:
    """The plain copies of SE's workflows that the template's CI calls, from SE at `se_root` into
    `path`."""
    workflows = _sibling("se_workflows")
    try:
        workflows.copy(path, APP_WORKFLOWS, se_root)
    except (workflows.WorkflowError, OSError) as error:
        raise NewError(str(error)) from error


def github_owner(se_root: Path) -> str:
    """The owner of SE's home on github.com (scripts/se_home.py), the owner the new repository most
    likely shares; `<owner>` where SE's home is elsewhere or unknown."""
    found = _sibling("se_home").find(se_root)
    return found.owner if found and found.host == "github.com" else "<owner>"


def create(name: str, path: Path, se_root: Path = SE_ROOT) -> list[str]:
    """Create the application `name` in `path` and make its first commit; answers the lines to say,
    the last of them the owner's GitHub step."""
    if not NAME_RE.fullmatch(name):
        raise NewError(f"{name!r} is no application name: lower-case letters, digits and dashes, "
                       "starting with a letter")
    if path.exists() and (not path.is_dir() or any(path.iterdir())):
        raise NewError(f"{path} exists and is not empty: name a new or empty folder with --path")
    work_tickets = _sibling("work_tickets")
    identity = work_tickets.commit_identity(se_root)
    if identity is None:
        raise NewError(f"no commit identity for the application: set identity = \"Name <email>\" in "
                       f"[project] of {se_root / 'se.toml'} (docs/settings.md \"Project settings\")")
    modules = _sibling("se_modules")
    try:
        version, tag = modules.kern_pin(se_root)
    except modules.ModuleError as error:
        raise NewError(str(error)) from error
    kern = modules.kern_dir(se_root)
    ref = source_ref(kern, tag)
    commit = kern_lock(se_root, version, kern, ref)
    path.mkdir(parents=True, exist_ok=True)
    unpack(kern, ref, path, name)
    _fill(path / "go.mod", KERN_REQUIRE,
          lambda match: f"{match['lead']}{modules.go_version(version, match['path'])}", tag)
    _fill(path / "go.mod", KERN_REPLACE, app_replace, tag)
    _fill(path / "se.toml", TEMPLATE_IDENTITY, f'identity = "{identity[0]} <{identity[1]}>"', tag)
    if KERN_TABLE not in (path / "se.toml").read_text(encoding="utf-8"):
        _fill(path / "se.toml", TEMPLATE_KERN_TABLE, KERN_TABLE + "\n", tag)
    (path / modules.LOCK).write_text(modules.lock_text({modules.KERN: (version, commit)}),
                                     encoding="utf-8", newline="\n")
    write_workflows(se_root, path)
    place_kern(kern, commit, path)
    _git(path, "init", "-q", "-b", "main")
    failed = git_door.set_identity(path, identity[:2])
    if failed is not None:
        raise NewError(f"git config {failed.args[-2]} failed in {path}: {failed.stderr.strip()}")
    _git(path, "add", "-A")
    _git(path, "commit", "-q", "-m", f"Start {name}, a bare application on kern {version}",
         env=git_door.identity_environment(identity[:2]))
    first = _git(path, "rev-parse", "--short=12", "HEAD")
    owner = github_owner(se_root)
    return [
        f"se new app: {name} created in {path} from kern's template at {tag} ({commit[:12]}), "
        f"first commit {first}",
        f"kern {version} placed in {path / KERN_PLACE}, which git ignores; run "
        f"{se_script.command_line('<se>/scripts/se_modules.py', 'sync kern')} there to keep it at the pin",
        f"Owner's step: create the GitHub repository {owner}/{name}, empty, with a ruleset on main "
        f"that requires the check \"check / battery\", then run: git -C {path} remote add origin "
        f"https://github.com/{owner}/{name}.git && git -C {path} push -u origin main",
    ]


# `se new repo` (docs/applications.md "New repository"): an existing, empty GitHub repository filled
# from the code templates `software` and `software-<kind>` (templates/software.md), and SE's GitHub
# settings applied through SE's GitHub door from SE's `fleet/settings.toml`, the settings every
# repository that works with SE needs (scripts/fleet_settings.py); run again, it changes nothing and
# names each file it lacks and each setting GitHub holds differently.

#: The kinds of repository, each with the one line its README and docs open with where the command
#: names none (`--says`).
KINDS = {
    "python-library": "Shared Python code for every project SE serves.",
    "go-library": "Shared Go code for every project SE serves.",
    "templates": "Language-neutral templates for every project SE serves.",
    "app": "An application on kern.",
}
#: The template every kind starts from; a kind adds `software-<kind>`, except an application, whose
#: own files are kern's template (`create`).
SOFTWARE = "software"
#: The files every project shares as SE's root holds them, copied from there, their one owner; the
#: issue templates are each `.md` file of ISSUE_TEMPLATES.
SHARED = ("RUNME.sh", "RUNME.ps1", "LICENSE")
ISSUE_TEMPLATES = ".github/ISSUE_TEMPLATE"
EXECUTABLE = frozenset({RUNME})
FULL_NAME = re.compile(r"(?P<owner>[A-Za-z0-9][A-Za-z0-9-]*)/(?P<name>[a-z][a-z0-9-]*)")


def github_door(root: Path, full: str):
    """SE's GitHub door as the settings code calls it: work_tickets.py's REST call through gh."""
    return _sibling("work_tickets").settings_api(root, full)


def repository_url(se_root: Path, owner: str, name: str) -> str:
    """The repository `<owner>/<name>` beside SE's origin, reached the same way (scripts/se_home.py),
    so this module names no host."""
    home = _sibling("se_home")
    origin = home.origin(se_root)
    if origin is None:
        raise NewError(f"{se_root} has no origin, so the repository {owner}/{name} cannot be reached beside it")
    suffix = ".git" if origin.rstrip("/").endswith(".git") else ""
    return home.module_url(origin.rstrip("/"), f"../../{owner}/{name}{suffix}")


def template_files(name: str, kind: str, says: str, se_root: Path) -> dict[str, str]:
    """The files the templates of `kind` scaffold for the repository `name`, by path, each checked by
    the Go engine against the template that claims it (template_door.scaffolded); refused where two
    templates write one path."""
    template_door = _sibling("template_door")
    files: dict[str, str] = {}
    for template in (SOFTWARE,) if kind == "app" else (SOFTWARE, f"{SOFTWARE}-{kind}"):
        try:
            made = template_door.scaffolded(template, ".", says, name=name, root=se_root, tree=True)
        except template_door.TemplateDoorError as error:
            raise NewError(str(error)) from error
        for path, text in made.items():
            path = PurePosixPath(path).as_posix()
            if path in files:
                raise NewError(f"the templates {SOFTWARE} and {template} both write {path}: one owns it")
            files[path] = text
    return files


def shared_files(se_root: Path) -> dict[str, str]:
    """SHARED and the issue templates, as SE's root holds them."""
    paths = [*SHARED, *(f"{ISSUE_TEMPLATES}/{p.name}" for p in sorted((se_root / ISSUE_TEMPLATES).glob("*.md")))]
    return {path: (se_root / path).read_text(encoding="utf-8") for path in paths}


def repository_files(name: str, kind: str, says: str, se_root: Path, identity: tuple[str, str]) -> dict[str, str]:
    """Every file `se new repo` writes into the empty repository `name` of `kind`, by path: the
    templates' with the commit identity filled into se.toml, then SE's shared ones. An application
    first gets kern's template (`create`), and the template `software` adds only what it lacks."""
    files = template_files(name, kind, says, se_root)
    if kind == "app":
        with tempfile.TemporaryDirectory() as folder:
            place = Path(folder) / name
            create(name, place, se_root)
            own = {p.relative_to(place).as_posix(): p.read_text(encoding="utf-8")
                   for p in sorted(place.rglob("*")) if p.is_file()
                   and p.relative_to(place).parts[0] not in (".git", ".se")}
        files = {**files, **own}
    if "se.toml" in files and TEMPLATE_IDENTITY in files["se.toml"]:
        files["se.toml"] = files["se.toml"].replace(TEMPLATE_IDENTITY, f'identity = "{identity[0]} <{identity[1]}>"', 1)
    for path, text in shared_files(se_root).items():
        files.setdefault(path, text)
    return files


#: How `se new repo` says each kind of settings line (fleet_settings.Line).
SAID = {"difference": "differs", "changed": "set", "refused": "Owner's step", "unchecked": "unchecked"}


def apply_settings(api, full: str, se_root: Path, apply: bool) -> list[str]:
    """SE's GitHub settings (fleet/settings.toml) against `full`'s, through `api`, and where `apply`
    set: each line said, a setting the door could not reach as the owner's step."""
    settings = _sibling("fleet_settings")
    try:
        lines = settings.repository_lines(api, full, settings.load(se_root), apply)
    except settings.SettingsError as error:
        raise NewError(str(error)) from error
    return [f"{SAID[line.kind]}: {line.where}" + (f": {line.text}" if line.text else "")
            for line in lines if line.kind != "same"]


def _remote_main(url: str) -> str:
    """The commit `url`'s main points at, or "" where it has none (an empty repository)."""
    done = git_door.run("ls-remote", "--heads", url, "main", no_prompt=True)
    if done.returncode != 0:
        raise NewError(f"git ls-remote {url} failed: {done.stderr.strip()}; the repository must exist "
                       "and this machine must reach it")
    return done.stdout.split()[0] if done.stdout.strip() else ""


def fill(clone: Path, files: dict[str, str], identity: tuple[str, str], message: str) -> str:
    """Write `files` into the empty clone `clone` and commit them under `identity`, after SE's public
    check of the clone passes; the commit."""
    for path, text in files.items():
        target = clone / path
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_text(text, encoding="utf-8", newline="\n")
        if PurePosixPath(path).name in EXECUTABLE:
            target.chmod(0o755)
    _git(clone, "symbolic-ref", "HEAD", "refs/heads/main")
    failed = git_door.set_identity(clone, identity)
    if failed is not None:
        raise NewError(f"git config {failed.args[-2]} failed in {clone}: {failed.stderr.strip()}")
    _git(clone, "add", "-A")
    _git(clone, "commit", "-q", "-m", message, env=git_door.identity_environment(identity))
    if _sibling("public_check").main(["--repo", str(clone)]) != 0:
        raise NewError(f"SE's public check refuses the files for {clone.name}; nothing was pushed")
    return _git(clone, "rev-parse", "HEAD")


def repo(full: str, kind: str, says: str = "", *, se_root: Path = SE_ROOT, api=None) -> tuple[list[str], int]:
    """`se new repo <owner>/<name> --kind <kind>`: fill the empty repository from the templates and
    apply SE's GitHub settings, or, where its main exists, change nothing and name each file it lacks and
    each setting GitHub holds differently. (the lines to say, the exit code: 1 where something
    differs)."""
    match = FULL_NAME.fullmatch(full)
    if not match:
        raise NewError(f"{full!r} is no repository: <owner>/<name>, the name in lower-case letters, digits "
                       "and dashes, starting with a letter")
    if kind not in KINDS:
        raise NewError(f"{kind!r} is no kind of repository: {', '.join(KINDS)}")
    owner, name = match["owner"], match["name"]
    identity = _sibling("work_tickets").commit_identity(se_root)
    if identity is None:
        raise NewError(f"no commit identity for {full}: set identity = \"Name <email>\" in [project] of "
                       f"{se_root / 'se.toml'} (docs/settings.md \"Project settings\")")
    files = repository_files(name, kind, says or KINDS[kind], se_root, identity[:2])
    api = api or github_door(se_root, full)
    url = repository_url(se_root, owner, name)
    head = _remote_main(url)
    lines: list[str] = []
    with tempfile.TemporaryDirectory() as folder:
        clone = Path(folder) / name
        _git(Path(folder), "clone", "-q", *(("--branch", "main") if head else ()), url, str(clone))
        if not head:
            commit = fill(clone, files, identity[:2], f"Start {name}, a {kind} from SE's template {SOFTWARE}")
            pushed = git_door.push(clone, ["-q", "-u", "origin", "main"])
            if pushed.returncode != 0:
                raise NewError(f"git push of {full}'s main failed: {pushed.stderr.strip()}")
            lines.append(f"se new repo: {full} filled from the templates {SOFTWARE} and "
                         f"{SOFTWARE if kind == 'app' else SOFTWARE + '-' + kind}: {len(files)} files on main "
                         f"at {commit[:12]}")
        else:
            for path in sorted(files):
                if not (clone / path).is_file():
                    lines.append(f"differs: {path} is missing on main")
    said = apply_settings(api, full, se_root, apply=not head)
    lines += [line for line in said if not line.startswith(SAID["refused"])]
    if head and not any(line.startswith("differs:") for line in lines):
        lines.insert(0, f"se new repo: {full} is set up: every file is the templates' and every "
                        "setting SE's; nothing changed")
    differs = any(line.startswith("differs:") for line in lines)
    return lines + [line for line in said if line.startswith(SAID["refused"])], 1 if differs else 0
