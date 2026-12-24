import subprocess,sys
w=sys.argv[1]; f=w+'/se/internal/hub/revive.go'; src=open(f).read()
M=[('no stands',"if r.stands() {","if false && r.stands() {"),
('tell without back',"if r.stands() {\n\t\t\tback()","if r.stands() {"),
('tell without start','_ = r.Start(append(r.Env, WhyEnv+"="+crashed), true)','_ = 0'),
('alone false','WhyEnv+"="+crashed), true)','WhyEnv+"="+crashed), false)'),
('one look removed','removed < 2','removed < 1'),
('removed not reset','removed = 0\n\t\t}','}'),
('needed always','return s.live(now)','return true'),
('nil sessions none','if k.Sessions == nil {\n\t\treturn true','if k.Sessions == nil {\n\t\treturn false'),
('look 10 s','reviveLook = time.Second','reviveLook = 10 * time.Second'),
('no back before start','if back(); r.again() {','if r.again() {'),
('no why','append(r.Env, WhyEnv+"="+crashed)','r.Env'),
('fail not counted','r.Env = env\n','if may { r.Env = env }\n'),
('failed start gives up','return may && r.Start(env, false) == nil','if may { _ = r.Start(env, false) }; return may'),
('start while removing','removed > 0 || !may','!may')]
try:
    for n,a,b in M:
        assert src.count(a)==1,(n,src.count(a)); open(f,'w').write(src.replace(a,b))
        o=subprocess.run(['se','test','se/internal/hub/revive_test.go'],cwd=w,capture_output=True,text=True); t=o.stdout+o.stderr
        print(f'{n:24}',[l for l in t.split('\n') if 'selected' in l or 'build' in l or '.go:' in l][:2],flush=True)
finally: open(f,'w').write(src)
