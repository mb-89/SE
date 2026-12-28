// The form se-std/form/use-case (TPL1.13): one goal, reached in one go.

template: {name: "form/use-case", version: "1.0.0", ancestry: ["se-std/form"], steps: ["2.3"]}

UseCase: {
	Form
	id!: =~"^UC[0-9]+$"
	// What happens when all goes well?
	main_path!: #Texts
	// What can go another way and still reach the goal? An empty list says none.
	variations!: [...#Text]
	// What can go wrong, and what happens then?
	failures!: #Texts
	// Which stories does it come from?
	from!: #Refs
	// Which risks and assumptions does it rely on?
	relies_on?: #Refs
}

#UseCase: UseCase
