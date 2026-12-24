from lib import *
M2='''package model
uses: {
	"1.1": #Step & {tags: "chapter-1": true, owns: ["ch1/vision/"]}
	"1.9": #Step & {tags: {"chapter-1": true, "gate-prep": true}, inputs: ["1.1"], owns: ["ch1/gate-prep/"]}
	"gate-1": #Step & {kind: "gate", tags: "chapter-1": true, inputs: ["1.9"], owns: ["ch1/gate/"], holds: [{in: "ch1/gate/", verdict: true}]}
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
def gate(n,step,f,t):
    w(f,t); print(ag(step)[:150]); w(f'ch{n}/gate-prep/p.md','handed over\n'); print(ag(f'{n}.9')[:150])
    w(f'ch{n}/gate/r.md','# Review\n\nVerdict: passed, by an agent\n\n## Open points\n\nnone\n'); print('AGENT gate:',ag(f'gate-{n}')[:200]); print('PERSON:',pt(r,p,SE+f'gate-{n}; true')[-250:])
gate(1,'1.1','ch1/vision/v.md','# Vision\n\nThe pump must stop when a hand is near.\n')
gate(6,'6.3','ch6/contracts/c.yaml',C)
S='git log --format="%h %s | %(trailers:key=SE-Review)" -12; '+SE+'state'
print(r.sh(S,p)[0])
w('ch1/vision/v.md','# Vision\n\nThe pump must not stop when a hand is near. We sell it to schools.\n')
w('ch1/gate-prep/p.md','handed over again\n'); print('--- agent changes the vision'); print(ag('1.1')); print(ag('1.9'))
w('ch6/contracts/c.yaml','photo:\n  max: 5\n  door:\n    locked: true\nalarm: true\nopen: false\n'); w('ch6/gate-prep/p.md','handed over again\n'); print('--- agent moves alarm out of door'); print(ag('6.3')); print(ag('6.9'))
print(r.sh(S,p)[0]); print(ag('push')[:700])
r.stop()
