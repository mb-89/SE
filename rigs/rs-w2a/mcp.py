from ev import *
import threading
def q(i,m,p=None,**k):
    d={'jsonrpc':'2.0','id':i,'method':m}; 
    if p is not None: d['params']=p
    d.update(k); return json.dumps(d).encode()
def call(i,n,a): return q(i,'tools/call',{'name':n,'arguments':a})
INIT=q(0,'initialize',{'protocolVersion':'2025-06-18','capabilities':{},'clientInfo':{'name':'x','version':'1'}})
RDY=b'{"jsonrpc":"2.0","method":"notifications/initialized"}'
L=[INIT,RDY,q(1,'ping'),q('s','ping',{}),q(2,'tools/list'),q(3,'nope'),b'{',b'[]',b'null',b'5',b'"x"',b'[{"jsonrpc":"2.0","id":1,"method":"ping"}]',b'{"id":4,"method":"ping"}',b'{"jsonrpc":"1.0","id":4,"method":"ping"}',b'{"jsonrpc":"2.0","id":null,"method":"ping"}',b'{"jsonrpc":"2.0","id":true,"method":"ping"}',b'{"jsonrpc":"2.0","id":[1],"result":{}}',b'{"jsonrpc":"2.0","id":5}',b'{"jsonrpc":"2.0","id":6,"method":7}',b'{"jsonrpc":"2.0","id":6,"method":null}',b'{"jsonrpc":"2.0","id":7,"result":{}}',b'{"id":7,"error":{}}',b'{"jsonrpc":"2.0","id":8,"method":"ping","params":[1]}',b'{"jsonrpc":"2.0","id":8,"method":"ping","params":null}',b'{"jsonrpc":"2.0","method":"ping","params":[1]}',b'{"jsonrpc":"2.0","method":5}',b'{"jsonrpc":"2.0","id":1.5,"method":"ping"}',b'{"jsonrpc":"2.0","id":1e400,"method":"ping"}',b'{"jsonrpc":"2.0","id": "a<b>\\u2028" ,"method":"ping"}',b'{"JSONRPC":"2.0","ID":9,"METHOD":"ping"}',b'{"jsonrpc":"2.0","id":9,"method":"ping"}\xff',b'\xef\xbb\xbf{"jsonrpc":"2.0","id":9,"method":"ping"}',b'   ',b'\t{"jsonrpc":"2.0","id":10,"method":"ping"} \r',b'{"jsonrpc":"2.0","id":10,"id":11,"method":"ping"}',
 q(12,'initialize'),q(13,'initialize',{'protocolVersion':'1999'}),q(14,'initialize',{'protocolVersion':5}),
 q(20,'tools/call'),q(21,'tools/call',{}),q(22,'tools/call',{'name':5}),q(23,'tools/call',{'name':'x'}),q(24,'tools/call',{'name':'se_next','arguments':[1]}),q(25,'tools/call',{'name':'se_next','arguments':None}),q(26,'tools/call',{'name':'se_next','_meta':{'progressToken':'t'}}),q(27,'tools/call',{'name':'se_next','_meta':{'progressToken':{}}}),
 call(30,'se_next',{}),call(31,'se_next',{'x':1}),call(32,'se_cfg_get',{'query':'process.size'}),call(33,'se_cfg_get',{'ke':'process.size'}),call(34,'se_cfg_get',{'query':5}),call(35,'se_cfg_get',{'query':'nokey'}),call(36,'se_cfg_get',{}),call(37,'se_cfg_get',{'query':'process.size','ke':'x'}),call(38,'se_cfg_set',{'key':'process.size','value':'small'}),call(39,'se_cfg_set',{'key':'process.size','value':'small','session':True}),call(40,'se_cfg_set',{'key':'process.size','value':'small','session':'yes'}),call(41,'se_note',{'text':'a <b>\n"c"'}),call(42,'se_note',{'text':''}),call(43,'se_note',{'text':None}),call(44,'se_help',{'words':'git.force-push'}),call(45,'se_help',{}),call(46,'se_help',{'words':'zzz'}),call(47,'se_id',{}),call(48,'se_id',{'kind':'story'}),call(49,'se_cockpit',{}),call(50,'se_doc_get',{'path':'doc.md'}),call(51,'se_doc_get',{'path':'none.md'}),call(52,'se_doc_create',{'template':'nope'}),call(53,'se_doc_patch',{'path':'doc.md','ops':[1]}),call(54,'se_doc_patch',{'path':'doc.md','ops':['x']}),call(55,'se_new',{}),call(56,'se_retro',{}),call(57,'se_push',{}),call(58,'se_release',{}),call(59,'se_cfg_get',{'query':'*'}),call(60,'se_cfg_get',{'query':'rule.*'}),call(61,'se_next',{'project':'zz'}),call(62,'se_doc_render',{'path':'doc.md'}),call(63,'SE_NEXT',{}),call(64,'se_cfg_get',{'query':'process.*'}),q(99,'ping')]
