"""How often does a commit change the code a function rests on? The whole package against the modules it reaches by import."""
import ast, subprocess, sys
repo, count = sys.argv[1], int(sys.argv[2])
git = lambda *a: subprocess.run(["git", "-C", repo, *a], capture_output=True, text=True, check=True).stdout
names = [p for p in git("ls-tree", "-r", "--name-only", "HEAD", "src/obs").splitlines() if p.endswith(".py")]
short = {p[8:-3].replace("/", "."): p for p in names}
direct = {}
for name, path in short.items():
    found = set()
    for node in ast.walk(ast.parse(git("show", f"HEAD:{path}"))):
        if isinstance(node, ast.ImportFrom) and node.module and node.module.split(".")[0] == "obs":
            found |= {node.module[4:]} if node.module != "obs" else {a.name for a in node.names}
        elif isinstance(node, ast.Import):
            found |= {a.name[4:] for a in node.names if a.name.startswith("obs.")}
    direct[name] = found & set(short)
def reach(name, seen):
    if name not in seen:
        seen.add(name)
        for other in direct[name]: reach(other, seen)
    return seen
commits = git("log", "--no-merges", f"-{count}", "--format=%H").split()
changed = [set(git("show", "--name-only", "--format=", c).split()) for c in commits]
print(len(commits), "commits; src/obs changed in", sum(any(p.startswith("src/obs/") for p in c) for c in changed))
for name in sys.argv[3:]:
    closure = {short[m] for m in reach(name, set())}
    print(f"{name}: reaches {len(closure)} of {len(short)} modules; changed in", sum(bool(c & closure) for c in changed), sorted(m[8:-3] for m in closure))
