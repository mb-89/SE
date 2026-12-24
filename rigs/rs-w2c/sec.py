import sys
f=sys.argv[1]; names=set(sys.argv[2].split(','))
for b in open(f).read().split('===== ')[1:]:
    if b.split()[0] in names: print('=====',b,end='')
