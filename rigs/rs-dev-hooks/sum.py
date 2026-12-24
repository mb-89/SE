import sys
t=open(sys.argv[1]).read().split('\n## ')
for c in t:
    L=c.split('\n'); b=[l for l in L if l.startswith('   base')]; n=[l for l in L if l.startswith('   new')]
    if n and 'far:' in n[0]: print(L[0],'|',b[0].strip(),'|',n[0].strip())
