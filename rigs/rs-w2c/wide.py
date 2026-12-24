from w import *
import resource
def cpu():
    r=0
    for d in glob.glob('/proc/[0-9]*'):
        try: x=os.readlink(d+'/exe'); f=open(d+'/stat').read().rsplit(')',1)[1].split()
        except OSError: continue
        if x.startswith((S+'/bo/',S+'/bn/')): r+=(int(f[11])+int(f[12])+int(f[13])+int(f[14]))/100
    c=resource.getrusage(resource.RUSAGE_CHILDREN); return r+c.ru_utime+c.ru_stime
b=subprocess.run(['git','-C','/home/user/SE','rev-parse','3d80a9f4f'],stdout=subprocess.PIPE).stdout.decode().strip()
for v in 'on':
    d=f'{S}/t-w{v}/proj'; clone(d,'2230ccba4')
    print(subprocess.run(f'git checkout -q -b work; git branch -f main {b}; git diff --name-only main | wc -l',shell=True,cwd=d,stdout=subprocess.PIPE).stdout)
    p=glob.glob(d+'/use-cases/UC0*.md')
    for f in p: 
        t=open(f).read(); open(f,'w').write(t.replace(' the ',' this one ',9))
    for q in('check --trace','check --trace','check --all'):
        a=cpu(); t=time.time(); o=se(v,q,d,t=170)[0]; print(v,q,'wall',round(time.time()-t,1),'cpu',round(cpu()-a,1),o[:110].replace('\n',' / '),flush=True)
