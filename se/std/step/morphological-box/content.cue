// The template se-std/step/morphological-box (TPL1.19). Step 4.4: options for each part of the solution, and the variants from them.

import (
	"list"
	"strings"
)

template: {name: "step/morphological-box", version: "1.0.0", ancestry: ["se-std/step"]}

// P and a number, such as P1.
#P: =~"^P[0-9]+$"

// The ID of a parameter, a dot and a letter, such as P1.a.
#PO: =~"^P[0-9]+\\.[a-z]$"

// X and a number, such as X1.
#X: =~"^X[0-9]+$"

// V and a number, such as V1.
#V: =~"^V[0-9]+$"

// MorphologicalBox is the open shape; #MorphologicalBox is the closed template.
MorphologicalBox: {
	Step
	step: "4.4"
	// The function structure or list that the parameters come from.
	draws_on!: [_, ...] & [...#Code]
	// What the solution must provide.
	parameters!: [_, ...] & [...close({
		id!:        #P
		parameter!: #Text
		source!:    or(_draws)
	})]
	options!: [_, ...] & [...close({
		id!:        #PO
		parameter!: or(_parameters)
		option!:    #Text
		note?:      #Text
	})]
	// Pairs of options that cannot go together.
	incompatible?: [...close({
		id!:     #X
		one!:    or(_options)
		other!:  or(_options)
		reason!: #Text
	})]
	// Each one takes one option for each parameter.
	variants!: [_, ...] & [...close({
		id!: #V
		options!: [_, ...] & [...or(_options)]
		rationale!: #Text
	})]
	_draws: draws_on
	_parameters: [for p in parameters {p.id}]
	_options: [for o in options {o.id}]
	_of: [for o in options {o.parameter}]
	_pairs: [if incompatible != _|_ for x in incompatible {[x.one, x.other]}]
	_rules: {
		"each parameter has an ID of its own": {at: "/parameters", holds: list.UniqueItems(_parameters)}
		"each option has an ID of its own": {at: "/options", holds: list.UniqueItems(_options)}
		"the ID of an option starts with that of its parameter": {
			at: "/options"
			holds: !list.Contains([for o in options {strings.HasPrefix(o.id, o.parameter+".")}], false)
		}
		"each parameter has two options or more": {
			at: "/options"
			holds: !list.Contains([for p in _parameters {len([for o in _of if o == p {o}]) >= 2}], false)
		}
		"each variant has an ID of its own": {at: "/variants", holds: list.UniqueItems([for v in variants {v.id}])}
		"each variant takes one option for each parameter": {
			at: "/variants"
			holds: !list.Contains([for v in variants for p in _parameters {len([for o in v.options if strings.HasPrefix(o, p+".") {o}]) == 1}], false)
		}
		"no variant takes two options that cannot go together": {
			at: "/variants"
			holds: !list.Contains([for v in variants for x in _pairs {list.Contains(v.options, x[0]) && list.Contains(v.options, x[1])}], true)
		}
	}
}

#MorphologicalBox: MorphologicalBox
