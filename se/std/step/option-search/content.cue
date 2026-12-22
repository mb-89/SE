// The template se-std/step/option-search (TPL1.18). Step 4.3: which options exist, and whether the search was wide enough.

import "list"

template: {name: "step/option-search", version: "1.0.0", ancestry: ["se-std/step"]}

// L and a number, such as L1.
#L: =~"^L[0-9]+$"

// S and a number, such as S1.
#S: =~"^S[0-9]+$"

// P and a number, such as P1.
#P: =~"^P[0-9]+$"

// OptionSearch is the open shape; #OptionSearch is the closed template.
OptionSearch: {
	Step
	step: "4.3"
	serves!: [_, ...] & [...#Code]
	// What must be solved, with no solution in it.
	problem!: #Text
	// What every option must keep.
	limits!: [_, ...] & [...close({
		id!:     #L
		limit!:  #Text
		source!: #Text
	})]
	searches!: [_, ...] & [...close({
		id!:    #S
		where!: #Text
		what!:  #Text
	})]
	search_ended_because!: #Text
	options!: [_, ...] & [...close({
		id!:     #P
		option!: #Text
		// How it solves the problem.
		how!: #Text
		// Its known weak point, or "none known".
		weak_point!: #Text
		found_in!:   or(_searches)
		link?:       #Text
		status!:     "kept" | "dropped"
		// For a dropped option: why, and the limits that it breaks.
		dropped_because?: #Text
		breaks?: [_, ...] & [...or(_limits)]
	})]
	questions!: close({
		// Does the problem avoid naming a solution?
		C1!: #Answer
		// Was more than one kind of place searched?
		C2!: #Answer
		// Are at least two options kept, or is it explained why not?
		C3!: #Answer
		// Is the option of changing nothing covered?
		C4!: #Answer
	})
	_limits: [for l in limits {l.id}]
	_searches: [for s in searches {s.id}]
	_rules: {
		"each limit has an ID of its own": {at: "/limits", holds: list.UniqueItems(_limits)}
		"each search has an ID of its own": {at: "/searches", holds: list.UniqueItems(_searches)}
		"each option has an ID of its own": {at: "/options", holds: list.UniqueItems([for o in options {o.id}])}
		"a dropped option says why and which limit it breaks, and a kept one does not": {
			at: "/options"
			holds: !list.Contains([for o in options {(o.dropped_because != _|_) == (o.status == "dropped") && (o.breaks != _|_) == (o.status == "dropped")}], false)
		}
	}
}

#OptionSearch: OptionSearch
