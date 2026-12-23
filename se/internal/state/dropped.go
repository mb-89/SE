package state

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/vc"
	wstate "se/internal/work/state"
)

// This file finds what a dropped requirement leaves behind: its part, its test, its code and its result. Git knows which
// requirements there were, so another name of the same form, such as the resistor R12, is no finding.

// dropped gives a line for each item that an earlier end of a step defined, that nothing defines now, and that the output of
// the step still names.
func dropped(x sio.IO, model []Step, step Step) ([]string, error) {
	if x.VCS == nil {
		return nil, nil
	}
	var out []string
	for _, from := range model {
		if from.ID == step.ID {
			continue
		}
		for _, h := range from.Holds {
			if h.Items == nil || h.Items.Results {
				continue
			}
			gone, err := goneItems(x, from, h)
			if err != nil || len(gone) == 0 {
				return out, err
			}
			for _, own := range step.Holds {
				if left, err := wstate.Named(own, x.Files, gone); err != nil {
					return nil, err
				} else if len(left) > 0 {
					out = append(out, fmt.Sprintf("%s still has %s, which %s dropped: take out what belongs to it, or write it in %s again",
						own.In, strings.Join(left, ", "), h.In, h.In))
				}
			}
		}
	}
	return out, nil
}

// goneItems gives the items that the output of h had at an earlier end of its step and lacks now.
func goneItems(x sio.IO, step Step, h msg.Hold) ([]string, error) {
	now, err := wstate.Items(h, x.Files)
	if err != nil {
		return nil, err
	}
	has := func(id string) bool { return slices.ContainsFunc(now, func(i wstate.Item) bool { return i.ID == id }) }
	marks, _, err := x.VCS.Trailed("HEAD", vc.TrailerStep)
	if errors.Is(err, sio.ErrNotFound) { // no commit yet
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var gone []string
	for _, c := range marks {
		if c.Trailers.Get(vc.TrailerStep) != step.ID {
			continue
		}
		was, err := x.VCS.Show(c.ID, h.In)
		if err != nil {
			if errors.Is(err, sio.ErrNotFound) {
				continue
			}
			return nil, err
		}
		for _, i := range wstate.ItemTexts(h, string(was)) {
			if !has(i.ID) && !slices.Contains(gone, i.ID) {
				gone = append(gone, i.ID)
			}
		}
	}
	slices.Sort(gone)
	return gone, nil
}
