// Command base is the cost baseline: what an SE command pays without CUE.
package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	var m map[string]any
	json.Unmarshal([]byte(`{"id":"F43"}`), &m)
	fmt.Fprintln(os.Stdout, m["id"])
}
