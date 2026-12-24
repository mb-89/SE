package cli

import (
	"slices"
	"strings"

	"se/internal/errid"
	"se/internal/msg"
)

// GoneCommand is a command that SE had, and what a person or an agent does in its place.
type GoneCommand struct {
	Name string // the words after se
	Do   string
}

// Gone lists the commands that SE had, in the order of their names: the one place for all of them. SE asks it only for words that are no command now.
func Gone() []GoneCommand {
	return []GoneCommand{
		{"benchmark", "give your agent the same small task twice, with SE and without, and compare what it cost and what came out"},
		{"cfg renew", "write the new key into se.yaml by hand, in place of the old one: se status W names each old key and its new place"},
		{"change", "make an issue of the late idea, and say in it which requirement or chapter it touches; do the same with each open request in docs/changes, which SE reads no more"},
		{"config", "se cfg get '*' shows the settings, se cfg set <key> <value> and se cfg reset <key> change one; in a chat, /se:cfg in place of se cfg"},
		{"raid", "write the risk into a file of its own, such as raid/R1.md; se help raid template shows its fields"},
	}
}

// goneRefusal is the refusal of words that name a command of before.
func goneRefusal(args []string) (*msg.Refusal, bool) {
	line := strings.ToLower(strings.Join(args, " ")) + " "
	i := slices.IndexFunc(Gone(), func(g GoneCommand) bool { return strings.HasPrefix(line, g.Name+" ") })
	if i < 0 {
		return nil, false
	}
	g := Gone()[i]
	return msg.Refuse(errid.CliCommandUnknown, "se "+g.Name+" is gone", "a command that se -h lists", g.Do), true
}
