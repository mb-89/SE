import sys
R='/tmp/claude-0/s/696064399085/scratchpad/r-yes/se/internal/'
F={'F1':('io/programs/above_linux.go','	var out []map[string]string\n','	var out []map[string]string\n	if os.Getppid() > 0 {\n		return nil\n	}\n'),
'F8':('io/programs/above_linux.go','n < maxAbove','n < 1'),
'F2':('state/person.go','x.Programs != nil {','x.Programs != nil && x.Dir == "-" {'),
'F3':('cli/confirm.go','l.Caller().Within {','l.Caller().Within && l.Clock == nil && l.Hub == nil {'),
'F4':('app/handin.go','return state.ByPerson(x) &&','c := x.Harness.Caller(x.Env)\n	return c.By == "person" && !c.Within &&'),
'F5':('state/verdict.go','if err := KeepYes(x, lines); err != nil {','if err := error(nil); err != nil {'),
'F6':('land/send.go','if state.ByPerson(x) {','if state.ByPerson(x) || again != "" {'),
'F7':('state/person.go','ts.Get(vc.TrailerStep), ts.Get(vc.TrailerInputs), ts.Get(vc.TrailerOutput)','"", "", ""'),
'F9':('app/app.go','return state.Caller(x) }','return x.Harness.Caller(x.Env) }')}
for f in sys.argv[1:]:
    p,a,b=F[f]; s=open(R+p).read(); assert s.count(a)==1,(f,s.count(a)); open(R+p,'w').write(s.replace(a,b))
