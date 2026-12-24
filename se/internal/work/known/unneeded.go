package known

import (
	"errors"

	sio "se/internal/io/port"
	"se/internal/msg"
)

// Unneeded gives the names of what no requirement needs any more, from the one trace of the project (trace/current), for the
// preparation of a gate (F61.h).
func Unneeded(h sio.Hub) ([]string, error) {
	if h == nil {
		return nil, errors.New("SE's daemon does not answer")
	}
	p, err := h.Port(ModuleName)
	if err != nil {
		return nil, err
	}
	return UnneededOn(p)
}

// UnneededOn gives what the trace names as needed by nothing. While a look at a changed text is open it gives none: the rework
// can give one of them its link back. No trace is an error, for "nothing" would be a guess.
func UnneededOn(p sio.HubPort) ([]string, error) {
	v, err := p.Read("trace/current")
	if err != nil {
		return nil, err
	}
	for _, m := range v.Messages {
		if tr, ok := m.(*msg.Trace); ok && v.Provided {
			if len(tr.Suspects) > 0 {
				return nil, nil
			}
			return tr.Orphans, nil
		}
	}
	return nil, errors.New("the trace of the project is not read yet")
}
