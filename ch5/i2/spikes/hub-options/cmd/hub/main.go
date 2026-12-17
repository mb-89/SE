// Command hub is the option B stand-in: one embedded NATS server per machine,
// one account per workspace, and a supervisor that starts each module process
// once per workspace on first use. Throw-away code for the hub Pugh matrix.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
)

type proc struct {
	cmd   *exec.Cmd
	ready chan struct{}
	done  chan struct{}
}

type hub struct {
	url    string
	modBin string
	mu     sync.Mutex
	procs  map[string]*proc // key: workspace/module
	readyC map[string]chan struct{}
}

func main() {
	// Workspaces ws1..wsN, password = "tok-" + name. Static accounts are enough for a probe.
	n := 3
	if v := os.Getenv("HUB_WS"); v != "" {
		fmt.Sscan(v, &n)
	}
	var accts []*server.Account
	var users []*server.User
	for i := 1; i <= n; i++ {
		a := server.NewAccount(fmt.Sprintf("ws%d", i))
		accts = append(accts, a)
		users = append(users, &server.User{Username: a.Name, Password: "tok-" + a.Name, Account: a})
	}
	opts := &server.Options{Host: "127.0.0.1", Port: -1, Accounts: accts, Users: users, NoSigs: true, NoLog: true}
	s, err := server.NewServer(opts)
	if err != nil {
		panic(err)
	}
	go s.Start()
	for !s.ReadyForConnections(time.Millisecond) {
		time.Sleep(200 * time.Microsecond)
	}
	h := &hub{url: s.ClientURL(), modBin: os.Getenv("HUB_MOD"), procs: map[string]*proc{}, readyC: map[string]chan struct{}{}}

	for _, a := range accts {
		ws := a.Name
		nc, err := nats.Connect("", nats.InProcessServer(s), nats.UserInfo(ws, "tok-"+ws))
		if err != nil {
			panic(err)
		}
		// Option A stand-in: an element compiled into the hub answers in the hub process.
		nc.Subscribe("se.inhub.echo", func(m *nats.Msg) { m.Respond(echo(m.Data)) })
		nc.Subscribe("hub.ready.*", func(m *nats.Msg) {
			key := ws + "/" + strings.TrimPrefix(m.Subject, "hub.ready.")
			h.mu.Lock()
			if p := h.procs[key]; p != nil {
				select {
				case <-p.ready:
				default:
					close(p.ready)
				}
			}
			h.mu.Unlock()
		})
		nc.Subscribe("hub.start", func(m *nats.Msg) {
			err := h.start(ws, string(m.Data), "1")
			if err != nil {
				m.Respond([]byte("refused: " + err.Error()))
				return
			}
			m.Respond([]byte("ok"))
		})
		nc.Subscribe("hub.swap", func(m *nats.Msg) {
			var req struct{ Module, Version, Mode string }
			json.Unmarshal(m.Data, &req)
			err := h.swap(ws, req.Module, req.Version, req.Mode)
			if err != nil {
				m.Respond([]byte("refused: " + err.Error()))
				return
			}
			m.Respond([]byte("ok"))
		})
		nc.Subscribe("hub.stopall", func(m *nats.Msg) {
			h.mu.Lock()
			var ps []*proc
			for k, p := range h.procs {
				if strings.HasPrefix(k, ws+"/") {
					ps = append(ps, p)
				}
			}
			h.mu.Unlock()
			for _, p := range ps {
				p.cmd.Process.Kill()
				<-p.done
			}
			m.Respond([]byte("ok"))
		})
		nc.Flush()
	}
	// Standing file: URL only. Real SE writes hub.json with mode 0600.
	os.WriteFile(os.Getenv("HUB_STAND"), []byte(h.url), 0o600)
	select {}
}

func echo(b []byte) []byte {
	var v map[string]any
	if json.Unmarshal(b, &v) != nil {
		return []byte(`{"refused":"bad json"}`)
	}
	v["seen"] = true
	out, _ := json.Marshal(v)
	return out
}

func (h *hub) spawn(ws, mod, version string) *proc {
	cmd := exec.Command(h.modBin)
	cmd.Env = append(os.Environ(), "SE_URL="+h.url, "SE_USER="+ws, "SE_PASS=tok-"+ws, "SE_MODULE="+mod, "SE_VERSION="+version)
	cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
	p := &proc{cmd: cmd, ready: make(chan struct{}), done: make(chan struct{})}
	return p
}

// start starts the module process of a workspace once. Later calls find it running.
func (h *hub) start(ws, mod, version string) error {
	key := ws + "/" + mod
	h.mu.Lock()
	p := h.procs[key]
	if p == nil {
		p = h.spawn(ws, mod, version)
		if err := p.cmd.Start(); err != nil {
			h.mu.Unlock()
			return err
		}
		h.procs[key] = p
		go h.reap(key, p)
	}
	h.mu.Unlock()
	select {
	case <-p.ready:
		return nil
	case <-p.done:
		return fmt.Errorf("%s ended during start", mod)
	case <-time.After(5 * time.Second):
		return fmt.Errorf("%s did not start in 5 s", mod)
	}
}

func (h *hub) reap(key string, p *proc) {
	p.cmd.Wait()
	close(p.done)
	h.mu.Lock()
	if h.procs[key] == p {
		delete(h.procs, key)
	}
	h.mu.Unlock()
}

// swap replaces a running module process. Mode "overlap": the new process joins
// the queue group first, then the old one drains. Mode "hard": kill, then start.
func (h *hub) swap(ws, mod, version, mode string) error {
	key := ws + "/" + mod
	h.mu.Lock()
	old := h.procs[key]
	h.mu.Unlock()
	if mode == "hard" {
		if old != nil {
			old.cmd.Process.Kill()
			<-old.done
		}
		return h.start(ws, mod, version)
	}
	np := h.spawn(ws, mod, version)
	if err := np.cmd.Start(); err != nil {
		return err
	}
	h.mu.Lock()
	h.procs[key] = np
	h.mu.Unlock()
	go h.reap(key, np)
	select {
	case <-np.ready:
	case <-time.After(5 * time.Second):
		return fmt.Errorf("new %s did not start", mod)
	}
	if old != nil {
		old.cmd.Process.Signal(syscall.SIGTERM)
		<-old.done
	}
	return nil
}
