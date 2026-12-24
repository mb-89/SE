import s1,s2,play,sys,os,glob
from rig import *
S=dict(s1.S); S.update({k:v for k,v in s2.S.items() if k!='silent'})
orig=Rig.__init__
def init(s,*a,**k): orig(s,*a,**k); s.env['GORACE']=f'log_path={os.getcwd()}/racelog halt_on_error=0 exitcode=0'
Rig.__init__=init; os.environ['TAG']='rc'
sel={k:S[k] for k in ('basics','small','push','brokense','rel_clean','sessions','githooks','news') if k in S}
o=play.run('race',sel,[])
for k in o: print(k,len(o[k]),'WARNING: DATA RACE' in o[k])
print(glob.glob('racelog*'))
