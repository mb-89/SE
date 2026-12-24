import json,sys,collections
a=json.load(open(sys.argv[1])); print(collections.Counter('deny' if '"deny"' in i else 'block' if '"block"' in i else 'nochk' if 'not check' in i else 'ERR' if i[:3]=='ERR' else '{}' if i=='{}' else 'ctx' for n,i in a))
for n,i in a:
    if len(sys.argv)>2: print(n[:120].replace('/tmp/claude-0/s/696064399085/scratchpad/rs-w2a/',''),'=>',i[:230])
