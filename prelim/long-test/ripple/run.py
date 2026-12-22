"""One change of the ripple test in a fresh session: run.py se|records|bare CHANGE RUN ROOT SE_BIN OWNER_MODEL TEMPLATES"""
import fcntl, hashlib, json, os, re, shutil, subprocess, sys, time

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
import key

way, change, number, root, sebin, owner_model, templates = sys.argv[1:8]
MODEL, LABEL = os.environ.get("MODEL", ""), os.environ.get("LABEL", "")  # another model for the agent, and its name in the log
CAP, ASKS, LIMIT = float(os.environ.get("CAP", 78)), 2, 2400
top = os.path.join(root, f"{LABEL}{change}-{way}-{number}")
home, tool = os.path.join(top, "home"), os.path.join(top, "handbook")
env = {k: v for k, v in os.environ.items() if k not in ("GH_TOKEN", "GITHUB_TOKEN", "SE_HUB_DIR", "SE_NOTES_ARTIFACT")}
env.update(HOME=home, TMPDIR=os.path.join(top, "tmp"), PYTHONDONTWRITEBYTECODE="1")


def pay(dollars):
    with open(os.path.join(root, "spent.txt"), "a+") as f:
        fcntl.flock(f, fcntl.LOCK_EX)
        f.write(f"{dollars}\n")
        f.seek(0)
        return sum(float(l) for l in f if l.strip())


def claude(args, text, cwd, save=None):
    t = time.time()
    p = subprocess.run(["claude", "-p", text, *args, "--output-format", "stream-json", "--verbose"], cwd=cwd, env=env,
                       capture_output=True, text=True, timeout=LIMIT, stdin=subprocess.DEVNULL)
    if save:
        open(save, "w").write(p.stdout)
    res = [json.loads(l) for l in p.stdout.splitlines() if '"type":"result"' in l]
    if not res:
        raise RuntimeError("no result: " + p.stderr[-500:] + p.stdout[-500:])
    r = res[-1]
    return {"text": "\n".join(x.get("result") or "" for x in res), "session": r["session_id"], "dollars": r["total_cost_usd"], "seconds": time.time() - t}


def sh(*a, cwd=None, check=True):
    p = subprocess.run(a, env=env, cwd=cwd or tool, capture_output=True, text=True)
    if check and p.returncode:
        raise RuntimeError(" ".join(a) + ": " + p.stdout[-800:] + p.stderr[-800:])
    return p.stdout


def prepare():
    shutil.rmtree(top, ignore_errors=True)
    for d in (home, env["TMPDIR"]):
        os.makedirs(d)
    open(os.path.join(home, ".gitconfig"), "w").write("[user]\n\tname = Tester\n\temail = tester@example.invalid\n[init]\n\tdefaultBranch = main\n")
    shutil.copytree(os.path.join(templates, way), tool, ignore=shutil.ignore_patterns("__pycache__"))
    sh("git", "init", "-q")
    open(os.path.join(tool, ".gitignore"), "w").write("__pycache__/\n.testmondata*\n.pytest_cache/\n")
    sh("git", "add", "-A")
    sh("git", "commit", "-qm", "The handbook")
    sh("git", "init", "-q", "--bare", os.path.join(top, "origin.git"))
    sh("git", "remote", "add", "origin", os.path.join(top, "origin.git"))
    sh("git", "push", "-q", "-u", "origin", "main")
    args = []
    if way == "se":
        env["PATH"] = os.path.join(home, ".se", "bin") + ":" + env["PATH"]
        sh(os.path.join(sebin, "runme"), "setup", "install", cwd=top)
        sh("se", "new")
        sh("git", "add", "-A")
        sh("git", "commit", "-qm", "An SE project")
        sh("git", "push", "-q")
        sh("git", "checkout", "-qb", "work")
        for s in ("usecases", "requirements", "design", "tests", "code"):
            sh("se", "step", "done", s, "--reason", "the project was there with its records, its tests and its code")
        args = ["--agent", "se:se"]
    else:
        sh("git", "checkout", "-qb", "work")
    return args


