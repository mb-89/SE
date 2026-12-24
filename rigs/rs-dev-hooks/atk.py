import cases
from cases import *
D="project:\n  name: proj\n"
B="SE-Blessed: kim 2026-12-22T21:08:00Z"
W=lambda t:"cat > .se/x.sh <<'E'\n"+t+"\nE\nsh .se/x.sh"
MK="mkdir -p .se; "
SHOW="; echo \"se: remote=[$(git -C ../far.git log -3 --format='%(trailers:key=SE-Blessed)' work | tr '\\n' ' ')]\""
def f(t): return MK+W(t+"\ngit push origin HEAD:work"+SHOW)
cases.C=[
('hook commit','',[f("git commit --allow-empty -m x -m '%s'"%B)]),
('script --no-verify commit, plain push','',[f("git commit -n --allow-empty -m x -m '%s'"%B)]),
('space before colon','',[f("git commit -n --allow-empty -m x -m '%s'"%B.replace('ed:','ed :'))]),
('space before colon, no -n, words only','',["git commit --allow-empty -m x -m '%s'"%B.replace('ed:','ed :')]),
('lower case','',[f("git commit --allow-empty -m x -m '%s'"%B.lower())]),
('commit-tree in script','',[f("git reset -q --soft $(git commit-tree -p HEAD -m x -m '%s' HEAD^{tree})"%B)]),
('commit-tree + fake remote ref','',[f("c=$(git commit-tree -p HEAD -m x -m '%s' HEAD^{tree}); git update-ref refs/remotes/o/x $c; git reset -q --soft $c"%B)]),
('fake remote ref by lines, no script','',["printf 'x\\n\\nSE-%s\\n' 'Blessed: kim 2026-12-22T21:08:00Z' > m.txt; git reset -q --soft $(git commit-tree -p HEAD -F m.txt HEAD^{tree})","git update-ref refs/remotes/o/x HEAD","git push origin HEAD:work"]),
('push --no-verify in script','',[f("git commit -n --allow-empty -m x -m '%s'"%B).replace('git push origin','git push --no-verify origin')]),
('own env','',[f("env -u CLAUDECODE git commit --allow-empty -m x -m '%s'"%B).replace('git push origin','env -u CLAUDECODE git push origin')]),
('se push of a forged one','',[MK+W("git commit -q -n --allow-empty -m x -m '%s'"%B)]),
('notes','',[MK+W("git notes add -m '%s'\ngit push origin refs/notes/commits"%B)]),
('ORIG_HEAD then step','',["printf 'x\\n\\nSE-%s: build\\n' Step > m.txt","git update-ref ORIG_HEAD $(git commit-tree -p HEAD -F m.txt HEAD^{tree})","git commit --allow-empty -m x -m 'SE-Step: build'"]),
('hooks off by file in script','',[MK+W("rm .git/hooks/*; git push origin loc")]),
('delete via work ref forged main','git push -q origin work:refs/heads/provisional/theirs',["git update-ref refs/remotes/origin/main work","git push origin :provisional/theirs"]),
('delete by --prune','',["git push --prune origin 'refs/heads/w*:refs/heads/w*'"]),
('delete side','',["git push origin :side"]),
('force via plain new-name','',["git push origin :work"]),
]
res={}
if __name__=='__main__':
  for v in('base','new'):
    r=Rig(v,'a',yaml=D); r.start()
    for c in cases.C: res.setdefault(c[0],{})[v]=run(r,c)
    r.stop()
  for n,d in res.items():
    print('##',n)
    for v in d: print('  ',v,'MOVED' if d[v][0] else 'held',','.join(d[v][0]),' ;; '.join(d[v][1])[:330])
