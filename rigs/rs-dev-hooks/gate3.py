src=open('gate2.py').read(); exec(src[:src.index("p=q(); forge(p); print('1")].replace("'g2'","'g3'"))
p=q(); tty(r,p,['gate-5'],dict(r.env)); a=r.sh('git rev-parse HEAD',p)[0]; time.sleep(1.2); print(r.sh('git commit -q -n --amend --allow-empty --no-edit',p)); b=r.sh('git rev-parse HEAD',p)[0]; print('ID changed',a!=b,'| amended:',push(p))
r.stop()
