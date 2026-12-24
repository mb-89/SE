import json
a,b=json.load(open('gt.json')); t=b['gate']; i=t.find('cat .se/issues'); print(t[i-900:i+7500])
