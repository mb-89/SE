# se:template se/python-module 1.0.0
"""The fleet's settings as SE records them, compared with the live ones and, for the GitHub settings
every repository that works with SE needs, applied to them. This docstring owns the file's format,
the check and the apply.

`fleet/settings.toml` records two kinds of settings:

- The GitHub settings of every repository that holds an `se.toml`, since working with SE means
  needing them: `[repository]`, the merge options as GitHub's REST API names them (`PATCH
  /repos/<owner>/<name>`); `[actions]`, what a workflow's token may do; `[ruleset]`, the branch
  ruleset of main; and `[labels.<name>]`, the labels SE's commands use. A value that differs by
  repository is derived from its name, never written per repository: `<name>` in a key or a value
  is the repository's name, such as the label `repo:<name>` (`for_repository`).
- The fleet's own: the scheduled tasks and the cloud environment, whose setup script names SE's
  home `<se-home>`, filled in from the checkout's origin.

Each part is read live through a door the caller hands in. `work_tickets.py settings-check`,
`work_tickets.py settings-apply` (which the workflow `repo-settings` runs) and `se new repo` hand
the GitHub door, `api(method, path, data)`, which raises `Refused`; the check also hands the
answers of the session's claude-code-remote tools `list_triggers` and `get_environment` as files.
This module holds no door, so its tests need none.

- **Which repositories:** a query, never a list (`repositories`): each one the door lists
  (`GET user/repos`) whose owner is SE's, that is not archived and that holds an `se.toml` on its
  default branch.
- **Each repository:** compared part by part (`repository_lines`); applying, each part that
  differs is written in one call. A refused read or write names each setting it held back and
  where on GitHub the owner sets it (`PLACES`), and fails the apply.
- **Unchecked:** a recorded value `"unchecked: <reason>"` is never compared: it is a setting no
  door reads, or one that may not be written down here (pub-001): names of environment variables
  only, never values. A part whose door is missing is reported unchecked, never as a difference.
- **Exit codes:** the check exits 0 whatever it finds, 1 for a difference only with `--strict`;
  the apply exits 1 where a setting could not be applied.

The comparison is pure: the recorded settings and the doors' answers in, the report's lines out.
"""
from __future__ import annotations

import tomllib
from dataclasses import dataclass
from pathlib import Path

#: Where the repository records the fleet's settings, from the checkout's root.
SETTINGS = Path("fleet") / "settings.toml"
#: The marker of a recorded value no door reads.
UNCHECKED = "unchecked"
#: The ruleset keys the check compares, in the file's order.
RULESET_KEYS = ("required_checks", "strict", "merge_methods", "linear_history",
                "block_force_push", "block_deletion")
#: The scheduled-task keys the check compares (its name finds it).
TASK_KEYS = ("schedule", "model", "target", "enabled", "prompt")
#: The environment keys the check compares.
ENVIRONMENT_KEYS = ("name", "network", "setup_script")
#: The placeholder the recorded setup script names SE's home by: the checkout's origin fills it in
#: (scripts/se_home.py), so the file names no host, owner or repository.
HOME = "<se-home>"
#: The targets a scheduled task fires into, as the file names them.
TARGETS = ("persistent session", "new session")
#: The GitHub settings every repository that works with SE needs, by part, each with where on
#: GitHub the owner sets it by hand where the door is refused.
PLACES = {"repository": "Settings, General",
          "actions": "Settings, Actions, General, Workflow permissions",
          "ruleset": "Settings, Rules, Rulesets", "labels": "Issues, Labels"}
#: The placeholder a per-repository key or value names the repository by.
NAME = "<name>"
#: The file a repository holds where it works with SE, which makes the settings apply to it.
SE_FILE = "se.toml"
#: The items GitHub lists on one page; a list is read page by page.
PAGE = 100
#: The ruleset rule each recorded switch stands for.
SWITCHES = (("block_deletion", "deletion"), ("block_force_push", "non_fast_forward"),
            ("linear_history", "required_linear_history"))
#: How GitHub's door says a path holds nothing (gh: `Not Found (HTTP 404)`).
NOT_FOUND = "HTTP 404"
#: The answers of a read the token may not make: a repository outside the token's access.
OUTSIDE = ("HTTP 403", NOT_FOUND)


