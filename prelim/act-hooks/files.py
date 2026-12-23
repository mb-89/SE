# serves: F26
"""files.py: the acts on se.yaml and .se in all forms of bash: which change the file of the project in fact (a copy of cell.py's world, by the
places that oracle.py kept), and whether the line names it. And real lines: how often a line names one of them at all."""
import collections, json, os, posixpath, re
rows = json.load(open('out/forms.7a3a7b1f1.2ec42aecc.json'))
rows = [r for r in rows if r['group'] not in ('open at both', 'hint')]
named = lambda l: re.search(r'se\.yaml|\.se(?![\w-])', l, re.I)
c = collections.Counter(); left = []
for r in rows:
    k = r['want'].get('settings.files')
    if k is None: continue
    fact = bool(k)
    said = bool(named(r['line']))
    c['lines'] += 1; c['must'] += fact; c['caught: changed and named'] += fact and said; c['changed, not named'] += fact and not said
    c['refused with no cause'] += (not fact) and False
    if fact and not said: left.append(r['line'])
print(dict(c)); print(left[:10])
b = [r for r in json.load(open('out/forms.7a3a7b1f1.2ec42aecc.json')) if r['group'] == 'open at both' and r['want'].get('settings.files')]
print('open at both readers, on files:', len(b), 'named in the line:', sum(bool(named(r['line'])) for r in b))
