import sys
for p in sys.argv[1:]:
    t=open(p).read()
    a=t.index("    for b in repo.get('heads', {}):\n"); b=t.index("    json.dump(hub, open(hf, 'w'))\n")
    t=t[:a]+'''    heads, commits = repo.setdefault('heads', {}), repo.setdefault('commits', {})
    def real(sha): # a commit that GitHub made, as one of git
        if sha not in commits or not re.fullmatch(r'c\\d+', sha): return git('rev-parse', 'refs/heads/main').strip() if re.fullmatch(r'c\\d+', sha) else sha
        up = real(commits[sha]['parents'][0])
        who = ['-c', 'user.name=flow', '-c', 'user.email=flow@example.com']
        return git(*who, 'commit-tree', up + '^{tree}', '-p', up, '-m', commits[sha]['message']).strip()
    for b in list(heads):
        if b == 'main': continue
        if b not in here or re.fullmatch(r'c\\d+', heads[b]) and git('rev-parse', 'refs/heads/' + b).strip() == git('rev-parse', 'refs/heads/main').strip(): git('update-ref', 'refs/heads/' + b, real(heads[b]))
    here = git('for-each-ref', '--format=%(refname:short)', 'refs/heads').split()
    for b in here:
        if b == 'main': continue
        heads[b] = git('rev-parse', 'refs/heads/' + b).strip()
        for l in git('log', '--format=%H%x1f%P%x1f%B%x1e', 'main..' + b).split('\\x1e'):
            f = l.strip('\\n').split('\\x1f')
            if len(f) == 3: commits[f[0]] = {'message': f[2], 'parents': f[1].split()}
    repo['pushed'] = {b: git('diff', '--name-only', 'main...' + b).split() for b in here if b != 'main'}
'''+t[b:]
    open(p+'.new','w').write(t)
    import os; os.replace(p+'.new',p)
