// The template se-std/step/consistency-check (TPL1.27). Step 6.2: whether the documents agree.

import "list"

template: {name: "step/consistency-check", version: "1.0.0", ancestry: ["se-std/step"]}

// S and a number, such as S1.
#S: =~"^S[0-9]+$"

// C and a number, such as C1.
#C: =~"^C[0-9]+$"

// F and a number, such as F1.
#F: =~"^F[0-9]+$"

// ConsistencyCheck is the open shape; #ConsistencyCheck is the closed template.
ConsistencyCheck: {
	Step
	step:     "6.2"
	verdict!: "consistent" | "inconsistent" | "incomplete"
	// Every document that was compared. Two or more.
	sources!: [_, _, ...] & [...close({
		id!:       #S
		document!: #Text
		version!:  #Text
	})]
	// Every statement that was held against another.
	comparisons!: [_, ...] & [...close({
		id!:        #C
		statement!: #Text
		source_a!:  or(_sources)
		source_b!:  or(_sources)
		result!:    "consistent" | "inconsistent" | "not checked"
		// The contradiction, for inconsistent.
		finding?: or(_findings)
		// Why it was not checked.
		reason?: #Text
	})]
	// Every contradiction. None: the documents agree.
	findings?: [...close({
		id!:          #F
		description!: #Text
		remedy!:      #Text
	})]
	_sources: [for s in sources {s.id}]
	_findings: [if findings != _|_ for f in findings {f.id}]
	_used: [for c in comparisons for s in [c.source_a, c.source_b] {s}]
	_named: [for c in comparisons if c.finding != _|_ {c.finding}]
	_results: [for c in comparisons {c.result}]
	_rules: {
		"each source has an ID of its own": {at: "/sources", holds: list.UniqueItems(_sources)}
		"each source is compared": {at: "/sources", holds: !list.Contains([for s in _sources {list.Contains(_used, s)}], false)}
		"each comparison has an ID of its own": {at: "/comparisons", holds: list.UniqueItems([for c in comparisons {c.id}])}
		"a comparison has two different sources": {at: "/comparisons", holds: !list.Contains([for c in comparisons {c.source_a != c.source_b}], false)}
		"an inconsistent row names its finding, one that was not checked its reason, and no other row either": {
			at: "/comparisons"
			holds: !list.Contains([for c in comparisons {(c.finding != _|_) == (c.result == "inconsistent") && (c.reason != _|_) == (c.result == "not checked")}], false)
		}
		"each finding has an ID of its own": {at: "/findings", holds: list.UniqueItems(_findings)}
		"a comparison names each finding": {at: "/findings", holds: !list.Contains([for f in _findings {list.Contains(_named, f)}], false)}
		"the verdict is inconsistent with one inconsistent row, else incomplete with one that was not checked, else consistent": {
			at: "/verdict"
			holds: verdict == [
				if list.Contains(_results, "inconsistent") {"inconsistent"},
				if list.Contains(_results, "not checked") {"incomplete"},
				"consistent",
			][0]
		}
	}
}

#ConsistencyCheck: ConsistencyCheck
