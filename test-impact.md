# Impact-based test selection: prior art and the old systems' lessons

Research note, 2026-12-06. Input for SE's design, not a design.

- **Target model:** during work, only the tests a change affects run. An affected test that has not passed since the change is an open error. Open errors block landing on dev or main, and a release needs all of them green.
- **Legend:** [V] means checked against the primary source in this session. [S] means secondary sources or vendor marketing only. [U] means from memory and not checked, so verify before citing.
- **Old-system references:** Q = `/home/user/mb-89/quackitect` (`git show origin/vN:<path>`), K = `/home/user/mb-89/kern`, S = `/home/user/SE`. `S#n` is GitHub issue mb-89/SE#n.
- **Stance given as input:** in doubt, a test is *not* affected, and only a release runs the full suite. In this note:
  - an **allow-list** tool runs only tests it can positively link to the change; an unknown change selects nothing;
  - a **deny-list** tool runs everything unless it can prove a test unaffected; an unknown change selects everything.
  - Section 2.1 classifies the tools by this.

## 1. Outside prior art

### 1.1 Go test cache (`go test` package-level reuse)

- **Mechanism:**
  - In package list mode (`go test ./...`), `go test` caches *successful* package results.
  - A hit needs the same test binary, which hashes the package and all its compiled dependencies, and only "cacheable" flags (`-run`, `-short`, `-v`, `-timeout`, `-coverprofile`, and a few more).
  - Files the test opens or stats, and env vars it reads, are logged through `testlog` and hashed into the key.
  - `-count=1` is the idiomatic way to turn the cache off. [V] https://tip.golang.org/src/cmd/go/internal/test/test.go
- **Selecting packages from a diff:**
  - The Go cache does not select anything; it only skips packages whose inputs did not change.
  - Tools like DigitalOcean `gta`, `affected`, `slim` and `cascade` take a git diff, walk `go list -deps` in reverse, and print the affected packages for `go test`. [S] https://www.digitalocean.com/blog/gta-detecting-affected-dependent-go-packages
