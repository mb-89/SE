from ev import *
r=Rig('new','c'); r.start(); p=r.project(yaml=Y); 
print(r.sh('"$HOME/.se/bin/se" cfg get "rule.*"|grep prc; "$HOME/.se/bin/se" cfg get "guard.*"',p,agent=False)[0]); r.stop()
