// The template se-std/step/quality-requirement (TPL1.15). Step 3.3: one quality as a scenario with a measure.

template: {name: "step/quality-requirement", version: "1.0.0", ancestry: ["se-std/step"]}

// QualityRequirement is the open shape; #QualityRequirement is the closed template.
QualityRequirement: {
	Step
	// QR and a number, such as QR1.
	id!: #Code & =~"^QR[0-9]+$"
	step: "3.3"
	// One quality: performance, availability, security, usability or another.
	attribute!: #Text
	serves!: [_, ...] & [...#Code]
	priority!: "must" | "should" | "could"
	// Who or what causes the stimulus.
	source!: #Text
	// What arrives.
	stimulus!: #Text
	// The state of the system when it arrives.
	environment!: #Text
	// The part of the system that is hit.
	artifact!: #Text
	// What the system does.
	response!: #Text
	// A number with a unit and its limit, such as: 95 % of the requests within 200 ms.
	response_measure!: #Text & =~"[0-9] ?[^0-9 .,]"
	// Why this quality matters, and to whom.
	rationale!: #Text
	// How a test or a review shows the measure.
	verification!: #Text
}

#QualityRequirement: QualityRequirement
