// Package install is E1 Installer.
package install

import (
	"se/internal/cli"
	sio "se/internal/io"
)

// harnesses are the harness programs SE installs for (C23), in the order of the report.
func harnesses() []string { return []string{"claude", "copilot"} }

// links are where a person gets a harness.
const links = "https://code.claude.com/docs/en/setup or " +
	"https://docs.github.com/en/copilot/how-tos/copilot-cli/set-up-copilot-cli/install-copilot-cli"

// TestedOn gives the operating systems the suites of the installed release ran on (C01 use 4): SE is built and
// tested on Linux (C44).
func TestedOn() []string { return []string{"linux"} }

// Found lists the harnesses that answer `<name> --version` on this machine.
func Found(p sio.Programs) []string {
	var out []string
	for _, h := range harnesses() {
		if r, err := p.Run(h, []string{"--version"}, ""); err == nil && r.Exit == 0 {
			out = append(out, h)
		}
	}
	return out
}

// Install is `se install` (C21). Only the harness check is built.
func Install(x sio.IO, _ []string) cli.Answer {
	if len(Found(x.Programs)) == 0 {
		return cli.Refuse("no harness found", "install Claude Code or Copilot first: "+links)
	}
	return cli.Stub()
}
