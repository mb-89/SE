// The template of the document of a retro, se-std/retro (LN2.4): what `se retro` writes to .se/retros/retro-<n>/retro.yaml.
// Its decisions are what only the person decides. Each answer stands in the decision that it answers, so the answered
// document is the record.

template: {name: "retro", version: "1.3.0", ancestry: []}

// What the person said to one version of a decision, on the issue that asks it or in a chat. With no act it is a comment alone.
#Answer: close({
	act?: "bless" | "decline" | "ask" | "pick"
	// The option of a pick.
	option?: string & !=""
	// The words of the person. A no, a question and a comment need them.
	text?: string & !=""
	// The version of the decision that the person read.
	version!: string & !=""
	// The person themselves, on the issue, or a session that says what the person said in its chat.
	by!: "person" | "session"
	// The address of the comment of the person.
	source?: =~"^https://"
	at!:     string & !=""
	if by != _|_ if by == "person" {source!: string}
	if act == _|_ {text!: string}
	if act != _|_ {
		if act == "pick" {option!: string}
		if act == "decline" || act == "ask" {text!: string}
	}
})

// issue: the issue that the finding went to.
#Finding: close({what!: string, evidence!: string, action!: string, issue?: int & >0})

#Decision: close({
	id!:    =~"^decision-[0-9]{2,}$" | "anything-else"
	title!: string & !=""
	// What a yes does.
	says!: string & !=""
	// What was found, with its evidence and the planned action.
	findings?: [...#Finding]
	// What exists today. The options are compared with it, by the criteria, with marks from -2 to 2.
	today?: string & !=""
	criteria?: [...close({key!: =~"^[a-z][a-z0-9-]*$", label!: string & !="", weight!: int & >=1 & <=5})]
	_keys: [if criteria != _|_ for c in criteria {c.key}]
	options?: [...close({
		id!:   string & !=""
		text!: string & !=""
		// One mark for each criterion, by its key.
		if len(_keys) > 0 {marks!: close({for k in _keys {(k)!: int & >=-2 & <=2}})}
	})]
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
	// The bottom line without the count of the findings.
	facts?: string
	// What we change: the findings by their cause, each with its one action or the link to its decision.
	classes?: [...close({name!: string & !="", findings!: [...#Finding]})]
	decisions?: [...#Decision]
	// The notes that the retro took, without private data. became says what became of one, once somebody said it.
	notes?: [...close({id!: string & !="", session!: string, text!: string, became?: string & !=""})]
})
