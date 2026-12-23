// The template of the document of a retro, se-std/retro (LN2.4): what `se retro` writes to .se/retros/retro-<n>/retro.yaml.
// Its decisions are what only the person decides. Each answer stands in the decision that it answers, so the answered
// document is the record.

template: {name: "retro", version: "1.0.0", ancestry: []}

// What the person said to one version of a decision, as the session wrote it down. With no act it is a comment alone.
#Answer: close({
	act?: "bless" | "decline" | "ask" | "pick"
	// The option of a pick.
	option?: string & !=""
	// The words of the person.
	text!: string & !=""
	// The version of the decision that the person read.
	version!: string & !=""
	// The session that wrote the answer down.
	by!: string & !=""
	at!:      string & !=""
	if act != _|_ {
		if act == "pick" {option!: string}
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
