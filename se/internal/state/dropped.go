package state

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/state/place"
	"se/internal/vc"
	wstate "se/internal/work/state"
)

// This file finds what a dropped requirement leaves behind: its test, its result, its part and its code. Git knows which
// requirements there were. It reads a file that defines items, as the small process has; the folders of the full process it leaves.

// dropped looks for each item that an earlier end of a step defined and that nothing defines now. sure has what belongs to it for
// certain: its result, or a test with its name; the step waits for that. maybe has where its name still stands: it can be a word
// of the project, such as a resistor R2, or the reason why it went, so it stops nothing.
func dropped(x sio.IO, model []place.Step, step place.Step) (sure, maybe []string, err error) {
	if x.VCS == nil {
		return nil, nil, nil
	}
	for _, from := range model {
		if from.ID == step.ID {
			continue
		}
		for _, h := range from.Holds {
			if h.Items == nil || h.Items.Results {
				continue
			}
			gone, err := goneItems(x, from, h)
			if err != nil {
				return nil, nil, err
			}
			if len(gone) == 0 {
				continue
			}
			for _, own := range step.Holds {
				its, named, err := wstate.Named(own, x.Files, gone)
				if err != nil {
					return nil, nil, err
				}
				if len(its) > 0 {
					sure = append(sure, fmt.Sprintf("%s still has %s, which %s dropped: take out what belongs to it, or write it in %s again",
						own.In, strings.Join(its, ", "), h.In, h.In))
				}
				if len(named) > 0 {
					maybe = append(maybe, fmt.Sprintf("%s still names %s, which %s dropped", own.In, strings.Join(named, ", "), h.In))
				}
			}
		}
	}
	return sure, maybe, nil
}

// goneItems gives the items that the output of h had at an earlier end of its step and lacks now.
func goneItems(x sio.IO, step place.Step, h msg.Hold) ([]string, error) {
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
