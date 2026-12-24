package keep

import "testing"

// A file of code holds tests when its name or its folder says so, in each language. A document in a folder of tests is no code.
func TestIsTest(t *testing.T) {
	for p, want := range map[string]struct{ code, test bool }{
		"src/fee.go": {true, false}, "src/fee_test.go": {true, true}, "tests/fee.py": {true, true}, "test_fee.py": {true, true}, "web/fee.spec.ts": {true, true},
		"src/FeeTest.java": {true, true}, "src/latest.go": {true, false}, "src/contest.rs": {true, false}, "tests/plan.md": {false, false}, "test_data.yaml": {false, false},
	} {
		if IsCode(p) != want.code || IsTest(p) != want.test {
			t.Errorf("%s: code %v, test %v; want %+v", p, IsCode(p), IsTest(p), want)
		}
	}
}
