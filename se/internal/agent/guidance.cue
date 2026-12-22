// The step context rule of AB1.4: which guidance a session gets for the step in work, in which order and in which
// words. Go only reads the hub and fills `in`; CUE holds the order, the headings and the words, like the restate
// rule of AB4.3 (se/internal/agent/doors/restate.cue). The texts are in the block itself: the agent reads no file
// for its guidance (the person, at the bless of the Design).
import "strings"

in: {
	// step: values.step of work/state; "" for none
	step: string | *""
	// found: steps/resolved holds the step
	found: bool | *false
	// model: the step model of the step (PS1.3), each row as its lines
	model: {[string]: [...string]} | *{}
	// guidance and tools: the names of the step's skill and rule notes, and of its tool notes, in order
	guidance: [...string] | *[]
	tools: [...string] | *[]
	// texts: the text of each note, by name
	texts: {[string]: string} | *{}
}

// _rows is the order of the step model's rows (PS1.3 C3).
_rows: ["suppliers", "inputs", "process", "outputs", "customers", "enablers", "why", "skip"]

// #note gives the lines of one note: its name, then its text.
#note: {
	name: string
	text: string
	out: [name + ":", for l in strings.Split(strings.TrimRight(text, "\n"), "\n") if text != "" {l}]
}

_model: [for r in _rows if in.model[r] != _|_ if len(in.model[r]) > 0 {r + ": " + strings.Join(in.model[r], "; ")}]

_texts: {for k, v in in.texts if v != "" {(k): v}}

_guidance: [for n in in.guidance {(#note & {name: n, text: [if _texts[n] != _|_ {_texts[n]}, ""][0]}).out}]
_tools: [for n in in.tools if _texts[n] != _|_ {(#note & {name: n, text: _texts[n]}).out}]

_block: [
	"SE step context: step " + in.step,
	if len(_model) > 0 {"Step model:"},
	for l in _model {l},
	if len(_guidance) > 0 {"Guidance for this step:"},
	for n in _guidance for l in n {l},
	if len(in.tools) > 0 {"Tools for this step: " + strings.Join(in.tools, ", ")},
	for n in _tools for l in n {l},
]

out: lines: [if in.step != "" && in.found {_block}, []][0]
