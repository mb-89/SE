// The examples, error cases and story lists of the names that sedoc answers (SET1.1). The catalog
// se/internal/msg/contracts.cue holds their meaning and types; se/internal/msg/examples.cue their shape.
package msg

#requests: "doc/create": {
	commands: ["doc create"]
	examples: "an agent creates the transport matrix": {
		outside: "se-documents": {}
		ask: {args: {template: "pugh", path: "docs/transport.md", state: "complete", instance: "{\"title\":\"How the team travels to the test site\",\"criteria\":[{\"key\":\"cost\",\"label\":\"Cost\",\"weight\":3}],\"candidates\":[{\"key\":\"car\",\"label\":\"Car\",\"marks\":{\"cost\":{\"mark\":0}}},{\"key\":\"train\",\"label\":\"Train\",\"marks\":{\"cost\":{\"mark\":1,\"because\":\"cheaper\"}}}],\"datum\":\"car\"}"}, actor: "agent", session: "s-41"}
		answer: text: =~"^created docs/transport.md"
	}
	errors: "a mark the template does not allow": {
		outside: "se-documents": {}
		ask: {args: {template: "pugh", path: "docs/transport.md", state: "complete", instance: "{\"title\":\"T\",\"criteria\":[{\"key\":\"cost\",\"label\":\"Cost\",\"weight\":3}],\"candidates\":[{\"key\":\"car\",\"label\":\"Car\",\"marks\":{\"cost\":{\"mark\":0}}},{\"key\":\"train\",\"label\":\"Train\",\"marks\":{\"cost\":{\"mark\":3}}}],\"datum\":\"car\"}"}, actor: "agent", session: "s-41"}
		outside_assume: false
		reply: refused: {id: "doc.refused", cause: =~"/candidates/1/marks/cost/mark is 3; allowed: -2, -1, 0, 1, 2", expectation: #Text, remedy: #Text}
	}
}

#requests: "doc/patch": {
	commands: ["doc patch"]
	examples: "an agent fixes a mark on its base": {
		outside: "se-documents": {"docs/transport.md": "the transport matrix, hash 9f2c41d07a3b5e18"}
		ask: {args: {path: "docs/transport.md", patch: "[{\"op\":\"test\",\"path\":\"/_hash\",\"value\":\"9f2c41d07a3b5e18\"},{\"op\":\"replace\",\"path\":\"/candidates/1/marks/cost/mark\",\"value\":2}]"}, actor: "agent", session: "s-41"}
		answer: text: =~"^patched docs/transport.md"
	}
	errors: "a stale base": {
		outside: "se-documents": {"docs/transport.md": "the transport matrix, hash 9f2c41d07a3b5e18"}
		ask: {args: {path: "docs/transport.md", patch: "[{\"op\":\"test\",\"path\":\"/_hash\",\"value\":\"0000000000000000\"},{\"op\":\"replace\",\"path\":\"/title\",\"value\":\"New\"}]"}, actor: "agent", session: "s-41"}
		outside_assume: false
		reply: refused: {id: "doc.patch", cause: =~"base hash", expectation: #Text, remedy: #Text}
	}
}

#requests: "doc/get": {
	commands: ["doc get"]
	examples: "the agent reads the matrix": {
		outside: "se-documents": {"docs/transport.md": "the transport matrix"}
		ask: {args: path: "docs/transport.md", actor: "agent", session: "s-41"}
		answer: text: "read docs/transport.md"
	}
	errors: "a home a person broke": {
		outside: "se-documents": {"docs/transport.md": "the transport matrix with the mark 5"}
		ask: {args: path: "docs/transport.md", actor: "person", proof: "typed command"}
		outside_assume: false
		reply: refused: {id: "doc.refused", cause: =~"is 5; allowed: -2, -1, 0, 1, 2", expectation: #Text, remedy: =~"last good snapshot"}
	}
}

#requests: "doc/render": {
	commands: ["doc render"]
	examples: "the person renders the matrix": {
		outside: "se-documents": {"docs/transport.md": "the transport matrix"}
		ask: {args: path: "docs/transport.md", actor: "person", proof: "typed command"}
		answer: {text: "rendered docs/transport.md to docs/transport.html", link: "docs/transport.html"}
	}
}

#requests: "doc/move": {
	examples: "a project whose documents fit": {
		outside: "se-documents": {"docs/transport.md": "the transport matrix"}
		ask: {args: paths: ["docs/transport.md"], actor: "person", proof: "typed command"}
		answer: {text: "0 of 1 documents are on another template than SE has", lines: []}
	}
}

#requests: "doc/trust": {
	commands: ["trust"]
	examples: "the person asks for the hash of a company module": {
		acts: true
		outside: "se-documents": {"se.yaml": "components: acme at v1.0.0"}
		ask: {args: module: "acme@v1.0.0", actor: "person", proof: "typed command"}
		answer: text: =~"^trust acme@v1.0.0 "
	}
}
