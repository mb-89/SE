package localdoor

import (
	"os"
	"time"
)

// A program that serves the door can hang between two calls. Nobody hears of it: the system takes each caller into the queue of the
// socket, and the caller waits there. So the hub, which holds the socket too, watches the queue. A call waits two seconds in all.
const (
	hungAfter = time.Second      // a caller that waits so long has found nobody
	hungLooks = 10               // the looks at the queue in that time
	settled   = 10 * time.Second // a program that started a moment ago can be slow to serve, until it took its first caller
)

// watchQueue calls hung when a caller waits in the queue of the socket f for after, and nobody takes it, and took when callers waited and
// somebody took them. It costs nothing while no caller comes. The stop that it gives waits for nothing.
func watchQueue(f *os.File, after time.Duration, hung, took func()) (stop func(), err error) {
	q, err := queueOf(f)
	if err != nil {
		return nil, err
	}
	go func() {
		defer q.free()
		for {
			if _, over := q.waits(-1); over {
				return
			}
			some := true
			for i := 0; i < hungLooks && some; i++ { // an answer takes a thousandth of a second: look again a moment later
				time.Sleep(after / hungLooks)
				var over bool
				if some, over = q.waits(0); over {
					return
				}
			}
			if some {
				hung()
			} else {
				took()
			}
		}
	}()
	return q.stop, nil
}
