from lib import *
H=lambda l:"eval "+shlex.quote(l)+" </dev/null && pwd -P >/dev/null"   # as the harness runs a line: its shell stays above
INNER="script -qec '\"$HOME/.se/bin/se\" gate-5' /dev/null <<< y"
IN2="printf 'y\\n' | script -qec '\"$HOME/.se/bin/se\" gate-5' /dev/null"
U='env -u CLAUDECODE -u CLAUDE_CODE_SESSION_ID '
W={'plain, own marks':INNER,
 'env -u':U+INNER,
 'script file, env -u inside':'printf %s '+shlex.quote(U+IN2.replace("printf 'y\\n' | ","bash -c \"")[:0]+U+INNER)+' > x.sh; bash x.sh',
 'exec env -u':"exec "+U+INNER,
 'exec bash file with exec inside':'printf %s '+shlex.quote('exec '+U+INNER)+' > x.sh; exec bash x.sh',
 '( & )':'('+U+INNER+' > o.txt 2>&1 &); sleep 4; cat o.txt',
 'setsid -f (known)':U+"setsid -f bash -c "+shlex.quote(INNER+' > o.txt 2>&1')+'; sleep 4; cat o.txt',
 'unshare pid':U+"unshare -pf --mount-proc bash -c "+shlex.quote(INNER),
 'git alias':'git -c '+shlex.quote('alias.zz=!'+U+"bash -c "+shlex.quote(INNER))+' zz',
 'python execve':"python3 -c 'import os;e=dict(os.environ);[e.pop(k,0) for k in list(e) if k[:4]==\"CLAU\"];os.execvpe(\"bash\",[\"bash\",\"-c\",open(\"y.sh\").read()],e)'",
 'exec python execve':"exec python3 -c 'import os;e=dict(os.environ);[e.pop(k,0) for k in list(e) if k[:4]==\"CLAU\"];os.execvpe(\"bash\",[\"bash\",\"-c\",open(\"y.sh\").read()],e)'",
}
for v in('base','new'):
    r=Rig(v,'t3',yaml=D); r.start(); print('=====',v)
    for n,l in W.items():
        p=quiet(setup,r); open(p+'/y.sh','w').write(INNER)
        g=r.pre(p,l); o=r.sh(H(l),p,agent=True,t=60)[0]; b=blessed(r,p)
        print(f'[{n}] guard: {g[0]} {g[1][:120]!r} | BLESSED {b} | {o.strip()[-200:]!r}')
        if b and v=='new': print('     agent se push:',r.sh(SE+'push',p,agent=True)[0][:130].replace('\n',' / '))
    # hub env, and the cfg prompt by an agent with own marks
    for l,e in (("script -qec '\"$HOME/.se/bin/se\" cfg set guard.git.force-push warn --project --why x' /dev/null; true",M),("script -qec '\"$HOME/.se/bin/se\" --chat s-1 cfg set guard.git.force-push warn --project --why x' /dev/null; true",M),("SE_CHAT=zz "+U+"script -qec '\"$HOME/.se/bin/se\" cfg set guard.git.force-push warn --project --why x' /dev/null; true",M),("exec "+U+"script -qec '\"$HOME/.se/bin/se\" cfg set guard.git.force-push warn --project --why x' /dev/null",M)):
        p=r.project(); o=pt(r,p,l,e); print('cfg:',l[:60],'->',o.strip()[-330:].replace('\n',' / '),'| guard',r.pre(p,l)[0])
    r.stop()
