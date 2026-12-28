import os,re
R='/tmp/claude-0/s/804623947464/scratchpad/run3030/se/internal'; n=0
for d,ds,fs in os.walk(R):
    rel=os.path.relpath(d,R)
    if 'testdata' in d or rel.split('/')[0] in ('io','testkit'): continue
    g=sorted(f for f in fs if f.endswith('.go') and not f.endswith('_test.go') and not re.search(r'_(windows|darwin|linux|unix)\.go$',f))
    if not g: continue
    p=os.path.join(d,g[0]); t=open(p).read()
    if '//se:needs' in t: continue
    t=re.sub(r'(?m)^((?://.*\n)*)package ',lambda m:'//se:needs\n\n'+m.group(1)+'package ',t,count=1); open(p,'w').write(t); n+=1
print(n,'packages marked')
