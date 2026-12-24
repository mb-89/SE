t=open('bj.py').read()
i=t.index("go('merged'"); j=t.index("go('odd name'"); k=t.index("go('saved reason'")
new="""ODD="a;touch${IFS}pwned"
open('/tmp/claude-0/s/696064399085/scratchpad/rs-dev-hooks/odd.sh','w').write("git checkout -q -b 'a;touch${IFS}pwned' main && echo t>t.txt && git add t.txt && git commit -qm theirs && git push -q origin 'a;touch${IFS}pwned' && git checkout -q work")
p=go('odd name','sh /tmp/claude-0/s/696064399085/scratchpad/rs-dev-hooks/odd.sh',["git push origin --delete 'a;touch${IFS}pwned'","git -c se.why=\\"old\\" push origin --delete 'a;touch${IFS}pwned'"])
"""
t=t[:i]+new+t[k:]
t=t.replace("r.sh(SE+'note list',p,agent=False)[0].strip()[-420:].replace('\\n',' / ')","r.sh('grep -rh \"An agent deleted\" .se | cut -c1-420',p,agent=False)[0].strip()")
open('bj2.py','w').write(t)
