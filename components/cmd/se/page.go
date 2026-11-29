package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	workqueue "se/components/work-queue"
)

// queuePage is the person's view of the work queue (workqueue.Page): SE's
// scripts/work_queue_page.py fills the work-queue template with the queue, builds it with
// obs-html into one page under the system's temporary folder and opens it where a browser can;
// it answers the page's path and whether it opened it. The SE it runs is the one `se agent`
// loads (findHome), else the checkout the binary serves where it is SE's.
func queuePage(q workqueue.Queue, role string) (string, bool, error) {
	claude, _ := exec.LookPath("claude")
	home, _ := findHome("", os.LookupEnv, &markets{claude: claude, stderr: io.Discard})
	if home == "" {
		if wd, err := os.Getwd(); err == nil && isSE(wd) {
			home = wd
		}
	}
	if home == "" {
		return "", false, fmt.Errorf("no SE found to build the page with: run SE's RUNME, or ask with --text")
	}
	body, err := json.Marshal(map[string]any{"queue": q, "role": role})
	if err != nil {
		return "", false, err
	}
	cmd := exec.Command("uv", "run", "--no-project", "--python", ">=3.11", "python",
		filepath.Join(home, "scripts", "work_queue_page.py"))
	cmd.Stdin = bytes.NewReader(body)
	var out, errs bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errs
	if err := cmd.Run(); err != nil {
		return "", false, fmt.Errorf("work_queue_page.py: %v: %s", err, strings.TrimSpace(errs.String()))
	}
	var answer struct {
		Path   string `json:"path"`
		Opened bool   `json:"opened"`
	}
	if err := json.Unmarshal(out.Bytes(), &answer); err != nil {
		return "", false, fmt.Errorf("work_queue_page.py answered %q: %v", out.String(), err)
	}
	return answer.Path, answer.Opened, nil
}
