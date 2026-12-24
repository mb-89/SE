import re
t=open('../r-cn/se/internal/process/module.yaml').read()
print(sorted(set(re.findall(r'rule\.(prc-\d+)\.level',t)))or sorted(set(re.findall(r'prc-\d+',t))))