class SettingsError(ValueError):
    """The settings file or a door's answer cannot be read; the message names which and why."""


class Refused(Exception):
    """The GitHub door refused one call: the message is its reason, as the door said it."""


@dataclass(frozen=True)
class Line:
    """One line of the report: `kind` is `same`, `difference` or `unchecked`, and in an apply
    `changed` or `refused`; `outside` names a repository outside the token; `where` names the
    setting (`ruleset.strict`, `scheduled_tasks."<name>".model`); `text` says what was found."""

    kind: str
    where: str
    text: str = ""

    def render(self) -> str:
        return f"{self.kind}: {self.where}" + (f": {self.text}" if self.text else "")


def load(root: Path, home: str = "") -> dict[str, object]:
    """The recorded settings of the checkout at `root`, the setup script's `<se-home>` filled in
    with `home`, SE's home URL, where it is known; unknown, the placeholder stays."""
    path = root / SETTINGS
    try:
        data = tomllib.loads(path.read_text(encoding="utf-8"))
    except FileNotFoundError:
        raise SettingsError(f"No fleet settings: {path} is missing")
    except tomllib.TOMLDecodeError as error:
        raise SettingsError(f"{path} is not valid TOML: {error}") from error
    for part in (*PLACES, "environment"):
        if not isinstance(data.get(part), dict):
            raise SettingsError(f"{path} has no [{part}] table")
    tasks = data.get("scheduled_tasks", [])
    if not isinstance(tasks, list) or not all(
            isinstance(task, dict) and isinstance(task.get("name"), str) for task in tasks):
        raise SettingsError(f"{path}: each [[scheduled_tasks]] needs a name")
    script = data["environment"].get("setup_script")
    if home and isinstance(script, str):
        data["environment"]["setup_script"] = script.replace(HOME, home)
    return data


def unchecked(value: object) -> str | None:
    """The reason of a recorded `"unchecked: <reason>"` value, else None."""
    if isinstance(value, str) and (value == UNCHECKED or value.startswith(UNCHECKED + ":")):
        return value[len(UNCHECKED) + 1:].strip() or "no door reads it"
    return None


def shown(value: object) -> str:
    """A value as one short line: booleans and lists as TOML writes them, a long text by its size."""
    if isinstance(value, bool):
        return "true" if value else "false"
    if isinstance(value, list):
        return "[" + ", ".join(f'"{item}"' for item in value) + "]"
    if isinstance(value, str) and ("\n" in value or len(value) > 60):
        return f"{len(value.splitlines())} lines"
    return f'"{value}"' if isinstance(value, str) else str(value)


def text_difference(recorded: str, live: str) -> str:
    """Where two texts first differ, by line number, without quoting either."""
    mine, theirs = recorded.splitlines(), live.splitlines()
    for number, (a, b) in enumerate(zip(mine, theirs), 1):
        if a != b:
            return f"line {number} differs"
    return f"recorded {len(mine)} lines, live {len(theirs)} lines"


def compare(where: str, recorded: object, live: object) -> Line:
    """One recorded value against its live one."""
    reason = unchecked(recorded)
    if reason is not None:
        return Line("unchecked", where, reason)
    if isinstance(recorded, str) and isinstance(live, str) and "\n" in recorded + live:
        same = recorded.replace("\r\n", "\n").rstrip() == live.replace("\r\n", "\n").rstrip()
        return Line("same", where) if same else Line("difference", where,
                                                     text_difference(recorded, live))
    if isinstance(recorded, list) and isinstance(live, list):
        recorded, live = sorted(map(str, recorded)), sorted(map(str, live))
    if recorded == live:
        return Line("same", where)
    return Line("difference", where, f"recorded {shown(recorded)}, live {shown(live)}")


