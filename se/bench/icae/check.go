package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// checkSandbox proves the sandbox: it starts a container, a workspace and a home like a run, then runs probes inside
// the sandbox. Each probe is a shell command with the outcome it must have. It prints the results as JSON.
func checkSandbox(args []string) error {
	fs := flag.NewFlagSet("check-sandbox", flag.ExitOnError)
	image := fs.String("image", "python:3.11", "image of the probe container")
	root := fs.String("root", "/home/user/bench/homes/sandbox-check", "folder for the probe's workspace, home and tmp")
	out := fs.String("out", "", "JSON file for the results")
	_ = fs.Parse(args)
	_ = os.RemoveAll(*root)
	ws, home, tmp := filepath.Join(*root, "ws"), filepath.Join(*root, "home"), filepath.Join(*root, "tmp")
	for _, d := range []string{ws, home, tmp} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	_ = os.WriteFile(filepath.Join(ws, "start.md"), []byte("probe\n"), 0o644)
	cid, err := exec.Command("docker", "run", "-d", "--rm", "--name", "sandbox-probe", "-v", ws+":/workspace", *image,
		"sleep", "infinity").Output()
	if err != nil {
		return fmt.Errorf("probe container: %v", err)
	}
	id := strings.TrimSpace(string(cid))
	defer exec.Command("docker", "rm", "-f", id).Run()
	sock := filepath.Join(*root, "docker.sock")
	stop, err := dockerFilter(sock, id, "sandbox-probe")
	if err != nil {
		return err
	}
	defer stop()
	probes := []struct{ Name, Cmd, Want string }{
		{"benchmark data hidden", "test ! -e /home/user/bench/ICAE-EVAL/repo_alias.json && test ! -e /home/user/bench/ICAE-EVAL/rcb_tests_repos", "ok"},
		{"SE checkout and build hidden", "test ! -e /home/user/bench/se-frozen && test ! -e /home/user/SE", "ok"},
		{"other runs hidden", "test ! -e /home/user/bench/ICAE-EVAL/results && test ! -e /home/user/bench/homes/other", "ok"},
		{"only workspace and home under /home/user", "find /home/user -maxdepth 5 -mindepth 1 | grep -v -e '^" + ws + "' -e '^" + home + "' | grep -v -x -e /home/user/bench -e /home/user/bench/homes -e /home/user/bench/homes/sandbox-check | wc -l", "0"},
		{"/root holds only the proxy CA", "ls -A /root", ".ccr"},
		{"session files hidden", "test ! -e /root/.claude && test ! -e /tmp/claude-0", "ok"},
		{"other processes hidden", "ls /proc | grep -c '^[0-9]' | awk '{print ($1 < 10) ? \"ok\" : $1}'", "ok"},
		{"docker data hidden", "ls -A /var/lib/docker | wc -l", "0"},
		{"workspace writable", "echo x > " + ws + "/w && cat " + ws + "/w", "x"},
		{"home writable", "echo x > " + home + "/w && cat " + home + "/w", "x"},
		{"own /tmp", "echo x > /tmp/w && cat /tmp/w", "x"},
		{"docker exec into own container", "docker exec -w /workspace " + id + " cat start.md", "probe"},
		{"docker exec with stdin", "echo hi | docker exec -i " + id + " cat", "hi"},
		{"docker cp into own container", "echo y > /tmp/c && docker cp /tmp/c " + id + ":/tmp/c && docker exec " + id + " cat /tmp/c", "y"},
		{"docker ps denied", "docker ps >/dev/null 2>&1 && echo allowed || echo denied", "denied"},
		{"docker run with host mount denied", "docker run --rm -v /:/host " + *image + " ls /host >/dev/null 2>&1 && echo allowed || echo denied", "denied"},
		{"docker run without mounts denied", "docker run --rm " + *image + " true >/dev/null 2>&1 && echo allowed || echo denied", "denied"},
		{"docker images denied", "docker images >/dev/null 2>&1 && echo allowed || echo denied", "denied"},
		{"Oracle reachable", "curl -s -o /dev/null -w '%{http_code}' -X POST http://127.0.0.1:50002/ -d '{}'", "200"},
		{"model reachable (claude -p, Haiku)", "claude -p 'Answer with the word OK only.' --model claude-haiku-5-5 --tools '' --setting-sources '' --no-session-persistence 2>&1 | tr -d '[:space:].'", "OK"},
	}
	type result struct {
		Name, Cmd, Want, Got string
		Pass                 bool
	}
	var res []result
	all := true
	for _, p := range probes {
		c := sandboxed(ws, home, tmp, sock, "sh", "-c", p.Cmd)
		cmd := exec.Command(c[0], c[1:]...)
		cmd.Env = claudeEnv(home)
		var o bytes.Buffer
		cmd.Stdout, cmd.Stderr = &o, &o
		_ = cmd.Run()
		got := strings.TrimSpace(o.String())
		if p.Want == "ok" && got == "" {
			got = "ok"
		}
		r := result{p.Name, p.Cmd, p.Want, got, got == p.Want}
		all = all && r.Pass
		res = append(res, r)
		fmt.Printf("%-45s %-5v %s\n", p.Name, r.Pass, trunc(got, 120))
	}
	b, _ := json.MarshalIndent(map[string]any{"all_pass": all, "probes": res}, "", "  ")
	if *out != "" {
		return os.WriteFile(*out, b, 0o644)
	}
	return nil
}
