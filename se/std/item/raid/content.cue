// The template of an entry of a RAID register, se-std/item/raid (PS2.8): a risk, an assumption, an issue or a dependency of a
// project, and in a file of its own also a decision or a debt. An instance is one entry: a row of docs/raid.md, which se raid
// writes, or a file. It does not build on se-std/item, for an entry has no title: its text says what it is.

template: {name: "item/raid", version: "1.0.0", ancestry: [], home: "front-matter"}

#Text: string & =~"\\S"
// How likely or how bad it is, from 1 (least) to 5 (most).
#Level: int & >=1 & <=5

#Raid: close({
	type!: "risk" | "assumption" | "issue" | "dependency" | "decision" | "debt"
	// Capital letters and a number, such as R46. A file may leave it out: its name says it.
	id?: string & =~"^[A-Z]+-?[0-9]+$"
	// The template of this entry, in a file.
	template?: #Text
	// The text of the entry: what stands before its first heading, and its sections.
	body!: close({
		lead!:     #Text
		outline?:  string
		sections?: {...}
	})
	probability?: #Level
	impact?:      #Level
	// The sign that it comes true.
	tripwire?: #Text
	// What to do when it does.
	fallback?: #Text
	// Where it comes from.
	from?: #Text
	// A shell command that ends with 0 when it came true. The retro runs it.
	check?: #Text
	// Where it stands; with none it is open.
	state?: "open" | "accepted" | =~"^closed: \\S" | =~"^merged into [A-Z]+-?[0-9]+$" | =~"^superseded by \\S"

	// A risk has both numbers, and one that can still come true with an impact of 4 or 5 has its sign.
	if type != _|_ if type == "risk" {
		probability!: _
		impact!:      _
		if impact != _|_ if impact >= 4 if [if state != _|_ {state}, "open"][0] =~ "^(open|accepted)$" {
			tripwire!: _
		}
	}
})
