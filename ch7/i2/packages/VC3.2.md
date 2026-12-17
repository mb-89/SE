---
id: VC3.2
title: Pull requests and releases
group: VC3
kind: port
serves: [IF6.d, F15.f]
in: [VC3.1]
do: "Open pull requests and publish releases and pages through the port."
out: pull request and release calls
where: [se/internal/io/github/pulls.go]
test: "against the fake and once against GitHub"
estimate_min: 100
---
# VC3.2 Pull requests and releases

Outcome: SE elements can open a package's pull request that closes its issue when merged, and publish a release
with its notes and files, through the same forge door and fake as the issues.

## For the person

1. The forge door gets three kinds of calls: pull requests (open, read, list), releases (make one on a pushed tag,
   attach files), and pages (read the site and set its source branch). The fake GitHub serves them all.
2. A package's pull request names its issue with "Closes #<n>", so GitHub closes the issue only when the pull
   request is merged (IF6.d). SE never closes a package issue itself.
3. **Pages:** SE publishes pages from a branch (`gh-pages`): the page files are pushed by a gate (DEC-U82), and the
   forge only points the site at that branch. Rejected: GitHub's deployment API, which needs a GitHub Actions
   build, and SE runs no CI (C13).
4. **No test writes to GitHub** (DEC-U40, as VC3.1). "Once against GitHub" is a read-only probe with `SE_REAL=1`
   (list pull requests and releases of this repository). Risk: the first real write happens in real use.
5. The card's folder `io/github/` is named by product; the code goes to `io/forge/pulls.go` (DEC-U67: doors by role).

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| G1 | New port `forge.Pulls` in `se/internal/io/forge/pulls.go`: `OpenPull(repo, Pull) (PullRef, error)`, `GetPull(repo, n)`, `ListPulls(repo, head)`. `Pull{Head, Base, Title, Body, Draft}`; `PullRef{Number, URL, State, Merged, MergeCommit}`. | IF6.b "pull requests". One door for the forge (VC3.1). | A separate door per resource: three doors with one token rule. |
| G2 | `OpenPull` first lists open pull requests of the head branch; one found is returned, not doubled. | Write once (VC3.1): a retry must not open a second pull request. | Open blindly: two pull requests per package after a lost answer. |
| G3 | The body ends with `Closes #<issue>` when the caller gives an issue. | IF6.d test: "an issue closes only after its package's pull request is merged". GitHub does it on merge. | SE closes the issue after a merge it sees: SE may never see it. |
| G4 | New port `forge.Releases`: `MakeRelease(repo, Release) (ReleaseRef, error)` on an existing pushed tag, `Attach(repo, id, name, data)`, `GetRelease(repo, tag)`. Release notes come from the caller (git-cliff, DEC-9f). A tag that is not on the remote is refused. | F15.f; the tag is Git's (VC1), pushed by a gate. | Let GitHub make the tag: a second tag source. |
| G5 | `MakeRelease` on a tag that has a release returns it; `Attach` of a name that exists replaces it. | Write once; a rerun is safe. | |
| G6 | Pages: `PagesSite(repo) (Site, error)` and `SetPagesSource(repo, branch, path)`. | For the person 3. | Deployment API. |
| G7 | Same rules as VC3.1: token from `GH_TOKEN` or `GITHUB_TOKEN`, ETag on reads, the API version header, errors as Q5 refusals naming the call. | One door, one way. | |
| G8 | The fake GitHub of VC3.1 gets pull requests, releases with files, and pages, with a `Merge(n)` helper that closes issues named by `Closes #n`. | The suite runs on the fake and the real HTTP code alike. | |
| G9 | No hub contract here: no `host/pulls` or `host/releases` name exists in `contracts.cue`. The callers (WQ4, CK5.6) reach the port through their element; a contract change is theirs. | The card names no names; contracts do not change here. | Add the names now: a contract change this card does not own. |

## Interfaces

- **Element → forge door (new Go calls).** Who: Work (the package's pull request, WQ4), the release step (CK5.6),
  pages (PG). Through: `se/internal/io/forge`, interfaces `Pulls`, `Releases`, `Pages`; fake `issues.Fake` extended.
  - `OpenPull(repo, Pull{Head, Base, Title, Body, Issue}) → PullRef{Number, URL, State, Merged, MergeCommit}`.
  - `MakeRelease(repo, Release{Tag, Name, Notes, Draft, Prerelease}) → ReleaseRef{ID, URL, Tag}`;
    `Attach(repo, id, name, data) → Asset{Name, Size, URL}`.
  - `PagesSite(repo) → Site{URL, Branch, Path}`; `SetPagesSource(repo, branch, path)`.
- **Forge door → GitHub (new routes).** HTTPS REST, API version as VC3.1:
  `GET/POST /repos/{o}/{r}/pulls`, `GET /repos/{o}/{r}/pulls/{n}`; `POST /repos/{o}/{r}/releases`,
  `GET /repos/{o}/{r}/releases/tags/{tag}`, `POST uploads.github.com/repos/{o}/{r}/releases/{id}/assets?name=`;
  `GET/POST/PUT /repos/{o}/{r}/pages`.
- **The person.** No new command. A token needs the scopes for pull requests, contents and pages.

## Tests

Contract suite run on the fake door and on the real door against the fake HTTP server; one read-only probe on GitHub.

- G-T1 `a pull request closes its issue only when merged` (IF6.d): open with `Issue: 12`; issue 12 stays open; after
  the fake's `Merge`, it is closed.
- G-T2 `a second OpenPull of one head returns the first`.
- G-T3 `a release on a pushed tag with one file`; G-T4 `a release on a tag not on the remote is refused`.
- G-T5 `a rerun of MakeRelease and Attach changes nothing more`.
- G-T6 `pages point at gh-pages`: `SetPagesSource`, then `PagesSite` gives the branch.
- G-T7 `no token is refused` with the remedy, for each call.
- G-T8 `an unchanged list costs no rate` (ETag) for pull requests.
- Probe with `SE_REAL=1`: list pull requests and releases of this repository; no write.

## Open

1. **Who opens the package's pull request.** WQ4.2 pushes `work/<id>`; the pull request is opened by the gate that
   hands it in or by the integrator. That caller and its contract name are a later card's.
