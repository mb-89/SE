import subprocess,sys
R='/tmp/claude-0/s/696064399085/scratchpad/rs-w2d/new/'; L='se/internal/land/'
G={
'A':[('release.go','		untagged(end, tags, version)\n',''),('card.go','		end.when(!in, cli','		end.when(false && !in, cli'),('tree.go','ferr == nil && now == id','false && now == id'),
     ('prepush.go','		end.when(a.Kind != cli.Done, a)\n',''),('dev.go','	end.when(apart, cli','	end.when(false, cli')],
'B':[('release.go','		kept(end, x, remote, id, again, private.Text{At: "the message of the tag " + name, Body: message})\n','		_ = private.Text{}\n'),('dev.go','slices.Concat(stop, gone, ','slices.Concat(stop, gone[:0], '),
     ('publish.go','	o.tagged(end, remote, last, tags)\n',''),('tree.go','first != u.Making && !onBranch(x.VCS, c.ID)','first != u.Making && !onBranch(x.VCS, c.ID) && false'),('confirm.go','len(changed) > 0 || !now','len(changed) < 0 || !now')],
'C':[('release.go','	for _, id := range st.Open {','	for _, id := range st.Open[:0] {'),('publish.go',', {o.pages, o.release.Dev}}','}'),('version.go','slices.Contains(dirty, p) && ','false && slices.Contains(dirty, p) && '),
     ('work.go','		stop = append(stop, lost...)\n','		_ = lost\n'),('prepush.go','ref = f[0] // a','_ = f[0] // a')],
'D':[('dev.go','	r.Blocking = still(end, x, r.Blocking)\n','	_ = still\n'),('tree.go','	if inTheWay {\n		keep()','	if false {\n		keep()'),('release.go','slices.Contains(files, f.Path)','slices.Contains(files[:0], f.Path)'),
     ('release.go','	case len(suite.OverTime) > 0:','	case false:'),('dev.go','		stop = append(stop, cli.Note{Cause: cmp.Or(no.Note.Cause, "the tests of the merged tree did not run"), Remedy: cmp.Or(no.Note.Remedy, "se test")})\n','		_ = cmp.Or("")\n'),
     ('publish.go','	for _, t := range o.targets { // a place that is not SE','	for _, t := range o.targets[:0] { // a place that is not SE')],
'E':[('release.go','	forward(end, x, branch, id, again)\n	end.git(x.VCS.Tag','	end.git(x.VCS.Tag'),('dev.go','	if no.Kind != cli.Done { // the remote has it','	if false { // the remote has it'),('dev.go','if r.Waits != "" && !to.blessed {','if false {'),
     ('publish.go','	end.when(o.agent, cli','	end.when(false, cli'),('dev.go','		if tip.Trailers.Get("SE-Push-Dev") != "" {','		if true || tip.ID != "" {'),('card.go','	end.when(!state.CardBranch(work), cli','	end.when(false, cli')],
}
G['X']=[m for m in G['D'] if 'did not run' in m[1]]+[m for m in G['E'] if 'the remote has it' in m[1]]
for g in sys.argv[1:]:
    old={}
    for f,a,b in G[g]:
        p=R+L+f; s=open(p).read(); old.setdefault(p,s)
        if s.count(a)!=1: print('BAD',g,f,a,s.count(a)); continue
        open(p,'w').write(s.replace(a,b))
    v=subprocess.run('cd '+R+'se && go vet ./internal/land 2>&1 | head',shell=True,capture_output=True,text=True).stdout
    print('=====',g,len(G[g]),v,flush=True)
    o=subprocess.run('T=1500 bash ../mt.sh se/internal/land',shell=True,cwd=R,capture_output=True,text=True).stdout
    print('\n'.join(l[:200] for l in o.split('\n') if ': fail' in l or 'selected' in l or 'panic' in l or 'took' in l or '_test.go:' in l),flush=True)
    for p,s in old.items(): open(p,'w').write(s)
