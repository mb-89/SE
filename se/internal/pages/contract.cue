// The contracts of the names that pages answers and writes: their meaning and types (MOD1.4). The types of the messages and what the names
// share stand in se/internal/msg/contracts.cue; the examples are in examples.cue beside this file.
package msg

#requests: "pages/open": #Question & {
	does:     "gives the link of the cockpit, se-flow's page; SE serves no page of its own, so another page is refused"
	assume: args: close({page?: #Text})
	guarantee: {link: #Text}
}

#requests: "pages/snapshot": #Question & {
	does:     "makes a page as one file in the review folder, such as the form of a template; the page's own rule decides what it holds (DEC-U54)"
	assume: args: close({page: #Text, choices?: #Text})
}

#requests: "pages/form": #Question & {
	does:     "takes the answers of a returned form page: each good one goes into the document or item, and each bad one is named with what is allowed there; a file that somebody else changed since the form went out is refused (PG2.2)"
	assume: args: close({file: #Text, to?: #DocPath})
	guarantee: {text: =~"^Saved "}
}
