// The template of the record of a release, se-std/release (TPL1.39): what `se release` writes to
// .se/releases/<version>.yaml. The record says no more than SE keeps; the tag and the notes have the rest.

template: {name: "release", version: "1.0.0", ancestry: []}

#Release: close({
	// The form of the record.
	format!: "release/1"
	// Three numbers with dots, such as 0.4.0. It is the name of the file.
	version!: =~"^(0|[1-9][0-9]*)\\.(0|[1-9][0-9]*)\\.(0|[1-9][0-9]*)$"
	// The release branch.
	branch!: string & !=""
	// The lines of the report.
	report!: [_, ...] & [...string & !=""]
	// The tests that the release missed, once the retro names them.
	missed?: [...string & !=""]
})
