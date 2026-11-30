---
# A Go library SE's projects take as a go.mod require, pinned to its release tag: what `se new repo
# <owner>/<name> --kind go-library` scaffolds beside the template `software` (scripts/se_new.py), its
# README, se.toml, Go module with one package and its test, check and hot workflows,
# and its empty `templates/` for the language's templates. Its package embeds `software`'s
# release.toml as its Version, so it holds no copy of the version (docs/settings.md "Version copies"). Its go.mod is the template go-module's
# shape, which claims every go.mod. components/template/scaffold.go owns this note's format;
# docs/applications.md "New repository" owns what the command does.
name: software-go-library
version: 1.1.0
kind: code
reader: fleet
says: "A Go library: its README, se.toml, Go module with one package and its test, check and hot workflows, and its templates folder."
tags: ["code", "go"]
applies:
  actions: ["file.write"]
  paths: ["version_test.go"]
  marker_pattern: "// se:template [\\w.-]+/software-go-library \\d+\\.\\d+\\.\\d+"
adapter:
  lines:
    - pattern: "// se:template [\\w.-]+/software-go-library 1\\.\\d+\\.\\d+"
      first: true
      says: "the template marker: the first line is `// se:template se/software-go-library <version>`, the template and version it derives from"
    - pattern: "\\s*text, err := os\\.ReadFile\\(\"release\\.toml\"\\)"
      says: "the test that holds the library's Version to release.toml's"
---

## README.md

````markdown
# {{name}}

```sh
git clone https://github.com/<owner>/<repository> {{name}} && cd {{name}} && ./RUNME.sh ./...
```

That line gets {{name}}, installs what the machine lacks and runs the library's tests; it exits
non-zero when anything is broken. The [full documentation](docs/index.md) starts there;
`<owner>/<repository>` is where you got {{name}} from.

## What it is

{{says}} A project takes it as a go.mod require pinned to a release tag, so its components share
one library and depend on nothing above them.

## Read on

- [Upgrading](docs/upgrading.md): the steps across each major release.
- [The agent guide](AGENTS.md): everything here stays publishable.

License: MIT, see [LICENSE](LICENSE).
````

## se.toml

````toml
# se:template {{template}} {{version}}
# SE's settings for {{name}}, read when SE works on it: they pin no SE version, so SE works on
# {{name}} at the SE that runs.
[project]
# The commit identity sync sets where the machine sets no public_identity.
identity = "<name> <name>"
integration_branch = "main"
# Every push to the integration branch runs SE's public check first.
public_check = true

# {{name}}'s declaration for the generic RUNME: what it needs on a machine with only its package
# manager, and its command line, the library's tests. RUNME.sh's header owns the format.
[runme]
lines = [
    'path /usr/local/go/bin',
    'path ~/go/bin',
    'need git command git',
    'get git winget Git.Git',
    'get git apt git',
    'get git dnf git',
    'get git brew git',
    'need go command go',
    'get go winget GoLang.Go',
    'get go apt golang-go',
    'get go dnf golang',
    'get go brew go',
    'run go -C "$RUNME_ROOT" test',
]

# A landing moves main to the tested landing commit, the integrator's own.
[integrate]
landing = "fast-forward"

# The library's Go tests.
[tests]
command = ["go", "test", "./..."]
target_seconds = 30
limit_seconds = 60
````

## go.mod

````go
// se:template se/go-module 1.0.0
// {{says}}
module {{name}}

go 1.24
````

## {{package}}.go

````go
// se:template {{template}} {{version}}

// Package {{package}}: {{says}}
//
// Slot: say here what the package offers and who imports it.
package {{package}}

import (
	_ "embed"
	"regexp"
)

//go:embed release.toml
var release string

// Version is the library's version, read from release.toml, the one file that holds it, which
// each landing raises and the release cuts as its tag: derived, never copied.
var Version = version(release)