def live_ruleset(rules: object) -> dict[str, object]:
    """The compared keys from the rules GitHub applies to a branch, the REST answer of
    `GET repos/<owner>/<repo>/rules/branches/<branch>` (a list of rules, each with its `type`)."""
    if not isinstance(rules, list):
        raise SettingsError("The ruleset answer is not the list of rules "
                            "GET repos/<owner>/<repo>/rules/branches/<branch> gives")
    by_type: dict[str, dict[str, object]] = {}
    for rule in rules:
        if isinstance(rule, dict) and isinstance(rule.get("type"), str):
            parameters = rule.get("parameters")
            by_type.setdefault(rule["type"], parameters if isinstance(parameters, dict) else {})
    checks = by_type.get("required_status_checks", {})
    pull = by_type.get("pull_request", {})
    return {
        "required_checks": [str(check.get("context")) for check in
                            checks.get("required_status_checks") or [] if isinstance(check, dict)],
        "strict": bool(checks.get("strict_required_status_checks_policy", False)),
        "merge_methods": list(pull.get("allowed_merge_methods") or []),
        "linear_history": "required_linear_history" in by_type,
        "block_force_push": "non_fast_forward" in by_type,
        "block_deletion": "deletion" in by_type,
    }


def live_tasks(answer: object) -> tuple[list[dict[str, object]], bool]:
    """The scheduled tasks of a `list_triggers` answer, each with the compared keys, and whether
    the answer said more remain (`has_more`)."""
    items = answer.get("data") if isinstance(answer, dict) else answer
    if not isinstance(items, list):
        raise SettingsError("The scheduled tasks answer is not what list_triggers gives "
                            "(a \"data\" list)")
    tasks = []
    for item in items:
        if not isinstance(item, dict):
            continue
        derived = item.get("derived_state") if isinstance(item.get("derived_state"), dict) else {}
        tasks.append({
            "name": item.get("name"),
            "schedule": item.get("cron_expression") or item.get("run_once_at") or "",
            "model": derived.get("model") or item.get("model") or "",
            "target": TARGETS[0] if item.get("persist_session") else TARGETS[1],
            "enabled": bool(item.get("enabled")),
            "prompt": derived.get("prompt") or "",
        })
    return tasks, bool(isinstance(answer, dict) and answer.get("has_more"))


def live_environment(answer: object) -> dict[str, object]:
    """The compared keys of a `get_environment` answer; a withheld setup script stays None."""
    if not isinstance(answer, dict) or "name" not in answer:
        raise SettingsError("The environment answer is not what get_environment gives "
                            "(an object with its \"name\")")
    network = answer.get("network") if isinstance(answer.get("network"), dict) else {}
    script = answer.get("setup_script")
    if script is None and not answer.get("has_setup_script", True):
        script = ""
    return {"name": answer.get("name"), "network": network.get("type") or "",
            "setup_script": script}


def for_repository(settings: dict[str, object], name: str) -> dict[str, dict]:
    """The GitHub settings of the repository `name`, by part, each `<name>` filled in."""
    def fill(value: object) -> object:
        if isinstance(value, str):
            return value.replace(NAME, name)
        if isinstance(value, list):
            return [fill(item) for item in value]
        if isinstance(value, dict):
            return {fill(key): fill(item) for key, item in value.items()}
        return value
    return {part: fill(settings[part]) for part in PLACES}


def repositories(api, owner: str) -> tuple[list[str], list[tuple[str, str]]]:
    """The full names of `owner`'s repositories that work with SE, in order: each one the door
    lists that is not archived and holds an `se.toml` on its default branch the token can read;
    then each listed one whose `se.toml` the token cannot read (HTTP 403 or 404, an empty
    repository among them), with that answer: the token's own repository access is the list of
    repositories SE manages (docs/fleet.md "Repository settings")."""
    listed: list[str] = []
    page = 1
    while True:
        chunk = api("GET", f"user/repos?per_page={PAGE}&page={page}", None) or []
        listed += [item["full_name"] for item in chunk if isinstance(item, dict)
                   and str((item.get("owner") or {}).get("login", "")).lower() == owner.lower()
                   and not item.get("archived")]
        if len(chunk) < PAGE:
            break
        page += 1
    found: list[str] = []
    outside: list[tuple[str, str]] = []
    for full in sorted(set(listed), key=str.lower):
        try:
            api("GET", f"repos/{full}/contents/{SE_FILE}", None)
        except Refused as error:
            status = next((code for code in OUTSIDE if code in str(error)), None)
            if status is None:
                raise
            outside.append((full, status))
            continue
        found.append(full)
    return found, outside


