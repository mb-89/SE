package timeline

import (
	"fmt"
	"strings"
	"time"
)

// Column is one column of the table: its row field and the name the page shows.
type Column struct{ Key, Name string }

// Columns are the table's columns, in its order.
var Columns = []Column{{"repository", "Repo"}, {"place", "Place"}, {"date", "Date"}, {"number", "Item"},
	{"subject", "Title"}, {"status", "Status"}, {"mark", "Mark"}}

// PageSize is how many rows a page of the table shows.
const PageSize = 20

// IssuesURL is the live read of a repository (obs-html's live data: its spec/generic-tables.md,
// Current data): GitHub's public REST list of its issues, which needs no token and answers any
// page's origin; obs fills in {since}.
const IssuesURL = "https://api.github.com/repos/%s/issues?state=all&since={since}&sort=updated&direction=asc&per_page=100"

func equals(field, value string) Object { return object("field", field, "equals", value) }

func when(value string, conditions ...Object) Object {
	where := make([]any, len(conditions))
	for i, c := range conditions {
		where[i] = c
	}
	return object("where", where, "value", value)
}

func placeNames() []any {
	names := make([]any, len(Places))
	for i, p := range Places {
		names[i] = p.Name
	}
	return names
}

// LiveSource is the Base's `obsHtml.liveSource` for the repositories names (each with at least one
// row).
//
// Its derive repeats PlaceOf and Status for an issue as GitHub's REST list gives it, so obs's check
// proves every saved row; the mark is the build's alone. An issue a read changes or adds moves to
// its place in the open page; a pull request is left out.
//
// The delivery is the build's too: its path names nothing GitHub's issue list gives, so a saved
// row keeps it, which the check proves Waiting for integrator, and an issue a read returns changed
// has none and takes the place its state and labels give (the package doc, Live).
func LiveSource(names []string) Object {
	delivered := object("field", "delivery", "exists", true)
	hidden := []any{when("hidden", equals("labels", FieldReport))}
	for _, reason := range HiddenReasons {
		hidden = append(hidden, when("hidden", equals("state_reason", reason)))
	}
	place := append(hidden,
		when(PlaceName("done"), equals("state", "closed")),
		when(PlaceName("backlog"), equals("labels", Backlogged)),
		when(PlaceName("waiting"), delivered),
		when(PlaceName("today"), equals("labels", InProgress)),
		when(PlaceName("next"), equals("labels", Ready)),
		when(PlaceName("needs-you"), equals("labels", Person)),
		object("value", "hidden"))
	status := []any{
		when("done", equals("state", "closed")),
		when("waiting for your input", equals("labels", Backlogged)),
		when("needs you", equals("labels", Person)),
		when(Delivered, delivered),
		when("in progress", equals("labels", InProgress)),
		when("ready", equals("labels", Ready)),
		object("value", "open"),
	}
	requests := []any{}
	for _, name := range names {
		requests = append(requests, object("set", object("repository", LaneName(name)), "url", fmt.Sprintf(IssuesURL, name)))
	}
	return object(
		"name", "GitHub",
		"key", []any{"repository", "number"},
		"notePath", "entries/{repository}-{number}.md",
		"fields", object("number", "number", "subject", "title", "state", object("path", "state", "lowercase", true),
			"state_reason", "state_reason", "labels", "labels[].name", "pullRequest", "pull_request.url",
			"delivery", "delivery"),
		"derive", object(
			"place", place,
			"status", status,
			"date", []any{object("where", []any{equals("state", "closed")}, "path", "closed_at"), object("path", "created_at")}),
		"bodyPath", "body",
		"exclude", []any{object("field", "pullRequest", "exists", true)},
		"changes", []any{object("provider", "web", "next", "link", "maxPages", 3, "requests", requests)},
	)
}

