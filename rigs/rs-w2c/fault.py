# fault.py: put one fault into new/, run the tests, take it out
import subprocess,sys,time
S='/tmp/claude-0/s/696064399085/scratchpad/rs-w2c/new'
F=[
 ('se/internal/checks/owner.go','h != o.took && h != any(o.mark)','h != any(o.mark)','se/internal/checks/askowner_test.go::TestAWakeWithNothingHeardTakesNothingIn'),
 ('se/internal/checks/owner.go','	o.after()\n	if !asks("more") || o.mark == "" {','	if !asks("more") || o.mark == "" {','se/internal/checks/owner_test.go::TestARunBesideTheOwnerLeavesNoOldFinding'),
 ('se/internal/checks/check.go','			ids = nil // a deleted page has no findings at all','			// ids','se/internal/checks/findings_test.go::TestADeletedPageClosesTheFindingsOfEachRule'),
 ('se/internal/checks/takes/handover.go','return errors.Is(err, sio.ErrNotFound)\n		})\n		if len(ps) > 0 && base','return err != nil\n		})\n		if len(ps) > 0 && base','se/internal/checks/takes'),
 ('se/internal/checks/takes/handover.go','many, home(now.Files, last))','many)','se/internal/checks/takes'),
 ('se/internal/checks/push.go','(f.Rule == looks.LookRule || f.Path == store.CodePath)','f.Rule == looks.LookRule','se/internal/checks'),
 ('se/internal/checks/worktree/lastpush.go',None,None,None),
 ('se/internal/checks/looks/ripple.go','said.any && said.prepared == ""','said.any','se/internal/checks/ripple_test.go'),
 ('se/internal/io/localdoor/talk/talk.go','case "PostToolUse":\n		return 12','case "PostToolUse":\n		return 2','se/internal/io/localdoor'),
 ('se/internal/io/files/memory.go','m.left == 1','m.left == 0','se/internal/io/files'),
 ('se/internal/io/files/real.go','if errors.Is(err, errNoFile) {','if false {','se/internal/io/files'),
 ('se/internal/io/programs/programs.go','c.Dir, c.Stdin, c.Stdout, c.Stderr = "", stdin','c.Stdin, c.Stdout, c.Stderr = stdin','se/internal/io/programs'),
 ('se/internal/io/watch/watch.go','			if p == top {\n				return err\n			}\n','','se/internal/io/watch'),
 ('se/internal/editable/editable.go','err == nil && tracked','false && tracked','se/internal/settings'),
 ('se/internal/msg/contract/contract.go','f.Name = "se/" + f.Name','','se/internal/msg/contract'),
 ('se/internal/checks/boundary/circles.go','		if links[l] == nil || way(links, l.To, l.From) == nil {','		if links[l] == nil {','se/internal/checks/boundary'),
 ('se/internal/checks/store/levels.go','if f.Severity != "info" {','if true {','se/internal/checks'),
 ('se/internal/io/clock/writer.go','err == nil {\n			last = minute','true {\n			last = minute','se/internal/io/clock'),
]
for i,(p,a,b,t) in enumerate(F):
    if a is None or sys.argv[1:] and str(i) not in sys.argv[1:]: continue
    s=open(S+'/'+p).read()
    if s.count(a)!=1: print(i,'NOT FOUND',s.count(a),a[:50],flush=True); continue
    open(S+'/'+p,'w').write(s.replace(a,b))
    q=time.time()
    try:
        r=subprocess.run(['se','test',t],cwd=S,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,timeout=600); o=r.stdout.decode(); c=r.returncode
    except subprocess.TimeoutExpired as x: o=(x.stdout or b'').decode(); c=-9
    open(S+'/'+p,'w').write(s)
    print(i,p.split('/')[-1],repr(a[:45]),'exit',c,round(time.time()-q),'s',o[:350].replace('\n',' / '),flush=True)
