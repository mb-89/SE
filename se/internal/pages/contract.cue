// The contracts of the names that pages answers and writes: their meaning and types (MOD1.4). The types of the messages and what the names
// share stand in se/internal/msg/contracts.cue; the examples are in examples.cue beside this file.
package msg

#requests: "pages/open": #Question & {
	does:     "gives the link of the cockpit, se-flow's page; SE opens no other page this way"
	assume: args: close({page?: #Text})
	guarantee: {link: #Text}
}

#requests: "pages/snapshot": #Question & {
	does:     "makes a page as one file in the review folder, such as the form of a template; the page's own rule decides what it holds (DEC-U54)"
	assume: args: close({page: #Text, choices?: #Text})
}

#requests: "pages/form": #Question & {
	does:     "a form on its way to a person and back. Of a returned page it takes the answers: each good one goes into the document or item, and each bad one is named with what is allowed there; a file that somebody else changed since the form went out is refused (PG2.2). Of a document, an item or a template it gives the form to fill in: a link on this computer, or a file where the browser of the person does not reach SE (IF4.h)"
	assume: args: close({file: #Text, to?: #DocPath})
	guarantee: {text: =~"^(Saved|Fill in) "}
}

#requests: "pages/filled": #Question & {
	does:     "ends when the person presses Save on the form with this name of a wait, which opens no page, and says what was saved and what is still open; the page is then still open for a correction, and the answer gives the name to wait for that (IF4.h)"
	wait:     7200 // a person fills it in; the form ends by itself before
	each:     true // it waits for one person
	assume: args: close({key: #Text})
}

#requests: "pages/served": #Question & {
	does:     "what the browser of the person gets at the address of the form with this key: the page, or with the filled page what became of its answers, as JSON for the script of the page (IF4.h)"
	wait:     60 // a large form on a busy machine
	assume: args: close({key: #Text, page?: #Text})
}
