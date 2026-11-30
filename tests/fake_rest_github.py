"""GitHub's REST API in memory, answering `gh` as Claude Code's cloud does: `gh auth status` fails,
`gh api` answers, and the porcelain that reaches GraphQL (`gh issue`, `gh pr`, `gh label`) is
refused with HTTP 403.

Reader: whoever writes a test of a command where gh reaches GitHub over REST alone
(scripts/gh_rest.py, `work_tickets._gh_backend`), or changes the routes the REST door calls.

A test hands a `RestGitHub` to the process door's fake (`fake_processes.on("gh", github)`) and
fills it with issues, comments, labels and pull requests (`issue`, `pull`); each REST call is
answered from them and each write changes them, so a command's reads after its writes see them.
`calls` records every gh call's words, `writes` every write as `(method, path, body)`. A route it
does not know answers 404, naming it. `signed_in=True` makes `gh auth status` pass, as a signed-in
gh's; `rest=False` refuses `gh api` too, as a host with no account; `host` names the host its page
addresses carry; a repository in `unreachable` answers 404 to every call.

A repository's GitHub settings (scripts/fleet_settings.py) are filled with `repository`: its own
settings, the files on its default branch, its rulesets and its workflow permissions, listed by
`GET user/repos`; a path that starts with an entry of `refused` (`<owner>/<repo>/<route>`) answers
HTTP 403, as a cloud session's proxy refuses Actions paths.
"""

from __future__ import annotations

import json
import re
from dataclasses import dataclass, field
from pathlib import Path
from urllib.parse import parse_qs, unquote, urlsplit

import fake_processes as fake_programs

GRAPHQL_REFUSED = ("HTTP 403: GitHub GraphQL is not available from Claude Code sessions; use the "
                   "REST API (gh api repos/{owner}/{repo}/...). (https://api.github.com/graphql)\n")
HOST = "github.com"


