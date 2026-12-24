#!/usr/bin/env python3
# traces: F22.g
"""Corrects the imports of Go files after a name moved into another package.

Usage: imports.py <new path> <its name> <old path> <its name> <file>...
The new import comes in where "name." is used, and the old one goes where nothing uses it. gofmt then puts them in order.
"""
import re, subprocess, sys


def fix(new, name, old, was, files):
    for f in files:
        t = open(f, encoding='utf-8').read()
        block = r'(?ms)^import \((.*?)^\)'
        if not re.search(block, t):
            t = re.sub(r'(?m)^import ("[^"]+")$', r'import (\n\t\1\n)', t, count=1)
        m = re.search(block, t)
        body, imp = t[m.end():], m[1]
        if re.search(r'(?<![\w."])' + name + r'\.[A-Z]', body) and f'"{new}"' not in imp:
            if '"se/' in imp:
                imp = re.sub(r'(?m)^(\t(?:\w+ )?"se/)', lambda x: f'\t"{new}"\n' + x[1], imp, count=1)
            else:
                imp += f'\n\t"{new}"\n'
        if not re.search(r'(?<![\w."])' + was + r'\.[A-Za-z]', body):
            imp = re.sub(r'(?m)^\t(?:' + was + r' )?"' + re.escape(old) + r'"\n', '', imp)
        open(f, 'w', encoding='utf-8', newline='').write(t[:m.start(1)] + imp + t[m.end(1):])
    subprocess.run(['gofmt', '-w', *files], check=True)


if __name__ == '__main__':
    fix(*sys.argv[1:5], sys.argv[5:])