// Base is the one table: every entry, grouped by place in Places' order, newest first, paged by obs;
// with a live source where names holds a repository.
func Base(names []string) Object {
	properties := Object{}
	order := []any{}
	for _, c := range Columns {
		properties = append(properties, Member{Key: c.Key, Value: object("displayName", c.Name)})
		order = append(order, c.Key)
	}
	definition := object(
		"filters", object("and", []any{"place != null", `place != "hidden"`}),
		"properties", properties,
		"views", []any{object("type", "table", "name", "Timeline", "order", order,
			"groupBy", object("property", "place", "direction", "ASC"),
			"sort", []any{object("property", "date", "direction", "DESC"), object("property", "rank", "direction", "ASC")},
			"obsHtml", object("pageSize", PageSize, "groupOrder", placeNames()))},
	)
	if len(names) > 0 {
		definition = append(definition, Member{Key: "obsHtml", Value: object("liveSource", LiveSource(names))})
	}
	return definition
}

// frontmatter is YAML frontmatter, each value as JSON (which YAML reads as it is); an empty value
// (nil, "" or an empty list) is left out.
func frontmatter(fields Object) string {
	var lines []string
	for _, m := range fields {
		switch v := m.Value.(type) {
		case nil:
			continue
		case string:
			if v == "" {
				continue
			}
		case []string:
			if len(v) == 0 {
				continue
			}
		}
		lines = append(lines, m.Key+": "+dumps(m.Value, compact))
	}
	return "---\n" + strings.Join(lines, "\n") + "\n---\n"
}

// ShortDate is an ISO day as the page names it, `11 Nov 2026`.
func ShortDate(iso string) string {
	when, err := time.Parse("2006-01-02", iso)
	if err != nil {
		return iso
	}
	return fmt.Sprintf("%d %s %d", when.Day(), when.Month().String()[:3], when.Year())
}

// Vault is the Timeline as obs notes, by vault path: the manifest with the table, and one note per
// row.
func Vault(s *Snapshot, ages bool) map[string]string {
	table := Rows(s, ages)
	var names, lanes []string
	for _, r := range s.Repositories {
		lane := LaneName(r.Name)
		lanes = append(lanes, lane)
		for _, row := range table {
			if row.Repository == lane {
				names = append(names, r.Name)
				break
			}
		}
	}
	shown := strings.Join(lanes, "")
	if len(lanes) > 1 {
		shown = strings.Join(lanes[:len(lanes)-1], ", ") + " and " + lanes[len(lanes)-1]
	}
	gaps := ""
	for _, g := range s.Unreadable {
		gaps += fmt.Sprintf("Not shown: %s could not be read (%s).\n\n", Text(g.Name), Text(g.Reason))
	}
	live := ""
	if len(names) > 0 {
		live = "When the page opens, it asks GitHub for what changed since; where GitHub answers, the " +
			"line under the table says it shows current data. "
	}
	for _, row := range table {
		if row.Delivery != "" {
			live += "An issue whose pull request is delivered waits for the integrator under Waiting for integrator. "
			break
		}
	}
	files := map[string]string{"manifest.md": strings.Replace(frontmatter(object("title", "Timeline")), "\n---\n",
		"\nobsHtml:\n  layout: scrolling\n  heading: compact\n  pages: [{page: abstract}]\n---\n", -1) +
		"\nThe issues and releases of " + Text(shown) + ", newest first in each place, from the snapshot read on " +
		ShortDate(Day(s.ReadAt)) + ". " + live + "A backlog idea waits for your input before it is work.\n\n" + gaps +
		"```base\n" + dumps(Base(names), indented) + "\n```\n"}
	for rank, row := range table {
		item := row.Number.Tag
		var number any = row.Number.Tag
		if item == "" {
			item, number = fmt.Sprintf("#%d", row.Number.Number), row.Number.Number
		}
		link := fmt.Sprintf("[Open %s on GitHub](<%s>)", Text(item), row.URL)
		note := frontmatter(object("repository", row.Repository, "place", row.Place, "date", row.Date, "number", number,
			"subject", row.Subject, "status", row.Status, "mark", row.Mark, "state", row.State,
			"state_reason", row.StateReason, "labels", row.Labels, "delivery", row.Delivery, "url", row.URL, "rank", rank)) + "\n"
		if row.Goal != "" {
			note += Text(row.Goal) + "\n\n"
		}
		files[row.Path] = note + link + "\n"
	}
	return files
}
