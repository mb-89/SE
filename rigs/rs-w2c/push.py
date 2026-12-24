from w import *
for v in 'on':
    d=f'{S}/h-{v}p/proj'; shutil.rmtree(os.path.dirname(d),ignore_errors=True); os.makedirs(d)
    open(d+'/se.yaml','w').write('project:\n  name: b\n'); open(d+'/a.md','w').write('# A\n')
    sh(v,'git init -q --bare ../far.git; git init -q -b main .; git add -A; git commit -qm one; git remote add origin ../far.git; git push -q -u origin main; git remote set-head origin main; git checkout -qb work',d)
    open(d+'/b.md','w').write('\ufeff# B\n'); sh(v,'git add -A; git commit -qm two --no-verify',d)
    g=lambda x: ' '.join(w for w in se(v,'check --all',x)[0].split('\n') if 'chk-108' in w)[:60]
    print(v,'before push:',g(d)); print(sh(v,'git push -q --no-verify origin HEAD:main; git status -sb | head -1',d)[0].strip())
    time.sleep(3); print(v,'after push :',g(d)); print(v,'one file   :',se(v,'check b.md',d)[0][:90].replace('\n',' '))
    e=d+'2'; subprocess.run(['cp','-a',d,e]); shutil.rmtree(e+'/.se',ignore_errors=True); print(v,'fresh copy :',g(e))
    sh(v,'git commit -q --allow-empty -m three --no-verify',d); time.sleep(2); print(v,'next commit:',g(d))
