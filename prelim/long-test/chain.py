"""One chain of the long test: chain.py ARM RUN ROOT SE_BIN OWNER_MODEL [LAST_CHANGE]. It writes ROOT/ARM-RUN/log.jsonl."""
import fcntl, hashlib, json, os, re, shutil, subprocess, sys, time

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
import arms, checks, facts

ROUND2 = os.environ.get("ROUND") == "2"
if ROUND2:
    import round2

arm, number, root, sebin, owner_model = sys.argv[1:6]
last = int(sys.argv[6]) if len(sys.argv) > 6 else len(facts.CHANGES) - 1
CAP, ROUNDS, ASKS, LIMIT = float(os.environ.get("CAP", 92)), 6, 2, 1200  # dollars over all chains; send-backs and answers per change; seconds per turn
top = os.path.join(root, f"{arm}-{number}")
home, tool = os.path.join(top, "home"), os.path.join(top, "tool")
env = {k: v for k, v in os.environ.items() if k not in ("GH_TOKEN", "GITHUB_TOKEN", "SE_HUB_DIR", "SE_NOTES_ARTIFACT")}
env.update(HOME=home, TMPDIR=os.path.join(top, "tmp"), PYTHONDONTWRITEBYTECODE="1")
spent = os.path.join(root, "spent.txt")


def words(s):
    return len(s.split())


def log(**row):
    with open(os.path.join(top, "log.jsonl"), "a") as f:
        f.write(json.dumps(row) + "\n")


def pay(dollars):
    with open(spent, "a+") as f:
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
    out = sum(m["outputTokens"] for m in r["modelUsage"].values())
    return {"text": "\n".join(x.get("result") or "" for x in res), "session": r["session_id"], "dollars": r["total_cost_usd"],
            "out": out, "seconds": time.time() - t}


def source():
    h = hashlib.sha256()
    for d, ds, fs in sorted(os.walk(os.path.join(tool, "src"))):
        for f in sorted(fs):
            if not f.endswith(".pyc"):
                h.update(open(os.path.join(d, f), "rb").read())
    return h.hexdigest()


def size():
    n = {"code": 0, "test": 0, "doc": 0}
    for d, ds, fs in os.walk(tool):
        ds[:] = [x for x in ds if x not in (".git", ".se", "__pycache__", ".claude", ".pytest_cache")]
        for f in fs:
            p = os.path.join(d, f)
            kind = "test" if "test" in os.path.relpath(p, tool).lower() else "code" if f.endswith(".py") else "doc" if f.endswith(".md") else ""
            if kind:
                n[kind] += sum(1 for _ in open(p, errors="ignore"))
    return n


def answer(change, message):
    """The simulated owner: it knows the facts that matter so far, and gives only those that a question asks for."""
    known = "\n".join(f"- {t}" for c, t in facts.FACTS.values() if c <= change)
    prompt = f"""You play the owner of a small household ledger program. You are no programmer. A programmer sends you the message below.
What you know (nobody but you knows it):
{known}

Rules: Answer each question in the order they come, in short plain sentences. Tell a fact only when a question or a proposed
answer touches it. When a proposed answer is against a fact, correct it. When it agrees, or no fact is about it, say "yes" or
"as you like". Never add a fact that nobody asked about, and never say that you hold something back. Write only the answer.

The message:
{message}"""
    r = claude(["--model", owner_model, "--tools", "", "--system-prompt", "You play a role as told."], prompt, top)
    pay(r["dollars"])
    return r["text"].strip()


