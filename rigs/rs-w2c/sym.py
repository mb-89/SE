from w import *
for v in 'on':
    d=f'{S}/h-{v}s/proj'; shutil.rmtree(os.path.dirname(d),ignore_errors=True); os.makedirs(d+'/docs')
    open(d+'/se.yaml','w').write('project:\n  name: b\n'); open(d+'/a.md','w').write('# A\n'); open(d+'/docs/b.md','w').write('# B [x](no.md)\n')
    sh(v,'git init -q -b main .; git add -A; git commit -qm one',d)
    print(v,'before',se(v,'check --all',d)[0][:200])
    os.remove(d+'/a.md'); os.symlink('docs',d+'/a.md'); time.sleep(1)
    print(v,'incr',se(v,'check --all',d)[0][:300])
    e=f'{S}/h-{v}s2'; shutil.rmtree(e,ignore_errors=True); os.makedirs(e); subprocess.run(['cp','-a',d,e+'/proj']); shutil.rmtree(e+'/proj/.se',ignore_errors=True)
    print(v,'fresh',se(v,'check --all',e+'/proj')[0][:300])
