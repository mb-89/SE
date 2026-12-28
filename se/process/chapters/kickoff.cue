// The kickoff of a chapter, defined once and used in each chapter with its number (PS1.3, F43).
package model

#Kickoff: #StepDef & {
	#params: close({chapter: int & >=1})
	with:    #params
	name:    "Kickoff"
	owns:    ["ch\(with.chapter)/kickoff/"]
	tags: {"methods": true, "kickoff": true} // the cards of the method page: every chapter starts with a kickoff; Cynefin
	holds: [{
		in: "ch\(with.chapter)/kickoff/"
		sections: [{name: "Goals", says: "what this chapter must reach, so that its gate can judge it"}]
	}]
}
