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
	tools:    [...string] | *[]
	// texts: the text of each note, by name
	texts: {[string]: string} | *{}
}

// _rows is the order of the step model's rows (PS1.3 C3).
_rows: ["suppliers", "inputs", "process", "outputs", "customers", "enablers", "why", "skip"]

_model: [for r in _rows if in.model[r] != _|_ if len(in.model[r]) > 0 {r + ": " + strings.Join(in.model[r], "; ")}]

// _note gives the lines of each note that has a text: its name, then the text. The guidance names one with no text too.
_note:     {for k, v in in.texts if v != "" {(k): [k + ":", for l in strings.Split(strings.TrimRight(v, "\n"), "\n") {l}]}}
_guidance: [for n in in.guidance for l in [if _note[n] != _|_ {_note[n]}, [n + ":"]][0] {l}]
_tools:    [for n in in.tools if _note[n] != _|_ for l in _note[n] {l}]

_block: [
	"SE step context: step " + in.step,
	if len(_model) > 0 {"Step model:"},
	for l in _model {l},
	if len(_guidance) > 0 {"Guidance for this step:"},
	for l in _guidance {l},
	if len(in.tools) > 0 {"Tools for this step: " + strings.Join(in.tools, ", ")},
	for l in _tools {l},
]

out: lines: [if in.step != "" && in.found {_block}, []][0]
