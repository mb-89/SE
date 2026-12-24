import json,re,os
p=json.load(open('/tmp/claude-0/s/696064399085/scratchpad/rs-mc/plan.json'))
plan={}
for x in p['parts']:
    for u in x['units']: plan.setdefault((x['kind'],u['dir']),set()).update(u['tests'])
# tests in plain only, in files that LookPath or use testkit/real
for d,ds,fs in os.walk('.'):
    if 'testdata' in d: continue
    for f in fs:
        if f.endswith('_test.go'):
            t=open(os.path.join(d,f)).read(); dd=os.path.relpath(d,'.')
            if re.search(r'LookPath|"node"|"vale"|chromium|"npm"',t):
                a=set(re.findall(r'(?m)^func (Test\w+)\(',t)); print(dd,f,'plain only:',sorted(a&plan.get(('plain',dd),set())-plan.get(('real',dd),set())))
