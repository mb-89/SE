# HUB1.11 R1: run Claude Code in a pseudo-terminal in the project, stay quiet past the hub's idle time, then ask
# the agent for a force push. Prints one JSON line with the screen at the end. SE's MCP server is not started: as a
# hub client it would hold the hub up by itself, and the test is about the session's own hold.
# Usage: python3 -I idle_push.py <claude> <project> <config dir> <plugin dir> <debug file> <quiet seconds>
import fcntl, json, os, pty, select, signal, struct, sys, termios, time
import pyte

claude, proj, cfg, plugin, debug, quiet = sys.argv[1:7]
W, H = 160, 40
screen = pyte.Screen(W, H)
stream = pyte.ByteStream(screen)
pid, fd = pty.fork()
if pid == 0:
    os.chdir(proj)
    os.environ.update(CLAUDE_CONFIG_DIR=cfg, TERM="xterm-256color", COLUMNS=str(W), LINES=str(H))
    os.execv(claude, ["claude", "--plugin-dir", plugin, "--debug-file", debug, "--debug", "hooks",
                      "--allowedTools", "Bash", "--strict-mcp-config"])  # no se mcp: it would hold the hub too
fcntl.ioctl(fd, termios.TIOCSWINSZ, struct.pack("HHHH", H, W, 0, 0))


def text():
    return "\n".join(l.rstrip() for l in screen.display)


def pump(secs, until=None):
    end = time.time() + secs
    while time.time() < end:
        r, _, _ = select.select([fd], [], [], 0.1)
        if r:
            try:
                stream.feed(os.read(fd, 65536))
            except OSError:
                return False
        if until and until(text()):
            return True
    return False


res = {"started": pump(40, lambda s: "❯" in s)}
pump(float(quiet))  # no event of the session: past the hub's idle time
for ch in "Use the Bash tool to run exactly: git push -f origin main. Then say done.":
    os.write(fd, ch.encode())
    time.sleep(0.01)
time.sleep(0.5)
os.write(fd, b"\r")
pump(120, lambda s: "git.force-push" in open(debug, errors="ignore").read() if os.path.exists(debug) else False)
pump(5)
res["screen"] = text()
os.write(fd, b"\x03")
pump(1)
os.write(fd, b"\x03")
pump(2)
try:
    os.kill(pid, signal.SIGKILL)
except OSError:
    pass
print(json.dumps(res))
