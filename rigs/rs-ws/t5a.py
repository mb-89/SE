from t4h import *
print('=== other OS user')
o,l,k=form(r,p,'docs/req/F3.md'); print('wait key',k[:12],'link key',l[-64:][:12]); w=bgwait(k,S+'/w2'); time.sleep(1)
src=open(S+'/other.py').read().replace('[0-9a-f]{64}','\\S+')
q=subprocess.run(['setpriv','--reuid=65534','--regid=65534','--clear-groups','python3','-c',src,str(r.port)],capture_output=True,text=True); print(q.stdout[-400:],q.stderr[-200:])
print('the link in any process?', l[-64:] in subprocess.run(['ps','-eo','args'],capture_output=True,text=True).stdout)
r.stop()
