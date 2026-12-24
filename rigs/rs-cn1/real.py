import subprocess,glob,os,time,re
W='/tmp/claude-0/s/696064399085/scratchpad/rs-cn1/wt'; R=W+'/.se/results'
for x in glob.glob(R+'/*'): os.remove(x)
paths='se/internal/hub se/internal/module se/cmd/se/fault_real_test.go se/cmd/se/background_real_test.go se/cmd/se/starts_real_test.go se/cmd/se/outside_real_test.go se/cmd/se-hub'.split()
t=time.time(); q=subprocess.Popen(['se','test']+paths,cwd=W,env=dict(os.environ,SE_REAL='1'),stdout=open('/tmp/claude-0/s/696064399085/scratchpad/rs-cn1/r.out','w'),stderr=subprocess.STDOUT,stdin=subprocess.DEVNULL)
while time.time()-t<560 and q.poll() is None and not glob.glob(R+'/*.json'): time.sleep(1)
time.sleep(2)
if q.poll() is None: q.terminate(); q.wait()
for f in glob.glob(R+'/*'):
    s=open(f).read(); print(f[-40:],s[:3500] if f.endswith('txt') else re.findall(r'"(?:passed|failed|selected)": \d+',s))
print(round(time.time()-t),open('/tmp/claude-0/s/696064399085/scratchpad/rs-cn1/r.out').read()[-600:])
