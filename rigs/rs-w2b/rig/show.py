import json,sys
a,b=json.load(open('last.json'))
for k in sys.argv[2:] or b: print('######',k); print(b[k][:int(sys.argv[1])])
