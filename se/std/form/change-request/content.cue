// The form se-std/form/change-request (TPL1.36): what is to change, why, and what follows.

template: {name: "form/change-request", version: "1.0.0", ancestry: ["se-std/form"], steps: []}

ChangeRequest: {
	Form
	// Who asks, as a role?
	requested_by!: #Text
	// Which need, finding or event asks for it?
	reason!: #Text
	changes!: [_, ...] & [...close({
		// Which requirement or contract?
		item!:   #Ref
		now!:    #Text
		after!:  #Text
		effect!: #Text
	})]
	// Which issues, outputs and contracts must follow? An empty list says none.
	must_follow!: [...#Text]
	// Which checks show that the change is in?
	shown_by!: #Texts
	decision!: "open" | "accepted" | "rejected"
	// Who decided and why, or what does it wait for?
	because!: #Text
}

#ChangeRequest: ChangeRequest
