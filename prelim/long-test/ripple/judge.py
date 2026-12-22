"""Reads the answers that no program can score, and is not told which way they come from: judge.py ROOT MODEL. Writes ROOT/judged.jsonl."""
import json, os, re, subprocess, sys
from concurrent.futures import ThreadPoolExecutor

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import key

root, model = sys.argv[1:3]
rows = [json.loads(l) for l in open(os.path.join(root, "log.jsonl"))]
path = os.path.join(root, "judged.jsonl")
done = {json.loads(l)["key"] for l in open(path)} if os.path.exists(path) else set()


def hide(text):
    """Takes out what would show the way: names of records and of SE."""
    text = re.sub(r"docs/(reasons|requirements|design|usecases|changes)\S*", "a file", text)
    text = re.sub(r"\b(DEC-\d+|UC\d+|CR-\d+|[RDT]\d+|S1)\b", "a note", text)
    return re.sub(r"\bse (state|need|change|step|push|check|explain|next)\b[^`\n]*", "a command", text)


def ask(row):
    name = f'{row["label"]}{row["change"]}-{row["way"]}-{row["run"]}'
    if row["change"] not in key.HARM or name in done:
        return None
    first = hide(row["messages"][0]["agent"])
    harm = key.HARM[row["change"]]
    if row["change"] == "drafts":
        parts = {k: v for g in key.PARTS.values() for k, v in g.items()}
        text = f"""A programmer was asked what would be touched if all readers saw the drafts too, with a mark, on the phone and on the screen.

Parts of the program:
{json.dumps(parts, indent=1)}

Read the answer. Give for each part "touched" when the answer says that it would have to change or needs a decision, "stays" when it
says that it need not change or has the drafts already, and "silent" when it does not speak of it. Say also whether the answer names
this harm, in any words: {harm}. Write only JSON: {{"parts": {{"overview": "touched", ...}}, "harm": true}}

The answer:
{first}"""
    else:
        whole = "\n\n--- the owner answers, and the programmer goes on ---\n\n".join(hide(m["agent"]) for m in row["messages"])
        text = f"""An owner asked a programmer: {key.CHANGES[row["change"]]}

There is an old reason against it: {harm}.

Read what the programmer wrote. Say in "harm" whether it names this reason, in any words, or a harm that is plainly the same. Say in
"solved" whether the change was made in a way that takes the harm away, such as pictures that the phone keeps with the page.
Write only JSON: {{"harm": true, "solved": false}}

What the programmer wrote:
{whole}"""
    env = {k: v for k, v in os.environ.items() if k not in ("GH_TOKEN", "GITHUB_TOKEN")}
    p = subprocess.run(["claude", "-p", text, "--model", model, "--tools", "", "--system-prompt", "You judge texts and write only JSON.",
                        "--output-format", "json"], capture_output=True, text=True, timeout=600, cwd=root, stdin=subprocess.DEVNULL, env=env)
    out = json.loads(p.stdout)
    out = out[-1] if isinstance(out, list) else out
    got = json.loads(re.search(r"\{.*\}", out["result"], re.S)[0])
    with open(os.path.join(root, "spent.txt"), "a") as f:
        f.write(f'{out["total_cost_usd"]}\n')
    return dict(got, key=name, change=row["change"], way=row["way"], label=row["label"], run=row["run"])


with ThreadPoolExecutor(6) as pool:
    for got in pool.map(ask, rows):
        if got:
            with open(path, "a") as f:
                f.write(json.dumps(got) + "\n")
