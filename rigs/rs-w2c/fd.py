import sys,re,os,difflib
S=os.path.dirname(os.path.abspath(__file__))
def load(root,sub):
    out={}
    for d,_,fs in os.walk(f'{S}/{root}/se/internal/{sub}'):
        if 'testdata' in d: continue
        for f in fs:
            if not f.endswith('.go') or f.endswith('_test.go')!=TESTS: continue
            L=open(os.path.join(d,f)).read().split('\n'); i=0
            while i<len(L):
                m=re.match(r'func (?:\((\w+ )?\*?([\w.\[\]]+)\) )?(\w+)',L[i])
                if m:
                    j=i
                    if not L[i].rstrip().endswith('}') or L[i].count('{')>L[i].count('}'):
                        while L[j]!='}': j+=1
                    name=m.group(3)
                    out.setdefault(name.lower(),[]).append((os.path.relpath(os.path.join(d,f),f'{S}/{root}/se/internal'),L[i:j+1])); i=j
                i+=1
    return out
PK=r'\b(trace|store|worktree|looks|itemlist|takes|say|prose|keep|port|sio|idform|vc|where|talk|chatwords|owns|quote|wiring|openpoint|fake|state|files|statedir|localdoor|harness|io)\.'
def norm(L):
    r=[]
    for l in L:
        l=re.sub(r'(^|\s)//.*','',l); l=re.sub(PK,'',l); l=re.sub(r'\s+',' ',l).strip().lower()
        if l: r.append(l)
    return r
TESTS='-t' in sys.argv; subs=[a for a in sys.argv[1:] if a!='-t']
o,n={}, {}
for s in subs:
    for k,v in load('old',s).items(): o.setdefault(k,[]).extend(v)
    for k,v in load('new',s).items(): n.setdefault(k,[]).extend(v)
same=0
for k in sorted(set(o)|set(n)):
    A=[x for x in o.get(k,[])]; B=[x for x in n.get(k,[])]
    for a in list(A):
        for b in B:
            if norm(a[1])==norm(b[1]): A.remove(a);B.remove(b);same+=1;break
    if not A and not B: continue
    print('=====',k,[a[0] for a in A],'->',[b[0] for b in B])
    if len(A)==len(B)==1:
        for l in list(difflib.unified_diff(norm(A[0][1]),norm(B[0][1]),lineterm='',n=0))[2:]:
            if not l.startswith('@@'): print(l)
    else:
        for t,X in(('-',A),('+',B)):
            for x in X:
                for l in x[1]: print(t,l)
print('same',same)
