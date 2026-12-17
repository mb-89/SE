# AB5 try kit, terminal case: run Claude Code in a pseudo-terminal in a checkout that has the try mod, read the
# screen with pyte, then move the mouse over the band row and press [+], and report what changed.
# Usage: python3 tui-try.py <checkout> <out dir> [seconds]    Needs pyte (pip install pyte).
import os, pty, sys, time, select, re, struct, fcntl, termios, json, shutil
import pyte
root, out = sys.argv[1], sys.argv[2]; secs = float(sys.argv[3]) if len(sys.argv) > 3 else 20
os.makedirs(out, exist_ok=True)
cfg = out + "/cfg"; os.makedirs(cfg, exist_ok=True)
src = os.path.expanduser("~/.claude.json")
d = json.load(open(src)) if os.path.exists(src) else {}
d.setdefault("projects", {})[root] = {"hasTrustDialogAccepted": True, "hasCompletedProjectOnboarding": True}
d["hasCompletedOnboarding"] = True
json.dump(d, open(cfg + "/.claude.json", "w"))
for f in (".credentials.json", "settings.json"):
    p = os.path.expanduser("~/.claude/" + f)
    if os.path.exists(p): shutil.copy(p, cfg + "/" + f)
W, H = 160, 40
screen = pyte.Screen(W, H); stream = pyte.ByteStream(screen)
pid, fd = pty.fork()
if pid == 0:
    os.chdir(root); os.environ.update(CLAUDE_CONFIG_DIR=cfg, TERM="xterm-256color", COLUMNS=str(W), LINES=str(H))
    os.execv(os.environ.get("CLAUDE", "/opt/claude-code/bin/claude"), ["claude"])
fcntl.ioctl(fd, termios.TIOCSWINSZ, struct.pack("HHHH", H, W, 0, 0))
raw = b""
def pump(t):
    global raw
    end = time.time() + t
    while time.time() < end:
        r, _, _ = select.select([fd], [], [], 0.1)
        if r:
            try: b = os.read(fd, 65536)
            except OSError: return
            raw += b; stream.feed(b)
def shot(name):
    txt = "\n".join(l.rstrip() for l in screen.display)
    open(f"{out}/{name}.txt", "w").write(txt); return txt
def row_of(word):
    for i, l in enumerate(screen.display):
        if word in l: return i, l.index(word)
    return None
pump(8); os.write(fd, b"\r"); pump(secs)
a = shot("1-start")
modes = {m: (m.encode() in raw) for m in ["\x1b[?1000h", "\x1b[?1002h", "\x1b[?1003h", "\x1b[?1006h"]}
band = row_of("SE ") ; plus = row_of("[+]")
res = {"mouse_modes_on": modes, "band_row": band, "plus_at": plus}
if plus:  # move the pointer onto the band row (SGR motion, no button), then click [+]
    y, x = plus
    os.write(fd, f"\x1b[<35;{x+1};{y+1}M".encode()); pump(2); shot("2-hover")
    res["hover_shows_long_form"] = row_of("(hover)") is not None
    y, x = row_of("[+]")  # the band grew: find [+] again
    os.write(fd, f"\x1b[<0;{x+2};{y+1}M\x1b[<0;{x+2};{y+1}m".encode()); pump(3)
    os.write(fd, b"\x1b[<35;1;1M"); pump(2); shot("3-click-pointer-away")
    res["click_expands"] = row_of("[-]") is not None and row_of("(hover)") is None
    os.write(fd, f"\x1b[<35;{x+1};{y+1}M".encode()); pump(1); y, x = row_of("[-]")
    os.write(fd, f"\x1b[<0;{x+2};{y+1}M\x1b[<0;{x+2};{y+1}m".encode()); pump(2)
    os.write(fd, b"\x1b[<35;1;1M"); pump(2); shot("4-collapsed-pointer-away")
    res["click_collapses_and_hover_hides"] = row_of("[+]") is not None and row_of("no checkpoint yet\n") is None and row_of("(hover)") is None
os.write(fd, b"\x03"); pump(1); os.write(fd, b"\x03"); pump(2)
open(f"{out}/raw.bin", "wb").write(raw)
res["osc8_https"] = len(re.findall(rb"\x1b\]8;[^;]*;https://", raw))
res["prefix_row"] = bool(re.search(r"se-try: SE ·", a))
res["plain_row"] = any(l.startswith("SE · ") or l.strip().startswith("SE · ") for l in a.splitlines())
print(json.dumps(res))
