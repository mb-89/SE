// Command mod2 is one module version as its own process, shared by every
// workspace that uses this version (option B, reshaped). It joins its own
// module account, answers se.<module>.* for the workspaces that import it, and
// keeps no state: it reads and writes values only through the asking
// workspace's process model (pm.<workspace>.*). The workspace comes from the
// Nats-Request-Info header, which the server sets.
//
// With SE_ROLE=index it is a stand-in for a workspace's index process: it joins
// the workspace account itself and answers se.index.*.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/nats-io/nats.go"
)

func main() {
	mod, ver := os.Getenv("SE_MODULE"), os.Getenv("SE_VERSION")
	// One copy per module version per machine: an OS lock on a file of that version. The OS drops it when the
	// process ends, also on a crash, so no lock is left behind (LockFileEx on Windows has the same rule).
	if lp := os.Getenv("SE_LOCK"); lp != "" {
		f, err := os.OpenFile(lp, os.O_CREATE|os.O_RDWR, 0o600)
		if err != nil {
			os.Exit(5)
		}
		if syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
			os.Exit(4) // another copy of this version runs
		}
		defer f.Close()
	}
	nc, err := nats.Connect(os.Getenv("SE_URL"), nats.UserInfo(os.Getenv("SE_USER"), os.Getenv("SE_PASS")), nats.NoReconnect(),
		nats.ClosedHandler(func(*nats.Conn) { os.Exit(0) })) // ends with its hub: no orphan
	if err != nil {
		os.Exit(3)
	}
	counter := 0
	lastCap := ""
	var last atomic.Int64
	last.Store(time.Now().UnixNano())
	nc.QueueSubscribe("se."+mod+".*", mod, func(m *nats.Msg) {
		last.Store(time.Now().UnixNano())
		var info struct {
			Acc string `json:"acc"`
		}
		json.Unmarshal([]byte(m.Header.Get("Nats-Request-Info")), &info)
		ws := info.Acc
		op := m.Subject[len("se."+mod+"."):]
		out := map[string]any{"v": ver, "acc": ws}
		switch op {
		case "echo":
		case "crash":
			os.Exit(2)
		case "get", "put":
			// The process model of the asking workspace only. The body cannot name another workspace.
			r, err := nc.Request("pm."+ws+"."+op, m.Data, 2*time.Second)
			if err != nil {
				out["refused"] = "process model of " + ws + ": " + err.Error()
			} else {
				out["pm"] = json.RawMessage(r.Data)
			}
		case "sput", "sget", "sdel":
			// The module's private state lives in its sidecar in the hub, per workspace.
			r, err := nc.Request("pm."+ws+".state."+mod+"."+op[1:], m.Data, 2*time.Second)
			if err != nil {
				out["refused"] = err.Error()
			} else {
				out["pm"] = json.RawMessage(r.Data)
			}
		case "count":
			counter++ // state in the module's own memory: the no-state check must catch it
			out["n"] = counter
		case "scount":
			r, _ := nc.Request("pm."+ws+".state."+mod+".get", []byte(`{"Key":"n"}`), 2*time.Second)
			var v struct{ Val string }
			json.Unmarshal(r.Data, &v)
			n, _ := strconv.Atoi(v.Val)
			n++
			b, _ := json.Marshal(map[string]string{"Key": "n", "Val": strconv.Itoa(n)})
			nc.Request("pm."+ws+".state."+mod+".put", b, 2*time.Second)
			out["n"] = n
		case "capget", "capstale":
			// Capability mode: the module has no import of any process model. It reaches the asking workspace's
			// values only with the capability the hub put on this request; the hub revokes it after the answer.
			cap := m.Header.Get("Se-Cap")
			if op == "capstale" {
				cap = lastCap // a capability kept from an earlier request
			}
			lastCap = m.Header.Get("Se-Cap")
			q := nats.NewMsg("pm.cap.get")
			q.Header.Set("Se-Cap", cap)
			q.Data = m.Data
			r, err := nc.RequestMsg(q, 2*time.Second)
			if err != nil {
				out["refused"] = err.Error()
			} else {
				out["pm"] = json.RawMessage(r.Data)
			}
		case "capcross":
			_, err := nc.Request("pm.ws2.get", []byte(`{"key":"k"}`), 300*time.Millisecond)
			out["refused"] = fmt.Sprint(err)
		case "pure":
			// Pure function: the hub pushed the inputs; the module returns outputs and holds no handle.
			var in struct{ In string }
			json.Unmarshal(m.Data, &in)
			out["out"] = in.In + "!"
		case "cross":
			// A module bug on purpose: read the workspace that the body names.
			var b struct{ WS, Key string }
			json.Unmarshal(m.Data, &b)
			kb, _ := json.Marshal(map[string]string{"key": b.Key})
			r, err := nc.Request("pm."+b.WS+".get", kb, 300*time.Millisecond)
			if err != nil {
				out["refused"] = err.Error()
			} else {
				out["pm"] = json.RawMessage(r.Data)
			}
		}
		b, _ := json.Marshal(out)
		m.Respond(b)
	})
	nc.Flush()
	if res := os.Getenv("SE_CLAIM"); res != "" {
		cid, _ := nc.GetClientID()
		b, _ := json.Marshal(map[string]any{"Res": res, "CID": cid})
		nc.Request("hub.claim", b, 2*time.Second)
	}
	if idle, _ := strconv.Atoi(os.Getenv("SE_IDLE_MS")); idle > 0 {
		go func() {
			for range time.Tick(time.Duration(idle) * time.Millisecond / 10) {
				if time.Since(time.Unix(0, last.Load())) > time.Duration(idle)*time.Millisecond {
					nc.Drain()
					return
				}
			}
		}()
	}
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, os.Interrupt)
	<-sig
	nc.Drain()
	time.Sleep(time.Second) // the closed handler exits
}
