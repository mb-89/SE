package atwork

import (
	"testing"
	"testing/synctest"
	"time"
)

// serves: Q17.g
// A program that runs is work for as long as it runs, and a file that was read for a moment. The work in one project says nothing of another.
func TestTheSignOfLife(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const top = "/work/a"
		w := &Work{}
		is := func(what string, want bool) {
			t.Helper()
			if got := w.In(top, 30*time.Second); got != want {
				t.Errorf("%s: at work %t; want %t", what, got, want)
			}
		}
		is("nothing began", false)
		w.Mark("/work/b")
		is("another project is read", false)
		first, second := w.Program(top), w.Program(top)
		time.Sleep(time.Hour)
		is("a program runs for an hour", true)
		first()
		first()
		time.Sleep(time.Hour)
		is("one of two ended, told twice", true)
		second()
		is("the last one ended now", true)
		time.Sleep(30 * time.Second)
		is("it ended half a minute ago", false)
		w.Mark(`/work/a`)
		time.Sleep(29 * time.Second)
		is("a file was read", true)
		time.Sleep(time.Second)
		is("and nothing since", false)
		var none *Work // where nobody notes it
		none.Mark(top)
		none.Program(top)()
		if none.In(top, time.Hour) {
			t.Error("nobody notes the work, and it says that there is some")
		}
	})
}
