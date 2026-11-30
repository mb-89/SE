// se:template se/go-package 1.0.0

package overhaul

import (
	"fmt"
	"strings"
)

// Render is the facts as their report reads: a section per fact, then, with the questions, each
// question of the overhaul's own with the facts behind it.
func Render(f Facts, bound int, questions []Question) string {
	out := []string{"# Overhaul facts", ""}
	section := func(title string, rows []string) {
		out = append(out, "## "+title, "")
		if len(rows) == 0 {
			out = append(out, "none")
		}
		for _, row := range rows {
			out = append(out, "- "+row)
		}
		out = append(out, "")
	}
	var rows []string
	for _, item := range f.Unreached {
		reach := " (not even tests)"
		if item.Tests {
			reach = " (tests only)"
		}
		rows = append(rows, item.At+" "+item.What+reach)
	}
	section("Reached by nothing but tests", rows)
	rows = nil
	for _, block := range f.Duplicates {
		rows = append(rows, fmt.Sprintf("%d lines: %s and %s", block.Lines, block.A, block.B))
	}
	section(fmt.Sprintf("Duplicate blocks (%d lines or more)", Window), rows)
	rows = nil
	for _, group := range f.Helpers {
		rows = append(rows, "one helper for "+strings.Join(group, ", "))
	}
	section("Helpers to make, one per group of duplicate blocks", rows)
	rows = nil
	for _, pair := range f.Near {
		rows = append(rows, fmt.Sprintf("%d%%: %s and %s", pair.Alike, pair.A, pair.B))
	}
	section(fmt.Sprintf("Near-duplicate functions (%d%% alike or more)", NearAlike), rows)
	rows = nil
	total, tested := 0, 0
	for _, row := range f.Sizes {
		total += row.Lines
		tested += row.TestLines
		rows = append(rows, fmt.Sprintf("%s: %d code, %d tests", row.Script, row.Lines, row.TestLines))
	}
	section(fmt.Sprintf("Lines of code and of tests (%d and %d)", total, tested), rows)
	rows = nil
	for _, item := range f.LongFunctions {
		rows = append(rows, fmt.Sprintf("%s %s: %d lines", item.At, item.What, item.Lines))
	}
	section("Longest functions", rows)
	rows = nil
	for _, item := range f.LongFiles {
		rows = append(rows, fmt.Sprintf("%s: %d lines", item.At, item.Lines))
	}
	section("Longest files", rows)
	rows = nil
	for _, item := range f.LongParameters {
		rows = append(rows, fmt.Sprintf("%s %s: %d parameters", item.At, item.What, item.Parameters))
	}
	section("Longest parameter lists", rows)
	rows = nil
	for _, item := range f.Untouched {
		rows = append(rows, item.At+": "+item.Last)
	}
	section("Untouched longest", rows)
	section("Commands no authored text names", f.Unnamed)
	section("Slow: recorded overruns and the slowest test files", f.Slow)
	out = append(out, repeatSections(f.Repeats)...)
	out = append(out, scrutinySections(f, bound)...)
	if len(questions) > 0 {
		rows = nil
		for _, question := range questions {
			rows = append(rows, question.Heading+" "+factsBehind(question.Name))
		}
		section("The questions and the facts behind them", rows)
	}
	return strings.TrimRight(strings.Join(out, "\n"), " \t\n") + "\n"
}

// repeatSections are the sections of the tests that repeat another's lines, or how to measure
// them.
func repeatSections(found *Repeats) []string {
	if found == nil {
		return []string{"## Tests that repeat another's lines", "", NotMeasured, ""}
	}
	counts := repeatCounts(*found)
	seconds := 0.0
	for _, group := range found.Groups {
		seconds += group.Seconds
	}
	out := []string{fmt.Sprintf("## Tests that run the same lines as another (%d in %d groups, %.1f s; repeated_tests: %s)",
		counts["repeated_tests"], len(found.Groups), seconds, found.Levels["repeated_tests"]), ""}
	for _, group := range found.Groups {
		out = append(out, fmt.Sprintf("- %.2f s: keep %s, prune %s", group.Seconds, group.Keep, strings.Join(group.Prune, ", ")))
	}
	if len(found.Groups) == 0 {
		out = append(out, "none")
	}
	seconds = 0
	for _, item := range found.Subsets {
		seconds += item.Seconds
	}
	out = append(out, "", fmt.Sprintf("## Tests whose lines another test runs (%d, %.1f s; subset_tests: %s)",
		counts["subset_tests"], seconds, found.Levels["subset_tests"]), "")
	files := subsetFiles(found.Subsets)
	for _, row := range files {
		out = append(out, fmt.Sprintf("- %s: %d tests, %.2f s", row.File, row.Tests, row.Seconds))
	}
	if len(files) == 0 {
		out = append(out, "none")
	}
	return append(out, "")
}

// scrutinySections are the report's sections of the files over the bound, the doors, the spawn
// marks and the lines Broad tests or more run.
func scrutinySections(f Facts, bound int) []string {
	out := []string{fmt.Sprintf("## Files over %d lines and their jobs (%d)", bound, len(f.LongFileJobs)), ""}
	for _, row := range f.LongFileJobs {
		reason := row.Reason
		if reason == "" {
			reason = "no reason stated"
		}
		line := fmt.Sprintf("- %s: %d lines; %s", row.At, row.Lines, reason)
		var commands []string
		for _, name := range sortedKeys(row.Components) {
			commands = append(commands, name+": "+strings.Join(row.Components[name], ", "))
		}
		if len(commands) > 0 {
			line += "; commands by component: " + strings.Join(commands, "; ")
		}
		var jobs []string
		for _, job := range row.Jobs {
			jobs = append(jobs, fmt.Sprintf("%s %d", job.Job, job.Lines))
		}
		if len(jobs) > 0 {
			line += "; lines per job: " + strings.Join(jobs, ", ")
		}
		out = append(out, line)
	}
	if len(f.LongFileJobs) == 0 {
		out = append(out, "none")
	}
	out = append(out, "", "## Doors and their reaches outside", "")
	for _, row := range f.Doors {
		tests := strings.Join(row.ContractTests, ", ")
		if tests == "" {
			tests = "none"
		}
		out = append(out, fmt.Sprintf("- %s (%s): %d reaches in %d files outside; contract tests: %s",
			row.Door, row.Level, row.Reaches, row.Files, tests))
	}
	if len(f.Doors) == 0 {
		out = append(out, "none")
	}
	out = append(out, "", "## Spawn marks by kind", "")
	for _, row := range f.SpawnMarks {
		out = append(out, fmt.Sprintf("- %s: %d marks in %d files", row.Kind, row.Marks, len(row.Files)))
	}
	if len(f.SpawnMarks) == 0 {
		out = append(out, "none")
	}
	out = append(out, "", fmt.Sprintf("## Lines %d tests or more run", Broad), "")
	switch {
	case f.Repeats == nil:
		out = append(out, NotMeasured)
	case len(f.BroadLines) == 0:
		out = append(out, "none")
	default:
		for _, row := range f.BroadLines {
			out = append(out, fmt.Sprintf("- %s: %d lines, the most run by %d tests", row.File, row.Lines, row.Most))
		}
	}
	return append(out, "")
}