- **Misses:**
  - Files outside the module, GOPATH and GOROOT are not tracked ("Do not recheck files outside the module..."). [V]
  - Inputs read by a child process (exec), over the network, or from a server the test starts are not seen. [U]
  - Temp paths that differ per run defeat the cache (golang/go#29111). [S]
  - It is hard to see why a run missed the cache (golang/go#35301). [S]
  - Granularity is the package: one changed file reruns every test in the package.
- **Cost:** free, built in, and local (`GOCACHE`). CI needs the cache dir restored to benefit.
- **Languages:** Go only.

### 1.2 pytest-testmon (coverage-based, per test)

- **Mechanism:**
  - Runs tests under coverage.py.
  - Splits source into blocks (function bodies with "holes") and stores a checksum per block, plus each test's set of blocks, in `.testmondata` (SQLite).
  - A test reruns when any block it executed changes; unexecuted code is ignored by design. [V] https://testmon.org/determining-affected-tests.html
- **Misses:**
  - Limits are "pretty much the same" as coverage.py's. [V]
  - Data files, templates and config are not tracked. Declaring file dependencies is only a roadmap item. [S]
  - Changes to module-level or class-level globals are missed when no function in the module runs (open issue). [S]
  - Subprocesses are covered only if coverage is hooked into every Python process. [S]
  - It also watches installed library versions, which makes `.testmondata` hard to share across machines (the reason the `pytest-testmon-skip-libraries` fork exists). [S]
  - Hidden test-order dependencies (shared global state) show up as inconsistent results. [S]
- **Cost:**
  - Coverage overhead on every run [U on its size].
  - A first full run to build the map.
  - xdist is supported since v1.4. [S]
  - Has a CI mode (testmon.org/ci). [S]
- **Languages:** Python only.

Close relatives:

- **Ekstazi (Java) / Ekstazi# (.NET):**
  - Dynamic, file-level dependencies per test class, with checksums.
  - STARTS is the static, class-level counterpart, with similar end-to-end time.
  - Ekstazi# cut executed tests by about 76% beyond module-level selection. [S] https://users.ece.utexas.edu/~gligoric/papers/VasicETAL17EkstaziSharp.pdf
- **Datadog Test Impact Analysis:**
  - Per-test coverage compared with the changed files.
  - "Tracked files" (Dockerfile, Makefile, lockfiles, ...) force a full run.
  - Data files of data-driven tests are explicitly *not* detected; the workaround is tracked files or "unskippable" tests.
  - Limits: a commit touching more than 5,000 files, or a test covering more than 16,000 files, is not skipped.
  - Languages: .NET, Java, JS, Swift, Python, Ruby and Go. Paid SaaS. [V] https://docs.datadoghq.com/tests/test_impact_analysis/
- **Codecov ATS:** Python only. Static analysis plus coverage "labels"; still beta. [S] https://docs.codecov.com/docs/automated-test-selection

### 1.3 Jest `--findRelatedTests` / `--onlyChanged`

- **Mechanism:**
  - Jest resolves `import`/`require` statically into a module graph.
  - `--findRelatedTests <files>` runs the tests that reach the given files.
  - `-o/--onlyChanged` and `--changedSince <ref>` take the files from git or hg.
  - `--watch` defaults to `-o`. [V] https://jestjs.io/docs/cli
- **Misses:**
  - The docs say `-o` "requires a static dependency graph (ie. no dynamic requires)". [V]
  - Non-JS files are seen only when imported.
  - No flaky handling and no cache of results across runs.
- **Cost:** none to set up. It parses the graph at every start (the haste map is cached).
- **Languages:** JS/TS.

### 1.4 Build-graph "affected": Bazel, Pants, Nx

- **Bazel:**
  - **Mechanism:** every test is a target with declared `srcs`, `deps` and `data`. A test result is cached under the digest of all its inputs. "(cached) PASSED" is reused; failures are not cached.
  - **Affected targets:** `bazel-diff` and `target-determinator` compute affected targets between two revisions. Aspect's `cache diff` asks the remote cache which tests would miss. [S] https://aspect.build/blog/selective-testing-with-cache-diff.md
  - **Misses:** inputs that are not declared. The sandbox turns many of them into build errors rather than silent misses [U]. Tests tagged `external` (non-hermetic) are never cached. `bazel-diff` flags targets whose inputs changed even when the output is byte-identical. [S]
  - **Flaky tests:** `flaky = True` or `--flaky_test_attempts=N` reruns a failing test, and passes after retry are reported FLAKY. [S]
  - **Cost:** the highest of all. Every package needs BUILD files (Gazelle can generate them for Go and Python), a hermetic toolchain and a remote cache. [S]
  - **Languages:** any.
- **Pants:**
  - **Mechanism:** dependency *inference* from Python and Go imports, file-level targets, and `--changed-since=<ref> --changed-dependents=transitive`. [V] https://www.pantsbuild.org/stable/docs/using-pants/advanced-target-selection
  - **Data files:** optional `[python-infer].assets` infers dependencies on data files from string literals that look like paths (`# pants: no-infer-dep` silences one). [S] https://www.pantsbuild.org/2.16/reference/subsystems/python-infer
  - **Test results:** cached by input digest. [U]
  - **Misses:** a change in the lockfile marks every user of *any* third-party dependency changed, transitively (a documented gap). [V] Undeclared or uninferable `files`/`resources` are missed.
  - **Cost:** medium. BUILD files are mostly generated (`pants tailor`).
  - **Languages:** Python, Go, JVM, Shell and more.
- **Nx:**
  - **Mechanism:** a project and task graph plus `inputs`/`namedInputs`. `nx affected -t test` takes the git diff and selects the tasks whose inputs changed, plus the tasks that read their outputs.
    - Nx 24 selects per task; Nx 23 and older select per project and all its dependents.
    - A lockfile change affects every task unless `projectsAffectedByDependencyUpdates: "auto"`.
    - `--explain` says why a task was selected. [V] https://nx.dev/docs/features/ci-features/affected
  - **Misses:** undeclared inputs or outputs, and files changed by sync generators. "Ultracache" (2026, Nx Cloud) selects from the files each task actually read in CI, which closes that gap. [V on the docs claim]
  - **Results:** remote cache replays task output.
  - **Cost:** low to medium for JS. Go and Python are covered through community plugins. [U]
  - **Languages:** JS/TS natively.

### 1.5 Microsoft Test Impact Analysis (Azure Pipelines, VSTest)

- **Mechanism:**
  - A data collector records per-test dynamic dependencies (file level) for `.cs` and `.vb` files.
  - A commit runs its impacted tests plus previously failing and newly added tests. [V] https://learn.microsoft.com/en-us/azure/devops/pipelines/test/test-impact-analysis
- **Handling of unknowns:**
  - "Safe fallback": a commit TIA cannot reason about, such as HTML/CSS or "an unknown file type", runs all tests.
  - `TIA_IncludePathFilters` scopes it or ignores file types.
  - A configurable periodic full run is "recommended".
  - The suggested way to validate TIA is to run the selected tests, then all tests, and compare.
  - Custom XML dependency maps extend it to other languages or to multi-machine setups. [V]
- **Misses / not supported:** multi-machine topology, data-driven tests, adapter-level parallel runs, .NET Core and UWP. With VS2015, tests run serially and coverage is not collected. [V]
- **Cost:** a tick box in VSTest v2, plus the collector's overhead. The docs still target VSTest v2 and VS2015+, so it is effectively legacy. [S]
- **Languages:** .NET Framework managed code only. Others need a hand-made map.

### 1.6 Google TAP

- **Mechanism:**
  - Blaze BUILD dependencies give, per changelist, the set of AFFECTED test targets.
  - Running every affected target per CL is too costly (it can be millions). So TAP cuts a "milestone" about every 45 minutes at peak and runs, once, every target affected since the last milestone, at its latest affecting CL.
  - A target not yet run "remains AFFECTED, until (if) run on demand". [V] Memon et al., ICSE-SEIP 2017, https://research.google/pubs/pub45861/
  - Presubmit runs as well. [U on its exact scope]
- **Numbers (2016):**
  - 150M test runs a day.
  - Of 5.5M affected targets in a month, only 63K ever failed.
  - 1.23% of executions found a breakage or fix, and pass:fail per change is 99:1.
  - Targets more than 10 dependency edges from the change rarely fail. [V]
- **Misses / limits:**
  - Coverage-based selection was rejected: no cross-language instrumenter, churn makes coverage stale, and the overhead is too high.
  - "Rerun what failed recently" was rejected because it would mostly rerun flaky tests. [V]
  - An earlier coverage tool (Testar, 2006) "cannot automatically determine which tests depend on a given resource file". [S] https://martinfowler.com/articles/rise-test-impact-analysis.html
- **Cost:** the whole Blaze/monorepo infrastructure.
- **Languages:** all of Google's.
- **Note for SE:** TAP's AFFECTED state, "affected and not yet run green", is the closest prior art to the "open error" in the target model.

### 1.7 Predictive test selection: Meta, Launchable / CloudBees, Develocity

- **Meta (Machalica et al., ICSE-SEIP 2019):**
  - **Problem:** build-dependency selection picked on the order of 10^4 tests per change, and about 99.9% of them passed.
  - **Mechanism:** a gradient-boosted model over change features (files, extensions, authors), test history and the graph distance between changed files and the test. It is retrained automatically and replaced only when it meets thresholds (for example, selection rate below 0.3 at 0.9 recall).
  - **Results:** fewer than a third of the tests, over 95% of individual failures and over 99.9% of faulty changes caught, and half the infrastructure cost. [V] https://arxiv.org/abs/1810.05286
  - **Misses:** by design it is not conservative, so some real failures are missed.
  - **Flaky tests:** training labels must separate flaky failures from real ones, otherwise the model learns to predict flakes. Retries are used to de-flake, and the paper treats its flake estimate as a lower bound. [V]
- **Launchable, now CloudBees Smart Tests:**
  - Launchable was described as ML on test and code history.
  - The current docs say it ranks tests by "semantic similarity between the application source code and the test source code", adjusted by last failure and flakiness. It uses no coverage and works from the first run. [V] https://docs.cloudbees.com/docs/cloudbees-smart-tests/latest/features/predictive-test-selection/how-we-select-tests
  - An observation mode builds a "confidence curve", and you pick a target by confidence, time or percentage. [S]
  - Framework-agnostic: a CLI records test reports. Paid SaaS.
- **Develocity PTS (Gradle/Maven):**
  - ML on Build Scan history, with Conservative, Standard and Fast profiles and a simulation before enabling.
  - Flaky outcomes are filtered from training.
  - Gradle itself advises using it later in the lifecycle (post-merge, nightly, release-ready). The vendor claims 35-70% time saved. [S] https://docs.gradle.com/develocity/predictive-test-selection
  - JVM only.
- **Cost of all three:** history (or SaaS indexing), sending code or metadata to a vendor, and a full run somewhere to catch what was skipped.

### 1.8 Consumer-driven contracts: Robinson (2006) and Pact

- **Robinson, "Consumer-Driven Contracts: A Service Evolution Pattern"** (martinfowler.com, 12 June 2006). [V] https://martinfowler.com/articles/consumerDrivenContracts.html
  - **Mechanism:** each consumer states only the parts of a provider it relies on (a "consumer contract"). The provider adopts these as tests, run with each build or as runtime checks.
  - The union of the consumer contracts is the "consumer-driven contract", the mandatory set of exportable elements.
  - The provider can change anything no consumer asserts, and sees "which consumers depend on what".
  - **Liabilities he names:**
    - fits only a closed community of known services;
    - adds protocol complexity;
    - "a breaking change is still a breaking change";
    - exposes coupling without reducing it.
- **Pact** (the main open-source implementation).
  - **Mechanism:**
    - Consumer tests run in the consumer's own suite against a Pact mock provider, and they write a pact file: one minimal expected request and response per interaction.
    - Provider verification replays each interaction against the real provider and compares the response with the minimal expectation. "Provider states" set up the data an interaction needs first.
    - Consumer and provider are never started together. [V] https://docs.pact.io/getting_started/how_pact_works
  - **Stopping the spread, through the Pact Broker:**
    - Pacts are stored per consumer version.
    - The `contract_requiring_verification_published` webhook fires only for provider versions (main head, deployed or released) that have *no* verification result for that pact *content*.
    - Republishing identical content "inherits the verification from the previous publication" and is marked "pre-verified" or "pre-failed". [V] https://docs.pact.io/pact_broker/webhooks
    - `can-i-deploy` reads the "Matrix" of consumer and provider versions verified against each other, and the versions recorded per environment, instead of deploying sets of applications together. [V] https://docs.pact.io/pact_broker/can_i_deploy
    - "Pending pacts" let a new consumer expectation fail without breaking the provider's build until the provider first meets it. [U on the details; kern copied the idea, §4.3]
  - **Misses:**
    - only what a consumer wrote down is protected; behaviour the consumer relies on but never asserted is invisible;
    - contracts are about messages, not provider behaviour (the docs warn against "general functional tests for the provider");
    - data-dependent checks and broker semantics are out of scope.
  - **Cost:** a mock per interaction, provider-state setup code, and a broker (self-hosted or PactFlow) to keep matrix history.
  - **Languages:** JVM, JS, .NET, Go, Python, Ruby, Rust and more, all through one shared core. [S]
- **How a contract keeps a change to a helper from retesting everything that uses it:**
  - The users test against the helper's *stated contract* (a mock or fake), not against the helper itself.
  - So a change inside the helper reruns the helper's own tests plus the verification of every consumer contract on it. It does not rerun the users' suites.
  - A user's suite reruns only when its own code changes, or when the contract it depends on changes, and a contract change is a content diff of the pact or interface.
  - Identical contract content reuses the earlier verification. The contract file acts as an early-cutoff point (§1.9) for test impact.
  - Robinson's caveat stands: the guarantee covers only what the contracts assert.

### 1.9 Early cutoff in build systems, and content hashes as the record of what passed

- **Early cutoff:** when a rebuilt task's result is unchanged from the previous build, its dependents are not rebuilt. The example is a comment added to `main.c`, which leaves `main.o` unchanged, so the link does not rerun.
- **"Build systems à la carte"** (Mokhov, Mitchell, Peyton Jones; ICFP 2018; expanded in JFP 2020) is the reference model. [V] https://www.microsoft.com/en-us/research/uploads/prod/2018/03/build-systems-a-la-carte.pdf
  - It splits a build system into a scheduler and a rebuilder.
  - **Minimality:** each task runs at most once per build, and only if its inputs changed.
  - **Early cutoff:** stop when a result is unchanged.
  - Rebuilders keep one of four kinds of record:
    - **dirty bit** (Make, Excel): no early cutoff;
    - **verifying traces** (Shake): hashes of the dependencies used last time; early cutoff;
    - **constructive traces** (Bazel, CloudBuild): the results too, shareable through a cloud cache; early cutoff;
    - **deep constructive traces** (Nix, Buck): hashes of terminal inputs only. These "cannot support early cutoff" beyond the levels skipped, and they require deterministic tasks.
- **Shake:** a verifying trace per key, with dynamic dependencies discovered while a task runs. If a task's result hashes the same, its dependents count as clean. [V, from the paper]
- **Bazel:**
  - Constructive traces plus a content-addressable cache: each action is keyed by the digests of its inputs.
  - An unchanged output digest leaves every downstream action key unchanged, so dependents (including test actions) are cache hits. The paper says Bazel "supports the early cutoff optimisation". [V]
  - Inputs travel as a Merkle tree of directory digests (the Remote Execution API). [U]
- **Nix:**
  - Input-addressed by default: an output path is the hash of the derivation's inputs, so any input change rebuilds every dependent. There is no early cutoff.
  - Content-addressed derivations (the experimental `ca-derivations` feature, RFC 62, shipped experimental since Nix 2.4) name outputs by their content. A byte-identical rebuild "short-circuits downstream rebuilds".
  - Status is still experimental, and a Nix pull request reports wrong "needs rebuilding" answers on cache hits. [S] https://wiki.nixos.org/wiki/Ca-derivations , https://www.tweag.io/blog/2020-09-10-nix-cas/
- **Go's own caches:**
  - The test cache keys on the test binary, so a dependency change that leaves the binary identical keeps "(cached)". [U whether the key uses the binary's content or its inputs]
  - Whether importers recompile when a dependency's export data is unchanged is also unchecked. [U]
- **Content hashes and Merkle trees as the record of what passed:**
  - **Git:**
    - Every directory in a commit is a tree object whose hash covers its entries' names, modes and child hashes (SHA-1, or SHA-256 in sha256 repositories).
    - `git rev-parse <rev>:<dir>` gives a directory's hash; `git ls-tree` and `git diff-tree` compare them.
    - Identical subtrees have identical hashes across commits and branches. A verdict keyed on the tree hash of exactly the inputs a test reads therefore stays valid wherever that subtree recurs, including after a rebase or merge that does not touch it.
    - The limit is that git hashes only tracked content. Untracked or ignored files, the environment and the toolchain are outside the hash. [V git object model; application to tests is inference]
  - **Where the same idea appears:**
    - Bazel's action cache and REAPI input roots;
    - Nix store paths;
    - Nx and Turborepo task hashes (hashes of declared inputs);
    - Pact's "pre-verified" inheritance for identical content;
    - Go's test cache;
    - in the old systems: quack v1's merkle-root verdict cache, SE's reuse key (the merged tree) and SE's resumable per-file verdicts (§4).
  - **Limit:** the record is only as good as the declared or observed input set. Every system in this note that keys on hashes also needed a "these inputs affect everything" list (lockfile, toolchain, the selector itself).

## 2. Known failure modes and how the tools handle them

| Failure mode | How tools handle it |
|---|---|
| **Non-code inputs** (config, data, templates, prose, goldens) | Bazel, Pants and Nx: declared or inferred inputs (Pants asset inference from string literals). MS TIA: unknown file type → run all. Datadog: "tracked files" → run all, plus unskippable tests. testmon and Jest: not seen. TAP and Testar: a known blind spot for coverage tools. |
| **Global/harness inputs** (lockfile, go.mod, conftest, toolchain, CI config) | Nx: lockfile → everything by default. Pants: lockfile → all third-party users. Datadog: tracked files. Go cache: in the binary hash. testmon: watches library versions. Usual answer: "run everything" lists. |
| **Dynamic imports, reflection, exec'd children** | Static graphs (Jest, Pants, `gta`) miss them; Jest says so outright. Coverage tools (testmon, Ekstazi, Datadog) see what actually ran, but not subprocesses unless instrumented. Go `testlog` sees files and env, not children. |
| **Stale map / cache invalidation** | Coverage maps go stale with churn. Responses: rebuild on run (testmon, Ekstazi), periodic full runs (MS TIA recommends one), or a nightly. Content-hash keys (Bazel, Go, Nx) avoid staleness but need complete inputs. A cache must also key on the tool's own version. |
| **Flaky tests** | Bazel `flaky`/`--flaky_test_attempts` (pass on retry = FLAKY). Meta, Develocity and CloudBees: down-weight or filter flakes in training. TAP: flakes are why "rerun recent failures" fails. Go: failures are never cached. Selection reduces flake exposure (fewer runs) but makes each red harder to attribute. |
| **New tests, previously failing tests** | MS TIA always adds both. Coverage tools must run a new test once to map it (JTestMe: not a candidate "until it is instrumented"). |
| **High fan-in code** (a util every test imports) | All graph and coverage methods select nearly everything. Testar's savings were "inconsistent" for this reason. Predictive selection is the only family that cuts here, at the price of misses. |
| **Coarse granularity** (package, project, target) | Go: package. Nx before v24: project. Bazel: target as written. Finer means more bookkeeping. |
| **A change to a widely used helper** | Contracts (§1.8): users test against the contract, so only the contract's verification reruns. Early cutoff (§1.9): if the helper's built output or interface is unchanged, dependents stay cached. Neither helps when the helper's *behaviour* changes in a way no contract asserts. |

### 2.1 Allow-list or deny-list: what a tool does when in doubt

| Allow-list: in doubt, not run | Deny-list: in doubt, run (or run all) |
|---|---|
| Jest `--findRelatedTests`/`-o`: dynamic requires and unimported files select nothing | Go test cache: reruns unless binary, files and env are proven unchanged |
| `go list` reverse-dependency tools (`gta`, `affected`, `slim`): embedded or data files select nothing | Bazel test cache: reruns unless every declared input digest matches; `external` tests always run |
| Pants `--changed-since`/`--changed-dependents`: only the graph's dependents (but a lockfile change goes broad) | MS TIA: an unknown file type runs all tests; new and previously failing tests always run |
| Nx `affected`: only tasks whose declared inputs changed (but a lockfile change runs everything by default) | Datadog TIA: everything runs unless coverage proves it skippable; tracked files and unskippable tests force a run |
| `bazel-diff`/`target-determinator`: only affected targets (safe only because the graph is hermetic) | testmon for code: a new test or a changed executed block runs |
| Google TAP: only AFFECTED targets, batched (complete graph); not run means still AFFECTED | SE `impact_selection.py`: falls back to *everything* when it cannot decide (§4.1) |
| Predictive selection (Meta, CloudBees/Launchable, Develocity): only the top-ranked tests | quack v4 `se test`: whole battery on triggers, maps missing, or more than 40% selected (§4.2) |
| Consumer-driven contracts/Pact: only interactions someone asserted; a provider verifies only pacts that lack a result | |
| testmon for non-Python files: a data, template or config change selects nothing | |
| quack v4's "Uncovered" list: changed files no test reaches are reported, not run (§4.2) | |

- Allow-list tools that are safe in practice owe that to a complete graph (Bazel, TAP) or a stated contract (Pact), not to the selector.
- Allow-list tools without either (predictive selection, Jest with dynamic requires) accept misses and rely on a later full run. Gradle recommends its predictive selection for post-merge, nightly or release builds; Meta measured about 95% of failures caught.
- Every deny-list tool turns an incomplete input list into extra runs, never into misses.

## 3. Comparison

| Approach | Change → tests by | Safe (no misses)? | Setup cost | Run cost | Go | Python | Non-code inputs |
|---|---|---|---|---|---|---|---|
| Go test cache | content hash of binary, files and env read | yes within the module; no for exec, network, outside files | none | none | yes | no | files opened inside the module |
| `go list` reverse deps (`gta`) | static import graph, package level | no for embed/data/exec | low | `go list` | yes | no | no |
| pytest-testmon | per-test coverage, block checksums | mostly; misses data, globals, subprocesses | low | coverage overhead | no | yes | no |
| Jest related/onlyChanged | static import graph | no dynamic requires | none | low | no | no (JS) | only if imported |
| Bazel (+ bazel-diff) | declared build graph + hashed inputs | yes if hermetic | very high | low with remote cache | yes | yes | declared `data` |
| Pants | inferred import graph + hashed inputs | mostly; lockfile coarse | medium | low | yes | yes | declared or inferred assets |
| Nx affected | project/task graph + declared inputs | if inputs are complete | low to medium (JS) | low | plugin | plugin | declared inputs; Ultracache traces reads |
| MS TIA | per-test dynamic file deps | falls back to all on unknowns | low (.NET) | collector overhead | no | no | unknown type → all |
| Datadog TIA | per-test coverage | tracked files → all | low, SaaS | coverage overhead | yes | yes | tracked-files list |
| Google TAP | Blaze graph, batched milestones | yes, but delayed | monorepo-scale | huge, amortized | yes | yes | declared in BUILD |
| Meta predictive | ML on change, history, distance | no (~95% of failures) | high (data, ML ops) | low | any | any | as a model feature only |
| CloudBees / Launchable | semantic similarity + flake/failure history | no (confidence target) | low, SaaS | low | any | any | not stated |
| Develocity PTS | ML on build history | no (profiles) | medium, SaaS | low | no (JVM) | no | not stated |
| Consumer-driven contracts / Pact | stated consumer needs, verified at the provider; content-hashed pacts | for asserted interactions only | medium (mocks, provider states, broker) | low; verification only on new content | yes | yes | not applicable (message contracts) |
| Early cutoff (Shake, Bazel, Nix CA) | unchanged output hash stops propagation | yes if tasks are deterministic and inputs complete | comes with the build system | hashing | via Bazel or Nix | via Bazel or Nix | as hashed inputs |
| Git tree hash as verdict key | hash of the subtree(s) a test reads | tracked files only | low | `git rev-parse` per directory | any | any | tracked ones only |

Every tool that skips tests also runs everything somewhere: nightly, periodically, or at milestones. Every dependency-based tool keeps a "run everything if X changed" list.

## 4. The old systems

### 4.1 SE (`/home/user/SE`, Oct to Dec 2026)

**What it did, in order**

1. **Focused tests by the worker's judgment; the full suite at landing.**
   - Budget: `target_seconds = 60`, `limit_seconds = 120` (S:se.toml `[tests]`, S:docs/tests.md "Test budget").
   - Mid-November suites ran 42-70 s (S:docs/retro-2026-11-13-to-24.md, suite-time column).
2. **Selection by judgment failed.**
   - About 45 steps in 12 chapters passed their focused tests and were refused only by the full suite, CI or landing. The refusals came from docs paragraph lint, generated goldens, registry and guard tests, the Go suite, and hygiene.
   - The retro called this "the window's biggest cost" (S#1818 `focused-tests-follow-changes`, still open; retro S#1810 findings 20 and 24).
   - Retro rows ask again and again for a "focused-test map" from paths to tests (rows #941, #956, #959, #1347, #1678 in that retro doc).
3. **The suite ran many times per tree.**
   - It ran three times per landing (S#2026 `suite-once-per-tree`).
   - PR description and label edits re-ran it (S#1641 `edits-skip-the-suite`).
   - `deliver` ran it inline for more than 10 minutes with no progress shown (S#2390).
   - A worker spent a 7-minute run on code that had not changed (S#2395), and 35 minutes on a branch with no new code (S#2394).
   - Fix: reuse keyed on the merged tree (S:scripts/ci_reuse.py, S:docs/tests.md "One suite run per tree").
4. **Time budgets refused correct work** on slow machines until they became record-only (S#2023 `slow-suites-never-refused`).
5. **The battery broke down.**
   - By 2 Dec the full battery aborted after more than 90 minutes, and the owner bypassed it in CI (S#2327, commit `7a89c8b5`, `temp_bypass`).
   - S#2339 `battery-observability` found the causes, none of them selection:
     - a Windows lock hang;
     - 600 s per-test hang bounds;
     - xdist crashing the whole run when it replaced a worker;
     - `go run` once per test case;
     - a 77 s fixture serialized under a lock on each worker;
     - 10-19 s per Go test binary to build and start, part of it antivirus scanning of new executables (also S#2362);
     - a 12.9 s plugin-layout build on every pytest start.
   - After S#2343 `battery-fast`, one full run took 777.9 s:
     - 3,633 tests;
     - pytest 220 s on 28 workers;
     - Go 86 s;
     - the eight "suites beside" 417 s, more than half.
   - S#2360 counted 67 to 76 processes in one run.
6. **Impact selection** (S#2334, S:scripts/impact_selection.py, S:docs/tests.md "Selected runs", 2 Dec).
   - **Python:** an AST import graph, plus SE's own dynamic loads (`sibling("x")`, `import_module`), plus string literals that name a changed path or folder.
   - **Go:** the owning package, plus `go list -test -deps` dependents, plus packages that read SE's root and name the file.
   - **`se.toml [tests.selection]`:** `map` for paths no graph sees (guidance/, templates/, skills/, agents/, docs/), `everything` (pyproject.toml, uv.lock, go.mod), and `fixtures` (paths a conftest fixture reads).
   - **Everything runs when:** a `conftest.py` or harness module changed, the selector itself changed, a file does not parse, or the change cannot be read.
   - **Nightly:** `--full`.
   - **Measured, out of 124 test files:**
     - a test file alone → 1 file;
     - `scripts/readme.py` → 2;
     - a guidance rule → 18;
     - `templates/work.md` → 20 files and 15 Go packages;
     - `components/checks/hygiene.go` → 80;
     - `scripts/verdicts.py` → 84 files and 16 Go packages.
7. **Resumable verdicts.**
   - Each test file and Go package records a verdict keyed on the hash of what it reaches (S:docs/tests.md "Resuming the battery").
   - A Go package that reads SE's root hashes every tracked file outside its module, so it reruns on almost any change.
8. **The test door.**
   - A hook refuses `pytest` and `go test` run by hand, and runners stop unless `SE_TEST_DOOR` names their checkout (S#2399, S:docs/tests.md "The test door").
   - The variable is kept stable on purpose, because Go's cache keys on env vars a test reads.
9. **Still open:**
   - skip the suite for version-only stamps (S#2425);
   - test platform modules only when their module or contract changes (S#2426);
   - land on the local verdict (S#2350);
   - suite options workers scripted by hand: `--at`, `--dry-run`, `--failed-only`, `--only` (S#2359);
   - cap processes (S#2360).

### 4.2 quackitect (Q, branches v1 to v5, Jun to Oct 2026)

- **v1 (Go engine):**
  - A verdict cache keyed on the workspace's merkle root plus the running binary's own sha256 (Q@v1:product/engine-go/i22_laws.go `batteryCacheKey`).
  - The binary hash was chosen because a version constant someone forgets to bump serves stale verdicts (Q@v1:spec/decisions/adr-build-identity.md).
  - The selftest rode every build and was slow (>2 s) in 39 of 59 calls, so a fast tier was split off (Q@v1:spec/iterations/i0021_field_ux/req-selftest-tiers.md).
  - 72 selftest calls in one window, 35 of them failing (Q@v1:spec/iterations/i0022_engine_laws/M1-frame.md).
- **v3 (TypeScript):**
  - One session ran the full battery about 60 times in two hours, mostly to answer single-test questions.
  - Two gates, "no battery while a scoped run fits" and "no more scoped runs past a threshold", closed on each other, so no test call was legal for four milestones.
  - Fix: the engine decides the scope from the diff, the agent cannot widen or narrow it, and an unchanged tree answers "nothing" (Q@v3:spec/trace/design-spec/dsp-lane-door.md "The scope economy", "The engine decides what gets tested").
  - Battery wall time is the slowest file: `refs.test.ts` took 99 s of a 508 s battery (Q@v3:spec/iterations/i12-performance-hold-the-one-second-rule-on-/record.md).
- **v4 (Go), the most complete selector:**
  - `se test` takes the delta against the snapshot made when the work token was taken (Q@v4:src/engine/tests.go).
  - It keeps a per-test *line* coverage map in the index, built "the way pytest-testmon and Ekstazi map theirs": one `-cover` test binary per package, one run per test. The map "heals through use" (Q@v4:src/engine/testmap.go).
  - Checks that are whole processes declare `// reads: <globs>`. A check that declares nothing runs only with the whole battery.
  - The whole battery runs when:
    - a trigger changed (checks, schemas, `go.mod`/`go.sum`, toolchain config);
    - a package has no map yet;
    - the selection is over 40% of a suite of at least 20 tests.
  - A skipped trigger is recorded as a battery the branch `Owes` before merge.
  - The run waits 45 s, then reports where the result will land, because the agent harness cuts a tool call at 60 s.
  - The gate is "a new failure against a recorded baseline", not absolute red. The battery was red all afternoon with 3-6 failures from other agents, and the agent pushing was never the one who broke it (Q@v4:spec/design_input/nothing-broken-lands.md, Q@v4:spec/work/wk-814acc87a2.md).
  - A red check that names only files outside the delta is "the project's red", not this token's. A Go test is never excused (Q@v4:src/engine/testedgate.go).
  - The battery was 70 s, and timing it while several agents were on the box measured the load (Q@v4:spec/work/wk-b5457ab991.md).
- **v5 (Go + JS):**
  - No selection. `./RUNME.sh check` runs the full battery and writes a stamp per commit, which `branch done` and pre-push read (Q@v5:spec/design_output/work.md "The battery answers first").
  - The battery grew from 90 s to 11 min across four branches, and "nobody saw it, because no run kept its time". Two cases fetched binaries from the network, and 200 Vale spawns at once turned green cases red under load (Q@v5:spec/rationales/effect.md §5, §7).
  - Go's cache did not help: `src/quack` "reruns on nearly every commit, because its tests read the whole tree and the Go test cache keys on the files a test opens" (Q@v5:spec/tickets/check-patterns-compile-once.md).

### 4.3 kern (K)

- **Focused tests:** "the packages a change touches", `go test ./<package>/`, plus `uv run pytest` for `python/`. The full suite runs through SE's `work_tickets.py suite` (K:AGENTS.md).
- **Suite rules:** every package is held offline, and no test waits on the wall clock.
- **Suite time:** about 24 s (K:docs/retro-2026-11-24-to-29.md, row #59).
- **Cache:** `tools/expect` runs `go test -count=1 ./...`, so it never uses Go's cache (K:tools/expect/main.go).
- **A focused-step miss:** a name clash in `contract/` surfaced only in `go test ./...`. The fix was a real-index test inside the component, so the focused step catches it (same retro, #51).
- **Contracts already in use** (K:docs/tests.md "Pending expectations"):
  - A reader states an "expectation" of a claimer, "after Pact's pending pacts" (the person's decision of 22 Nov).
  - A new expectation is pending until the claimer's test meets it, and while pending it blocks only the reader.
  - `tools/expect pending` lists the pending ones per claimer against `KERN_EXPECT_BASE`.
  - SE's Go core has one contract suite run against the Go fake, the Python fake and the real core (S:docs/go-core.md).
  - SE#2426 `bound-tests-by-contracts` (open) states the owner's rule: "no contract change, no retest across that boundary", including the Windows leg.

## 5. Lessons from the old systems (facts, not a design)

1. **Unwatched growth.** The suites grew past their budget while nobody watched: quack 90 s → 11 min, SE 60 s → more than 90 min, then 13 min after fixes. Recording every run's time per file came only after the damage (S#2339, Q@v5 effect.md).
2. **The worst time went to defects in the run itself, not to running too many tests:** hangs, per-test process and binary spawns, fixtures serialized under locks, antivirus scans of new binaries, xdist crashes, and suites beside that build apps. Selection would not have fixed a 90-minute full run, and the release still needs one.
3. **Agent-chosen scope fails both ways.** It was too narrow in SE (S#1818, about 45 late refusals) and too wide in quack v3 (60 batteries in 2 hours). Two gates grading the agent's choice deadlocked. Engine-decided scope from the diff (quack v3/v4, SE #2334) removed both problems.
4. **Non-code inputs dominate in these repos:** docs and prose lint, guidance, templates, skills, goldens, se.toml. Both selectors needed declared maps (SE `[tests.selection].map`, quack `// reads:` headers), and the late refusals in S#1818 were mostly of this kind.
5. **High fan-in and whole-tree readers defeat selection.** `verdicts.py` selects 84 of 124 files. Go packages that read the repo root rerun on almost any change, in SE and in quack v5. Quack v4 stopped selecting above 40% of a suite.
6. **Re-running the same tree was a large, avoidable cost.** The fix in each system was a content hash of the tree or the inputs: SE's reuse key and resumable verdicts, quack v1's merkle cache, quack v3's "nothing" scope. The key must include the tool itself: quack v1 hashes its own binary, and SE's selector changing selects everything.
7. **Absolute red on a shared tree blocks the wrong agent.** Quack v4 moved to "new failure against a baseline" and to attributing a red by the paths it names. This bears directly on what counts as "an open error that blocks landing".
8. **Gates on time refused correct work**, and SE made budgets record-only (S#2023). Tool calls are cut at about 60 s, and a long inline run blocks the session with no output (quack v4 `theTestBudget`, S#2390). Runs had to become background, observable and resumable.
9. **Every selector kept a full run as a safety net.** SE runs it nightly with `--full`, quack v4 records an owed battery before merge, and the outside tools all do the same.
10. **Both old selectors were deny-list in doubt, and that is what made them broad.** SE selects everything on conftest, lockfile, settings or parse doubt; quack v4 runs the whole battery on triggers and over 40%. The input stance (in doubt, not affected; full suite only at release) is the allow-list side.
    - Outside, the allow-list side is safe only behind a complete graph (Bazel, TAP) or a stated contract (Pact, kern's expectations, SE#2426).
    - Without either, its misses surface at the release run, as Meta and Gradle accept.
11. **Contracts and hashes were already the owner's direction.** Kern adopted pending expectations after Pact, SE#2426 wants "no contract change, no retest across that boundary", and quack v1 and SE key verdicts on content hashes. No old system was found to use a contract's content hash as the cut-off for a helper's users (§1.8, §1.9).
