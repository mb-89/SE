package golden

import "testing"

func TestRemedyNamesTheTest(t *testing.T) {
	want := "se test --update se/internal/testkit/golden/golden_test.go::TestRemedyNamesTheTest"
	t.Run("a case", func(t *testing.T) {
		if got := Remedy(t); got != want {
			t.Errorf("%q, want %q", got, want)
		}
	})
}
