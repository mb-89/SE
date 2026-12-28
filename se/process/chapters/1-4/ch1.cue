// Chapter 1, Vision and value propositions: the steps to the first gate (the board, PS1.3).
// Gate preparation 1.10 and gate 1 come with the gate steps (PS5.1).
// How to do each step (model) is in the words of the board: its method page and the page of the chapter. A line that the board
// does not have says so. Suppliers and customers are worked out from the steps that name them.
package model

uses: [=~"^1\\."]: tags: "chapter-1": true

// What the gate of the chapter passes on, line by line from the board. Gate preparation and the gate ask for each.
passes: "1": [
	"every step above has its outputs",
	"the problem is agreed; it may stay unsolved here",
	"each value proposition has a success measure, without numbers",
	"each risk is in the RAID register",
]

uses: {
	"1.0": #Kickoff & {with: chapter: 1}
	"1.1": #Step & {
		name:   "Vision"
		inputs: ["1.0"]
		owns:   ["ch1/vision/"]
		tags: {"methods": true, "ideality": true, "asks": true}
		model: {
			suppliers: [
				"1.0: the goals of the chapter",
				"The person: the raw ideas",
			]
			inputs: [
				"The raw ideas, as the person says them",
				"What people do today without it",
			]
			process: [
				"1. Let the person talk. Then write down the big idea in a few sentences.",
				"2. Write the world as it is once this exists: who does what in another way.",
				"3. Name the goals. Name the two that conflict, and write the ruling: which one wins, and what a gain in it may cost.",
				"4. Write the bet: what must be true for this to pay off, and where it does not. Name the result that would show that it failed.",
				"5. Ask the person wherever you would guess. The vision is theirs. When nobody answers, go on with a proposal that is marked.", // not on the board
			]
			outputs: [
				"Vision: what is different, for whom",
				"Goals, with the ruling where two conflict",
				"The bet, with the result that kills it",
			]
			customers: [
				"1.3 Delta: the distance from today to the vision",
				"1.5 Value propositions: the goals they serve",
				"4.2 Decision criteria: the goal system",
			]
			enablers: [
				"Method: function analysis and ideality",
				"The person: the vision and the ruling",
			]
			why: [
				"The vision says what and why. How belongs to design. Good output solves nothing when the problem was not specified.",
			]
		}
	}
	"1.2": #Step & {
		name:   "As-is"
		inputs: ["1.1"]
		owns:   ["ch1/as-is/"]
		tags: {"methods": true, "rca": true, "ideality": true, "asks": true}
		model: {
			suppliers: [
				"1.1: the vision, and the people it names",
				"The person and the people who do the work today",
			]
			inputs: [
				"How the work is done today, step by step",
				"What it costs: time, errors, money",
			]
			process: [
				"1. Describe today without the new thing: who does what, with which tools.",
				"2. Go from the symptom to its cause and to the root cause: ask why, five times.",
				"3. Class what today's means do: useful, too little, badly controlled, too much, or harmful.",
				"4. Give evidence for each problem.",
			]
			outputs: [
				"Today: what people do now, and what that costs them",
				"The problem, with its evidence and its root cause",
			]
			customers: [
				"1.3 Delta: what is missing",
				"1.5 Value propositions: the needs",
				"5.1 Pugh matrix: what exists today is the datum",
			]
			enablers: [
				"Method: RCA on an A3",
				"Method: function analysis and ideality",
				"The person: how it is today",
			]
			why: [
				"The problem has to be named, with evidence, before anybody solves it.",
				"A later chapter compares each candidate with today. With no picture of today, nothing can be better.", // not on the board
			]
		}
	}
	"1.3": #Step & {
		name:   "Delta"
		inputs: ["1.2"]
		owns:   ["ch1/delta/"]
		tags: {"asks": true}
		model: {
			suppliers: [
				"1.2: today and its root causes",
				"Step 1.1: the vision",
			]
			inputs: [
				"Today",
				"The vision",
				"What changed in the world recently",
			]
			process: [
				"1. Write the gap claim in one or two sentences: what exists, and what none of it does.",
				"2. Write why now: what makes this the time, and what was missing before.",
			]
			outputs: [
				"Gap: what is missing between today and the vision",
				"Why now",
			]
			customers: [
				"1.4 Prior art: the claim to test",
				"1.5 Value propositions: the gaps to close",
				"1.9 Pitch",
			]
			enablers: [
				"The person: why it matters now",
			]
			why: [
				"The gap is what the project is for. Everything that does not close it can go.", // not on the board
			]
		}
	}
	"1.4": #Step & {
		name:   "Prior art"
		inputs: ["1.3"]
		owns:   ["ch1/prior-art/"]
		tags: {"methods": true, "prior-art": true}
		model: {
			suppliers: [
				"1.3: the gap claim",
				"The outside world: papers, products, open repositories, standards",
				"Old systems of our own",
			]
			inputs: [
				"The gap claim",
				"What we built before, and how it ended",
			]
			process: [
				"1. Search online, never from memory. Memory only gives search words.",
				"2. Our own old systems: what worked, what was unclear, what failed and why.",
				"3. Outside: what exists, what is closest to us, and what its critics say.",
				"4. Write each find with its link and the date you saw it.",
				"5. Say what we take over and what we do in another way. Where something outside solves the problem, use it, or weigh it against building our own by benchmark.",
				"6. Search also for what breaks the gap claim. When somebody has closed the gap already, go back to 1.3.", // not on the board
			]
			outputs: [
				"Found: what exists, each with its source",
				"Used: what we take over, and what we do in another way",
			]
			customers: [
				"1.5 Value propositions",
				"1.6 Top risks: the ways others failed",
				"4.3 Option search: the first options",
			]
			enablers: [
				"Web search",
				"Method: prior art before solutions",
			]
			why: [
				"A step that frames a solution starts from a live scan of what exists, our old systems included.",
			]
			skip: [
				"Skip it only for a throwaway tool that nobody else will use, with that as the reason.", // not on the board
			]
		}
	}
	"1.5": #Step & {
		name:   "Value propositions"
		inputs: ["1.4"]
		owns:   ["ch1/value-propositions/"]
		tags: {"methods": true, "kano": true, "asks": true}
		model: {
			suppliers: [
				"1.4: what exists, and what we take over",
				"Step 1.2: the needs of today",
				"Step 1.3: the gap",
			]
			inputs: [
				"Needs, with their evidence",
				"The gap claim",
				"The goals of the vision",
			]
			process: [
				"1. Write each value as need, answer and measure: what hurts, what we do about it, how we will see that it works.",
				"2. The measure has no number yet. It says what is counted and which way is better.",
				"3. Class each value: expected (its lack annoys), more is better, or unasked delight. Size the effort to the class.",
				"4. Add a measure only with a plausible case that it serves a goal.",
				"5. Name for whom each value is. Take out a value that is for nobody.", // not on the board
			]
			outputs: [
				"Value propositions V1, V2 and on: each with its Need and its Measure",
			]
			customers: [
				"2.1 User stories: each value shows up in a story step",
				"4.2 Decision criteria: the seed",
				"Gate 1: each value has a success measure",
				"Each gate after it: met by which step, or not met",
			]
			enablers: [
				"Method: Kano",
				"The person: which values count",
			]
			why: [
				"Each value answers a need and has a measure, so a gate can judge later whether it was delivered. A mention does not count.",
			]
		}
	}
	"1.6": #Step & {
		name:   "Top risks"
		inputs: ["1.5"]
		owns:   ["ch1/top-risks/"]
		tags: {"methods": true, "fmea": true, "asks": true}
		model: {
			suppliers: [
				"1.5: the values and their measures",
				"Step 1.4: how others failed",
				"The person: what they fear",
			]
			inputs: [
				"Values, and what each of them needs",
				"Failures of our own and of others",
			]
			process: [
				"1. Ask what would sink the project. Look at each value, at each thing outside that we need, and at what went wrong before.", // not on the board
				"2. For each failure, rate how often, how bad, and how late one would see it. Act on the highest.",
				"3. Give each risk its Sign (what shows that it happens) and its Answer (what you do about it).", // not on the board
				"4. Put each risk into the RAID register, with its probability and its impact from 1 to 5, and where it comes from.",
				"5. The command is se raid add risk, with --p and --i. With an impact of 4 or 5 it needs --tripwire: the Sign.", // not on the board
			]
			outputs: [
				"Top risks K1, K2 and on: each with its Sign and its Answer",
				"The entries of the RAID register",
			]
			customers: [
				"1.7 Scope and non-goals: what we leave out for now",
				"4.2 Decision criteria: impact and probability",
				"The retro: the risks that came true",
			]
			enablers: [
				"Method: FMEA",
				"The RAID register, with its own scales",
				"The person: what they accept",
			]
			why: [
				"A risk that is named early can still change the plan. Its sign tells you when it comes true.", // not on the board
			]
		}
	}
	"1.7": #Step & {
		name:   "Scope and non-goals"
		inputs: ["1.6"]
		owns:   ["ch1/scope-and-non-goals/"]
		tags: {"asks": true}
		model: {
			suppliers: [
				"1.6: the risks",
				"Step 1.5: the values",
			]
			inputs: [
				"Values",
				"Risks",
				"What the person wants later",
			]
			process: [
				"1. Scope: what the first release has. Say what is delivered.",
				"2. Non-goals: what it leaves out, and why.",
				"3. Later, and must slot in: what comes afterwards and may not be blocked by what we build now.",
				"4. Test each value against the scope. A value with nothing in scope that delivers it is a gap.", // not on the board
			]
			outputs: [
				"Scope",
				"Non-goals, each with its reason",
			]
			customers: [
				"1.8 PR-FAQ pressure test",
				"2.1 User stories: what a story may ask for",
				"Chapter 3: what gets a requirement",
			]
			enablers: [
				"The person: what is in and what is out",
			]
			why: [
				"What is left out by choice does not come back as a surprise.", // not on the board
				"Without the list, an agent fills the open space with things that nobody asked for.", // not on the board
			]
		}
	}
	"1.8": #Step & {
		name:   "PR-FAQ pressure test"
		inputs: ["1.7"]
		owns:   ["ch1/pr-faq-pressure-test/"]
		tags: {"methods": true, "goldfish": true, "asks": true}
		model: {
			suppliers: [
				"1.7: scope and non-goals",
				"Step 1.5: the values",
				"A reader who is hostile",
			]
			inputs: [
				"Values, scope, risks and prior art",
			]
			process: [
				"1. Write the release as its users would read it: what they can do now, in their words.",
				"2. Ask the questions of a hostile reader: why not the simple thing, why does it work this time, what proves it.",
				"3. Answer each question with what is known. \"Not yet\" is an answer; say what would change it.",
				"4. A question with no answer goes back to the step that owes it, or into the RAID register.", // not on the board
			]
			outputs: [
				"Announcement",
				"Hard questions, each with its answer",
			]
			customers: [
				"1.9 Pitch",
				"Gate 1: red team and steelman",
			]
			enablers: [
				"Method: elephant-goldfish. The fresh reader asks the hard questions.",
				"The person",
			]
			why: [
				"Scope and non-goals are clear, and the pitch survives a hostile FAQ.",
			]
			skip: [
				"Skip it when only the person uses the result and nobody has to be convinced, with that as the reason.", // not on the board
			]
		}
	}
	"1.9": #Step & {
		name:   "Pitch"
		inputs: ["1.8"]
		owns:   ["ch1/pitch/"]
		tags: {"methods": true, "goldfish": true, "asks": true}
		model: {
			suppliers: [
				"1.8: the answers that held",
				"Step 1.1: the vision",
			]
			inputs: [
				"Vision, gap, values and the hard questions",
			]
			process: [
				"1. One paragraph: for whom, what it is, what it gives them, and why this way and no other.",
				"2. Say what sets it apart from the closest thing that exists.",
				"3. Give it to a reader with no context, and let them say it back. Change what they get wrong.",
				"4. Leave out each word that praises.", // not on the board
			]
			outputs: [
				"Pitch",
			]
			customers: [
				"Gate 1: the chapter in one paragraph",
				"The README",
				"Each fresh agent that starts a chapter",
			]
			enablers: [
				"Method: elephant-goldfish",
				"The person: does it say what they mean?",
			]
			why: [
				"What cannot be said in one paragraph is not clear yet.", // not on the board
			]
		}
	}
}
