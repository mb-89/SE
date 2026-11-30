---
# What every repository SE serves holds, whatever its language: its agent guide, its upgrade guide,
# its documentation, its ignore list, its line endings, its release, the workflows that cut it and delete its spent
# branches, and its GitHub settings.
# `se new repo` (scripts/se_new.py) scaffolds it with the template of the repository's kind,
# `software-<kind>`, which adds the README, se.toml with RUNME's entries, the check and hot
# workflows and the code; the files every project shares as they are (RUNME.sh, RUNME.ps1, LICENSE,
# the issue templates) are copied from SE's root, their one owner. components/template/scaffold.go
# owns this note's format; docs/applications.md "New repository" owns what the command does.
name: software
version: 1.2.0
kind: code
reader: fleet
says: "What every repository SE serves holds: its agent guide, documentation, ignore list, release, branch cleanup and GitHub settings."
tags: ["code"]
applies:
  actions: ["file.write"]
  paths: [".github/settings.toml"]
  marker_pattern: "# se:template [\\w.-]+/software \\d+\\.\\d+\\.\\d+"
adapter:
  lines:
    - pattern: "# se:template [\\w.-]+/software 1\\.\\d+\\.\\d+"
      first: true
      says: "the template marker: the first line is `# se:template se/software <version>`, the template and version the settings derive from"
    - pattern: "\\[repository\\]"
      says: "the repository's own settings, `[repository]`"
    - pattern: "\\[labels\\.work\\]"
      says: "the labels SE's commands use, `[labels.<name>]`, the work label among them"
---

## AGENTS.md

````markdown
# Agent guide ({{name}})

{{says}}

- This repository is open source and publishable at any time: SE's public check runs on every
  commit and push (SE's AGENTS.md "Public safety"); use generic names (`<name>`, `alice`,
  `example.com`).
- One owner per fact; everything else links to it.
- No backwards compatibility unless asked.
- SE works on this repository at the SE that runs; `se.toml` holds its settings for it.
- Work arrives as work issues and leaves as pull requests whose description is the field report;
  only the integrator writes `main`.
- The tests, their command and their budget are `se.toml` `[tests]`; `.github/workflows/check.yml`
  runs them as `check`, the one check `main`'s ruleset requires.
- `.github/settings.toml` holds this repository's GitHub settings; `se new repo` applies them and
  reports each one GitHub holds differently.
- Upgrading across a major release is [docs/upgrading.md](docs/upgrading.md).
````

## docs/index.md

````markdown
# {{name}}

{{says}}

- [Upgrading](upgrading.md): the steps across each major release.
- [The agent guide](../AGENTS.md): the rules every change here follows.
````

## docs/upgrading.md

````markdown
# Upgrading {{name}}

Each major release of {{name}} adds one section here, newest first: what changed, the steps that
bring a project across it, and the check that shows they were taken.

No major release has been cut yet.
````

## .gitignore

````text
.venv/
__pycache__/
.se/
.public-check.local
se.lock
uv.lock
````

## .gitattributes

````text
# Every text file checks out with LF on every platform, as git stores it, and cmd.exe's scripts
# with CRLF, which it reads (SE's check windows-parity).
* text=auto eol=lf
*.cmd text eol=crlf
*.bat text eol=crlf
````

## .github/settings.toml

````toml
# se:template {{template}} {{version}}
# The GitHub settings of {{name}}: `se new repo` applies each one through SE's GitHub door and, run
# again, changes nothing and names each one GitHub holds differently (SE's docs/applications.md
# "New repository"). A setting the door cannot reach is named as a step for the owner.

# The repository's own settings, as GitHub's REST API names them (`PATCH /repos/<owner>/<name>`).
[repository]
default_branch = "main"
has_issues = true
has_wiki = false
has_projects = false
allow_squash_merge = true
allow_merge_commit = false
allow_rebase_merge = false
allow_auto_merge = true
allow_update_branch = true
delete_branch_on_merge = true
squash_merge_commit_title = "PR_TITLE"
squash_merge_commit_message = "PR_BODY"

