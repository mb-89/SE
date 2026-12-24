import json,glob,collections,os
f=max(glob.glob('.se/results/*.json'),key=os.path.getmtime); j=json.load(open(f)); print(f)
c=collections.Counter((t['id'].split('se/',1)[1].rsplit('/',1)[0],t['result']) for t in j['tests']); print(c)
