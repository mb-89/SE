// Package lines reads the messages of MCP, one in a line. The server reads those of the client with it, and Follow those of both sides.
package lines

import (
	"bufio"
	"bytes"
	"io"
)

// Max bounds one message of the client.
const Max = 16 << 20

// Each gives fn each line of r that is not empty, until r ends or fn gives an error. Of a line longer than most it gives the start, which
// is longer than most too, and goes on with the next one; most 0: each line is whole.
func Each(r io.Reader, most int, fn func(line []byte) error) error {
	in := bufio.NewReader(r)
	var line []byte
	for {
		part, err := in.ReadSlice('\n')
		if most == 0 || len(line) <= most {
			line = append(line, part...)
		}
		if err == bufio.ErrBufferFull {
			continue
		}
		if line = bytes.TrimSpace(line); len(line) > 0 {
			if err := fn(line); err != nil {
				return err
			}
		}
		if line = nil; err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}
