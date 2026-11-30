// se:template se/go-package 1.0.0

package ghread

import (
	"reflect"
	"testing"
	"time"
)

func TestTheValuesReadAsGitHubWritesThem(t *testing.T) {
	if at, ok := When("2026-11-29T10:00:00Z"); !ok || !at.Equal(time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC)) {
		t.Fatalf("a time: %v %v", at, ok)
	}
	for _, none := range []string{"", "yesterday"} {
		if _, ok := When(none); ok {
			t.Fatalf("%q is no time", none)
		}
	}
	if !HasLabel([]string{"work", "ready"}, "ready") || HasLabel([]string{"work"}, "Work") {
		t.Fatal("a label is held as written")
	}
	if got := Numbers(map[int]string{12: "b", 3: "a"}); !reflect.DeepEqual(got, []int{3, 12}) {
		t.Fatalf("numbers %v", got)
	}
}
