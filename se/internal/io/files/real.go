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
