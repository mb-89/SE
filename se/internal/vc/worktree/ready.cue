// The rules of the readiness check (WE1.2). Go fills `facts` through the ports; these rules give `findings`. Every
// text a person reads is here. A gap that blocks work is critical; one that does not is info (the bless of WE1.2).
package ready

import (
	"list"
	"strings"
)

#Text: string & !=""

// The facts Go collects. A fact that breaks this shape is a fault of the collector: Check refuses it.
#Facts: {
	dir:      #Text
	identity: {name: string, email: string}
	// have: the core.hooksPath Git uses in the worktree; tracked: the branch tracks .githooks/; own: the worktree's
	// .githooks folder; none: the null device, the hook path for no hooks.
	hooks: {have: string, tracked: bool, own: #Text, none: #Text}
	// One offline question per marker file: started is false when the tool could not run at all.
	deps: [...{path: #Text, folder: #Text, program: #Text, ask: #Text, install: #Text, started: bool, exit: int, output: string}]
	// The variables and PATH folders that worktree.Environment drops: the part inherited from another project.
	env: {dropped: [...#Text]}
}

facts: #Facts

#Finding: {
	id:          #Text
	rule:        "worktree.identity" | "worktree.hooks" | "worktree.deps" | "worktree.env" | "worktree.unchecked"
	severity:    "critical" | "info"
	path?:       #Text
	cause:       #Text
	expectation: #Text
	remedy:      #Text
	link:        "ch7/i2/packages/WE1.2.md"
}

// A tool too old to know the offline question says so instead of answering it.
_unknownFlag: "unexpected argument|unknown option|unrecognized option|unknown flag"

// uv answers 0 with "Would create project environment" when the worktree has no environment yet.
_wouldChange: "Would create project environment|Would install|Would uninstall"

_want: [if facts.hooks.tracked {
	// TODO(cue-fix): under the old semantics the embedding below closed the
	// enclosing struct when the comprehension fired; it no longer does.
	facts.hooks.own...
}, facts.hooks.none][0]

_identity: [if facts.identity.name == "" || facts.identity.email == "" {
	id:          "worktree.identity@git"
	rule:        "worktree.identity"
	severity:    "critical"
	cause:       "Git has no identity: a worker in \(facts.dir) cannot commit"
	expectation: "a Git name and email set by the person; SE never makes one up"
	remedy:      "run git config --global user.name \"<your name>\" and git config --global user.email \"<your email>\""
}]

_hooks: [if facts.hooks.have != _want {
	id:          "worktree.hooks@\(facts.dir)"
	rule:        "worktree.hooks"
	severity:    "critical"
	cause:       "the worktree \(facts.dir) runs the hooks in \"\(facts.hooks.have)\": they are not its own"
	expectation: "the hook path \(_want): the worktree's own .githooks, or none when the project tracks none"
	remedy:      "run git -C \(facts.dir) config --worktree core.hooksPath \(_want), or make the worktree again with worktree.Setup"
}]

_deps: [for d in facts.deps if !d.started || d.exit != 0 || d.output =~ _wouldChange {
	_unknown: !d.started || (strings.Contains(d.output, "--offline") || strings.Contains(d.output, "--check")) && d.output =~ _unknownFlag
	if _unknown {
		id:       "worktree.unchecked@\(d.path)"
		rule:     "worktree.unchecked"
		severity: "info"
		// NOTE(cue-fix): the spread operator below may not be needed: it only matters
		// if the value is a closed struct, or closes a nested struct at a path which
		// the enclosing struct also declares.
		path:        d.path...
		cause:       "\(d.ask) cannot answer in \(d.folder), so the dependencies of \(d.path) are not checked: \(d.output)"
		expectation: "\(d.program) installed, in a version that answers offline"
		remedy:      "install or update \(d.program) with RUNME setup repair"
	}
	if !_unknown {
		id:       "worktree.deps@\(d.path)"
		rule:     "worktree.deps"
		severity: "critical"
		// NOTE(cue-fix): the spread operator below may not be needed: it only matters
		// if the value is a closed struct, or closes a nested struct at a path which
		// the enclosing struct also declares.
		path:        d.path...
		cause:       "the dependencies of \(d.path) are not installed: \(d.ask) failed in \(d.folder) (exit \(d.exit)): \(d.output)"
		expectation: "every dependency of \(d.path) installed from its lock file"
		remedy:      "run \(d.install) in \(d.folder)"
	}
}]

_env: [if len(facts.env.dropped) > 0 {
	id:          "worktree.env@\(facts.dir)"
	rule:        "worktree.env"
	severity:    "info"
	cause:       "the worker's environment binds to another project: \(strings.Join(facts.env.dropped, ", "))"
	expectation: "an environment with nothing inherited from another project"
	remedy:      "start the worker with the environment worktree.Setup gives (Ready.Env)"
}]

findings: [...#Finding] & list.Concat([_identity, _hooks, _deps, _env])