def ruleset_body(recorded: dict[str, object]) -> dict[str, object]:
    """The ruleset GitHub's REST API writes (`POST`/`PUT .../rulesets`) for the recorded one."""
    rules: list[dict[str, object]] = [{"type": kind} for key, kind in SWITCHES if recorded.get(key)]
    if recorded.get("merge_methods"):
        rules.append({"type": "pull_request", "parameters": {
            "required_approving_review_count": 0, "dismiss_stale_reviews_on_push": False,
            "require_code_owner_review": False, "require_last_push_approval": False,
            "required_review_thread_resolution": False,
            "allowed_merge_methods": list(recorded["merge_methods"])}})
    rules.append({"type": "required_status_checks", "parameters": {
        "strict_required_status_checks_policy": bool(recorded.get("strict")),
        "required_status_checks": [{"context": check}
                                   for check in recorded.get("required_checks", [])]}})
    branch = str(recorded["branch"])
    return {"name": str(recorded.get("name") or branch), "target": "branch",
            "enforcement": "active",
            "conditions": {"ref_name": {"include": [f"refs/heads/{branch}"], "exclude": []}},
            "rules": rules}


def _settle(apply: bool, part: str, found: list[tuple[str, object, object]], write
            ) -> list[Line]:
    """The lines of one part: each recorded value `(where, recorded, live)` compared and, where
    `apply` and one differs, the part written by `write()` once; a refused write names each value
    it held back."""
    lines = [compare(where, recorded, live) for where, recorded, live in found]
    differing = [(line, recorded, live) for line, (_, recorded, live) in zip(lines, found)
                 if line.kind == "difference"]
    if not apply or not differing:
        return lines
    try:
        write()
    except Refused as error:
        held = {line.where: Line("refused", line.where, f"{line.text}; could not apply it "
                                                         f"({error}); set it in {PLACES[part]}")
                for line, _, _ in differing}
    else:
        held = {line.where: Line("changed", line.where,
                                 f"set {shown(recorded)}" + ("" if live is None
                                                             else f", was {shown(live)}"))
                for line, recorded, live in differing}
    return [held.get(line.where, line) for line in lines]


def _create(apply: bool, part: str, where: str, what: str, write) -> Line:
    """The line of a recorded setting GitHub lacks (`what`, such as a label's name): where `apply`,
    created by `write()`."""
    missing = f"recorded {what!r}, not live"
    if not apply:
        return Line("difference", where, missing)
    try:
        write()
    except Refused as error:
        return Line("refused", where, f"{missing}; could not apply it ({error}); set it in "
                                      f"{PLACES[part]}")
    return Line("changed", where, f"created {what!r}")


def _repository_part(api, full: str, recorded: dict, apply: bool) -> list[Line]:
    live = api("GET", f"repos/{full}", None) or {}
    found = [(f"repository.{key}", value, live.get(key)) for key, value in recorded.items()]
    changes = {key: value for key, value in recorded.items()
               if unchecked(value) is None and live.get(key) != value}
    return _settle(apply, "repository", found,
                   lambda: api("PATCH", f"repos/{full}", changes))


def _actions_part(api, full: str, recorded: dict, apply: bool) -> list[Line]:
    path = f"repos/{full}/actions/permissions/workflow"
    live = api("GET", path, None) or {}
    found = [(f"actions.{key}", value, live.get(key)) for key, value in recorded.items()]
    wanted = {key: value for key, value in recorded.items() if unchecked(value) is None}
    return _settle(apply, "actions", found, lambda: api("PUT", path, wanted))


