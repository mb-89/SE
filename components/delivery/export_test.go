package delivery

import "time"

// ForgetGh forgets which gh reaches GitHub, as a new process would, for a test that puts its own on
// PATH.
func ForgetGh() {
	ghMu.Lock()
	defer ghMu.Unlock()
	ghChecked = map[string]error{}
}

// NoWait makes a poll's wait return at once, noting each, until the returned restore.
func NoWait(waited *[]int) (restore func()) {
	before := wait
	wait = func(d time.Duration) { *waited = append(*waited, int(d.Seconds())) }
	return func() { wait = before }
}
