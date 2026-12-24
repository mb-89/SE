package part

import (
	"strings"
	"testing"

	"se/internal/agent"
	"se/internal/errid"
	"se/internal/hub"
	"se/internal/io/clock"
	"se/internal/msg"
	"se/internal/pages"
	"se/internal/testkit/hubkit"
)

// The door gives an address for each form, and asks the module pages of the project of the form what the browser gets. An
// address that is closed, and one of a project that is closed, gives nothing.
//
// serves: IF4.h
func TestTheAddressesOfTheForms(t *testing.T) {
	c := clock.Real{}
	bus, err := hubkit.Machine(t, c).Own(c, "test", hubkit.Contracts(t), hub.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(bus.Close)
	own, err := bus.Port(agent.ModuleName)
	if err != nil {
		t.Fatal(err)
	}
	theirs, err := bus.Port(pages.ModuleName)
	if err != nil {
		t.Fatal(err)
	}
	port, state := "", "open"
	d := &formDoor{Address: func(key string) string {
		if port == "" {
			return ""
		}
		return "http://127.0.0.1:" + port + "/form/" + key
	}}
	stop, err := d.Serve(own)
	if err != nil {
		t.Fatal(err)
	}
	stopPages, err := theirs.Answer(servedName, func(m msg.Message) ([]msg.Message, error) {
		r := m.(*msg.Request)
		page, sent := r.Args["page"].(string)
		switch {
		case state == "closed":
			return nil, msg.Refuse(errid.PagesFormClosed, "closed", "open", "a new one")
		case state == "broken":
			return nil, msg.Refuse(errid.PagesFormNone, "no <script>", "a form", "send a new one")
		case state == "slow":
			return nil, msg.Refuse(errid.HubUnanswered, "no answer", "an answer", "again")
		case r.Actor != "person":
			t.Errorf("the browser is %s", r.Actor)
		case !sent:
			return []msg.Message{&msg.Answer{Text: "<html>"}}, nil
		}
		return []msg.Message{&msg.Answer{Text: `{"text":"` + page + `"}`}}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stopPages)
	ask := func() (*msg.Answer, error) {
		ms, err := theirs.Call(doorPageName, &msg.Request{Kind: doorPageName, Actor: "agent", Args: map[string]any{}})
		if err != nil {
			return nil, err
		}
		return ms[0].(*msg.Answer), nil
	}
	if _, err := ask(); err == nil || !strings.Contains(err.Error(), "no local port") {
		t.Errorf("no door listens: %v", err)
	}
	port = "27190"
	one, err := ask()
	if err != nil {
		t.Fatal(err)
	}
	two, _ := ask()
	if one.Text == two.Text || len(one.Text) != 64 || !strings.HasSuffix(one.Link, "/form/"+one.Text) {
		t.Errorf("the keys %s and %s", one.Text, two.Text)
	}
	see := func(what, key string, page []byte, want string, there bool) {
		t.Helper()
		if b, ok := d.Page(key, page); ok != there || string(b) != want {
			t.Errorf("%s: %q %t; want %q %t", what, b, ok, want, there)
		}
	}
	see("the page", one.Text, nil, "<html>", true)
	see("Save", one.Text, []byte("it"), `{"text":"it"}`, true)
	see("a key that nobody gave", "0", nil, "", false)
	state = "broken"
	see("a refusal at Save", one.Text, []byte("it"), `{"open":true,"refused":true,"text":"SE did not take the answers: no \u003cscript\u003e. What to do: send a new one."}`, true)
	if b, _ := d.Page(one.Text, nil); strings.Contains(string(b), "<script>") || !strings.Contains(string(b), "no &lt;script&gt;") {
		t.Errorf("the words of a refusal are markup: %s", b)
	}
	state = "slow"
	if b, _ := d.Page(one.Text, []byte("it")); !strings.Contains(string(b), "not known whether your answers are saved") {
		t.Errorf("SE was slow: %s", b)
	}
	state = "closed"
	see("a form that is closed", one.Text, nil, "", false)
	if len(d.of) != 1 {
		t.Errorf("%d addresses are kept; want the one of the other form", len(d.of))
	}
	stop()
	if len(d.of) != 0 {
		t.Error("the project is closed, and an address of it is open")
	}
}