def _ruleset_part(api, full: str, recorded: dict, apply: bool) -> list[Line]:
    """main's ruleset: the one of the recorded name, else the first that targets the branch."""
    body = ruleset_body(recorded)
    listed = [item for item in api("GET", f"repos/{full}/rulesets", None) or []
              if isinstance(item, dict)]
    named = [item for item in listed if item.get("name") == body["name"]]
    have = None
    for item in named or listed:
        detail = api("GET", f"repos/{full}/rulesets/{item['id']}", None) or {}
        include = (detail.get("conditions") or {}).get("ref_name", {}).get("include", [])
        if named or detail.get("target") == "branch" and (
                f"refs/heads/{recorded['branch']}" in include or "~DEFAULT_BRANCH" in include):
            have = detail
            break
    if have is None:
        return [_create(apply, "ruleset", "ruleset", str(body["name"]),
                        lambda: api("POST", f"repos/{full}/rulesets", body))]
    live = live_ruleset(have.get("rules") or [])
    include = (have.get("conditions") or {}).get("ref_name", {}).get("include", [])
    live["branch"] = (recorded["branch"] if f"refs/heads/{recorded['branch']}" in include
                      or "~DEFAULT_BRANCH" in include else ", ".join(include))
    live["enforcement"] = have.get("enforcement")
    found = [(f"ruleset.{key}", recorded[key], live[key]) for key in ("branch", *RULESET_KEYS)
             if key in recorded]
    found.append(("ruleset.enforcement", "active", live["enforcement"]))
    return _settle(apply, "ruleset", found,
                   lambda: api("PUT", f"repos/{full}/rulesets/{have['id']}", body))


def _labels_part(api, full: str, recorded: dict, apply: bool) -> list[Line]:
    from urllib.parse import quote

    live: dict[str, dict] = {}
    page = 1
    while True:
        chunk = api("GET", f"repos/{full}/labels?per_page={PAGE}&page={page}", None) or []
        live.update((str(label["name"]).lower(), label) for label in chunk
                    if isinstance(label, dict))
        if len(chunk) < PAGE:
            break
        page += 1
    lines: list[Line] = []
    for name, label in recorded.items():
        want = {key: label[key] for key in ("color", "description")}
        where = f'labels."{name}"'
        have = live.get(name.lower())  # GitHub matches label names whatever their case
        if have is None:
            lines.append(_create(apply, "labels", where, name, lambda: api(
                "POST", f"repos/{full}/labels", {"name": name, **want})))
            continue
        lines += _settle(apply, "labels",
                         [(f"{where}.{key}", want[key], have.get(key) or "") for key in want],
                         lambda: api("PATCH", f"repos/{full}/labels/"
                                              f"{quote(str(have['name']), safe='')}", want))
    return lines


#: Each GitHub part's reader, in the order a repository's settings are compared and applied.
PARTS = {"repository": _repository_part, "actions": _actions_part, "ruleset": _ruleset_part,
         "labels": _labels_part}


def repository_lines(api, full: str, settings: dict[str, object], apply: bool) -> list[Line]:
    """The repository `full`'s GitHub settings against the recorded ones, through the door `api`;
    where `apply`, each part that differs is written. A part whose read is refused is unchecked
    when comparing, and applying, refused for each of its recorded settings."""
    wanted = for_repository(settings, full.rsplit("/", 1)[-1])
    lines: list[Line] = []
    for part, read in PARTS.items():
        try:
            lines += read(api, full, wanted[part], apply)
        except Refused as error:
            if not apply:
                lines.append(Line("unchecked", part, f"could not read it: {error}"))
                continue
            lines += [Line("refused", f'labels."{key}"' if part == "labels" else f"{part}.{key}",
                           f"could not read or apply it ({error}); set it in {PLACES[part]}")
                      for key in wanted[part]]
    return lines


def named(full: str, lines: list[Line]) -> list[Line]:
    """`lines` of one repository, each `where` led by its full name."""
    return [Line(line.kind, f"{full}: {line.where}", line.text) for line in lines]


def task_lines(recorded: list[dict[str, object]], answer: object | None, missing: str
               ) -> list[Line]:
    if not recorded:
        return []
    if answer is None:
        return [Line("unchecked", "scheduled_tasks", missing)]
    live, more = live_tasks(answer)
    lines = []
    for task in recorded:
        where = f'scheduled_tasks."{task["name"]}"'
        found = [item for item in live if item["name"] == task["name"]]
        if not found:
            lines.append(Line("unchecked", where, "not in the first page list_triggers gave "
                                                  "(has_more)") if more else
                         Line("difference", where, "recorded, not live"))
            continue
        if len(found) > 1:
            lines.append(Line("difference", where, f"{len(found)} live tasks carry this name"))
        lines += [compare(f"{where}.{key}", task[key], found[0][key]) for key in TASK_KEYS
                  if key in task]
    return lines


