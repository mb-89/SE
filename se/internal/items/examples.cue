// The examples, error cases and story lists of the names that items answers or writes (MOD1.4). The catalog
// se/internal/msg/contracts.cue holds their meaning and types; se/internal/msg/examples.cue their shape.
package msg

#values: "items/changed": {
	examples: "a hand edit of F12": {
		outside: "project-files":         {"docs/requirements/F12.md": "edited by hand"}
		then: "docs/requirements/F12.md": {template: "requirement/3", hash: =~"^9c1e"}
	}
}

#values: "files/changed": {
	examples: "an edit of a.go": {
		outside: "project-files": {"src/a.go": "edited by hand"}
		then: {kind: "files", values: mark: "5d2a9c1e.7"}
	}
}

#values: "findings/*": {
	examples: "bad YAML in F12": {
		member: "findings/items"
		outside: "project-files":                          {"docs/requirements/F12.md": "bad YAML"}
		then: "itm-003@docs/requirements/F12.md": #Q5Finding & {severity: "error", rule: "itm-003", path: "docs/requirements/F12.md"}
	}
}

#requests: "items/get": {
	actions: ["read the design input", "open the review", "in the queue, open"]
	examples: "open WP-12": {
		from: {story: "story-10-bless-a-work-item", line: "cockpit: in the queue, open WP-12"}
		outside: "project-files": "docs/packages/WP-12.md"
		ask: {args: path: "docs/packages/WP-12.md", actor: "person", proof: "page button"}
		answer: path: "docs/packages/WP-12.md"
	}
	examples: "the design input of WP-12": {
		from: {story: "story-10-bless-a-work-item", line: "WP-12: read the design input"}
		outside: "project-files": "docs/packages/WP-12-input.md"
		ask: {args: path: "docs/packages/WP-12-input.md", actor: "person", proof: "page button"}
		answer: path: "docs/packages/WP-12-input.md"
	}
	examples: "open WP-14": {
		from: {story: "story-11-build-your-product-on-two-fronts", line: "cockpit: in the queue, open WP-14"}
		outside: "project-files": "docs/packages/WP-14.md"
		ask: {args: path: "docs/packages/WP-14.md", actor: "person", proof: "page button"}
		answer: path: "docs/packages/WP-14.md"
	}
	examples: "the review of gate 6": {
		from: {story: "story-12-run-the-build-in-streams", line: "cockpit: on gate 6, open the review"}
		outside: "project-files": "docs/review/gate-6.md"
		ask: {args: path: "docs/review/gate-6.md", actor: "person", proof: "page button"}
		answer: path: "docs/review/gate-6.md"
	}
}

#requests: "items/query": {
	examples: "the interface requirements": {
		outside: "project-files": "docs/requirements/"
		ask: {args: {template: "requirement", filter: "kind: Interface"}, actor: "agent", session: "s-41"}
		answer: [string]: template: =~"^requirement"
	}
}

#requests: "items/requirements": {
	commands: ["requirements"]
	examples: "the interface requirements as a list": {
		outside: "project-files": "docs/requirements/"
		ask: {args: {filter: "kind: Interface"}, actor: "person"}
		answer: text: "2 of 3 requirements"
	}
}

#requests: "items/ids": {
	examples: "two items with one ID": {
		outside: "project-files": "docs/requirements/"
		ask: {args: {ids: ["REQ-7K3MQ", "F31", "F99"]}, actor: "agent", session: "s-41"}
		answer: fields: {known: ["F31", "REQ-7K3MQ"], twice: "REQ-7K3MQ": ["docs/requirements/a.md", "docs/requirements/b.md"]}
	}
	examples: "new IDs of a prefix": {
		outside: "project-files": "docs/requirements/"
		ask: {args: {prefix: "REQ", ids: ["REQ-7K3MQ", "REQ-9ZZZZ"]}, actor: "agent", session: "s-41"}
		answer: fields: {known: ["REQ-7K3MQ"], twice: {}, used: ["REQ-7K3MQ"], count: 1}
	}
}

#requests: "files/since": {
	examples: "an item that another names goes": {
		outside: "project-files": {"docs/requirements/F12.md": "deleted"}
		ask: {args: mark: "5d2a9c1e.7", actor: "agent", session: "s-41"}
		answer: fields: {mark: "5d2a9c1e.8", paths: ["docs/requirements/F12.md"], ids: ["F12"], twice: [], all: false, new: false}
	}
}

#requests: "items/put": {
	examples: "a field report without an issue": {
		ask:    {source: "learn", args: {path: "docs/findings/field-report-WP-12.md", template: "finding", fields: {package: "WP-12"}, body: "the rig needs a second sensor"}, actor: "worker", session: "w-12"}
		answer: {path: "docs/findings/field-report-WP-12.md", template: =~"^finding"}
	}
	errors: "a path the caller does not own": {
		ask:            {source: "learn", args: {path: "docs/requirements/F12.md", template: "requirement", fields: {}}, actor: "worker", session: "w-12"}
		outside_assume: true
		reply: refused: {cause: "learn does not own docs/requirements/F12.md", expectation: "a caller writes only the paths it owns", remedy: "write the field report under docs/findings/"}
	}
	errors: "an answer the template does not allow": {
		ask:            {source: "pages", args: {path: "docs/review/gate-6.md", template: "review", fields: {F12: "maybe"}, was: "b1"}, actor: "person", proof: "page button"}
		outside_assume: false
		reply: answer: path: "docs/review/gate-6.md"
		writes: "findings/items": [string]: path: "docs/review/gate-6.md"
	}
}
