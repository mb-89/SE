// The form se-std/form/options (TPL1.18, with TPL1.19): the ways to build each function, and the candidates made of them.

import "list"

template: {name: "form/options", version: "1.0.0", ancestry: ["se-std/form"], steps: ["4.3", "4.4"]}

Options: {
	Form
	box!: [_, ...] & [...close({
		id!: =~"^O[0-9]+$"
		// Which function does it do?
		function!: #Text
		// How does it do it?
		option!: #Text
		// Where does it come from?
		source!: #Text
		// Why is it out?
		dropped?: #Text
	})]
	// Which options cannot go together?
	do_not_fit?: [_, ...] & [...close({
		one!:   or(_ids)
		other!: or(_ids)
		why!:   #Text
	})]
	// Where did we look?
	looked_in!: #Texts
	// Where did we not look, and why?
	not_in?: #Texts
	candidates!: [_, ...] & [...close({
		name!: #Text
		// Which option does it take for each function?
		takes!: [_, ...] & [...or(_ids)]
		// What could sink it?
		doubt?: #Text
	})]
	_ids: [for o in box {o.id}]
	_functions: {for o in box {(o.function): true}}
	_rules: {
		"each option has an ID of its own": {at: "/box", holds: list.UniqueItems(_ids)}
		"each candidate takes one option for each function": {
			at: "/candidates"
			holds: !list.Contains([for c in candidates for f, _ in _functions {len([for o in box if o.function == f if list.Contains(c.takes, o.id) {o}]) == 1}], false)
		}
		"no candidate takes a dropped option": {
			at: "/candidates"
			holds: !list.Contains([for o in box if o.dropped != _|_ for c in candidates {list.Contains(c.takes, o.id)}], true)
		}
		"no candidate takes two options that do not fit": {
			at: "/candidates"
			holds: !list.Contains([if do_not_fit != _|_ for d in do_not_fit for c in candidates {list.Contains(c.takes, d.one) && list.Contains(c.takes, d.other)}], true)
		}
	}
}

#Options: Options
