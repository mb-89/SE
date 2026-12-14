// Package gen writes a synthetic workspace of item files in the real item format: YAML front matter with kind,
// id and title, a Markdown body, and [[...]] wiki links in the front matter and the body.
package gen

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
)

var Kinds = []string{"requirement", "use-case", "decision", "interface", "test", "risk", "story", "finding"}
var prefix = []string{"REQ", "UC", "DEC", "IF", "TST", "RSK", "ST", "FND"}

var words = strings.Fields(`the element reads its door and writes one value per change so that the hub routes
it to every reader of that name a step checks the gate before the work goes on when the budget is low the agent
asks you first an interface names its messages and the contract gives their shape each test traces to one
requirement and each risk has an owner role and a mitigation the index keeps every file in memory and answers
queries by id kind link and text`)

// ID gives the id of item i.
func ID(i int) string { return fmt.Sprintf("%s-%05d", prefix[i%len(prefix)], i) }

// Path gives the path of item i, relative to the root.
func Path(i int) string {
	k := Kinds[i%len(Kinds)]
	return fmt.Sprintf("docs/%s/%03d/%s.md", k, (i/len(Kinds))%100, ID(i))
}

// Text gives the bytes of item i; salt changes the body for an update.
func Text(i, n int, salt int64) []byte {
	r := rand.New(rand.NewSource(int64(i)*7919 + salt))
	var b strings.Builder
	fmt.Fprintf(&b, "---\nkind: %s\nid: %s\ntitle: \"%s %d\"\nstatus: %s\n", Kinds[i%len(Kinds)], ID(i),
		strings.Title(words[r.Intn(len(words))]+" "+words[r.Intn(len(words))]), i,
		[]string{"draft", "proposed", "blessed"}[r.Intn(3)])
	fmt.Fprintf(&b, "traces:\n  - \"[[%s]]\"\n  - \"[[%s]]\"\n", ID(r.Intn(n)), ID(r.Intn(n)))
	b.WriteString("---\n\n")
	fmt.Fprintf(&b, "# %s\n\n", ID(i))
	size := 300 + r.Intn(3500) // body 300 to 3,800 bytes, about 2 KB on average
	for b.Len() < size {
		for s := 0; s < 12; s++ {
			b.WriteString(words[r.Intn(len(words))])
			b.WriteByte(' ')
		}
		switch r.Intn(10) {
		case 0:
			fmt.Fprintf(&b, "See [[%s]]. ", ID(r.Intn(n)))
		case 1:
			fmt.Fprintf(&b, "Relies on [[%s|this item]]. ", ID(r.Intn(n)))
		case 2:
			if r.Intn(20) == 0 {
				b.WriteString("[[GONE-00000]] ") // a broken link
			}
		}
		if r.Intn(6) == 0 {
			b.WriteString("\n\n")
		}
	}
	if i%100 == 7 {
		b.WriteString("\nA rare word: zephyr.\n")
	}
	b.WriteByte('\n')
	return []byte(b.String())
}

// Write writes n items under root, unless root/.n holds n already.
func Write(root string, n int) error {
	mark := filepath.Join(root, ".n")
	if b, err := os.ReadFile(mark); err == nil && string(b) == fmt.Sprint(n) {
		return nil
	}
	os.RemoveAll(root)
	for i := 0; i < n; i++ {
		p := filepath.Join(root, Path(i))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(p, Text(i, n, 0), 0o644); err != nil {
			return err
		}
	}
	return os.WriteFile(mark, []byte(fmt.Sprint(n)), 0o644)
}