@dataclass
class RestGitHub:
    signed_in: bool = False
    rest: bool = True
    host: str = HOST
    unreachable: set[str] = field(default_factory=set)
    issues: dict[str, dict[int, dict]] = field(default_factory=dict)
    comments: dict[tuple[str, int], list[dict]] = field(default_factory=dict)
    labels: dict[str, list[dict]] = field(default_factory=dict)
    pulls: dict[str, dict[int, dict]] = field(default_factory=dict)
    check_runs: dict[str, list[dict]] = field(default_factory=dict)
    repositories: dict[str, dict] = field(default_factory=dict)
    files: dict[str, set[str]] = field(default_factory=dict)
    rulesets: dict[str, list[dict]] = field(default_factory=dict)
    workflow_permissions: dict[str, dict] = field(default_factory=dict)
    refused: set[str] = field(default_factory=set)
    calls: list[list[str]] = field(default_factory=list)
    writes: list[tuple[str, str, object]] = field(default_factory=list)
    next_id: int = 1000

    # Filling ------------------------------------------------------------------------------------

    def issue(self, slug: str, number: int, title: str, body: str = "", labels=(), state="open",
              comments=(), assignees=(), **extra) -> dict:
        """Issue `number` of `slug` (`owner/repo`), with comments given as bodies or dicts."""
        item = {
            "id": number * 10, "node_id": f"I_{number}", "number": number, "title": title,
            "body": body, "state": state, "state_reason": None,
            "html_url": f"https://{self.host}/{slug}/issues/{number}",
            "labels": [self.label(slug, name) for name in labels],
            "assignees": [{"login": login, "type": "User"} for login in assignees],
            "user": {"login": slug.split("/")[0], "type": "User"}, "author_association": "OWNER",
            "created_at": "2026-11-01T00:00:00Z", "updated_at": "2026-11-02T00:00:00Z",
            "closed_at": None, "comments": 0, **extra,
        }
        self.issues.setdefault(slug, {})[number] = item
        for comment in comments:
            self.add_comment(slug, number, comment if isinstance(comment, dict) else {"body": comment})
        return item

    def label(self, slug: str, name: str) -> dict:
        listed = self.labels.setdefault(slug, [])
        found = next((label for label in listed if label["name"] == name), None)
        if found is None:
            found = {"name": name, "color": "ededed", "description": "", "node_id": f"L_{name}"}
            listed.append(found)
        return found

    def pull(self, slug: str, number: int, title: str, head: str, base: str = "main", body: str = "",
             sha: str = "0" * 40, **extra) -> dict:
        item = {
            "id": number * 10, "node_id": f"PR_{number}", "number": number, "title": title,
            "body": body, "state": "open", "draft": False, "merged_at": None,
            "html_url": f"https://{self.host}/{slug}/pull/{number}",
            "head": {"ref": head, "sha": sha}, "base": {"ref": base}, "labels": [],
            "user": {"login": "worker", "type": "User"}, "assignees": [],
            "created_at": "2026-11-01T00:00:00Z", "updated_at": "2026-11-02T00:00:00Z", **extra,
        }
        self.pulls.setdefault(slug, {})[number] = item
        return item

    def add_comment(self, slug: str, number: int, data: dict) -> dict:
        self.next_id += 1
        comment = {"id": self.next_id, "node_id": f"IC_{self.next_id}", "body": data.get("body", ""),
                   "user": {"login": data.get("login", slug.split("/")[0]), "type": "User"},
                   "author_association": data.get("author_association", "OWNER"),
                   "created_at": data.get("created_at", "2026-11-03T00:00:00Z"),
                   "html_url": f"https://{self.host}/{slug}/issues/{number}#issuecomment-{self.next_id}"}
        self.comments.setdefault((slug, number), []).append(comment)
        if number in self.issues.get(slug, {}):
            self.issues[slug][number]["comments"] += 1
        return comment

    def repository(self, slug: str, files=("se.toml",), archived: bool = False, **settings) -> dict:
        """The repository `slug` as GitHub holds it before SE's settings: merge commits and rebases
        allowed, a wiki, the default `bug` label, no ruleset, a token that may write."""
        item = {"full_name": slug, "name": slug.split("/")[1], "owner": {"login": slug.split("/")[0]},
                "default_branch": "main", "archived": archived, "has_wiki": True,
                "allow_merge_commit": True, "allow_rebase_merge": True, **settings}
        self.repositories[slug] = item
        self.files[slug] = set(files)
        self.labels.setdefault(slug, []).append(
            {"name": "bug", "color": "d73a4a", "description": "Something isn't working"})
        self.rulesets.setdefault(slug, [])
        self.workflow_permissions[slug] = {"default_workflow_permissions": "write",
                                           "can_approve_pull_request_reviews": True}
        return item

    def label_names(self, slug: str, number: int) -> list[str]:
        return [label["name"] for label in self.issues[slug][number]["labels"]]

    # Answering ----------------------------------------------------------------------------------

    def __call__(self, invocation) -> fake_programs.Answer:
        words = invocation.words[1:]
        self.calls.append(words)
        if words[:2] == ["auth", "status"]:
            return (fake_programs.Answer(0, "", "Logged in to github.com\n") if self.signed_in else
                    fake_programs.Answer(1, "", "X Failed to log in to github.com using token "
                                                "(GH_TOKEN)\n"))
        if words[:1] != ["api"] or words[1:2] == ["graphql"]:
            return fake_programs.Answer(1, "", GRAPHQL_REFUSED)
        if not self.rest:
            return fake_programs.Answer(1, "", "HTTP 401: Bad credentials\n")
        method, path, body, jq = parse_api(words[1:])
        try:
            answer = self.route(method, path, body)
        except PermissionError as error:
            return fake_programs.Answer(1, "", "gh: Resource not accessible by personal access token "
                                               f"(HTTP 403): {error}\n")
        except LookupError as error:
            return fake_programs.Answer(1, "", f"gh: Not Found (HTTP 404): {error}\n")
        if jq:
            value = answer.get(jq.lstrip(".")) if isinstance(answer, dict) else None
            return fake_programs.Answer(0, f"{value}\n")
        return fake_programs.Answer(0, json.dumps(answer))

    def route(self, method: str, path: str, body: dict | None) -> object:
        parts = urlsplit(path)
        query = {key: values[-1] for key, values in parse_qs(parts.query).items()}
        segments = [unquote(segment) for segment in parts.path.strip("/").split("/")]
        if segments == ["rate_limit"]:
            return {"rate": {"limit": 5000, "remaining": 4999}}
        if segments == ["search", "issues"]:
            return {"items": self.search(query["q"])}
        page = int(query.get("page", 1)), int(query.get("per_page", 30))
        if segments == ["user", "repos"]:
            return paged(list(self.repositories.values()), *page)
        if segments[0] != "repos" or len(segments) < 3:
            raise LookupError(path)
        slug, rest = "/".join(segments[1:3]), segments[3:]
        if slug in self.unreachable:
            raise LookupError(path)
        if any(f"{slug}/{'/'.join(rest)}".startswith(prefix) for prefix in self.refused):
            raise PermissionError(path)
        if method != "GET":
            self.writes.append((method, "/".join(rest), body))
        if slug in self.repositories:
            found = self.settings_route(slug, method, rest, body)
            if found is not None:
                return found
        if not rest:
            raise LookupError(path)
        if rest == ["issues"]:
            if method == "POST":
                number = max([*self.issues.get(slug, {}), *self.pulls.get(slug, {}), 0]) + 1
                return self.issue(slug, number, body["title"], body.get("body", ""),
                                  body.get("labels", ()), assignees=body.get("assignees", ()))
            return paged(self.issue_list(slug, query), *page)
        if rest[0] == "issues" and len(rest) >= 2:
            number = int(rest[1])
            # A pull request is an issue to the REST API: its comments are the issue's.
            item = self.issues.get(slug, {}).get(number) or self.pulls.get(slug, {}).get(number)
            if item is None:
                raise LookupError(path)
            if rest[2:] == ["comments"]:
                if method == "POST":
                    return self.add_comment(slug, number, body)
                return paged(self.comments.get((slug, number), []), *page)
            if rest[2:] == ["assignees"]:
                item["assignees"] += [{"login": login, "type": "User"} for login in body["assignees"]]
                return item
            if rest[2:] == []:
                if method == "PATCH":
                    for key, value in body.items():
                        item[key] = ([self.label(slug, name) for name in value] if key == "labels"
                                     else value)
                    if body.get("state") == "closed":
                        item["closed_at"] = "2026-11-24T00:00:00Z"
                return item
        if rest == ["labels"]:
            if method == "POST":
                created = self.label(slug, body["name"])
                created.update({key: body[key] for key in ("color", "description") if key in body})
                return created
            return paged(self.labels.get(slug, []), *page)
        if rest == ["pulls"]:
            if method == "POST":
                number = max([*self.issues.get(slug, {}), *self.pulls.get(slug, {}), 0]) + 1
                return self.pull(slug, number, body["title"], body["head"], body["base"],
                                 body.get("body", ""))
            found = [pull for pull in self.pulls.get(slug, {}).values()
                     if pull["state"] == query.get("state", "open")
                     and ("base" not in query or pull["base"]["ref"] == query["base"])
                     and ("head" not in query or pull["head"]["ref"] == query["head"].split(":", 1)[-1])]
            return paged(found, *page)
        if rest[0] == "pulls" and len(rest) == 2:
            pull = self.pulls.get(slug, {}).get(int(rest[1]))
            if pull is None:
                raise LookupError(path)
            if method == "PATCH":
                pull.update(body)
            return pull
        if "/".join(rest).startswith("git/matching-refs/heads/"):
            return []
        if rest[0] == "commits" and rest[2:] == ["check-runs"]:
            return {"check_runs": self.check_runs.get(rest[1], [])}
        raise LookupError(path)

    def settings_route(self, slug: str, method: str, rest: list[str], body: dict | None) -> object:
        """A repository's settings, files, rulesets and workflow permissions; None for any other
        route of it."""
        if rest == []:
            if method == "PATCH":
                self.repositories[slug].update(body)
            return dict(self.repositories[slug])
        if rest[0] == "contents":
            if "/".join(rest[1:]) not in self.files[slug]:
                raise LookupError("/".join(rest))
            return {"name": rest[-1], "type": "file"}
        if rest[0] == "labels" and len(rest) == 2 and method == "PATCH":
            found = next(label for label in self.labels[slug] if label["name"] == rest[1])
            found.update(body)
            return found
        if rest == ["rulesets"]:
            if method == "POST":
                self.rulesets[slug].append({"id": self.next_id, "source": slug, **body})
                self.next_id += 1
                return self.rulesets[slug][-1]
            return [{"id": item["id"], "name": item["name"], "target": item["target"]}
                    for item in self.rulesets[slug]]
        if rest[0] == "rulesets" and len(rest) == 2:
            found = next((item for item in self.rulesets[slug] if item["id"] == int(rest[1])), None)
            if found is None:
                raise LookupError("/".join(rest))
            if method == "PUT":
                found.update(body)
            return found
        if rest == ["actions", "permissions", "workflow"]:
            if method == "PUT":
                self.workflow_permissions[slug].update(body)
            return dict(self.workflow_permissions[slug])
        return None

    def issue_list(self, slug: str, query: dict[str, str]) -> list[dict]:
        wanted = [name for name in query.get("labels", "").split(",") if name]
        state = query.get("state", "open")
        found = [item for item in self.issues.get(slug, {}).values()
                 if state in ("all", item["state"])
                 and all(name in [label["name"] for label in item["labels"]] for name in wanted)]
        listed = sorted(found, key=lambda item: -item["number"])
        # The REST API lists pull requests among the issues: gh_rest leaves them out.
        return [*listed, *({"number": pull["number"], "title": pull["title"], "pull_request": {}}
                           for pull in self.pulls.get(slug, {}).values() if state != "closed")]

    def search(self, q: str) -> list[dict]:
        slug = re.search(r"repo:(\S+)", q)[1]
        state = (re.search(r"state:(\w+)", q) or [None, "all"])[1]
        title = (re.search(r'"([^"]+)" in:title', q) or [None, ""])[1]
        return [item for item in self.issue_list(slug, {"state": state})
                if "pull_request" not in item and title in item["title"]]


def parse_api(words: list[str]) -> tuple[str, str, dict | None, str]:
    """`gh api`'s method, path, JSON body (its --input file, else its -f/-F fields) and --jq."""
    method, path, body, fields, jq = "GET", "", None, {}, ""
    items = iter(words)
    for word in items:
        if word == "-X":
            method = next(items)
        elif word == "--input":
            body = json.loads(Path(next(items)).read_text(encoding="utf-8"))
        elif word in ("-f", "-F"):
            key, _, value = next(items).partition("=")
            fields[key] = value
        elif word == "--jq":
            jq = next(items)
        elif word == "--hostname":
            next(items)
        elif not path:
            path = word
    if fields and body is None and method != "GET":
        body = fields
    return method, path, body, jq


def paged(items: list[dict], page: int, per_page: int) -> list[dict]:
    return items[(page - 1) * per_page:page * per_page]
