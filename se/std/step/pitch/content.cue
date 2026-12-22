// The template se-std/step/pitch (TPL1.10). Step 1.9: a problem, its appetite and a solution that fits.

template: {name: "step/pitch", version: "1.0.0", ancestry: ["se-std/step"]}

// Pitch is the open shape; #Pitch is the closed template.
Pitch: {
	Step
	step: "1.9"
	serves!: [_, ...] & [...#Code]
	// Who pitches, as a role.
	owner!:         #Text
	whose_problem!: #Text
	// What happens today, and what it costs.
	today!: #Text
	// The time that the problem is worth, in whole days.
	appetite_days!:     int & >0
	why_this_appetite!: #Text
	// What is cut when the work takes longer.
	cut_first!: #Text
	// The main parts of the solution.
	elements!: [_, ...] & [...#Text]
	// How somebody goes through it.
	how_it_is_used!: #Text
	why_it_fits!:    #Text
	// What could sink it, and how the pitch avoids or bounds that.
	risks!: [_, ...] & [...close({
		risk!:   #Text
		answer!: #Text
	})]
	// What is left out on purpose.
	no_gos!: [_, ...] & [...#Text]
}

#Pitch: Pitch
