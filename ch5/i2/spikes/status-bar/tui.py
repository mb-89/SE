# SP6: run the terminal UI in a pseudo-terminal, read the screen, keep the raw bytes.
# Usage: python3 tui.py <workdir with proj/ and cfg/> <plugin dir or -> <case name> [seconds] [prompt]
import os, pty, sys, time, select, re, struct, fcntl, termios
W, plug, case = sys.argv[1], sys.argv[2], sys.argv[3]
secs = float(sys.argv[4]) if len(sys.argv) > 4 else 24
prompt = sys.argv[5] if len(sys.argv) > 5 else ""
pid, fd = pty.fork()
if pid == 0:
    os.chdir(W + "/proj")
    os.environ["CLAUDE_CONFIG_DIR"] = W + "/cfg"
    os.environ["TERM"] = "xterm-256color"
    os.environ["COLUMNS"] = "160"; os.environ["LINES"] = "40"
    args = ["claude"] + (["--plugin-dir", plug] if plug != "-" else [])
    os.execv(os.environ.get("CLAUDE", "/opt/claude-code/bin/claude"), args)
fcntl.ioctl(fd, termios.TIOCSWINSZ, struct.pack("HHHH", 40, 160, 0, 0))
out = b""; snaps = []
def pump(t):
    global out
    end = time.time() + t
    while time.time() < end:
        r, _, _ = select.select([fd], [], [], 0.2)
        if r:
            try: out += os.read(fd, 65536)
            except OSError: return
def clean(b):
    return re.sub(rb'\x1b\[[0-9;?<>=]*[a-zA-Z~]|\x1b\][^\x07\x1b]*(\x07|\x1b\\)|\x1b[()][0-9A-B]|\x1b[=>78]', b'', b).decode('utf8', 'replace')
pump(6)
os.write(fd, b"\r"); pump(2)  # accept a first-run dialog, if any
if prompt:
    for ch in prompt: os.write(fd, ch.encode()); time.sleep(0.03)
    os.write(fd, b"\r")
step = 4.0; n = int(secs / step)
for i in range(n):
    pump(step)
    m = re.findall(rb'tick (\d+)', out)
    snaps.append(m[-1].decode() if m else "-")
os.write(fd, b"\x03"); pump(1); os.write(fd, b"\x03"); pump(2)
open(f"{W}/log/{case}.raw", "wb").write(out)
txt = clean(out)
open(f"{W}/log/{case}.txt", "w").write(txt)
osc8 = len(re.findall(rb'\x1b\]8;[^;]*;https?://', out))
print(f"case={case} ticks_seen_per_read={snaps} osc8_links={osc8}")
print(txt[-1500:])
