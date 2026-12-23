// The content of the Pugh template, se-std/pugh (SET1.1, D3, D4). An instance is closed and typed: a draft may miss
// required values (!), a complete matrix has all of them and meets every rule (D5). Totals are computed, never
// stored.

// ancestry: the templates this one specializes, nearest first (SET1.2, A3); the Pugh matrix has none.
template: {name: "pugh", version: "1.1.0", ancestry: []}

// A stable ID of an item: lowercase, digits and hyphens.
#Key: =~"^[a-z][a-z0-9-]*$"

// At most 5 words.
#Short: =~"^\\S+( \\S+){0,4}$"

// A mark against the datum, from -2 (much worse) to +2 (much better), with its reason.
#Mark: close({
	mark!:    -2 | -1 | 0 | 1 | 2
	because?: string & !=""
})

#Pugh: close({
	// The question the matrix decides.
	title!: string & !=""
	// What the candidates are judged by. weight: how much a criterion counts, 1 to 5.
	criteria!: [...close({
		key!:    #Key
		label!:  string & !=""
		weight!: int & >=1 & <=5
		// What do we look at to mark a candidate?
		judged_by?: string & !=""
		// Which requirement does it come from?
		from?: string & !=""
	})]
	_keys: [for c in criteria {c.key}]
	// The options. marks: one mark for each criterion, by its key. The datum's marks are 0.
	candidates!: [...close({
		key!:   #Key
		label!: string & !=""
		short?: #Short
		what?:  string & !=""
		// Which candidates does it combine?
		combines?: [_, _, ...] & [...or(_candidates)]
		marks!: close({for k in _keys {(k)!: #Mark}})
		if datum != _|_ if key == datum {marks: [string]: mark: 0}
	})]
	_candidates: [for c in candidates {c.key}]
	// The candidate that the others are marked against.
	datum!: or(_candidates)
	// The person's choice; the total only suggests one.
	winner?: close({
		candidate!: or(_candidates)
		because!:   string & !=""
		// What could change the choice?
		changes_if!: string & !=""
	})
})
