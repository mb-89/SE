from lib import *
import concurrent.futures as cf, sys
r=Rig('new','t3',yaml=D); r.start(); p=r.project(yaml=D)
def me(a,cwd=p,**k): # argv, no shell
    q=subprocess.run([r.se]+a,cwd=cwd,env=dict(r.env,**k),stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.STDOUT); return q.returncode,q.stdout.decode(errors='replace').strip()
print(me(['raid','add','risk','The pump is late','--p','2','--i','3'])); print(open(p+'/raid/R1.md').read())
for a in (['raid','add','risk','high','--p','5','--i','5'],['raid','add','risk','x','--p','9','--i','1'],['raid','add','decision','x'],['raid','add','risk'],['raid','close','R9','--reason','x'],['raid','close','../se','--reason','x'],['raid','close','R1','--reason',''],['raid','add','dependency','The lab'],['raid','add','risk','noprob']): print(a,me(a))
with cf.ThreadPoolExecutor(8) as e: o=list(e.map(lambda i:me(['raid','add','issue',f'par {i}']),range(8)))
print('PAR raid',sorted(x[1].split('\n')[0] for x in o))
with cf.ThreadPoolExecutor(8) as e: o=list(e.map(lambda i:me(['change','add',f'idea {i}','--enters','build']),range(8)))
print('PAR change',[x for x in o]); print(sorted(os.listdir(p+'/docs/changes')))
odd=['say "no" \'yes\' --- : # [x] {y} & * | > %','line1\r\nline2\n\n---\nid: X\n','a: b\n- c','x'*20000,'  lead and trail  ','`code`  two  spaces','ü €\u200b\tTAB','<!-- c -->','#1 fix','| a | b |','%%c%%','\x01ctl']
for w in odd:
    n,a=me(['change','add',w,'--enters','need']); 
    i=re.search(r'CR-\d+',a); b=open(p+'/docs/changes/'+i[0]+'.md',newline='').read().split('---\n\n',1)[1] if i and n==0 else None
    n2,a2=me(['raid','add','issue',w]); j=re.search(r'raid/(I\d+).md',a2); b2=open(p+'/'+j[0],newline='').read().split('---\n\n',1)[1] if j else None
    print(repr(w[:50]),'| change',n,'SAME' if b==w+'\n' else (repr((b or a)[:200])),'| raid',n2,'SAME' if b2==w+'\n' else repr((b2 or a2)[:250]))
    if i and n==0: print('   drop:',me(['change','drop',i[0],'--reason',w[:300]])[1][:200],'| reason in file:',[l for l in open(p+'/docs/changes/'+i[0]+'.md',newline='').read().split('\n') if l.startswith('reason')][:1])
    if j: print('   close:',me(['raid','close',j[1],'--reason',w[:300]])[1][:200])
for a in (['drop','CR-999','--reason','x'],['drop','../../se','--reason','x'],['drop','cr-1','--reason','x'],['drop','CR-1'],['enter','CR-1','now'],['enter','CR-1','gate'],['enter','CR-1','later'],['drop','CR-1','--reason','a: b'],['drop','CR-1','--reason','again'],['enter','CR-1','now'],['suspects','CR-2'],['gates','CR-2'],['add','x','--enters','nope'],['add','x','--changes','F1'],['add','x'],['hello there'],['drop','','--reason','x'],['drop','CR-2/','--reason','x']): print(a,me(['change']+a))
print(open(p+'/docs/changes/CR-1.md').read())
# a file that is there, unreadable
open(p+'/docs/changes/CR-50.md','w').write('my own words\n'); print(me(['change','add','after 50','--enters','need']))
open(p+'/raid/R77.md','w').write('my own words\n'); print(me(['raid','add','risk','after77','--p','1','--i','1'])); print(me(['raid','close','R1','--reason','ok'])); os.remove(p+'/raid/R77.md')
os.makedirs(p+'/docs/changes/CR-60.md'); print(me(['change','add','dir','--enters','need']))
print(me(['next'])); print(me(['status'])[1][:1500]); print(me(['check'])[1][:1500])
r.stop()
