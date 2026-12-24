import re,os,json,subprocess
from rig import *
REQ='''---
id: %s
template: requirement
title: The old road
kind: functional
status: review
statement: SE shall name the road
phases: ["6"]
facets:
  - verification: {methods: [test], pass: "Test: it does"}
why: It is so
traces: [UC1]
---
'''
def world(tag,**k):
    r=Rig('new',tag); 
    p=r.project(extra='mkdir -p docs/req'); 
    for i in range(1,9): open(f'{p}/docs/req/F{i}.md','w').write(REQ%f'F{i}')
    return r,p
def se(r,p,a,**k): return r.sh('"$HOME/.se/bin/se" '+a,p,**k)
def form(r,p,a):
    o,c=se(r,p,'form '+a); m=re.search(r'http://\S+/form/([0-9a-f]+)',o)
    return o,(m and m.group(0)),(m and m.group(1))
def node(js,t=90):
    open(S+'/x.js','w').write("const {chromium}=require('playwright');(async()=>{const b=await chromium.launch();try{"+js+"}catch(e){console.log('ERR',e.message)}await b.close()})()")
    q=subprocess.run(['node',S+'/x.js'],capture_output=True,text=True,timeout=t); return q.stdout+q.stderr
