import subprocess,glob,os,time,re,signal,sys
W='/tmp/claude-0/s/696064399085/scratchpad/rs-cn1/wt'; H='se/internal/hub/'
F=[('start keeps next',H+'supervise.go','m.run, m.next = r, time.Time{}','m.run = r',H),
('Gone not told',H+'supervise.go','	s.c.Gone(m.comp.Name)\n','',H),
('error of the end is raw',H+'forward.go','				return nil, errGone\n			default:','				return r.b, r.err\n			default:',H),
('reset of nobody',H+'forward.go','if f.name == name {\n			f.reset()','if f.name == name+"x" {\n			f.reset()',H),
('count not published on release',H+'claims.go','	if changed {','	if changed && holds {',H),
('watch gets no word',H+'watch.go','	w.queue = append(w.queue, e)\n	w.more.Signal()','	w.queue = append(w.queue, e)',H),
('closed client keeps claims in memory',H+'static.go','	defer c.r.claims.drop(c.holder())\n','',H),
('up leaves it critical',H+'parts.go','if f.until == program && program != "" {','if f.until == program+"x" {',H),
('again does not restart',H+'parts.go','if now == o.stamp && !always {','if now == o.stamp {',H),
('waitIn deaf',H+'daemon.go','	return d\n}\n\n// ready polls','	return max(d, hostUpWait)\n}\n\n// ready polls',H),
('swap tells watchers of a refused write',H+'values.go','			return ErrMoved\n','			ws = slices.Clone(b.watchers[key])\n			return ErrMoved\n',H),
('broken never ends',H+'supervise.go','			m.faults = nil\n','',H),
('stops in the wrong order','se/internal/module/starts.go','slices.Backward(stops)','slices.All(stops)','se/internal/module '+H),
('reply error lost','se/internal/module/host.go','	return r, r.Err()\n}\n\n// Remote','	return r, nil\n}\n\n// Remote','se/internal/module '+H),
('older version taken','se/internal/msg/msg.go','if v == want {','if v <= want {','se/internal/msg'),
('missing field taken','se/internal/msg/contract/contract.go','if !missing && def','if (!missing || true) && def','se/internal/msg'),
('cut line has no time','se/internal/log/read.go','at = ls.Entries[n-1].At','at = ""','se/internal/log'),
('finding has no path','se/internal/toolfile/run.go','		f.Path = cmp.Or(r.Source, projectFile)\n','		_ = cmp.Or(r.Source, projectFile)\n','se/internal/toolfile'),
('unknown type in a port','se/internal/msg/wiring.go','if Version(t) == 0 {','if false {','se/internal/msg'),
('service per name lost','se/internal/hub/services.go','v.ends.Delete(id)','_ = id',H),
('token not kept','se/internal/hub/route.go','		b.token = token\n','		_ = token\n',H),
('reopened hub gets no values (withValues)',H+'handover.go','		fn(bk)\n','		_ = bk\n',H),
]
R=W+'/.se/results'
for n,f,a,b,paths in F[int(sys.argv[1]):int(sys.argv[2])]:
    p=W+'/'+f; s=open(p).read()
    if s.count(a)!=1: print('?? ',n,s.count(a)); continue
    for x in glob.glob(R+'/*'): os.remove(x)
    open(p,'w').write(s.replace(a,b))
    t=time.time(); q=subprocess.Popen(['se','test']+paths.split(),cwd=W,stdout=open('/tmp/claude-0/s/696064399085/scratchpad/rs-cn1/f.out','w'),stderr=subprocess.STDOUT,stdin=subprocess.DEVNULL)
    while time.time()-t<170 and q.poll() is None:
        time.sleep(1)
        if [x for x in glob.glob(R+'/*.json')]: time.sleep(2); break
    if q.poll() is None: q.terminate(); 
    try: q.wait(10)
    except Exception: q.kill()
    red=[]
    for x in glob.glob(R+'/*failed.txt'): red+=re.findall(r'^--- FAIL: (Test\S+)|^(\S+\.go:\d+:\d+: .*)',open(x).read(),re.M)
    js=glob.glob(R+'/*.json'); n0=sum(open(x).read().count('"test"') for x in js)
    print(f'{n}: {"RED" if red else "GREEN" if js else "NO RESULT"} {round(time.time()-t)}s tests~{n0}',[a or b for a,b in red][:5],'' if js else open('/tmp/claude-0/s/696064399085/scratchpad/rs-cn1/f.out').read()[-300:],flush=True)
    open(p,'w').write(s)
