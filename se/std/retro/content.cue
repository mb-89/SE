// The template of the document of a retro, se-std/retro (LN2.4): what `se retro` writes to .se/retros/retro-<n>/retro.yaml.
// Its decisions are what only the person decides. Each answer stands in the decision that it answers, so the answered
// document is the record.

template: {name: "retro", version: "1.0.0", ancestry: []}

// The answer of a person to one version of a decision, with the fields that the answers of obs-html have. With no act it is a
// comment alone.
#Answer: close({
	act?: "bless" | "decline" | "ask" | "pick"
	// The option of a pick.
	option?: string & !=""
	// The words of the person. A decline, a question and a comment need them.
	text?: string & !=""
	// The version of the decision that the person read.
	version!: string & !=""
	by!:      string
	at!:      string & !=""
	if act == _|_ {text!: string}
	if act != _|_ {
		if act == "pick" {option!: string}
		if act == "decline" || act == "ask" {text!: string}
	}
})

#Decision: close({
	id!:    =~"^decision-[0-9]{2,}$" | "anything-else"
	title!: string & !=""
	// What a yes does.
	says!: string & !=""
	// What was found, with its evidence and the planned action.
	findings?: [...close({what!: string, evidence!: string, action!: string})]
	options?: [...close({id!: string & !="", text!: string & !=""})]
	// The option that SE recommends.
	if options != _|_ {suggest?: or([for o in options {o.id}])}
	answer?: #Answer
})

#Retro: close({
	// The form of the record.
	format!: "retro/1"
	// The number of the retro. It is the name of the folder.
	retro!:    int & >0
	at!:       string & !=""
	overhaul!: bool
	decisions?: [...#Decision]
})
