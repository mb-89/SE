import json,glob,collections
f=[x for x in glob.glob('.se/results/*.json') if 'd4c118' in x][0]; j=json.load(open(f))
print(collections.Counter(t['result'] for t in j['tests'])); print([t['id'].split('internal/')[1] for t in j['tests'] if t['result']=='fail'])
print(collections.Counter(t['id'].split('internal/')[1].rsplit('/',1)[0] for t in j['tests']))