// version is the value of release.toml's line version = "<major>.<minor>.<patch>".
func version(text string) string {
	found := regexp.MustCompile(`(?m)^version = "([^"]+)"`).FindStringSubmatch(text)
	if found == nil {
		panic(`release.toml names no version = "<major>.<minor>.<patch>"`)
	}
	return found[1]
}
````

## version_test.go

````go
// se:template {{template}} {{version}}

package {{package}}_test

import (
	"os"
	"regexp"
	"testing"

	"{{name}}"
)

// The built package's Version is the one release.toml names on disk, which the release cuts as
// its tag.
func TestVersionIsTheOneReleaseTomlNames(t *testing.T) {
	text, err := os.ReadFile("release.toml")
	if err != nil {
		t.Fatal(err)
	}
	found := regexp.MustCompile(`(?m)^version = "([^"]+)"`).FindSubmatch(text)
	if found == nil {
		t.Fatal(`release.toml names no version = "<major>.<minor>.<patch>"`)
	}
	if string(found[1]) != {{package}}.Version {
		t.Fatalf("Version is %s, release.toml names %s", {{package}}.Version, found[1])
	}
}
````

## templates/README.md

````markdown
# Templates

The templates of this library's language live here, found and pinned as SE's template
repositories are.
````

## .github/workflows/check.yml

````yaml
# se:template {{template}} {{version}}
# {{name}}'s CI, the one check main's ruleset requires by its name `check`: on every pull request,
# every push to main and nightly. It fails where `gofmt -l` lists a file, vets the library, runs its
# tests and its README's one command, as a person would on a fresh machine.
name: check

on:
  pull_request:
  push:
    branches: [main]
  schedule:
    - cron: "23 3 * * *"

permissions:
  contents: read

jobs:
  check:
    runs-on: ubuntu-26.04
    steps:
      - uses: actions/checkout@v7
      - uses: actions/setup-go@v6
        with:
          go-version-file: go.mod
      - name: The library is formatted
        run: |
          unformatted=$(gofmt -l $(git ls-files '*.go'))
          if [ -n "$unformatted" ]; then
            echo "::error::gofmt -l lists files not formatted: $(echo $unformatted); run gofmt -w on them"
            exit 1
          fi
      - name: The library vets
        run: go vet ./...
      - name: The library's tests pass
        run: go test ./...
      - name: The README's one command runs
        run: ./RUNME.sh ./...
````

## .github/workflows/hot.yml

````yaml
# se:template {{template}} {{version}}
# {{name}}'s hot tests: each test named `TestHot...` meets its real outside service, nightly and by
# hand, with HOT=1. No required check: a failure blocks no unrelated work, and opens an issue, or
# comments on the one still open. While the library has none, the run passes.
name: hot

on:
  schedule:
    - cron: "41 2 * * *"
  workflow_dispatch:

permissions:
  contents: read
  issues: write

jobs:
  hot:
    runs-on: ubuntu-26.04
    steps:
      - uses: actions/checkout@v7
      - uses: actions/setup-go@v6
        with:
          go-version-file: go.mod
      - name: The hot tests pass
        env:
          HOT: "1"
        run: go test -count=1 -run '^TestHot' ./...
      - name: A failure opens an issue
        if: failure()
        env:
          GH_TOKEN: ${{ github.token }}
          RUN: ${{ github.server_url }}/${{ github.repository }}/actions/runs/${{ github.run_id }}
        run: |
          title="hot test failed"
          body="The hot tests failed: ${RUN}."
          open=$(gh issue list --repo "$GITHUB_REPOSITORY" --state open --search "\"$title\" in:title" --json number --jq '.[0].number')
          if [ -n "$open" ]; then
            gh issue comment "$open" --repo "$GITHUB_REPOSITORY" --body "$body"
          else
            gh issue create --repo "$GITHUB_REPOSITORY" --title "$title" --body "$body"
          fi
````
