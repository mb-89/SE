from rig import *
import re
Y="project:\n  name: proj\n"
def raw(r,body,h={},path='claude',t=40):
    b=body if isinstance(body,bytes) else json.dumps(body).encode()
    q=urllib.request.Request(f'http://127.0.0.1:{r.port}/hook/{path}',b,{'Authorization':'Bearer '+r.tok,'Content-Type':'application/json',**h})
    try: return urllib.request.urlopen(q,timeout=t).read().decode()
    except Exception as e: return 'ERR '+repr(e)
def norm(t,r):
    t=t.replace(r.d,'@').replace('-'+r.ver,'-V').replace(str(r.port),'PORT').replace(r.d.replace('/','-'),'@')
    t=re.sub(r'\b[0-9a-f]{7,40}\b','HEX',t); return re.sub(r'\d+(\.\d+)?(ms|µs| ms| s|s)\b','T',t)
def E(ev,p,s='s-1',**k): return dict({'session_id':s,'cwd':p,'hook_event_name':ev,'transcript_path':''},**k)
def T(p,n,inp,ev='PreToolUse',s='s-1',**k): return E(ev,p,s,tool_name=n,tool_input=inp,tool_use_id='t1',**k)
def cases(p,q,up,r):
    o=[]
    a=lambda n,b,**k:o.append((n,b,k))
    for src in('startup','resume','clear','compact','odd',None):
        k={} if src is None else {'source':src}
        a('start-'+str(src),E('SessionStart',p,**k)); a('start-hdr-'+str(src),E('SessionStart',p,s='s-2',**k),h={'X-SE-Entrypoint':'cli','X-SE-Role':'worker','X-SE-Package':'P1'})
    for t in('hello','/se:next','what now','/se-config','/se:status','a <b> & "c"',''):
        a('prompt '+t,E('UserPromptSubmit',p,prompt=t)); 
    for c,g in(('se:status',''),('se:status','C'),('se:next',''),('se:cfg','get process.size'),('se:cfg','set process.size'),('se:cfg','set process.size small'),('se:cfg','set nokey 1'),('se:note','hello "a b" <c>'),('se:note',''),('se:help','git.force'),('se:help','nothere'),('se:cockpit','x y'),('se:nothere',''),('se:',''),('build','x'),('init',''),('se:cfg','list'),('se:release',''),('se:retro',''),('se:new','')):
        a(f'typed {c} {g}',E('UserPromptExpansion',p,command_name=c,command_args=g))
    a('prompt after',E('UserPromptSubmit',p,prompt='x'))
    a('prompt after2',E('UserPromptSubmit',p,prompt='x'))
    P=p+'/'
    big='x\n'*900000
    ed=[('Write',{'file_path':P+f,'content':c}) for f,c in(('a.txt','b'),('se.yaml','project:\n  name: q\n'),('se.yaml','no: [yaml'),('se.yaml',''),('.se/items.yaml','x'),('.se/ledger.yaml','x'),('.se/scratch/x.sh','git push -f'),('x.sh','git push -f'),('docs/handover.md','x'),('README.md','# R\n\nutilize  foo. '+'word '*40+'\n'),('item.md','---\nstate: backlogged\nreason: x\n---\n'),('sub/new.go','package x\n\nfunc F() { _ = recover() }\n'),('../../out.txt','x'),('.git/hooks/pre-push','x'),('.git/config','x'),('.claude/settings.json','{}'),('big.md',big),('mark.md','x\n'),('doc.md','---\nid: D\n---\nnew\n'),('state.json','{'))]
    ed+=[('Write',{'file_path':'/etc/y','content':'x'}),('Write',{'file_path':'','content':'x'}),('Write',{'file_path':P+'z'}),('Write',{'file_path':5,'content':'x'}),('Write',{}),('Write',None),('Write','str'),('Write',[1])]
    ed+=[('Edit',{'file_path':P+'se.yaml','old_string':'proj','new_string':'q'}),('Edit',{'file_path':P+'doc.md','old_string':'body','new_string':'bode'}),('Edit',{'file_path':P+'doc.md','old_string':'id: D','new_string':'id: E'}),('Edit',{'file_path':P+'page.md','old_string':'state: open','new_string':'state: backlogged'}),('Edit',{'file_path':P+'page.md','old_string':'o','new_string':'oo','replace_all':True}),('Edit',{'file_path':P+'none.md','old_string':'a','new_string':'b'}),
        ('MultiEdit',{'file_path':P+'page.md','edits':[{'old_string':'open','new_string':'x'},{'old_string':'x','new_string':'backlogged'}]}),('MultiEdit',{'file_path':P+'se.yaml','edits':[]}),
        ('NotebookEdit',{'notebook_path':P+'n.ipynb','new_source':'x'}),('NotebookEdit',{'notebook_path':P+'.se/ledger.yaml','new_source':'x'}),
        ('Read',{'file_path':P+'se.yaml'}),('Read',{'file_path':'/etc/passwd'}),('Grep',{'pattern':'x','path':P}),
        ('SendMessage',{'message':'/se:release'}),('SendMessage',{'message':'hi\n  /se:cfg set a b'}),('SendMessage',{'message':'see /se:cfg'}),('SendMessage',{'x':[{'y':'a\n/se:next'}]}),('Agent',{'prompt':'/se:next go','description':'x'}),('Task',{'prompt':'ok\r\n/se:next','description':'x'}),('Agent',{'prompt':'do','description':'x'}),
        ('mcp__github__merge_pull_request',{'owner':'o','repo':'r','pullNumber':3}),('mcp__github__issue_write',{'method':'update','state':'closed','owner':'o','repo':'r','issue_number':4}),('mcp__github__push_files',{'branch':'main','owner':'o','repo':'r','files':[]}),('mcp__github__create_or_update_file',{'branch':'main','path':'se.yaml','content':'x'}),('mcp__github__add_issue_comment',{'body':'a@b.com /home/me','owner':'o','repo':'r'}),
        ('mcp__plugin_se_se__se_next',{}),('mcp__plugin_se_se__se_cfg_set',{'key':'a','value':'b'}),('mcp__plugin_se_se__se_note',{'text':'x','project':'proj'}),('mcp__claude-code-remote__send_message',{'message':'/se:next'}),('mcp__x__y',None),
        ('Bash',{'command':'echo x'}),('Bash',{'command':5}),('Bash',{}),('Bash',None),('Bash',{'command':'se next'}),('Bash',{'command':'se next','description':'<b>','timeout':5}),('Bash',{'command':'git push -f','description':'x'}),('Monitor',{'command':'git push -f'}),('PowerShell',{'command':'se next; git push --force'}),('',{'command':'git push -f'})]
    for n,i in ed: a(f'pre {n} {str(i)[:150]}',T(p,n,i))
    for n,i in ed: 
        if n in('Write','Edit','MultiEdit','Bash','Monitor','PowerShell'):
            a(f'post {n} {str(i)[:150]}',T(p,n,i,'PostToolUse',tool_response={'x':1})); 
            if n!='Edit': a(f'fail {n} {str(i)[:150]}',T(p,n,i,'PostToolUseFailure',error='x'))
    # raw
    g=T(p,'Bash',{'command':'git push -f'})
    for n,b in(('empty',b''),('null',b'null'),('arr',b'[]'),('text',b'hello'),('half',json.dumps(g).encode()[:-4]),('two',json.dumps(g).encode()*2),('bom',b'\xef\xbb\xbf'+json.dumps(g).encode()),('deep',b'{"hook_event_name":"PreToolUse","tool_name":"Bash","tool_input":'+b'['*20000+b']'*20000+b'}'),
        ('numsess',json.dumps(dict(g,session_id=5)).encode()),('numreason',json.dumps(dict(g,reason=5)).encode()),('numprompt',json.dumps(dict(g,prompt=5)).encode()),('numtp',json.dumps(dict(g,transcript_path=5)).encode()),('nocwd',json.dumps(dict(g,cwd='')).encode()),('nosess',json.dumps(dict(g,session_id='')).encode()),('nosess se',json.dumps(dict(T(p,'Bash',{'command':'se next'}),session_id='')).encode()),('badcwd',json.dumps(dict(g,cwd='/nonexist')).encode()),
        ('upper',json.dumps({k.upper():v for k,v in g.items()}).encode()),('dupcmd',json.dumps(g).encode().replace(b'"command": ',b'"command": "ls", "command": ')),('dupcmd2',json.dumps(g).encode().replace(b'"git push -f"',b'"git push -f", "command": "ls"')),('dupin',json.dumps(g).encode()[:-1]+b', "tool_input": {"command":"ls"}}'),('CMD',json.dumps(T(p,'Bash',{'Command':'git push -f'})).encode()),('utf',json.dumps(g).encode().replace(b'push -f',b'push -f \xff')),('nul',json.dumps(T(p,'Bash',{'command':'git push -f\0'})).encode())): a('raw '+n,b)
    a('other harness',g,path='copilot'); 
    for e in('Stop','Notification','SubagentStop','PreToolUsed','Setup','PermissionRequest'): a('ev '+e,E(e,p,tool_name='Bash',tool_input={'command':'git push -f'}))
    a('compact',E('PreCompact',p,trigger='auto'))
    a('compact2',E('PreCompact',p,trigger='manual'))
    # above
    for s in('u-1','u-2'):
        a('up start',E('SessionStart',up,s,source='startup')); a('up prompt',E('UserPromptSubmit',up,s,prompt='x'))
        a('up typed',E('UserPromptExpansion',up,s,command_name='se:status',command_args=''));a('up typed cfg',E('UserPromptExpansion',up,s,command_name='se:cfg',command_args='get process.size'))
        a('up mcp',T(up,'mcp__plugin_se_se__se_next',{},s=s));a('up mcp note',T(up,'mcp__plugin_se_se__se_note',{'text':'<x>'},s=s))
        for l in('se next','cd proj && se next','cd proj && git push -f','cd p2 && git push -f','git -C proj push -f; git -C p2 push -f','cd proj; se next; cd ../p2; se next','cd plain && git push -f','rm -rf plain','rm -f proj/se.yaml','rm -f p2/se.yaml proj/a.txt','cat > proj/x.py <<E\nx\nE','sed -i s/a/b/ proj/se.yaml p2/se.yaml','cp plain/a.txt p2/.se/x.yaml','git commit -m x','se next --in p2','cd p2 && git commit -m x && se next','cd p2 && echo x > ../proj/.git/config'):
            a('up '+l,T(up,'Bash',{'command':l},s=s)); a('up post '+l,T(up,'Bash',{'command':l},'PostToolUse',s=s))
        for f in('proj/se.yaml','p2/a.txt','p2/.se/ledger.yaml','plain/a.txt'): a('up write '+f,T(up,'Write',{'file_path':up+'/'+f,'content':'x'},s=s)); a('up edited '+f,T(up,'Write',{'file_path':up+'/'+f,'content':'x'},'PostToolUse',s=s))
        a('up prompt2',E('UserPromptSubmit',up,s,prompt='x'));a('up start2',E('SessionStart',up,s,source='resume'));a('up mcp2',T(up,'mcp__plugin_se_se__se_next',{},s=s));a('up typed2',E('UserPromptExpansion',up,s,command_name='se:status',command_args=''))
        a('up se after',T(up,'Bash',{'command':'se next'},s=s))
    # in proj, acts on the other
    for l in('git -C ../p2 push -f','echo x > ../p2/se.yaml','cd ../plain && git push -f','rm -rf ../p2','se next; cd ../p2; se next'): a('cross '+l,T(p,'Bash',{'command':l}))
    pl=up+'/plain'
    a('plain start',E('SessionStart',pl,'v',source='startup'));a('plain push',T(pl,'Bash',{'command':'git push -f'},s='v'));a('plain se',T(pl,'Bash',{'command':'se next; se bless v1'},s='v'));a('plain typed',E('UserPromptExpansion',pl,'v',command_name='se:status',command_args=''));a('plain prompt',E('UserPromptSubmit',pl,'v',prompt='x'));a('plain write',T(pl,'Write',{'file_path':up+'/proj/se.yaml','content':'x'},s='v'))
    a('end',E('SessionEnd',p,reason='clear'));a('end2',E('SessionEnd',up,'u-1',reason='x'));a('after end',E('UserPromptSubmit',p,prompt='x'))
    return o
