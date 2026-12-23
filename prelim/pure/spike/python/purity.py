"""How much of a Python package touches the outside world, counted from Git, without running it.

    python3 -I purity.py <repository> <package folder> <doors, by comma> <revision>...

For each revision: the functions, those marked @pure, and the share of lines in functions that touch the outside
themselves (a file, a process, the network, the clock, the environment, random) though their module is no door. A mark
changes nothing in that share: the last share, "of it marked", says which part of it carries @pure, whose check allows only
the package's own files. A function is named by its place; a call counts by its name, so `path.exists()` counts and a
wrapper of it in a door does not. --list gives the functions with their causes. One git process per revision.
"""
import ast, io, subprocess, sys, tarfile, time

METHODS = {"read_text", "read_bytes", "write_text", "write_bytes", "open", "exists", "is_file", "is_dir", "is_symlink", "stat", "lstat", "glob",
           "rglob", "iterdir", "mkdir", "unlink", "rmdir", "touch", "resolve", "samefile", "rename", "readlink", "symlink_to", "cwd", "home", "expanduser"}
MODULES = {"subprocess", "shutil", "socket", "urllib", "http", "tempfile", "random", "secrets", "time", "webbrowser", "threading", "ctypes"}
OS = {"environ", "getenv", "getcwd", "replace", "remove", "rename", "stat", "walk", "listdir", "scandir", "makedirs", "urandom", "getpid", "kill", "chmod", "access"}
NOW = {("datetime", "now"), ("date", "today"), ("datetime", "today"), ("datetime", "utcnow")}
OUT = {"print", "input", "open"}


def imports(tree):
    """The outside modules a file imports whole, and its own names for what it takes out of one: `from time import time`."""
    whole = {a.name.split(".")[0] for n in ast.walk(tree) if isinstance(n, ast.Import) for a in n.names}
    parts = {a.asname or a.name: f"{n.module}.{a.name}" for n in ast.walk(tree) if isinstance(n, ast.ImportFrom) and n.module
             for a in n.names if n.module.split(".")[0] in MODULES and n.module != "urllib.parse" or n.module == "os" and a.name in OS}
    parts |= {a.asname: a.name for n in ast.walk(tree) if isinstance(n, ast.Import) for a in n.names if a.asname and a.name in MODULES}
    return whole, parts


def causes(node, imported):
    imported, parts = imported
    for n in ast.walk(node):
        if isinstance(n, ast.Name) and n.id in parts and isinstance(n.ctx, ast.Load): yield parts[n.id]
        elif isinstance(n, ast.Call) and isinstance(n.func, ast.Name) and n.func.id in OUT: yield n.func.id
        elif isinstance(n, ast.Attribute):
            base = n.value.id if isinstance(n.value, ast.Name) else n.value.attr if isinstance(n.value, ast.Attribute) else ""
            if base in MODULES & imported or base == "os" and n.attr in OS or (base, n.attr) in NOW or base == "sys" and n.attr in ("stdin", "stdout", "stderr", "argv"): yield f"{base}.{n.attr}"
            elif n.attr in METHODS and base not in ("re", "sympy", "self"): yield "." + n.attr
        elif isinstance(n, (ast.Global, ast.Nonlocal)) and isinstance(n, ast.Global): yield "global"


def functions(tree):
    stack = [(tree, "")]
    while stack:
        node, name = stack.pop()
        for child in ast.iter_child_nodes(node):
            if isinstance(child, (ast.FunctionDef, ast.AsyncFunctionDef)): yield name + child.name, child  # with its inner functions
            elif isinstance(child, ast.ClassDef): stack.append((child, name + child.name + "."))
            elif isinstance(child, (ast.If, ast.Try)): stack.append((child, name))


def count(repository, package, doors, revision, listing):
    data = subprocess.run(["git", "-C", repository, "archive", "--format=tar", revision, package], capture_output=True, check=True).stdout
    sums = dict.fromkeys(("functions", "lines", "pure", "kept", "touching", "touching_lines", "marked_lines"), 0)
    with tarfile.open(fileobj=io.BytesIO(data)) as tar:
        for member in tar:
            if not member.name.endswith(".py"): continue
            module = member.name.rsplit("/", 1)[1][:-3]
            tree = ast.parse(tar.extractfile(member).read())
            imported = imports(tree)
            for name, node in functions(tree):
                lines = node.end_lineno - node.lineno + 1
                sums["functions"] += 1; sums["lines"] += lines
                marks = [ast.unparse(d) for d in node.decorator_list]
                marked = any(m == "pure" or m.startswith("pure(") for m in marks)
                sums["pure"] += marked; sums["kept"] += any("keep=" in m or m in ("cache", "functools.cache") for m in marks)
                found = sorted(set(causes(node, imported)))
                if found and module not in doors:
                    sums["touching"] += 1; sums["touching_lines"] += lines; sums["marked_lines"] += lines * marked
                    if listing: print(f"{lines:4} {module}.{name}: {', '.join(found)}{'  @pure' if marked else ''}")
    return sums


if __name__ == "__main__":
    arguments = [a for a in sys.argv[1:] if a != "--list"]
    repository, package, doors, *revisions = arguments
    print(f"{'revision':12}{'functions':>10}{'lines':>8}{'@pure':>7}{'kept':>6}{'touch the outside':>19}{'share of lines':>16}{'of it marked':>14}{'s':>6}")
    for revision in revisions:
        start = time.perf_counter()
        s = count(repository, package, set(doors.split(",")), revision, "--list" in sys.argv)
        print(f"{revision[:10]:12}{s['functions']:10}{s['lines']:8}{s['pure']:7}{s['kept']:6}{s['touching']:19}{s['touching_lines'] / s['lines']:16.1%}{s['marked_lines'] / s['lines']:14.1%}{time.perf_counter() - start:7.2f}")