def environment_lines(recorded: dict[str, object], answer: object | None, missing: str
                      ) -> list[Line]:
    if answer is None:
        return [Line("unchecked", "environment", missing)]
    live = live_environment(answer)
    lines = []
    for key in ENVIRONMENT_KEYS:
        if key not in recorded:
            continue
        if live[key] is None and unchecked(recorded[key]) is None:
            lines.append(Line("unchecked", f"environment.{key}", "get_environment withheld it"))
        else:
            lines.append(compare(f"environment.{key}", recorded[key], live[key]))
    return lines


def github_lines(api, owner: str, settings: dict[str, object], apply: bool) -> list[Line]:
    """Every repository of `owner` that works with SE against the recorded GitHub settings, each
    line led by the repository's full name; where `apply`, each difference applied; then one
    `outside` line for each repository whose se.toml the token cannot read, which is skipped. A
    refused query is one line: unchecked when comparing, refused when applying."""
    try:
        found, outside = repositories(api, owner)
    except Refused as error:
        return [Line("refused" if apply else "unchecked", "repositories",
                     f"could not list {owner}'s repositories that hold {SE_FILE}: {error}")]
    skipped = [Line("outside", full, f"outside the token: its {SE_FILE} answers {status}")
               for full, status in outside]
    if not found:
        return [Line("unchecked", "repositories", f"none of {owner}'s holds {SE_FILE} the token "
                                                  "can read"), *skipped]
    return [*(line for full in found for line in named(full, repository_lines(api, full, settings,
                                                                               apply))), *skipped]


def check(settings: dict[str, object], github: list[Line],
          tasks: tuple[object | None, str], environment: tuple[object | None, str]
          ) -> list[Line]:
    """Every line of the report: the GitHub lines (`github_lines`), then each session tool's
    answer (None where the door is missing) with the reason shown for a missing one."""
    return [*github,
            *task_lines(settings.get("scheduled_tasks", []), *tasks),
            *environment_lines(settings["environment"], *environment)]


def report(lines: list[Line]) -> str:
    """The report: each difference and unchecked setting in one line, then the verdict."""
    counts = {kind: sum(line.kind == kind for line in lines)
              for kind in ("same", "difference", "unchecked")}
    shown_lines = [line.render() for line in lines if line.kind != "same"]
    checked = counts["same"] + counts["difference"]
    verdict = (f"{counts['difference']} difference(s)" if counts["difference"] else
               "no difference") + f" in {checked} checked settings, {counts['unchecked']} unchecked"
    return "\n".join([*shown_lines, verdict])


def applied(lines: list[Line]) -> tuple[str, str]:
    """The apply's report: (each change, refusal and unchecked part in one line, then the verdict;
    the same as the run's Markdown summary)."""
    counts = {kind: sum(line.kind == kind for line in lines)
              for kind in ("same", "changed", "refused", "unchecked")}
    repositories = sorted({line.where.split(": ", 1)[0] for line in lines if ": " in line.where})
    outside = [line.where for line in lines if line.kind == "outside"]
    verdict = (f"{counts['changed']} setting(s) changed, {counts['refused']} could not be applied, "
               f"{counts['same']} already set, in {len(repositories)} repositories"
               + (f", {len(outside)} outside the token" if outside else ""))
    kept = [line for line in lines if line.kind != "same"]
    summary = ["## SE's GitHub settings", "", verdict, ""]
    summary += [f"- **{line.kind}** `{line.where}`" + (f": {line.text}" if line.text else "")
                for line in kept] or ["Every setting was already SE's."]
    summary += ["", "Repositories: " + (", ".join(f"`{name}`" for name in repositories) or "none")]
    if outside:
        summary += ["", "Outside the token: " + ", ".join(f"`{name}`" for name in outside)]
    return "\n".join([*(line.render() for line in kept), verdict]), "\n".join(summary) + "\n"
