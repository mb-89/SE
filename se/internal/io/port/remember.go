package port

// remembers is a door to the files whose process remembers what it read (files.Real). The functions below ask one.
type remembers interface {
	Pace(patient bool) Files
	Opened() []string
	Share(ps []string) []byte
	Learn(share []byte)
}

// forgets is any other door: it gives nothing, and is as it was.
type forgets struct{ Files }

func (f forgets) Pace(bool) Files     { return f.Files }
func (forgets) Opened() []string      { return nil }
func (forgets) Share([]string) []byte { return nil }
func (forgets) Learn([]byte)          {}

func memoryOf(f Files) remembers {
	if r, ok := f.(remembers); ok {
		return r
	}
	return forgets{f}
}

// Patient gives the files f for a reader that has time: it rather waits a moment than opens a file for nothing. It waits
// for the kept memory at a start, and for a file that changed just now.
func Patient(f Files) Files { return memoryOf(f).Pace(true) }

// Hurried gives the files f for a reader in whose place an agent or a person waits, as after an edit: it opens a file that
// changed just now, and the next reader opens it once more.
func Hurried(f Files) Files { return memoryOf(f).Pace(false) }

// Opened gives the files of f that this process opened itself, for Share.
func Opened(f Files) []string { return memoryOf(f).Opened() }

// Share gives what this process remembers of the files ps of f, for another process that reads them now (Learn): a file
// that changed is opened once on the machine, and not once in each process. It leaves out what no longer fits in a
// message; nil: nothing.
func Share(f Files, ps []string) []byte { return memoryOf(f).Share(ps) }

// Learn takes in what another process shared of the files of f. A read still asks for the stamp of the file, so a share
// that comes late does no harm.
func Learn(f Files, share []byte) { memoryOf(f).Learn(share) }
