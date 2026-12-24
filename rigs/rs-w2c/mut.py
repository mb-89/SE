import random,os,subprocess,re,shutil
def files(d):
    return sorted(x for x in subprocess.run(['git','-C',d,'ls-files','-z','-c','-o','--exclude-standard'],stdout=subprocess.PIPE).stdout.decode().split('\0') if x and os.path.isfile(d+'/'+x))
PLANT={
 '.md':['See issue #123 and fix it. This is a very long sentence that goes on and on and on and on because nobody stopped the writer and so it has far more words than anybody wants to read.','[gone](nowhere.md) and [anchor](#no-such)','---\nid: REQ999\nkind: requirement\ntraces: NOPE1\n---','```\nopen block','| a | b |\n|---|\n| 1 |','- F1: a line','Refer to UC99 and Story 77.','\u201cquoted\u201d \u2014 dash; TODO','The the word was done by him.',' trailing  ','# Heading\n### Skipped','<!-- serves: UC2 -->','https://github.com/mb-89/SE/issues/12'],
 '.go':['// serves: NOPE9','// serves: UC2','// traces: C17.u1','import "net/http"','func init() { panic("x") }','var _ = exec.Command("git")','return cli.Refuse("nope.id", "x", "")','}{','// issue #55 says so','import "se/internal/hub"','func F() { os.WriteFile("x", nil, 0) }','return cli.Fail(errid.Nope, "x", "y")','fmt.Errorf("a: %v", err)','// Deprecated'],
 '.yaml':['code: [nowhere/]','- x: [','name: other','requires: [nope]','errors: [a.b.c]','blocks: ["os.Open"]','io: true','name: other','\tbad'],
 '.cue':['x: 1 & 2','#Foo: {','package other','a: string | *1'],
 '.json':['{"a":','{"a":1}',',,'],
 '.py':['# serves: NOPE1','import os,requests','def f(:'],
 '.toml':['a = ','[x]\na=1\na=2'],
}
def mutate(d,rnd,n,log):
    for _ in range(n):
        fs=files(d); f=rnd.choice(fs)
        # weight interesting files
        if rnd.random()<.45:
            c=[x for x in fs if re.search(r'(module\.yaml|modules\.yaml|se\.yaml|\.cue|contracts\.json|^(requirements|stories|use-cases|cuts|raid|cards)/|\.py|flow\.yaml|\.json|go\.mod)$|^(requirements|stories|use-cases|raid|cards)/',x)]
            f=rnd.choice(c or fs)
        p=d+'/'+f; ext=os.path.splitext(f)[1]
        k=rnd.choice(['plant']*5+['del','dup','cut','rename','copy','swap','rm','empty','crlf','bom','bin','big','newfile','sym','ids','ids']+([])+['ids'])
        log.append((k,f))
        try: b=open(p,'rb').read()
        except OSError: continue
        L=b.split(b'\n')
        i=rnd.randrange(len(L))
        w=lambda x: open(p,'wb').write(x)
        if os.path.islink(p): continue
        if k=='plant':
            t=rnd.choice(PLANT.get(ext,PLANT['.md'])).encode(); L[i:i]=[t]; w(b'\n'.join(L))
        elif k=='del': del L[i:i+rnd.randint(1,4)]; w(b'\n'.join(L))
        elif k=='dup': L[i:i]=L[i:i+3]; w(b'\n'.join(L))
        elif k=='cut': w(b[:rnd.randrange(len(b)+1)])
        elif k=='rename': 
            q=p.replace(ext,'_x'+ext) if ext else p+'x'
            if os.path.exists(q): continue
            os.rename(p,q)
        elif k=='copy': shutil.copy(p,os.path.dirname(p)+'/zz'+str(rnd.randrange(99))+ext)
        elif k=='swap':
            ws=re.findall(rb'[A-Za-z]{3,}\d*',b)
            if len(ws)>2: w(b.replace(rnd.choice(ws),rnd.choice(ws),3))
        elif k=='rm': os.remove(p)
        elif k=='empty': w(b'')
        elif k=='crlf': w(b.replace(b'\n',b'\r\n'))
        elif k=='bom': w(b'\xef\xbb\xbf'+b)
        elif k=='bin': w(b[:50]+bytes(rnd.randrange(256) for _ in range(30))+b[50:])
        elif k=='big': w(b+b'// a line of words that is here\n'*rnd.choice([100,900]))
        elif k=='newfile':
            e=rnd.choice(list(PLANT)+['.sh','.txt','.html']); open(os.path.dirname(p)+'/new%d%s'%(rnd.randrange(999),e),'w').write('\n'.join(rnd.choice(PLANT.get(e,PLANT['.md'])) for _ in range(4)))
        elif k=='sym':
            os.remove(p); os.symlink(rnd.choice(['nowhere','nowhere2','/etc/passwd']),p)
        elif k=='dir':
            os.remove(p); os.mkdir(p); open(p+'/in.md','w').write('# x\n')
        elif k=='ids':
            ids=re.findall(rb'\b[A-Z]{1,3}\d+(?:\.\d+)?',b)
            if ids: w(b.replace(rnd.choice(ids),rnd.choice([b'UC2',b'NOPE4',b'F22',rnd.choice(ids)])))
