// acme/conflict contradicts se-std/pugh: its weights are 6 and up, and se-std allows 1 to 5 only.
template: {name: "conflict", extends: "se-std/pugh", ancestry: []}

#Conflict: base & {
	criteria!: [...{weight: int & >=6}]
}
