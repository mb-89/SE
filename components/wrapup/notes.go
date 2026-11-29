package wrapup

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// notesFile holds the session's notes, one per line, each opening with its UTC time.
func (e Env) notesFile() string { return filepath.Join(e.Dir(), "notes.md") }

// Note adds one note to the session's local notes, which its report carries to the retro.
func (e Env) Note(text string) error {
	text = strings.Join(strings.Fields(text), " ")
	if text == "" {
		return errors.New("a note holds some text")
	}
	if err := e.remember(); err != nil {
		return err
	}
	if err := os.MkdirAll(e.Dir(), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(e.notesFile(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = fmt.Fprintf(f, "%s %s\n", e.Now().UTC().Format("2006-01-02T15:04Z"), text)
	return err
}

// Notes are the session's notes, oldest first, without their times.
func (e Env) Notes() ([]string, error) {
	data, err := os.ReadFile(e.notesFile())
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var notes []string
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if _, text, ok := strings.Cut(strings.TrimSpace(line), " "); ok && text != "" {
			notes = append(notes, text)
		}
	}
	return notes, nil
}
