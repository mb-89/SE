package items

// This file answers items/get and items/put (IT1.3): read one item from the warm index, and write an item in a
// path that the caller owns, or the answer fields of a returned form. The proof of the writer is the hub's stamp
// `source`: a port stamps its own instance on every ask, so a caller cannot name another.

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/msg"
)

// Server is the Items element's responder of items/ids and files/since. Its asks are safe at the same time.
type Server struct {
	x *Index
	// Fresh, when set, brings the index up to the working tree before a read (Watcher.Fresh).
	Fresh func() error
}

// answerAll answers each request of the element on p with ask.
func answerAll(p sio.HubPort, ask func(msg.Message) ([]msg.Message, error)) (stop func(), err error) {
	var stops []func()
	stopAll := func() {
		for _, stop := range stops {
			stop()
		}
	}
	for _, name := range []string{IDsName, SinceName} {
		stop, err := p.Answer(name, ask)
		if err != nil {
			stopAll()
			return nil, err
		}
		stops = append(stops, stop)
	}
	return stopAll, nil
}

// Ask answers one request of items/ids or files/since.
func (s *Server) Ask(ask msg.Message) ([]msg.Message, error) {
	r, ok := ask.(*msg.Request)
	if !ok {
		return nil, refuse("the ask is a "+msg.NameOf(ask)+", not a request", "items answers requests",
			"send a request")
	}
	if want := msg.Version("request"); r.V != 0 && r.V != want {
		return nil, &msg.Refusal{Cause: fmt.Sprintf("request v%d is not the version this se reads (v%d)", r.V, want),
			Expectation: fmt.Sprintf("request with v %d", want),
			Remedy:      "update se on this machine, so that every process on the hub reads the same versions",
			Link:        msg.Contracts}
	}
	if s.Fresh != nil {
		if err := s.Fresh(); err != nil {
			return nil, refuse("the item index cannot follow the working tree: "+err.Error(),
				"an answer from the index is the answer of the files", "check the files and Git as the cause says, then ask again")
		}
	}
	switch r.Kind {
	case IDsName:
		return s.ids(r)
	case SinceName:
		return s.since(r)
	}
	return nil, refuse("items does not answer "+r.Kind, "items answers items/ids and files/since",
		"ask the element that answers "+r.Kind)
}

func refuse(cause, expectation, remedy string) *msg.Refusal {
	return &msg.Refusal{Cause: cause, Expectation: expectation, Remedy: remedy}
}

// answer gives the item message of an entry (#Item).
func answer(e Entry) *msg.Item {
	fields := e.Fields
	if fields == nil {
		fields = map[string]any{}
	}
	return &msg.Item{Path: e.Path, Template: e.Template, Hash: e.Hash, Fields: fields, Body: e.Body}
}

// args checks the args of an ask against `assume`: the texts it needs, and no other arg than these and the
// others it takes (each checked by its put).
func args(r *msg.Request, texts, others []string) error {
	contract := "the contract of " + r.Kind
	all := append(slices.Clone(texts), others...)
	for _, k := range slices.Sorted(maps.Keys(r.Args)) {
		if !slices.Contains(all, k) {
			return refuse(r.Kind+" takes no arg "+k, contract+" names the args "+strings.Join(all, ", "),
				"leave out "+k)
		}
	}
	for _, k := range texts {
		if v, ok := r.Args[k].(string); !ok || v == "" {
			return refuse(r.Kind+" has no text "+k, contract+" takes "+k+" as a text", "give "+k+" as a text")
		}
	}
	return nil
}
