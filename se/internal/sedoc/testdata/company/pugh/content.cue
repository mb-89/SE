// acme/pugh tightens se-std/pugh: a weight is 1 to 3 only. base is the extended template (SET1.3, M5).
template: {name: "pugh", extends: "se-std/pugh", ancestry: []}

#Pugh: base & {
	criteria!: [...{weight: int & <=3}]
}
