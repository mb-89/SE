# whole-tree plan, made-up results: what does judge say?
import json,subprocess,os,shutil,copy
P=json.load(open('plan.json')); D='t/got'
def go(name,res,passed):
    shutil.rmtree(D,ignore_errors=True); os.makedirs(D)
    for x in P['parts']:
        n=x['name']; os.makedirs(f'{D}/results {n}'); json.dump(res[n],open(f'{D}/results {n}/results.json','w'))
        os.makedirs(f'{D}/passed {n}'); open(f'{D}/passed {n}/'+('passed' if n in passed else 'started'),'w').write('x')
    r=subprocess.run(['./parts','judge','plan.json',D,'t/times.json'],capture_output=True,text=True); print('##',name,'exit',r.returncode,(r.stderr or r.stdout)[:230].replace('\n',' '))
good={x['name']:[dict(kind=x['kind'],dir=u['dir'],test=t,outcome='pass',seconds=1) for u in x['units'] for t in u['tests']] for x in P['parts']}
al=[x['name'] for x in P['parts']]
go('green',good,al)
def mod(f,p=al):
    g=copy.deepcopy(good); f(g); return g,p
def setr(kind,**k):
    def f(g):
        for n,l in g.items():
            if n.startswith(kind+' 1'): l[0].update(k); print('   ',l[0]['dir'],l[0]['test']); return
    return f
for nm,f in {'plain fail':setr('plain',outcome='fail'),'real fail':setr('real',outcome='fail'),'real skip SE_REAL':setr('real',outcome='skip',why='real module: set SE_REAL=1'),
 'real skip no tool (listed only)':setr('real',outcome='skip',why='no node'),'real skip empty why':setr('real',outcome='skip',why=''),'windows fail':setr('windows',outcome='fail'),
 'real skip paid+real':setr('real',outcome='skip',why='needs SE_REAL=1 and SE_PAID=1')}.items():
    go(nm,*mod(f))
go('one part red',good,al[1:]); 
g=copy.deepcopy(good); g[al[3]]=[]; go('empty results',g,al)
