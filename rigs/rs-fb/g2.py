from lib import *
M2='''package model
uses: {
	"4.1": #Step & {tags: "chapter-4": true, owns: ["ch4/vision/"]}
	"4.5": #Step & {tags: {"chapter-4": true, "gate-prep": true}, inputs: ["4.1"], owns: ["ch4/gate-prep/"]}
	"gate-4": #Step & {kind: "gate", tags: "chapter-4": true, inputs: ["4.5"], owns: ["ch4/gate/"], holds: [{in: "ch4/gate/", verdict: true}]}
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

f='ch4/vision/v.md'
w(f,'# Functions\n\nThe pump must stop when a hand is near.\n'); ag('4.1'); w('ch4/gate-prep/p.md','handed over\n'); ag('4.5')
w('ch4/gate/r.md','# Review\n\nVerdict: passed, by an agent\n\n## Open points\n\nnone\n'); ag('gate-4'); print('PERSON:',pt(r,p,SE+'gate-4; true')[-150:])
w(f,'# Functions\n\nThe pump must not stop when a hand is near. We sell it to schools.\n'); print(ag('4.1')); w('ch4/gate-prep/p.md','handed over again\n'); print(ag('4.5')); print(ag('state')[:200])
q=r.d+'/p/clone'; print(r.sh('git clone -q --shared /tmp/claude-0/s/696064399085/scratchpad/r-fb '+q,r.d)[0]); 
t=time.time(); print(r.sh(SE+'retro --overhaul',q,agent=False,t=400)[0][:900], round(time.time()-t))
print(r.sh('ls .se/retros/*; for f in $(grep -rliE "design principles" .se/retros | head -3); do echo "#### $f"; head -c 3500 $f; done; ls .se/bench',q)[0])
r.stop()
