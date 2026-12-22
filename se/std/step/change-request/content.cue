// The template se-std/step/change-request (TPL1.36). A change request: what is to change, why, and what follows.

template: {name: "step/change-request", version: "1.0.0", ancestry: ["se-std/step"]}

// ChangeRequest is the open shape; #ChangeRequest is the closed template.
ChangeRequest: {
	Step
	overview!: #Text
	// Who asks for the change, as a role.
	requested_by!: #Text
	// Each requirement, feature or contract that it changes.
	changes!: [_, ...] & [...close({
		item!:   #Code
		now!:    #Text
		after!:  #Text
		effect!: #Text
	})]
	// The need, finding or event that asks for it.
	reason!: #Text
	// The cards, outputs and contracts that break or must follow. None: nothing does.
	must_follow?: [...#Text]
	// The checks that show that the change is in.
	shown_by!: [_, ...] & [...#Text]
	questions!: close({
		// Is it one thing?
		R1!: #Answer
	})
	decision!: "open" | "accepted" | "rejected"
	// Who decided and why. For open: what the decision waits for.
	decision_reason!: #Text
}

#ChangeRequest: ChangeRequest
