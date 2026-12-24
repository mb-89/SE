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

#requests: "pages/form": {
	commands: ["form"]
	examples: "se form form-pugh.html --to docs/store.md": {
		ask: {args: {file: "form-pugh.html", to: "docs/store.md"}, actor: "person", proof: "typed command"}
		answer: text: =~"^Saved "
	}
	examples: "se form F1": {
		calls: [{name: "door/page", ask: {}, reply: answer: {text: "a1b2", link: "http://127.0.0.1:27190/form/a1b2", needs_person: false}}]
		ask: {args: file: "F1", actor: "agent", session: "s-41"}
		answer: {text: =~"^Fill in ", link: "http://127.0.0.1:27190/form/a1b2", needs_person: true}
	}
	errors: "no file for a new document": {
		ask:            {args: file: "form-pugh.html", actor: "person", proof: "typed command"}
		outside_assume: false
		reply: refused: {cause: "the form is for a new pugh, and no file is named for it", expectation: "a new document or item gets a file in the project", remedy: "name the file with --to, such as --to docs/pugh.md"}
	}
}

#requests: "pages/filled": {
	commands: ["form wait"]
	examples: "the person pressed Save": {
		ask: {args: key: "a1b2", actor: "person", proof: "typed command"}
		answer: text: =~"^Saved "
	}
	errors: "nobody came": {
		ask:            {args: key: "c3d4", actor: "person", proof: "typed command"}
		outside_assume: false
		reply: refused: {cause: "nobody pressed Save on the form in 2 hours", expectation: "a person fills in the form and presses Save", remedy: "ask the person whether they still want to fill it in; se form gives a new link"}
	}
}

#requests: "pages/served": {
	examples: "the browser opens the form": {
		ask: {args: key: "a1b2", actor: "person"}
		answer: text: =~"^<!doctype html>"
	}
	errors: "the form is closed": {
		ask:            {args: key: "c3d4", actor: "person"}
		outside_assume: false
		reply: refused: {cause: "the form is complete", expectation: "a form that is open: SE closes it once it is complete, after 2 hours, or when SE starts again", remedy: "look into the document whether the answers are there; else make a new form with se form"}
	}
}
