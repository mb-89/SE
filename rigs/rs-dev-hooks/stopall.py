from rig import *
for d in os.listdir(S):
    if d.endswith(('-new', '-base', '-trial')):
        r = Rig.__new__(Rig)
        r.d = S + '/' + d
        r.stop()
