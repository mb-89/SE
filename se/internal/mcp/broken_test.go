package mcp_test

import (
	"strings"
	"testing"

	"se/internal/cli"
	"se/internal/mcp"
	"se/internal/resolve"
)

// The harness starts the server once in a session. A message that is longer than any before it, and a tool at which SE breaks, end no
// server: the call gets an error, and the next message its answer.
func TestTheServerOutlivesOneMessage(t *testing.T) {
	r := tools(t)
	tl := r.In(resolve.PlaceTool)[0]
	give, _ := sampleArgs(tl)
	s := mcp.Server{Tools: r, Here: map[string]cli.Here{tl.Request: func(map[string]any, cli.Term) cli.Answer { panic("planted") }}}
	long := strings.Replace(call(2, "none", nil), `"none"`, `"`+strings.Repeat("x", 17<<20)+`"`, 1)
	got, _ := serve(t, s, long, call(1, tl.AgentName(), give), `{"jsonrpc":"2.0","id":3,"method":"ping"}`)
	if len(got) != 3 || got[0].Error == nil || !got[1].Result.IsError || !strings.Contains(text(got[1]), "planted") || string(got[2].ID) != "3" || got[2].Error != nil {
		t.Errorf("%d answers: %.600v; want an error, an error with planted and an answer", len(got), got)
	}
}
