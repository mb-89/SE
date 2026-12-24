s=open('t8.py').read()
s=s.replace("    r.sh('git add -A; git commit -qm t'","    import hashlib; h=hashlib.sha256(open(p+'/tools/greeter.html','rb').read()).hexdigest(); open(p+'/se.yaml','a').write(f'components:\\n  greeter: {{source: tools/greeter.html, version: 1.2.0, sha256: {h}}}\\n')\n    r.sh('git add -A; git commit -qm t'")
s=s.replace("q.stdin.close(); q.wait(10)","q.stdin.close(); q.wait(10); print(r.sh(SE+'tool greeter fail',p,agent=False,env=A)[0][-200:])")
open('t8.py','w').write(s)
