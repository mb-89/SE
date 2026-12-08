package files

import (
	"errors"
	"os"
	"path/filepath"
	"sort"

	sio "se/internal/io"
)

// Real is the files module on the disk. Relative paths are under Root, the repository.
type Real struct {
	Root string
	Rules
}

func (r Real) full(q string, a area) string {
	if a == repo {
		return filepath.Join(r.Root, filepath.FromSlash(q))
	}
	return filepath.FromSlash(q)
}

// In is the module of the folder dir of the repository, with the same rules.
func (r Real) In(dir string) (sio.Files, error) {
	q, a, err := r.where(dir)
	if err == nil && (a != repo || q == ".") {
		err = &sio.Refused{Msg: dir + " is not a folder in the repository"}
	}
	if err != nil {
		return nil, err
	}
	return Real{Root: r.full(q, a), Rules: r.Rules}, nil
}

func (r Real) Read(p string) ([]byte, error) {
	q, a, err := r.where(p)
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(r.full(q, a))
	if errors.Is(err, os.ErrNotExist) {
		return nil, sio.ErrNotFound
	}
	return b, err
}

func (r Real) Write(p string, data []byte, by string) error {
	q, err := r.canWrite(p, by)
	if err != nil {
		return err
	}
	_, a, _ := r.where(q)
	full := r.full(q, a)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return err
	}
	return os.WriteFile(full, data, 0o644)
}

// Append opens the file for appending only (O_APPEND) and writes the line with its line break in one write, so
// lines that callers append at the same time do not overwrite each other.
func (r Real) Append(p, line, by string) error {
	q, err := r.canWrite(p, by)
	if err == nil {
		err = oneLine(p, line)
	}
	if err != nil {
		return err
	}
	_, a, _ := r.where(q)
	full := r.full(q, a)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(full, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o644)
	if err != nil {
		return err
	}
	_, err = f.Write([]byte(line + "\n"))
	return errors.Join(err, f.Close())
}

func (r Real) List(dir string) ([]string, error) {
	q, a, err := r.where(dir)
	if err != nil {
		return nil, err
	}
	es, err := os.ReadDir(r.full(q, a))
	if errors.Is(err, os.ErrNotExist) {
		return nil, sio.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range es {
		out = append(out, e.Name())
	}
	sort.Strings(out)
	return out, nil
}
