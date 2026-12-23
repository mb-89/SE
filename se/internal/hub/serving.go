package hub

import "sync"

// serving waits for the first hello of each program that runs parts of SE: the module host, and each part that runs apart.
type serving struct {
	mu   sync.Mutex
	left map[string]bool // the programs that did not say hello yet
	done func()          // runs once, when none is left
}

func (s *serving) up(name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.left[name] {
		return
	}
	delete(s.left, name)
	if len(s.left) == 0 {
		s.done()
	}
}

// Serves says whether each program of SE of the hub whose runtime folder is dir served once: the parts of the modules, and the parts that
// run apart, such as the sentinel. It is for a folder that is new for this hub (Build.try of the core): the file stays.
func (d Doors) Serves(dir string) bool {
	_, err := d.files(dir).Read(servesFile)
	return err == nil
}
