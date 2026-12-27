// Package stories runs the acceptance cases of the user stories on the installed program: SE is set up in a clean home as
// the README says, and an agent works in an empty folder. The agent is a recorded stand-in, which plays Claude Code: it
// runs the hooks, the MCP server and the tools as the installed plugin declares them. With SE_REAL=1 SE_PAID=1 and the program
// claude on PATH the agent is the real one; SE_AGENT=recorded keeps the stand-in.
//
// One walk of a story gives the evidence for all its cases (cases/i2, a run with a "story"): the walk runs once, and
// each case looks at what it left.
package stories
