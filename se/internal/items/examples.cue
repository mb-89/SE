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