# What a workflow's token may do (`PUT /repos/<owner>/<name>/actions/permissions/workflow`).
[actions]
default_workflow_permissions = "read"
can_approve_pull_request_reviews = false

# main's ruleset: never deleted, never rewritten, linear, and `check` passes first.
[ruleset]
name = "main"
branch = "main"
rules = ["deletion", "non_fast_forward", "required_linear_history"]
required_checks = ["check"]

# The labels SE's commands read and write on issues and pull requests, each with its colour and
# description.
[labels."repo:{{name}}"]
color = "ededed"
description = "Work for {{name}}"

[labels.work]
color = "ededed"
description = "A work issue: one package for one worker"

[labels.ready]
color = "ededed"
description = "Checked by SE and may be worked"

[labels.in-progress]
color = "ededed"
description = "A worker session works it"

[labels.backlogged]
color = "ededed"
description = "A far-out idea for the person; not work until SE re-files it"

[labels.escalated]
color = "ededed"
description = "Waits on SE or the person"

[labels.se-person]
color = "ededed"
description = "A step only the person takes"

[labels.retro]
color = "c5def5"
description = "A retro or an overhaul"

[labels.housekeeping]
color = "ededed"
description = "Housekeeping SE files for itself"

[labels.field-report]
color = "ededed"
description = "A field report filed as an issue"

[labels.discovery]
color = "ededed"
description = "Read-only research"

[labels.handover]
color = "ededed"
description = "The handover between sessions"

[labels.pause]
color = "ededed"
description = "While open, the fleet pauses"

[labels.off-template]
color = "ededed"
description = "Filed with --hold off its template; fix the text on the issue, then work_tickets.py unhold <issue>"
````

## release.toml

````toml
# se:template {{template}} {{version}}
# {{name}}'s release: the version the next release carries. A push to main that changes it cuts
# the release v<version> (.github/workflows/release.yml); a landing raises it by the kind the field
# report states.
version = "0.1.0"
````

## .github/workflows/release.yml

````yaml
# se:template {{template}} {{version}}
# {{name}}'s release: on every push to main it cuts the release v<version> that release.toml names,
# where it does not exist yet, so a push that changes the version cuts it, and it never changes a
# release that exists. A project pins {{name}} by that tag.
name: release

on:
  push:
    branches: [main]
  workflow_dispatch:

permissions:
  contents: write

concurrency:
  group: release

jobs:
  release:
    runs-on: ubuntu-26.04
    steps:
      - uses: actions/checkout@v7
      - name: Cut the release release.toml names, where it does not exist yet
        env:
          GH_TOKEN: ${{ github.token }}
        run: |
          version=$(sed -nE 's/^version = "([^"]+)"$/\1/p' release.toml)
          if [ -z "$version" ]; then
            echo "::error::release.toml names no version = \"<major>.<minor>.<patch>\""
            exit 1
          fi
          if gh release view "v$version" >/dev/null 2>&1; then
            echo "release: v$version exists; nothing to cut"
          else
            gh release create "v$version" --target "$GITHUB_SHA" --title "v$version" --generate-notes
          fi
````

## .github/workflows/clean-branches.yml

````yaml
# se:template {{template}} {{version}}
# Deletes {{name}}'s spent branches. Cloud sessions cannot delete a ref themselves (HTTP 403), so
# branches go only through this workflow, with the run's token. The commits stay reachable through
# the closed pull requests.
#
# On a pull request's close, merged or not, it deletes that pull request's head branch, only where
# the head repository is this repository, the branch is neither `main` nor the default branch and
# starts with neither `ccr-` nor `claude/` (a cloud session's own branch), no other open pull
# request has it as its head, and it still points at the pull request's head sha (the lease).
# Run by hand (Actions, clean-branches, Run workflow) with `dry_run`, it lists what a close would
# delete for every branch whose newest closed pull request still matches its tip, and deletes
# nothing; without it, it deletes them. Each outcome is one line of the run's summary.
name: clean-branches

on:
  pull_request:
    types: [closed]
  workflow_dispatch:
    inputs:
      dry_run:
        description: List what would be deleted, and delete nothing
        type: boolean
        default: false

permissions:
  contents: write
  pull-requests: read

