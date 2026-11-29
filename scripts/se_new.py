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
# from the code templates `software` and `software-<kind>` (templates/software.md), and its settings
# applied through SE's GitHub door from the `.github/settings.toml` the template writes; run again,
# it changes nothing and names each file it lacks and each setting GitHub holds differently.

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
#: Where a repository records the GitHub settings the template gives it.
SETTINGS = ".github/settings.toml"
FULL_NAME = re.compile(r"(?P<owner>[A-Za-z0-9][A-Za-z0-9-]*)/(?P<name>[a-z][a-z0-9-]*)")
#: The labels GitHub lists on one page; a repository's labels are read page by page.
LABEL_PAGE = 100
#: Where the owner changes what the GitHub door cannot reach, by settings table.
OWNER_PLACE = {"actions": "Settings, Actions, General, Workflow permissions"}


class DoorRefused(Exception):
    """GitHub, or the way to it, refused one call: its reason as the door said it."""


def github_door(root: Path):
    """SE's GitHub door as the Api `repo` calls: work_tickets.py's REST call through `gh api`."""
    work_tickets = _sibling("work_tickets")

    def api(method: str, path: str, data: dict | None = None) -> object:
        try:
            return work_tickets.rest_call(root, method, path, data, None)
        except work_tickets.QueueError as error:
            raise DoorRefused(str(error)) from None
    return api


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


def settings_of(files: dict[str, str]) -> dict:
    """The GitHub settings the repository's files record, SETTINGS read as TOML."""
    import tomllib
    return tomllib.loads(files[SETTINGS])


def _differs(lines: list[str], what: str, found: object, wanted: object, applied: bool) -> None:
    lines.append(f"set {what} to {wanted!r} (it was {found!r})" if applied
                 else f"differs: {what} is {found!r}, the template says {wanted!r}")


def apply_settings(api, full: str, settings: dict, apply: bool) -> tuple[list[str], list[str]]:
    """Compare the GitHub settings of `full` with `settings`, and where `apply` change each one that
    differs: (each line said, each owner's step for a setting the door could not reach)."""
    from urllib.parse import quote

    lines: list[str] = []
    steps: list[str] = []
    found = api("GET", f"repos/{full}", None)
    wanted = settings.get("repository", {})
    changes = {key: value for key, value in wanted.items() if found.get(key) != value}
    for key, value in changes.items():
        _differs(lines, f"repository {key}", found.get(key), value, apply)
    if apply and changes:
        api("PATCH", f"repos/{full}", changes)

    labels: dict[str, dict] = {}
    page = 1
    while True:
        chunk = api("GET", f"repos/{full}/labels?per_page={LABEL_PAGE}&page={page}", None) or []
        labels.update((label["name"], label) for label in chunk)
        if len(chunk) < LABEL_PAGE:
            break
        page += 1
    for label, wanted_label in settings.get("labels", {}).items():
        want = {"color": wanted_label["color"], "description": wanted_label["description"]}
        have = labels.get(label)
        if have is None:
            lines.append(f"created label {label}" if apply else f"differs: label {label} is missing")
            if apply:
                api("POST", f"repos/{full}/labels", {"name": label, **want})
            continue
        if {key: have.get(key) or "" for key in want} != want:
            _differs(lines, f"label {label}", {key: have.get(key) or "" for key in want}, want, apply)
            if apply:
                api("PATCH", f"repos/{full}/labels/{quote(label, safe='')}", want)

    rule = settings.get("ruleset")
    if rule:
        body = {"name": rule["name"], "target": "branch", "enforcement": "active",
                "conditions": {"ref_name": {"include": [f"refs/heads/{rule['branch']}"], "exclude": []}},
                "rules": [*({"type": kind} for kind in rule["rules"]),
                          {"type": "required_status_checks", "parameters": {
                              "strict_required_status_checks_policy": False,
                              "required_status_checks": [{"context": check} for check in rule["required_checks"]]}}]}
        rulesets = [r for r in api("GET", f"repos/{full}/rulesets", None) or [] if r.get("name") == rule["name"]]
        if not rulesets:
            lines.append(f"created ruleset {rule['name']}" if apply else f"differs: ruleset {rule['name']} is missing")
            if apply:
                api("POST", f"repos/{full}/rulesets", body)
        else:
            have = api("GET", f"repos/{full}/rulesets/{rulesets[0]['id']}", None)
            kinds = sorted(r["type"] for r in have.get("rules", []) if r["type"] != "required_status_checks")
            checks = sorted(c["context"] for r in have.get("rules", []) if r["type"] == "required_status_checks"
                            for c in r.get("parameters", {}).get("required_status_checks", []))
            branches = have.get("conditions", {}).get("ref_name", {}).get("include", [])
            shape = {"rules": kinds, "required_checks": checks, "branches": branches}
            want = {"rules": sorted(rule["rules"]), "required_checks": sorted(rule["required_checks"]),
                    "branches": [f"refs/heads/{rule['branch']}"]}
            if shape != want:
                _differs(lines, f"ruleset {rule['name']}", shape, want, apply)
                if apply:
                    api("PUT", f"repos/{full}/rulesets/{rulesets[0]['id']}", body)

    wanted = settings.get("actions", {})
    if wanted:
        path = f"repos/{full}/actions/permissions/workflow"
        try:
            have = api("GET", path, None)
            changes = {key: value for key, value in wanted.items() if have.get(key) != value}
            for key, value in changes.items():
                _differs(lines, f"actions {key}", have.get(key), value, apply)
            if apply and changes:
                api("PUT", path, wanted)
        except DoorRefused as error:
            asked = ", ".join(f"{key} = {value!r}" for key, value in wanted.items())
            steps.append(f"Owner's step: in {full}'s {OWNER_PLACE['actions']}, set {asked}: the GitHub door "
                         f"cannot reach it ({error})")
    return lines, steps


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
    apply its settings, or, where its main exists, change nothing and name each file it lacks and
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
    api = api or github_door(se_root)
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
            recorded = clone / SETTINGS
            if recorded.is_file() and recorded.read_text(encoding="utf-8") != files[SETTINGS]:
                lines.append(f"differs: {SETTINGS} on main is not the template's")
    changed, steps = apply_settings(api, full, settings_of(files), apply=not head)
    lines += changed
    if head and not any(line.startswith("differs:") for line in lines):
        lines.insert(0, f"se new repo: {full} is set up: every file and setting is the template's; nothing changed")
    differs = any(line.startswith("differs:") for line in lines)
    return lines + steps, 1 if differs else 0
