import sys
F=[
('se/internal/state/session/status.go','		if st.Behind, err = trail.Behind(x.VCS); err != nil {\n			return st, err\n		}','		st.Behind, _ = trail.Behind(x.VCS)'),
('se/internal/state/setting.go','			errs = append(errs, err)\n		}\n	}\n	return s.schema[key], layer','			errs = append(errs, err)\n			break\n		}\n	}\n	return s.schema[key], layer'),
('se/internal/land/notes.go','if err == nil && !wstate.HasFlow(x.Files) {','if err == nil {'),
('se/internal/work/module.go',' && was.cut == at.cut {',' {'),
('se/internal/work/state/state.go','return !green[in] && !free[in]','return !green[in]'),
('se/internal/work/output/output.go','		return do(p, nil, lerr)','		return do(p, nil, sio.ErrNotFound)'),
('se/internal/state/session/form.go','refused, err = append(refused, no.Cause), nil\n			}','refused, err = append(refused, no.Cause), nil\n			}\n			err = nil'),
('se/internal/state/githook/githook.go','			names, why, _ = setHooks(x, release)\n		}\n	}','			_, _, _ = setHooks(x, release)\n		}\n	}'),
('se/internal/state/session/manifest.go','slices.DeleteFunc(names, func(n string) bool { return slices.Contains(later, docsDir+n) })','names'),
('se/internal/vc/gatepush.go','errors.As(err, &moved) && moved.Now != seen.ID','errors.As(err, &moved)'),
('se/internal/vc/serve.go','if _, none := v.Head(ref); errors.Is(none, sio.ErrNotFound) {','if _, none := v.Head(ref); none != nil || true {'),
('se/internal/work/vcread.go','(r.ID == errid.VcRefUnknown || r.ID == errid.VcPathUnknown)','(r.ID == errid.VcRefUnknown)'),
('se/internal/work/recover.go','old.ID == "" || !model.In(f)','old.ID == ""'),
('se/internal/work/known/queue.go','		w.File = name\n',''),
('se/internal/vc/leftover/leftover.go','if a == remove && f.is["refused "+b.name]','if false'),
('se/internal/state/session/config.go','if err != nil || slices.Contains(tested, name) {','if err != nil {'),
]
for i,(f,a,b) in enumerate(F):
    t=open('new/'+f).read(); assert t.count(a)==1,(i,f,t.count(a)); open('new/'+f,'w').write(t.replace(a,b))
