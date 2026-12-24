package byhand

import (
	"strings"
	"testing"
)

// The refusal of a run by hand names the line of se test that does the same, ready to copy.
// serves: F29.a
func TestTheLineInsteadOfARunByHand(t *testing.T) {
	x, write := goWorld(t)
	write("tests/test_y.py", "def test_f(): pass\n")
	write("web/a.test.js", "test('a', () => {})\n")
	for hand, want := range map[string]string{
		"go test ./...":                           "se test",
		"go test -v ./...":                        "se test -v",
		"go test ./a":                             "se test a",
		"go test ./a/...":                         "se test a",
		"go test -count=1 -run TestA ./a":         "se test a -- -run TestA", // it fits TestA2 too
		"go test -run TestA2 ./a":                 "se test a TestA2",
		"go test -run TestB ./b":                  "se test b TestB",
		"go test -run TestB ./b/...":              "se test b -- -run TestB", // a folder below may have one more
		"go test -run ^TestA$ ./a -v":             "se test a TestA -v",
		"go test -run ^TestA$/one ./a":            "se test a TestA/one",
		"go test -run Tes ./a":                    "se test a -- -run Tes",
		"go test -race -timeout 5m ./a ./b":       "se test a b -- -race -timeout 5m",
		"go test -run xxx -bench . -benchmem ./a": "se test a -- -run xxx -bench . -benchmem",
		"go test -count=20 -run TestB ./b":        "se test b TestB -- -count=20",
		"go test -race ./...":                     "se test . -- -race",
		"go test ./a -args -deep":                 "se test a -- -args -deep",
		"go -C a test -run TestA2":                "se test a TestA2",
		"go test":                                 "se test",
		"go test ./gone":                          "",
		"go test m/a":                             "",
		"pytest":                                  "se test",
		"pytest -q tests/test_y.py::test_f":       "se test tests/test_y.py::test_f",
		"pytest -k f tests":                       "se test tests -- -k f",
		"npx jest web/a.test.js -t a --coverage":  "se test web/a.test.js -- -t a --coverage",
		"go build ./...":                          "",
	} {
		if got := Instead(x, "", strings.Fields(hand)); got != want {
			t.Errorf("%s: %q; want %q", hand, got, want)
		}
	}
	if got := Instead(x, "a", strings.Fields("go test -run TestA2 .")); got != "se test a TestA2" {
		t.Errorf("in the folder a: %q", got)
	}
}
