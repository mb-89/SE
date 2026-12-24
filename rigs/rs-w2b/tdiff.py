import subprocess,re,os
def lines(v):
    out={}
    for d in('internal/state','internal/work','internal/vc','internal/land','internal/release','internal/hub','internal/app','internal/keep','cmd/se'):
        for r,_,fs in os.walk(f'{v}/se/{d}'):
            for f in fs:
                if f.endswith('_test.go'):
                    fn=''
                    for l in open(r+'/'+f):
                        m=re.match(r'func (?:\(.*?\) )?(\w+)',l)
                        if m: fn=m[1]
                        n=re.sub(r'\b(vc|trail|idform|state|wstate|session|pstate|known|work|output|toperson|checks|store|takes|joinloss|itemlist|looks|edits|githook|files|fake|owns|sio|port|harness|chatwords|install|msg|wiring|openpoint)\.','',l.strip()); n=re.sub(r', Verify\)|, Ending\{\}\)|, StartHooks, Verify\)',')',n)
                        n=re.sub(r'\s+',' ',n)
                        if n and not n.startswith('//') and not re.match(r'^"?[\w/ ."]+$',n): out.setdefault(n,set()).add(f+':'+fn)
    return out
a,b=lines('old'),lines('new')
for l in a:
    if l not in b: print(sorted(a[l])[0],'|',l[:230])