def run(r,cwd,lines,end=b'\n',tail=b''):
    e=dict(r.env,CLAUDECODE='1',CLAUDE_CODE_SESSION_ID='s-1')
    p=subprocess.run([r.se,'mcp'],cwd=cwd,env=e,input=end.join(lines)+end+tail,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=200)
    return p.returncode,p.stdout.decode(errors='replace').split('\n'),p.stderr.decode(errors='replace')
if __name__=='__main__':
    res={}
    for v in('old','new'):
        r=Rig(v,'m',yaml=Y); r.start(); p=r.project(); r.sh("printf -- '---\\nid: D\\n---\\nbody\\n' > doc.md; mkdir ../plain",p,agent=False); r.pre(p,'git status'); time.sleep(3)
        o=[]
        def a(n,x): o.append((n,x[0],[norm(l,r) for l in x[1]],norm(x[2],r)))
        a('all',run(r,p,L)); a('up',run(r,os.path.dirname(p),L)); a('plain',run(r,os.path.dirname(p)+'/plain',L)); a('crlf',run(r,p,[INIT,RDY,q(1,'ping')],b'\r\n'))
        a('half',run(r,p,[INIT,RDY],tail=q(1,'ping'))); a('half2',run(r,p,[INIT,RDY],tail=q(1,'ping')[:-3])); a('empty',run(r,p,[])); a('onlynl',run(r,p,[b'']*50))
        big=lambda i,n:q(i,'ping',{'x':'x'*n})
        for n in(65400,65536,4096,1<<20,(16<<20)-200): a(f'big {n}',run(r,p,[INIT,RDY,big(1,n),q(2,'ping')]))
        B=len(big(1,0))
        for n in(-1,0): a(f'max{n}',run(r,p,[INIT,RDY,big(1,(16<<20)-B+n),q(2,'ping')]))
        for n in(1,2,1<<20): a(f'over{n}',run(r,p,[INIT,RDY,big(1,(16<<20)-B+n),q(2,'ping')]))
        a('over space',run(r,p,[INIT,RDY,b' '*(17<<20)+q(1,'ping'),q(2,'ping')])); a('over notif',run(r,p,[INIT,RDY,b'{"jsonrpc":"2.0","method":"notifications/x","params":{"x":"'+b'x'*(17<<20)+b'"}}',q(2,'ping')])); a('over last half',run(r,p,[INIT,RDY],tail=b'{"x":"'+b'x'*(17<<20)))
        res[v]=o; r.stop()
    n=0
    for (x,c,i,s),(y,d,j,t) in zip(res['old'],res['new']):
        print('--',x,c,d,len(i),len(j),'STDERR' if s!=t else '',(s[:300],t[:300]) if s!=t else '')
        for k in range(max(len(i),len(j))):
            u,w=(z[k] if k<len(z) else None for z in(i,j))
            if u!=w: print('   ',k,'\n      OLD',str(u)[:500],'\n      NEW',str(w)[:500])
    print('sample'); [print('  ',l[:260]) for l in res['new'][0][2]]