jobs:
  clean:
    runs-on: ubuntu-26.04
    steps:
      - name: Delete spent branches
        env:
          GITHUB_TOKEN: ${{ github.token }}
          NUMBER: ${{ github.event.pull_request.number }}
          HEAD_REF: ${{ github.event.pull_request.head.ref }}
          HEAD_SHA: ${{ github.event.pull_request.head.sha }}
          HEAD_REPOSITORY: ${{ github.event.pull_request.head.repo.full_name }}
          DRY_RUN: ${{ inputs.dry_run }}
        shell: python3 {0}
        run: |
          import json, os, urllib.error, urllib.parse, urllib.request

          PREFIXES = ("ccr-", "claude/")
          repository = os.environ["GITHUB_REPOSITORY"]
          owner = repository.split("/")[0]

          def api(method, path):
              """(status, JSON body or None) of one REST call; a 404 or 422 is an answer."""
              request = urllib.request.Request(
                  os.environ["GITHUB_API_URL"] + path, method=method,
                  headers={"Authorization": f"Bearer {os.environ['GITHUB_TOKEN']}",
                           "Accept": "application/vnd.github+json", "X-GitHub-Api-Version": "2022-11-28"})
              try:
                  with urllib.request.urlopen(request) as response:
                      body = response.read()
                      return response.status, json.loads(body) if body else None
              except urllib.error.HTTPError as error:
                  if error.code in (404, 422):
                      return error.code, None
                  raise

          def say(line):
              print(line)
              summary = os.environ.get("GITHUB_STEP_SUMMARY")
              if summary:
                  with open(summary, "a", encoding="utf-8") as out:
                      out.write(line + "\n")

          def ref(branch):
              return urllib.parse.quote(f"heads/{branch}", safe="/")

          _, about = api("GET", f"/repos/{repository}")
          default = (about or {}).get("default_branch", "main")

          def why_kept(branch, sha, number):
              if branch in {"main", default} or branch.startswith(PREFIXES):
                  return "it is a protected branch"
              query = urllib.parse.urlencode({"state": "open", "head": f"{owner}:{branch}"})
              _, open_pulls = api("GET", f"/repos/{repository}/pulls?{query}")
              others = sorted(p["number"] for p in open_pulls or [] if str(p["number"]) != str(number))
              if others:
                  return "it heads the open pull request " + ", ".join(f"#{n}" for n in others)
              status, found = api("GET", f"/repos/{repository}/git/ref/{ref(branch)}")
              tip = (found or {}).get("object", {}).get("sha", "")
              if status == 404:
                  return "it is already gone"
              if tip != sha:
                  return f"it moved to {tip[:12]} since the pull request's head {sha[:12]}"
              return ""

          def delete(branch, sha, number, dry):
              why = why_kept(branch, sha, number)
              if why:
                  return say(f"Branch cleanup: kept {branch} of #{number}: {why}.")
              if dry:
                  return say(f"Branch cleanup: would delete {branch} of #{number} at {sha[:12]}.")
              api("DELETE", f"/repos/{repository}/git/refs/{ref(branch)}")
              say(f"Branch cleanup: deleted {branch} of #{number} at {sha[:12]}.")

          if os.environ.get("GITHUB_EVENT_NAME") == "workflow_dispatch":
              dry = os.environ.get("DRY_RUN", "").lower() == "true"
              _, closed = api("GET", f"/repos/{repository}/pulls?state=closed&per_page=100")
              newest = {}
              for pull in closed or []:
                  if (pull.get("head") or {}).get("repo", {}) and pull["head"]["repo"]["full_name"].lower() == repository.lower():
                      newest.setdefault(pull["head"]["ref"], pull)
              for branch, pull in newest.items():
                  delete(branch, pull["head"]["sha"], pull["number"], dry)
          elif os.environ["HEAD_REPOSITORY"].lower() != repository.lower():
              say(f"Branch cleanup: kept {os.environ['HEAD_REF']}: its head repository is not {repository}.")
          else:
              delete(os.environ["HEAD_REF"], os.environ["HEAD_SHA"], os.environ["NUMBER"], False)
````
