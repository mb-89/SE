// The template se-std/step/prior-art (TPL1.5). Step 1.4: what exists already, and whether to reuse, adapt or build.

import "list"

template: {name: "step/prior-art", version: "1.0.0", ancestry: ["se-std/step"]}

// A and a number, such as A1.
#A: =~"^A[0-9]+$"

// A day as 2026-01-31.
#Day: =~"^[0-9]{4}-[0-9]{2}-[0-9]{2}$"

// A link that starts with https:// or http://.
#Link: =~"^https?://[^ ]+$"

// PriorArt is the open shape; #PriorArt is the closed template.
PriorArt: {
	Step
	step: "1.4"
	serves!: [_, ...] & [...#Code]
	// The day of the search: a finding gets old.
	searched_on!: #Day
	// What is needed, in one sentence.
	need!: #Text
	searches!: [_, ...] & [...close({
		place!: #Text
		terms!: [_, ...] & [...#Text]
	})]
	// What exists. None: the searches found nothing.
	findings?: [...close({
		id!:     #A
		source!: #Link
		what!:   #Text
		// How it fits the need.
		fit!: #Text
		// What it lacks.
		gap!: #Text
	})]
	decision!: "reuse" | "adapt" | "build"
	why!:      #Text
	// The findings that decide it.
	based_on?: [...or(_findings)]
	_findings: [if findings != _|_ for f in findings {f.id}]
	_rules: {
		"each finding has an ID of its own": {at: "/findings", holds: list.UniqueItems(_findings)}
		"a decision to reuse or adapt names the finding": {
			at:    "/based_on"
			holds: decision == "build" || len([if based_on != _|_ for b in based_on {b}]) > 0
		}
	}
}

#PriorArt: PriorArt
