F=[('se/internal/land/prepush.go','state.Machinery(verify(x))','state.Machinery(verify(x)[:0])'),
('se/internal/land/release.go','	st, err := asDerived(x)\n	if err != nil {\n		return nil, err\n	}','	st, _ := asDerived(x)'),
('se/internal/state/underway.go','	if p == UnderWayPath {','	if p != "" {'),
('se/internal/state/setting.go','e.Module != "" || !mods[k]','true'),
('se/internal/state/machinery.go','Severity: "critical"','Severity: "warning"')]
for i,(f,a,b) in enumerate(F):
    t=open('new/'+f).read(); assert t.count(a)==1,(i,f,t.count(a)); open('new/'+f,'w').write(t.replace(a,b))
