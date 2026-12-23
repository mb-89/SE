// The form se-std/form/spike (TPL1.21): one claim, tested before a choice rests on it.

template: {name: "form/spike", version: "2.0.0", ancestry: ["se-std/form"], steps: ["5.2"]}

Spike: {
	Form
	id!: =~"^SP[0-9]+$"
	// What do we claim?
	title!: #Text
	// What do we expect to see?
	prediction!: #Text
	// What would prove the claim wrong?
	refuted_if!: #Text
	// What may it cost?
	budget!: #Text
	// What did we see?
	result!: #Text
	// What did it change?
	changed!: #Text
}

#Spike: Spike
