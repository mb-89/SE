from w import *
def proj(v,files,tag):
    d=f'{S}/h-{v}{tag}/proj'; shutil.rmtree(os.path.dirname(d),ignore_errors=True); os.makedirs(d)
    for p,t in {'se.yaml':'project:\n  name: b\n','a.md':'# A\n',**files}.items():
        os.makedirs(os.path.dirname(d+'/'+p),exist_ok=True); open(d+'/'+p,'w').write(t)
    sh(v,'git init -q -b main .; git add -A; git commit -qm one',d)
    return d
cases={
 'plain20k':{'docs/x.md':'# X\n'+'// a line of words that is here\n'*20000},
 'item40k':{'stories/s1.md':'---\nid: S1\nkind: story\n---\n# X\n'+'// a line of words that is here\n'*40000},
 'plain40k':{'docs/x.md':'# X\n'+'// a line of words that is here\n'*40000},
 'para10k':{'docs/x.md':'# X\n'+'A line of words that ends here. See #12.\n\n'*10000},
 'table':{'docs/x.md':'# X\n\n| a | b |\n|---|---|\n'+'| R1 | words |\n'*20000},
 'go40k':{'x/x.go':'package x\n\n'+'// serves: S1\nfunc F() {}\n'*20000},
 'test10k':{'x/x_test.go':'package x\n\n'+''.join(f'// serves: S1\nfunc Test{i}(t *testing.T) {{\n\tx{i} := 1\n}}\n\n' for i in range(3000))},
}
for k,f in cases.items():
    if sys.argv[1:] and k not in sys.argv[1:]: continue
    for v in sys.argv[0:0] or 'on':
        d=proj(v,f,k); t=time.time(); o,c=se(v,'check --all',d,t=100); print(k,v,round(time.time()-t,1),c,o[:160].replace('\n',' / '),flush=True)
        shutil.rmtree(os.path.dirname(d))
