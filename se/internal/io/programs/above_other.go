//go:build !linux

package programs

import sio "se/internal/io/port"

// Above: see sio.Programs. Not built for this system yet: only the variables of the call itself tell who acts there.
func (Real) Above() []sio.Running { return nil }