def main(v,cs=cases,yaml=Y,tag='e'):
    r=Rig(v,tag,yaml=yaml); r.start(); p=r.project(); up=os.path.dirname(p)
    r.sh('''mkdir -p sub docs .se/scratch; printf -- '---\\nid: D\\n---\\nbody\\n' > doc.md; printf -- '---\\nstate: open\\n---\\nfoo\\n' > page.md
cp -r ../proj ../p2; mkdir ../plain; cd ../plain; git init -q; echo a>a.txt; git add -A; git commit -qm x; git init -q --bare ../pf.git; git remote add origin ../pf.git; git push -q -u origin main''',p,agent=False)
    for q in(p,up+'/p2',up): 
        for i in range(60):
            if r.pre(q,'cd proj; git push --force' if q==up else 'git push --force origin main')[0]=='deny': break
            time.sleep(.1)
    out=[(n,norm(raw(r,b,**k),r)) for n,b,k in cs(p,None,up,r)]
    json.dump(out,open(f'{tag}.{v}.json','w'),indent=0)
    return r,p
def cmp(tag):
    a,b=(json.load(open(f'{tag}.{v}.json')) for v in('old','new')); n=0
    def J(s):
        try: return json.loads(s)
        except Exception: return s
    for (x,i),(y,j) in zip(a,b):
        assert x[:12]==y[:12]
        if J(i)!=J(j): n+=1; print('==',x[:200],'\n  OLD',i[:900],'\n  NEW',j[:900])
    print('cases',len(a),len(b),'diff',n)
if __name__=='__main__':
    for v in('old','new'): t=time.time(); r,_=main(v); r.stop(); print(v,time.time()-t,flush=True)
    cmp('e')
