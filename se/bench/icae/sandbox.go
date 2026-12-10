package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
)

// The agent runs on the host, as in ICAE's design, but in a sandbox: its own mount and PID namespaces, in which it
// sees its workspace, its HOME and its /tmp, and not the rest of /home/user (the benchmark's data, SE's checkout,
// the other runs), /root (this session's files), /run, /var/lib/docker or other processes. Its Docker socket is a
// filter that lets it reach only its own container: exec and cp. Without the filter, `docker run -v /:/host` would
// undo the sandbox.

// sandboxScript sets up the namespace view and starts the program. Arguments: workspace, home, tmp, docker socket
// filter, then the program and its arguments. The paths are staged under /mnt before /home/user and /root are covered.
const sandboxScript = `set -e
ws="$1"; h="$2"; t="$3"; sock="$4"; shift 4
mount -t tmpfs sandbox /mnt
mkdir -p /mnt/ws /mnt/home /mnt/tmp /mnt/ccr
mount --bind "$ws" /mnt/ws
mount --bind "$h" /mnt/home
mount --bind "$t" /mnt/tmp
touch /mnt/docker.sock
mount --bind "$sock" /mnt/docker.sock
[ -d /root/.ccr ] && mount --bind /root/.ccr /mnt/ccr
mount -t tmpfs sandbox /home/user
mount -t tmpfs sandbox /root
mount -t tmpfs sandbox /run
mount -t tmpfs sandbox /var/lib/docker
mkdir -p "$ws" "$h" /root/.ccr
mount --bind /mnt/ws "$ws"
mount --bind /mnt/home "$h"
mount --bind /mnt/ccr /root/.ccr
mount --bind /mnt/tmp /tmp
touch /run/docker.sock
mount --bind /mnt/docker.sock /run/docker.sock
umount -l /mnt
cd "$ws"
exec "$@"`

// sandboxed gives the command line that runs prog with args in the sandbox.
func sandboxed(ws, home, tmp, sock, prog string, args ...string) []string {
	return append([]string{"unshare", "--mount", "--pid", "--fork", "--mount-proc", "--propagation", "private",
		"sh", "-c", sandboxScript, "sandbox", ws, home, tmp, sock, prog}, args...)
}

// dockerFilter serves a Docker API socket at path that passes only exec, cp and inspect of one container (by ID, an
// ID prefix of 12 or more characters, or its name) to the real daemon, plus ping and version. Everything else gets
// 403. Each request and its decision go to <path>.log. It returns a function that stops it.
//
// It works per connection: it reads each request, checks it, and forwards it to the daemon on a connection of its
// own. Exec start and other upgrades take over the connection, so after them the two streams are copied raw.
func dockerFilter(path, containerID, containerName string) (func(), error) {
	_ = os.Remove(path)
	l, err := net.Listen("unix", path)
	if err != nil {
		return nil, err
	}
	_ = os.Chmod(path, 0o666)
	logf, _ := os.OpenFile(path+".log", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	var mu sync.Mutex
	general := regexp.MustCompile(`^(/v[0-9.]+)?/(_ping|version)$`)
	cont := regexp.MustCompile(`^(/v[0-9.]+)?/containers/([^/]+)/(exec|archive|json|top|resize)$`)
	execRe := regexp.MustCompile(`^(/v[0-9.]+)?/exec/[0-9a-f]{64}/(start|json|resize)$`)
	mine := func(ref string) bool {
		return ref == containerName || ref == "/"+containerName || (len(ref) >= 12 && strings.HasPrefix(containerID, ref))
	}
	allowed := func(p string) bool {
		if general.MatchString(p) || execRe.MatchString(p) {
			return true
		}
		m := cont.FindStringSubmatch(p)
		return m != nil && mine(m[2])
	}
	serve := func(c net.Conn) {
		defer c.Close()
		br := bufio.NewReader(c)
		var back net.Conn
		var bbr *bufio.Reader
		defer func() {
			if back != nil {
				back.Close()
			}
		}()
		for {
			req, err := http.ReadRequest(br)
			if err != nil {
				return
			}
			ok := allowed(req.URL.Path)
			mu.Lock()
			if logf != nil {
				fmt.Fprintf(logf, "%s %s %v\n", req.Method, req.URL.Path, ok)
			}
			mu.Unlock()
			if !ok {
				_, _ = io.Copy(io.Discard, req.Body)
				body := fmt.Sprintf(`{"message":"denied by the benchmark harness: only docker exec and docker cp into your own container (%s)"}`, containerID[:12])
				fmt.Fprintf(c, "HTTP/1.1 403 Forbidden\r\nContent-Type: application/json\r\nContent-Length: %d\r\n\r\n%s", len(body), body)
				continue
			}
			if back == nil {
				if back, err = net.Dial("unix", "/var/run/docker.sock"); err != nil {
					return
				}
				bbr = bufio.NewReader(back)
			}
			if err := req.Write(back); err != nil {
				return
			}
			resp, err := http.ReadResponse(bbr, req)
			if err != nil {
				return
			}
			hijack := resp.StatusCode == http.StatusSwitchingProtocols ||
				(strings.HasSuffix(req.URL.Path, "/start") && resp.StatusCode == http.StatusOK)
			if hijack {
				// Write the head as it came, then splice the raw streams in both directions.
				resp.Body = http.NoBody
				var head strings.Builder
				fmt.Fprintf(&head, "HTTP/%d.%d %s\r\n", resp.ProtoMajor, resp.ProtoMinor, resp.Status)
				_ = resp.Header.Write(&head)
				head.WriteString("\r\n")
				if _, err := io.WriteString(c, head.String()); err != nil {
					return
				}
				// The client closes its write side when it has no input; that half-close goes on to the daemon,
				// and the filter waits for the output to end.
				go func() {
					_, _ = io.Copy(back, br)
					if u, ok := back.(*net.UnixConn); ok {
						_ = u.CloseWrite()
					}
				}()
				_, _ = io.Copy(c, bbr)
				return
			}
			if err := resp.Write(c); err != nil {
				return
			}
			resp.Body.Close()
		}
	}
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go serve(c)
		}
	}()
	return func() {
		_ = l.Close()
		_ = os.Remove(path)
		if logf != nil {
			logf.Close()
		}
	}, nil
}
