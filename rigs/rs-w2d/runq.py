import subprocess,sys
from concurrent.futures import ThreadPoolExecutor
J=[(s,m,v) for m in('fail','killafter','kill') for s in 'PCRSND' for v in('old','new')]
def go(j):
    s,m,v=j
    with open(f'sw.{s}.{m}.{v}','w') as f: subprocess.run(['python3','sweep.py',v,s,m],stdout=f,stderr=f)
with ThreadPoolExecutor(4) as e: list(e.map(go,J))
