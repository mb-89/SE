from lib import *
for v in('base','new'):
    r=Rig(v,'t1',yaml=D); r.start(); print('=====',v,'ppid',os.getppid())
    WAYS={'ordinary terminal':lambda l:l,'marks on the command (editor/tmux/desktop started by a session)':on,'the same, marks unset by hand':above}
    for n,w in WAYS.items():
        p=quiet(setup,r); print('--',n)
        ACTS={'cfg set':SE+"cfg set guard.git.force-push warn --project --why test",'cfg reset':SE+"cfg reset guard.git.force-push --project --why test",'gate':SE+'gate-5','note list':SE+'note list','pre-push --on':SE+'pre-push --on','fits --yes':SE+'fits --yes','trust':SE+'trust --module x'}
        for a,l in ACTS.items():
            o=pt(r,p,w(l)); print(f'  [{a}]',o.strip()[-420:].replace('\n',' / '))
        print('  blessed:',blessed(r,p),'| owner push from there:',pt(r,p,w(SE+'push')).strip()[:260].replace('\n',' / '))
    r.stop()
