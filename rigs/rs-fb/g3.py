from lib import *
M2='''package model
uses: {
	"7.1": #Step & {tags: "chapter-7": true, owns: ["ch7/vision/"]}
	"7.5": #Step & {tags: {"chapter-7": true, "gate-prep": true}, inputs: ["7.1"], owns: ["ch7/gate-prep/"]}
	"gate-7": #Step & {kind: "gate", tags: "chapter-7": true, inputs: ["7.5"], owns: ["ch7/gate/"], holds: [{in: "ch7/gate/", verdict: true}]}
	"6.3": #Step & {tags: "chapter-6": true, owns: ["ch6/contracts/"]}
	"6.9": #Step & {tags: {"chapter-6": true, "gate-prep": true}, inputs: ["6.3"], owns: ["ch6/gate-prep/"]}
	"gate-6": #Step & {kind: "gate", tags: "chapter-6": true, inputs: ["6.9"], owns: ["ch6/gate/"], holds: [{in: "ch6/gate/", verdict: true}]}
}
'''
r=Rig('new','g',yaml=D); r.start()
p=r.project(extra='git checkout -q -b w2 main')
def w(f,t): os.makedirs(os.path.dirname(p+'/'+f),exist_ok=True); open(p+'/'+f,'w').write(t)
def ag(l): return r.sh(SE+l,p)[0].strip()   # an agent, no terminal
w('process/model.cue',M2); r.sh('git add -A; git commit -qm process',p,agent=False)
C='photo:\n  max: 5\n  door:\n    locked: true\n    alarm: true\nopen: false\n'

f='ch7/vision/v.md'
w(f,'# Functions\n\nThe pump must stop when a hand is near.\n'); ag('7.1'); w('ch7/gate-prep/p.md','handed over\n'); ag('7.5')
w('ch7/gate/r.md','# Review\n\nVerdict: passed, by an agent\n\n## Open points\n\nnone\n'); ag('gate-7'); print('PERSON:',pt(r,p,SE+'gate-7; true')[-150:])
w(f,'# Functions\n\nThe pump must not stop when a hand is near. We sell it to schools.\n'); print(ag('7.1')); w('ch7/gate-prep/p.md','handed over again\n'); print(ag('7.5')); print(ag('state')[:200])

# two change requests at once: how often one is refused
n=0
import concurrent.futures as cf
p=r.project(yaml=D)
for k in range(10):
    with cf.ThreadPoolExecutor(2) as e: o=list(e.map(lambda i:r.sh(SE+f'change add "idea {k}.{i}" --enters need',p),range(2)))
    for a in o:
        if a[1]: n+=1; print(a[0].strip())
print('20 ideas in 10 pairs,',n,'refused,',len(os.listdir(p+'/docs/changes')),'kept')
r.stop()
