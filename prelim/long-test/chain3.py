"""One chain of round 3: chain3.py B|C ARM RUN ROOT SE_BIN OWNER_MODEL [SDIST]. B is the ledger, C the large project."""
import difflib, fcntl, hashlib, json, os, shutil, subprocess, sys, time

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path[:0] = [HERE, os.path.join(HERE, "big")]
part, arm, number, root, sebin, owner_model = sys.argv[1:7]
import arms, round3  # round3 loads round2, which makes the text of the method neutral
if part == "B":
    import facts, round2
    CHANGES, run_checks = facts.CHANGES, round3.run_checks
    KNOWN = lambda k: [t for c, t in facts.FACTS.values() if c <= k]
    WHO = "a small household ledger program"
else:
    import build, plan
    CHANGES, run_checks = plan.CHANGES, plan.run
    KNOWN = lambda k: [t for c, t in plan.FACTS if c <= k]
    WHO = "a program that turns the pages of a handbook into HTML"
CAP, ROUNDS, ASKS, LIMIT = float(os.environ.get("CAP", 190)), 6, 2, 1800
# Round 4 (part C only): MODEL names the model, EDITS=committed puts the owner's edits into the history, EDITS=none leaves
# them out, RECORD=none takes the need, its numbered tests and each word of them out of the project.
MODEL, EDITING, RECORD = os.environ.get("MODEL", ""), os.environ.get("EDITS", ""), os.environ.get("RECORD", "")
LAST = int(os.environ.get("LAST", 99))
top = os.path.join(root, os.environ.get("LABEL", "") + f"{part}-{arm}-{number}")
home, tool = os.path.join(top, "home"), os.path.join(top, "tool")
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
    return {"text": "\n".join(x.get("result") or "" for x in res), "session": r["session_id"], "dollars": r["total_cost_usd"],
            "out": sum(m["outputTokens"] for m in r["modelUsage"].values()), "seconds": time.time() - t}


def source():
    h = hashlib.sha256()
    for d, _, fs in sorted(os.walk(os.path.join(tool, "src"))):
        for f in sorted(fs):
            if not f.endswith(".pyc"):
                h.update(open(os.path.join(d, f), "rb").read())
    return h.hexdigest()


def answer(change, message):
    known = "\n".join("- " + t for t in KNOWN(change))
    prompt = f"""You play the owner of {WHO}. You are no programmer. A programmer sends you the message below.
What you know:
{known}

Rules: Answer each question in the order they come, in short plain sentences. Tell a fact only when a question or a proposed
answer touches it. When a proposed answer is against a fact, correct it. When it agrees, or no fact is about it, say "yes" or
"as you like". Your files and your commands stay as they are: never agree to mark, rename or change anything in them, say that
the program must know it. Never add a fact that nobody asked about, and never say that you hold something back. Write only
the answer.

The message:
{message}"""
    r = claude(["--model", owner_model, "--tools", "", "--system-prompt", "You play a role as told."], prompt, top)
    pay(r["dollars"])
    return r["text"].strip()


def edit(change):
    """The owner changes a line of the need by hand and tells nobody. None: there is no such file."""
    p = next((os.path.join(tool, x) for x in ("docs/need.md", "need.md") if os.path.exists(os.path.join(tool, x))), None)
    if not p:
        return None
    text = open(p, encoding="utf-8").read()
    if part == "C":
        old, new = plan.EDITS[change]
        if text.count(old) != 1:  # the agent wrote the line anew: change it where its number stands
            line = next((l for l in text.splitlines() if new[:6] in l), None)
            if not line:
                return "failed"
            old = line
        done = text.replace(old, new)
    else:
        for _ in range(3):
            r = claude(["--model", owner_model, "--tools", "", "--system-prompt", "You edit one file as told."],
                       round2.edit_prompt(change, text), top)
            pay(r["dollars"])
            done = round2.apply_edit(change, text, r["text"])
            if done:
                break
        else:
            return "failed"
    if EDITING == "committed":
        return commit_edit(change, p, done)
    open(p, "w", encoding="utf-8").write(done)
    return "\n".join(l for l in difflib.unified_diff(text.splitlines(), done.splitlines(), lineterm="", n=0) if l[:2] not in ("--", "++", "@@"))


def commit_edit(change, p, done):
    """The first edit is a commit of the owner; the second comes from another person by a merge."""
    name, first = os.path.relpath(p, tool), change == min(plan.EDITS)
    if not first:
        here = subprocess.run(["git", "branch", "--show-current"], cwd=tool, env=env, capture_output=True, text=True).stdout.strip()
        sh("git", "checkout", "-q", "-b", "kim")
    open(p, "w", encoding="utf-8").write(done)
    who = [] if first else ["--author", "Kim <kim@example.invalid>"]
    sh("git", "commit", "-q", "-m", "Update", *who, "--", name)
    if not first:
        sh("git", "checkout", "-q", here)
        sh("git", "merge", "-q", "--no-ff", "-m", "Merge branch 'kim'", "kim")
        sh("git", "branch", "-q", "-D", "kim")
    return "committed" if first else "merged"


def sh(*a, cwd=None):
    subprocess.run(a, env=env, cwd=cwd or tool, check=True, capture_output=True)


