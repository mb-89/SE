import re,subprocess,os,shutil
S='/tmp/claude-0/s/218243308574/scratchpad/'
P=[('4.1','ch4/function-structure/s.md','Function DSM','- FN1: FN2\n- FN2: FN3'),('5.5','ch5/element-structure/e.md','Allocation','- E1: FN1\n- E2: FN2\n- E3: FN3'),
('5.5','ch5/element-structure/e.md','Interfaces','- E1, E2: seconds\n- E2, E3: end'),('5.5','ch5/element-structure/e.md','Checked by','A fresh agent'),('4.4','ch4/morphological-box/b.md','New RAID assumptions','- A2'),
('5.2','ch5/spikes/s.md','Assumptions','- A2: confirmed'),('5.1','ch5/pugh-matrix/m.md','The optimal line','O3, O1, O2'),('5.1','ch5/pugh-matrix/m.md','Marked by','three fresh agents'),('5.3','ch5/synergies/y.md','The declared winner','CD2'),('5.6','ch5/allocation-and-fit/f.md','Budgets','- Q1: E2, 1 second*'),('5.6','ch5/allocation-and-fit/f.md','Walked by','A fresh agent'),
('6.1','ch6/usage-in-the-stories/u.md','Where it runs','shell'),('6.1','ch6/usage-in-the-stories/u.md','Outside interfaces','`timer <minutes>`'),('6.2','ch6/consistency-check/c.md','Findings','none'),('6.2','ch6/consistency-check/c.md','Each tool','se check --all: 0'),('6.2','ch6/consistency-check/c.md','Reader','a fresh agent'),('6.3','ch6/contracts-between-elements/c.md','Contract tests','- CT1: test_minutes\n- CT2: test_rings_once'),
('6.5','ch6/package-verification/v.md','Per package','- W1: none\n- W2: F3, IF1, C1, CT1\n- W3: F1, Q1, CT2\n- W4: F2'),('6.5','ch6/package-verification/v.md','Across packages','F1, F2: W3, W4'),('6.5','ch6/package-verification/v.md','In a story','F1: Story 1'),
('6.7','ch6/work-plan/p.md','Each package','- W1: agent\n- W2: agent, W1\n- W3: agent, W2\n- W4: agent, W3'),('6.7','ch6/work-plan/p.md','Green points','IT1'),('6.7','ch6/work-plan/p.md','Each green point','- IT1: W4'),('6.7','ch6/work-plan/p.md','Hand-offs','CT1, CT2'),('6.6','ch6/integration-tests/i.md','Reader','another agent'),
('6.4','ch6/work-packages/index.md','Enabler packages and spikes','- W1'),('6.4','ch6/work-packages/index.md','Assumptions','- A2: W1'),('6.8','ch6/red-for-the-right-reason/r.md','Red','- test_rings_once: no program'),('7.3','ch7/output-and-merge/index.md','Green points','IT1')]
for st,f,h,v in P:
    p=S+'walk/b/'+f; b=open(p).read()
    t=re.sub(r'(?ms)^## '+re.escape(h)+r'\n.*?(?=^## |\Z)',lambda m:'## '+h+'\n\n'+v+'\n\n',b,count=1); assert t!=b or v in b,(h)
    open(p,'w').write(t)
    out=subprocess.run([S+'walkends',S+'walk/b',st],capture_output=True,text=True).stdout
    open(p,'w').write(b)
    bad=[l for l in out.split('\n') if 'lacks:' in l and '"'+h+'"' in l]
    print('REFUSED' if bad else 'ok     ',st,h,'|',v.replace('\n',' / '))
