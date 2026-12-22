package data

import "se/internal/msg"

// Refused gives the refusal of a decision by anybody but a person with a proof (F64), or nil. Each Decide asks it.
func (w Who) Refused() *msg.Refusal {
	if w.Actor == "person" && w.Proof != "" {
		return nil
	}
	return &msg.Refusal{ID: "page/person", Cause: "a decision that no person proved", Expectation: "a person decides, by a press on the page (F64)",
		Remedy: "the person opens the page with se open and presses the button"}
}
