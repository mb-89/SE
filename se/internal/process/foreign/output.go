package foreign

// Output gives the lines that say what a foreign project gets from the agent, and how its own skills run there (F13.a,
// Q3.b): nothing that needs SE, and the project's process as it is written.
func Output() []string {
	return []string{
		"Rely on SE's dependencies, such as obs, only in an SE project. Here commit only output the project can use " +
			"without SE, such as one standalone HTML file with its source embedded, never a source vault.",
		"Run the project's own skills as written, and never act them out by hand. Where the project's process and SE's " +
			"differ, the project's process wins.",
		"Review only in the rounds the project names, one where it names none. After the last round, fix what it found, " +
			"name the rest in the pull request, and go on.",
	}
}
