import subprocess,sys,os,glob,json,time
W='/tmp/claude-0/s/696064399085/scratchpad/r-nc'
H='se/internal/hub/'
M={
'A':(H+'fault.go','for range pauses {','for range 1 {'),
'B':(H+'forward.go','if !ended {','if false && !ended {'),
'C':(H+'real.go','Sub(time.Unix(0, n)).Abs() <=','Sub(time.Unix(0, n)) <='),
'D':(H+'daemon.go','\t\t\tfwd.await(readRegister(ask).Workspace, min(waitIn(ask), module.HostWait))\n',''),
'E':(H+'daemon.go','if lost() {','if lost() && false {'),
'F':(H+'core/core.go','if took {','if took && false {'),
'G':(H+'daemon.go','if slices.Contains(users(a.srv), accountOf(ws)) {','if false && slices.Contains(users(a.srv), accountOf(ws)) {'),
'H':(H+'parts.go','\tdelete(p.buses, ws)\n\tdelete(p.begun, ws)\n','\tdelete(p.buses, ws)\n'),
'I':('se/cmd/se/items.go','\t\tvcs.Forget(mem, top)\n','\t\t_ = vcs.Forget\n'),
'J':('se/internal/checks/check.go','\t\tt.leave(r.id, sio.NotChecked{Input: "the word of SE on " + p','\t\t_ = func(string, sio.NotChecked) {}\n\t\tfunc(string, sio.NotChecked) {}(r.id, sio.NotChecked{Input: "the word of SE on " + p'),
'K':('se/internal/module/host.go','\tr.opened(o) // its','\t// its'),
'L':(H+'parts.go','\terr := p.a.values(ws) // it may rest\n','\tvar err error\n'),
'O':(H+'parts.go','host.AtMost(PartWait, func() {\n\t\t\t\tif there(top)','_, _ = host.AtMost, func() {}\n\t\t\tfunc(_ time.Duration, f func()) { f() }(PartWait, func() {\n\t\t\t\tif there(top)'),
'T':('se/cmd/se/world_real_test.go','\t\tif out := in("status"); !strings.Contains(out, "N 1") {\n\t\t\tt.Errorf("status of the project that is back: %s; want its note", out)\n\t\t}\n',''),
'0':None}
def run(k,paths,limit,real):
    m=M[k]; f=None
    if m:
        f=W+'/'+m[0]; old=open(f).read(); assert old.count(m[1])==1,(k,old.count(m[1])); open(f,'w').write(old.replace(m[1],m[2]))
    t=time.time(); e=dict(os.environ); 
    if real: e['SE_REAL']='1'
    try:
        p=subprocess.Popen(['se','test']+paths,cwd=W,env=e,stdout=subprocess.PIPE,stderr=subprocess.STDOUT); res=None
        while time.time()-t<limit and p.poll() is None:
            time.sleep(1); fs=[x for x in glob.glob(W+'/.se/results/*.json') if os.path.getmtime(x)>t]
            if fs: res=json.load(open(max(fs,key=os.path.getmtime))); break
        p.kill() if res is None or 'T' in k else p.kill(); out=p.stdout.read().decode()[-700:]
    finally:
        if f: open(f,'w').write(old)
    print(k,'real' if real else '',round(time.time()-t),'s',{x:res[x] for x in('passed','failed','selected')} if res else 'NO RESULT '+out,flush=True)
    if res: print('   red:',[x['id'].split('/',2)[2] for x in res['tests'] if x['result'] not in('pass','skip')][:12],flush=True)
for a in sys.argv[1:]:
    k,ps,lim,real=a.split('|'); run(k,ps.split(','),int(lim),real=='1')
