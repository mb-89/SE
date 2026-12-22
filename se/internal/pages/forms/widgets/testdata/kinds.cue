// A made-up template with each kind of field once.

// The name of a place: a capital first.
#Place: =~"^[A-Z][a-z ]*$"

#Report: close({
	// What was tested, in one line.
	title!: string & !=""
	// How the test ended.
	result!: "passed" | "failed" | "stopped"
	// Where the report is in its life.
	status: "draft" | "review" | "done" | *"draft"
	// Where the test ran.
	site?: "bench 1" | "bench 2" | "cold chamber" | "test track" | "road" | "supplier"
	// How often the test ran.
	runs!: int & >0
	// The mean braking distance in metres.
	distance?: number & >=0 & <100
	// Whether the test must run again.
	repeat?: bool
	// Who was there.
	people?: [...string]
	// The levels, from worst to best.
	levels?: [...int & >=1 & <=3]
	// The weather at the start.
	weather?: close({
		sky?:         "dry" | "rain" | "snow"
		temperature?: number
	})
	town?: #Place
	plate?: =~"^[A-Z]{2}$"
	marks?: [...close({
		grade!: -1 | 0 | 1
		note_text?: string
	})]
	// Any reading, by the name of its sensor.
	readings?: [string]: number
	step: "1.3"
})
