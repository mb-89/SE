import os, pty, sys, time, select, re
S=sys.argv[1]; line=sys.argv[2]
pid, fd = pty.fork()
if pid == 0:
    os.chdir(S+"/proj")
    os.environ["CLAUDE_CONFIG_DIR"]=S+"/cfg"; os.execv("/opt/claude-code/bin/claude", ["claude","--plugin-dir",S+"/plugin/se"])
out=b""
def pump(t):
    global out
    end=time.time()+t
    while time.time()<end:
        r,_,_=select.select([fd],[],[],0.2)
        if r:
            try: out+=os.read(fd,65536)
            except OSError: return
pump(8)
for ch in line:
    os.write(fd, ch.encode()); time.sleep(0.03)
pump(1); os.write(fd,b"\r"); pump(8)
os.write(fd,b"\x03"); pump(1); os.write(fd,b"\x03"); pump(2)
txt=re.sub(rb'\x1b\[[0-9;?]*[a-zA-Z]|\x1b\][^\x07]*\x07|\x1b[()][0-9A-B]',b'',out).decode('utf8','replace')
open(S+"/log/tui.txt","w").write(txt)
print(txt[-3000:])
