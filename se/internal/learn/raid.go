package learn

import (
	"errors"

	sio "se/internal/io"
)

// raidPath is the RAID register (C09, C41 raid/1).
const raidPath = "docs/raid.md"

// HighRisks gives the open high risks of the RAID register (C09) for the release report (E8). Built so far: a
// project with no register has none; reading a register answers sio.ErrNotImplemented.
func HighRisks(f sio.Files) ([]string, error) {
	_, err := f.Read(raidPath)
	switch {
	case errors.Is(err, sio.ErrNotFound):
		return nil, nil
	case err != nil:
		return nil, err
	}
	return nil, sio.ErrNotImplemented
}