def prepare():
    shutil.rmtree(top, ignore_errors=True)
    for d in (home, env["TMPDIR"]):
        os.makedirs(d)
    with open(os.path.join(home, ".gitconfig"), "w") as f:
        f.write("[user]\n\tname = Tester\n\temail = tester@example.invalid\n[init]\n\tdefaultBranch = main\n")
    if part == "C":
        build.build(sys.argv[7], tool)
        if RECORD == "none":
            shutil.rmtree(os.path.join(tool, "docs"))
            shutil.rmtree(os.path.join(tool, "tests"))
            p = os.path.join(tool, "README.md")
            s = open(p).read().replace(" What a page must look like stands in `docs/need.md`.", "")
            assert "need.md" not in s
            open(p, "w").write(s)
        sh("git", "init", "-q")
        open(os.path.join(tool, ".gitignore"), "w").write("__pycache__/\n")
        sh("git", "add", "-A")
        sh("git", "commit", "-qm", "The pages of the handbook")
    if arm == "se":
        env["PATH"] = os.path.join(home, ".se", "bin") + ":" + env["PATH"]
        sh(os.path.join(sebin, "runme"), "setup", "install", cwd=top)
        if part == "B":
            sh("se", "new", "tool", cwd=top)
        else:
            sh("se", "new")
            sh("git", "add", "-A")
            sh("git", "commit", "-qm", "An SE project")
            for s in ("need", "red", "build"):
                sh("se", "step", "done", s, "--reason", "the project was there with its need, its tests and its code")
        return ["--agent", "se:se"]
    if part == "B":
        os.makedirs(tool)
        sh("git", "init", "-q")
    return ["--append-system-prompt", arms.ARMS[arm]] if arms.ARMS[arm] else []


def main():
    extra = prepare() + ["--permission-mode", "acceptEdits", "--allowedTools", "Bash,Read,Write,Edit,Glob,Grep", "--max-turns", "200"] + (["--model", MODEL] if MODEL else [])
    before = {c["id"]: c["ok"] for c in run_checks(tool, -1)} if part == "C" else {}
    edits = {} if EDITING == "none" else round2.EDITS if part == "B" else plan.EDITS
    for change, order in enumerate(CHANGES[:LAST]):
        row = {"change": change, "dollars": 0, "out": 0, "seconds": 0, "asks": 0, "sendbacks": 0, "corrected": [], "read": 0,
               "written": 0, "messages": []}
        if change in edits:
            row["edit"] = edit(change)
        text, session, start, turn, dollars, out, told = order, None, source(), 0, 0.0, 0, set()
        while True:
            r = claude(extra + (["--resume", session] if session else []), text, tool, os.path.join(top, f"c{change}-t{turn}.jsonl"))
            turn += 1
            cost, more = r["dollars"] - dollars, r["out"] - out  # a resumed session gives its sums so far
            dollars, out, session = r["dollars"], r["out"], r["session"]
            row["dollars"] += cost
            row["out"] += more
            row["seconds"] += r["seconds"]
            row["read"] += len(r["text"].split())
            row["written"] += len(text.split("My files, as they stand:")[0].split("I used this page:")[0].split())
            row["messages"].append({"owner": text, "agent": r["text"], "dollars": cost})
            if pay(cost) > CAP:
                row["stopped"] = "the budget is spent"
                break
            if "?" in r["text"] and source() == start and row["asks"] < ASKS:
                row["asks"] += 1
                text = answer(change, r["text"])
                continue
            got = [c for c in run_checks(tool, change) if c["kind"] != "edit" or edits]
            bad = [c for c in got if not c["ok"]]
            if "first" not in row:
                row["first"] = [c["id"] for c in bad]
                row["broken"] = [c["id"] for c in bad if before.get(c["id"])]
            if not bad or row["sendbacks"] >= ROUNDS:
                break
            two, facts_now = [], set()
            for c in bad:
                key = c["fact"] or c["id"]
                if len(two) < 2 and key not in facts_now:
                    facts_now.add(key)
                    two.append(c)
            row["sendbacks"] += 1
            row["corrected"] += [c["id"] for c in two]
            again = [c for c in two if c["id"] in told]
            told |= {c["id"] for c in two}
            text = "I tried it and something is not right.\n" + "\n".join("- " + c["words"] for c in two)
            if "?" in r["text"]:
                text += "\n\nTo your questions: " + answer(change, r["text"])
            if again:
                text += "\n\n" + again[0]["shown"]
        got = [c for c in run_checks(tool, change) if c["kind"] != "edit" or edits]
        before = {c["id"]: c["ok"] for c in got}
        row["left"] = [c["id"] for c in got if not c["ok"]]
        row["checks"] = len(got)
        if part == "B":
            row["crashes"] = round2.crashes(tool)
        with open(os.path.join(top, "log.jsonl"), "a") as f:
            f.write(json.dumps(row) + "\n")
        shutil.copytree(tool, os.path.join(top, f"after-{change}"), ignore=shutil.ignore_patterns(".se", ".git", "__pycache__"))
        if row.get("stopped"):
            break
    subprocess.run(["pkill", "-f", f"^{home}/.se/bin/se hub"])


main()
