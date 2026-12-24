import sys
f,a,b=sys.argv[1:4]; b=b.replace('\\&','&'); s=open(f).read(); assert s.count(a)==1,(s.count(a),a); open(f,'w').write(s.replace(a,b))