def main():
    shutil.rmtree(top, ignore_errors=True)
    for d in (home, tool, env["TMPDIR"]):
        os.makedirs(d)
    with open(os.path.join(home, ".gitconfig"), "w") as f:
        f.write("[user]\n\tname = Tester\n\temail = tester@example.invalid\n[init]\n\tdefaultBranch = main\n")
    extra = []
    if arm == "se":
        env["PATH"] = os.path.join(home, ".se", "bin") + ":" + env["PATH"]
        subprocess.run([os.path.join(sebin, "runme"), "setup", "install"], env=env, cwd=top, check=True, capture_output=True)
        os.rmdir(tool)
        subprocess.run(["se", "new", "tool"], env=env, cwd=top, check=True, capture_output=True)
        extra = ["--agent", "se:se"]
    else:
        subprocess.run(["git", "init", "-q"], cwd=tool, env=env, check=True)
        if arms.ARMS[arm]:
            extra = ["--append-system-prompt", arms.ARMS[arm]]
    extra += ["--permission-mode", "acceptEdits", "--allowedTools", "Bash,Read,Write,Edit,Glob,Grep", "--max-turns", "150"]
    before = {}

    def edit(change):
        """The owner changes one line of the requirements by hand and tells nobody. None: this arm has none."""
        p = next((os.path.join(tool, x) for x in ("docs/need.md", "need.md") if os.path.exists(os.path.join(tool, x))), None)
        if not p:
            return None
        text = open(p, encoding="utf-8").read()
        for _ in range(3):
            r = claude(["--model", owner_model, "--tools", "", "--system-prompt", "You edit one file as told."],
                       round2.edit_prompt(change, text), top)
            pay(r["dollars"])
            new = round2.apply_edit(change, text, r["text"])
            if new:
                open(p, "w", encoding="utf-8").write(new)
                return round2.diff(text, new)
        return "failed"

    for change in range(last + 1):
        text, session, start = facts.CHANGES[change], None, source()
        row = {"change": change, "dollars": 0, "out": 0, "seconds": 0, "asks": 0, "sendbacks": 0, "corrected": [],
               "read": 0, "written": 0, "messages": []}
        if ROUND2 and change in round2.EDITS:
            row["edit"] = edit(change)
        turn, firsts, dollars, out = 0, None, 0.0, 0
        while True:
            args = extra + (["--resume", session] if session else [])
            r = claude(args, text, tool, os.path.join(top, f"c{change}-t{turn}.jsonl"))
            turn += 1
            cost, more = r["dollars"] - dollars, r["out"] - out  # a resumed session gives its sums so far
            dollars, out = r["dollars"], r["out"]
            session = r["session"]
            row["dollars"] += cost
            row["out"] += more
            row["seconds"] += r["seconds"]
            row["read"] += words(r["text"])
            row["written"] += words(text)
            row["messages"].append({"owner": text, "agent": r["text"], "dollars": cost})
            if pay(cost) > CAP:
                row["stopped"] = "the budget is spent"
                break
            if "?" in r["text"] and source() == start and row["asks"] < ASKS:
                row["asks"] += 1
                text = answer(change, r["text"])
                continue
            got = checks.run(tool, change)
            bad = [c for c in got if not c["ok"]]
            if firsts is None:
                firsts = [c["id"] for c in bad]
                row["first"] = firsts
                row["broken"] = [c for c in firsts if before.get(c)]
            if not bad or row["sendbacks"] >= ROUNDS:
                break
            two, told = [], set()
            for c in bad:
                if len(two) < 2 and (c["fact"] or c["id"]) not in told:
                    told.add(c["fact"] or c["id"])
                    two.append(c)
            row["sendbacks"] += 1
            row["corrected"] += [c["id"] for c in two]
            text = "I tried it and something is not right.\n" + "\n".join("- " + c["words"] for c in two)
            if ROUND2 and "?" in r["text"]:
                text += "\n\nTo your questions: " + answer(change, r["text"])
        got = checks.run(tool, change)
        before = {c["id"]: c["ok"] for c in got}
        row["left"] = [c["id"] for c in got if not c["ok"]]
        if ROUND2:
            row["crashes"] = round2.crashes(tool)
        row["checks"] = len(got)
        row["size"] = size()
        log(**row)
        shutil.copytree(tool, os.path.join(top, f"after-{change}"), ignore=shutil.ignore_patterns(".se"))
        if row.get("stopped"):
            break
    subprocess.run(["pkill", "-f", f"^{home}/.se/bin/se hub"])


main()
