t=open('bj4.py').read().replace('echo 2>>t.txt','echo more >> t.txt')
i=t.index("step('odd name'"); j=t.index("step('pull request of an older")
open('bj5.py','w').write(t[:i]+t[j:])