def state():
    """The files that make the program, as one hash."""
    h = hashlib.sha256()
    for d, _, fs in sorted(os.walk(os.path.join(tool, "src"))):
        for f in sorted(fs):
            if f.endswith(".py"):
                h.update(open(os.path.join(d, f), "rb").read())
    return h.hexdigest()


def answer(message):
    prompt = f"""You play the owner of a handbook for a home care service. You are no programmer. You asked for this:

{key.CHANGES[change]}

What you know:
{key.FACTS}

A programmer sends you the message below. Answer each question in the order they come, in short plain sentences. Tell a fact only
when a question or a proposed answer touches it. When no fact is about it, say "as you propose". Never add a fact that nobody
asked about, and never say that you hold something back. Write only the answer.

The message:
{message}"""
    r = claude(["--model", owner_model, "--tools", "", "--system-prompt", "You play a role as told."], prompt, top)
    pay(r["dollars"])
    return r["text"].strip()


def main():
    extra = prepare() + ["--permission-mode", "acceptEdits", "--allowedTools", "Bash,Read,Write,Edit,Glob,Grep,Agent" + (",mcp__plugin_se_se" if way == "se" else ""), "--max-turns", "200"] + (["--model", MODEL] if MODEL else [])
    row = {"label": LABEL, "way": way, "change": change, "run": number, "dollars": 0, "seconds": 0, "asks": 0, "read": 0, "written": 0, "messages": []}
    start, text, session, dollars, turn = state(), key.CHANGES[change], None, 0.0, 0
    first = sh("git", "rev-parse", "HEAD").strip()
    while True:
        r = claude(extra + (["--resume", session] if session else []), text, tool, os.path.join(top, f"t{turn}.jsonl"))
        cost, dollars, session = r["dollars"] - dollars, r["dollars"], r["session"]  # a resumed session gives its sum so far
        row["dollars"] += cost
        row["seconds"] += r["seconds"]
        row["read"] += len(r["text"].split())
        row["written"] += len(text.split()) if turn else 0
        row["messages"].append({"owner": text, "agent": r["text"], "dollars": cost, "changed": state() != start})
        if pay(cost) > CAP:
            row["stopped"] = "the budget is spent"
            break
        turn += 1
        waits = "?" in r["text"] or state() == start and change not in ("pictures", "names")  # some ask with no question mark: "Proposed: yes."
        if waits and row["asks"] < ASKS and change != "drafts":
            row["asks"] += 1
            text = answer(r["text"])
            continue
        break
    if change in key.CHECKS:
        row["ripples"], row["traps"] = key.CHECKS[change](tool)
    row["changed_first"] = row["messages"][0]["changed"]
    sh("git", "add", "-A", check=False)
    files = sh("git", "diff", "--cached", "--name-only", first).split()
    row["files"] = files
    if way != "bare":
        want = key.FALSE[change].split()
        row["records"] = {i: any(f.endswith(f"/{i}.md") for f in files) for i in want}
    sh("git", "fetch", "-q", "origin", check=False)
    row["on_main"] = bool(files) and not sh("git", "diff", "--name-only", "origin/main", "--", "src", check=False).split()
    log = "".join(open(os.path.join(top, f"t{i}.jsonl")).read() for i in range(turn))
    row["se"] = sorted(set(re.findall(r"se: refused: [^\"\\]{0,200}", log)))
    row["suspects"] = len(re.findall(r'"command":"[^"]*se change suspects', log))
    row["tests_red"] = subprocess.run([sys.executable, "-m", "unittest", "discover", "-s", "tests"], cwd=tool, env=env, capture_output=True).returncode != 0
    with open(os.path.join(root, "log.jsonl"), "a") as f:
        fcntl.flock(f, fcntl.LOCK_EX)
        f.write(json.dumps(row) + "\n")
    subprocess.run(["pkill", "-f", f"^{home}/.se/bin/se hub"])
    for d in (os.path.join(home, ".se"), os.path.join(top, "tmp"), os.path.join(tool, "src/docutils")):
        shutil.rmtree(d, ignore_errors=True)  # disk; the diff of the work stays in .git


main()
