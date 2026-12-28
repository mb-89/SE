package process

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"se/internal/msg"
	"se/internal/settings"

	processfiles "se/process"

	sio "se/internal/io"
)

// nameSet gives the name of the project in the se.yaml of f, "" for none.
func nameSet(f sio.Files) string {
	b, err := f.Read(settings.ProjectFile)
	if err != nil {
		return ""
	}
	es, _ := settings.ParseProject(b)
	if v := es["project.name"].Value; v != nil {
		return strings.TrimSpace(fmt.Sprint(v))
	}
	return ""
}

// call puts the name of the project where the holds and the step models of the process name it. The hashes of a step are those of its
// definition: another name opens no step.
func (m *Model) call(name string) {
	if m == nil {
		return
	}
	m.uses = slices.Clone(m.uses)
	for i := range m.uses {
		m.uses[i].Holds = called(m.uses[i].Holds, name)
		m.uses[i].Model = called(m.uses[i].Model, name)
	}
}

// call puts the name of the project into the holds, the step models and the notes.
func (r *Resolution) call(name string) {
	for id, u := range r.uses {
		u.Notes = slices.Clone(u.Notes)
		for i := range u.Notes {
			u.Notes[i].Text = processfiles.Called(u.Notes[i].Text, name)
		}
		u.Holds, u.Model = called(u.Holds, name), called(u.Model, name)
		r.uses[id] = u
	}
}

// called gives v with the name in each of its texts.
func called[T []msg.Hold | *StepModel](v T, name string) T {
	b, err := json.Marshal(v)
	if err != nil || !strings.Contains(string(b), processfiles.Project) {
		return v
	}
	n, _ := json.Marshal(processfiles.Called(processfiles.Project, name))
	var out T
	if json.Unmarshal([]byte(strings.ReplaceAll(string(b), processfiles.Project, string(n[1:len(n)-1]))), &out) != nil {
		return v
	}
	return out
}
