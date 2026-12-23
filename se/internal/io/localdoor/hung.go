package localdoor

import (
	"os"
	"time"
)

// A program that serves the door can hang between two calls. Nobody hears of it: the system takes each caller into the queue of the
// socket, and the caller waits there. So the hub, which holds the socket too, watches the queue. A call waits two seconds in all.
const (
	round     = 500 * time.Millisecond // how long the queue holds a caller before the hub looks what is wrong, and then again
	hungLooks = 5                      // the looks at the queue in that time
	hungAt    = 2                      // the rounds after which a program that serves has hung
	wordAt    = 3                      // the rounds after which a caller hears that nobody comes: its time is over soon
	settled   = 10 * time.Second       // a program that started a moment ago can be slow to serve, until it took its first caller
)

// watchQueue calls waits after each round of the time after in which the queue of the socket f held a caller, with the number of the
// rounds in a row; true: the callers have an answer. It calls took when callers waited and somebody took them. It costs nothing while no caller comes. The stop that it gives waits for nothing.
func watchQueue(f *os.File, after time.Duration, waits func(rounds int) (answered bool), took func()) (stop func(), err error) {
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
			for i := 1; ; i++ { // an answer takes a thousandth of a second: look again a moment later
				time.Sleep(after / hungLooks)
				some, over := q.waits(0)
				if over {
					return
				}
				if !some {
					took()
					break
				}
				if i%hungLooks == 0 && waits(i/hungLooks) {
					break
				}
			}
		}
	}()
	return q.stop, nil
}
