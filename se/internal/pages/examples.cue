// The examples, error cases and story lists of the names that pages answers or writes (MOD1.4). The catalog
// se/internal/msg/contracts.cue holds their meaning and types; se/internal/msg/examples.cue their shape.
package msg

#requests: "pages/open": {
	commands: ["cockpit"]
	examples: "se cockpit": {
		from: {story: "story-12-run-the-build-in-streams", line: "se cockpit"}
		ask:  {args: {}, actor: "person", proof: "typed command"}
	}
	examples: "/se:cockpit": {
		from: {story: "story-12-run-the-build-in-streams", line: "/se:cockpit"}
		ask:  {args: {}, actor: "person", proof: "typed command", session: "s-41"}
	}
}

#requests: "pages/snapshot": {
	commands: ["snapshot"]
	examples: "se snapshot status": {
		ask: {args: page: "status", actor: "person", proof: "typed command"}
		answer: link: =~"^review/status-"
	}
	errors: "a page with no rule": {
		ask:            {args: page: "plan", actor: "agent", session: "s-41"}
		outside_assume: false
		reply: refused: {cause: "the page plan has no snapshot rule", expectation: "a page gives the rule of what its snapshot holds", remedy: "snapshot another page, or give the page plan a rule in its page package"}
	}
}

#requests: "pages/show": {
	commands: ["open"]
	examples: "se open form-requirement": {
		ask: {args: page: "form-requirement", actor: "person", proof: "typed command"}
		answer: link: =~"^http://127\\.0\\.0\\.1:"
	}
	errors: "no such page": {
		ask:            {args: page: "form-nothing", actor: "person", proof: "typed command"}
		outside_assume: false
		reply: refused: {cause: "no page form-nothing", expectation: "a page of SE", remedy: "ask for one of: form-requirement"}
	}
}

#requests: "pages/form": {
	commands: ["form"]
	examples: "se form form-pugh.html --to docs/store.md": {
		ask: {args: {file: "form-pugh.html", to: "docs/store.md"}, actor: "person", proof: "typed command"}
		answer: text: =~"^Saved "
	}
	errors: "no file for a new document": {
		ask:            {args: file: "form-pugh.html", actor: "person", proof: "typed command"}
		outside_assume: false
		reply: refused: {cause: "the form is for a new pugh, and no file is named for it", expectation: "a new document or item gets a file in the project", remedy: "name the file with --to, such as --to docs/pugh.md"}
	}
}

#requests: "pages/import": {
	examples: "se review import a.html b.html": {
		ask: {args: {files: "a.html b.html"}, actor: "person", proof: "typed command"}
		answer: text: =~"^took 2 of 2 copies of "
	}
	errors: "no copy names its page": {
		ask:            {args: {files: "bare.html"}, actor: "person", proof: "typed command"}
		outside_assume: false
		reply: refused: {cause: "no copy names its page", expectation: "a copy that SE made, or the page named", remedy: "name the page of the copies"}
	}
}
