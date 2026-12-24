s=open('ev2.py').read()
s=s.replace("RULES=[","Y+='components:\\n  se:\\n    config:\\n      process:\\n'+''.join(f'        rule.prc-{i:03}.level: {{value: warning, why: a test}}\\n' for i in range(16,39))\nRULES=[")
import re
s=s.replace("""    for u in RULES: o+=r.sh(f'"$HOME/.se/bin/se" cfg set rule.{u}.level warning --project --why test',p,agent=False)[0]\n""","")
open('ev2.py','w').write(s)
