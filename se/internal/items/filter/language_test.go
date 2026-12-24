package filter_test

import (
	"slices"
	"testing"
	"time"

	"go.yaml.in/yaml/v3"

	"se/internal/hub"
	"se/internal/io/clock"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/io/vcs"
	"se/internal/items"
	"se/internal/msg"
	"se/internal/testkit/filtertable"
	"se/internal/testkit/hubkit"
	"se/internal/testkit/itemindex"
)

// PG5 (IF4.e): each filter of the one table gives its items through items/query, the one way of the shell and of a session.
// TestRealOneFilterLanguage of internal/pages/frame gives the same table to a page.
func TestOneFilterLanguage(t *testing.T) {
	table := filtertable.Read(t)
	tree := fakefiles.NewFake(filerules.Rules{Repo: "/r"})
	for _, it := range table.Items {
		head, err := yaml.Marshal(it.Fields)
		if err != nil {
			t.Fatal(err)
		}
		if err := tree.Seed("docs/"+it.ID+".md", []byte("---\n"+string(head)+"---\n\n"+it.Text+"\n")); err != nil {
			t.Fatal(err)
		}
	}
	g := vcs.NewFake(tree)
	if err := g.Init("main"); err != nil {
		t.Fatal(err)
	}
	if _, err := g.Commit("start", nil, []string{"."}); err != nil {
		t.Fatal(err)
	}
	c := clock.NewFake(time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC))
	bus, err := hubkit.Machine(t, c).Own(c, "filters", hubkit.Contracts(t), hub.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(bus.Close)
	itemindex.Serve(t, bus, tree, g)
	work, err := bus.Port("work") // it answers se status in the shell and in a session
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range table.Cases {
		ms, err := work.Call(items.QueryName, &msg.Request{Kind: items.QueryName, Args: map[string]any{"filter": x.Filter}, Actor: "person"})
		if (err != nil) != x.Refused {
			t.Errorf("%q: %v; refused: %v", x.Filter, err, x.Refused)
			continue
		}
		var got []string
		for _, m := range ms {
			got = append(got, m.(*msg.Item).Fields["id"].(string))
		}
		slices.Sort(got)
		if !slices.Equal(got, x.Finds) {
			t.Errorf("%q finds %v; want %v", x.Filter, got, x.Finds)
		}
	}
}
