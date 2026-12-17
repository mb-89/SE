# AB5.4 R1: run Claude Code in a pseudo-terminal in the project, wait until SE's band shows, kill the hub daemon,
# and read the screen until the band shows the hub down. Prints one JSON line: what the screen showed.
# Usage: python3 -I band_screen.py <claude> <project> <config dir> <plugin dir> <daemon pid>   Needs pyte.
import fcntl, json, os, pty, select, signal, struct, sys, termios, time
import pyte

claude, proj, cfg, plugin, daemon = sys.argv[1], sys.argv[2], sys.argv[3], sys.argv[4], int(sys.argv[5])
W, H = 160, 40
screen = pyte.Screen(W, H)
stream = pyte.ByteStream(screen)
pid, fd = pty.fork()
if pid == 0:
    os.chdir(proj)
    os.environ.update(CLAUDE_CONFIG_DIR=cfg, TERM="xterm-256color", COLUMNS=str(W), LINES=str(H))
    os.execv(claude, ["claude", "--plugin-dir", plugin])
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


res = {}
res["band_before"] = pump(40, lambda s: "STATE" in s and "SE7" in s)
res["before"] = text()
res["down_before_kill"] = "C!!" in res["before"]
os.kill(daemon, signal.SIGKILL)
t0 = time.time()
res["band_down"] = pump(40, lambda s: "C!!" in s and "SE hub not running" in s)
res["seconds_to_show"] = round(time.time() - t0, 1)
res["after"] = text()
os.write(fd, b"\x03")
pump(1)
os.write(fd, b"\x03")
pump(2)
try:
    os.kill(pid, signal.SIGKILL)
except OSError:
    pass
print(json.dumps(res))
