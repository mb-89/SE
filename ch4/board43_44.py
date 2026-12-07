import json
exec(open('board41_42.py').read().split("E={}")[0])  # reuse table/text/shape helpers
d3=json.load(open('step43.out.json')); d4=json.load(open('step44.out.json'))
O=d4['options']; E={}; Y=7440
E['e927']=text(-11000,Y,'4.3 Option search')
E['e928']=table(-11000,Y+60,[('ID',50),('Finder',80),('Option',200),('What it does',360),('Source',240),('In → out',240),('Evidence',110)],
  [[o['id'],o['finder'],o['name'],o['does'],o['source'],o['flows'],o['evidence']] for o in sorted(O,key=lambda o:(o['cluster'],int(o['id'].split('.')[1])))])
E['e929']=table(-9670,Y+60,[('Cluster',55),('Pruned option',220),('Reason',420)],[[p['cluster'],p['name']+(' '+p['reason'].split('):',1)[0]+')' if p['reason'].startswith('(') else ''),(p['reason'].split('):',1)[1].strip() if p['reason'].startswith('(') else p['reason'])] for p in d3['pruned']])
E['e930']=table(-9670,Y+1260,[('Cluster',55)]+[(f,95) for f in d3['finders']],d3['coverage'])
E['e931']=shape(-9670,Y+1760,720,420,
"**4.3 findings**\n- 88 options, 21 pruned. Prior art (one researcher worker, 20 web searches) found 66; the six other finders added 22; 2 were twins of prior art and merged.\n- Most finder skips read \"prior art covers it\": for a tool like SE, the cheap finders mostly echo what exists. TRIZ and SCAMPER gave the least.\n- Old SE breaks C7 on its default path (CI verdict, release workflow). Its local path (`ci = false`) is the baseline; the rest is pruned.\n- No outside tool gives a machine factor; C6 allows one only for performance budgets outside the test suite.\n- Probe: a 20-line miner over this session's log (361 tool calls) found the board write sequence (claim, write, order, id note, clear) 10 or more times. A tool candidate for us today.\n- Data: `ch4/options-prior-art.md`, `options_own.json`, `step43.py`.")
X=-8780
E['e932']=text(X,Y,'4.4 Morphological box')
names={n:n for n in d4['lines']}
clusters=F_cl=json.load(open('functions.json'))['clusters']
cols=[('Row (cluster)',140)]+[(n,225) for n in d4['lines']]
oid={o['id']:o for o in O}
def lab(n):
    n=n.replace(' (baseline)','')
    if n.startswith('Old SE: '): return 'Old SE '+n[8:].split(' (')[0]
    return n.split(': ')[0].split(' (')[0].strip()
rows=[]
for k,v in clusters.items():
    r=[f"{k} {v['name']}"]
    for n,L in d4['lines'].items():
        r.append('\n'.join(f"{i} {lab(oid[i]['name'])}" for i in L if i.startswith(k+'.')))
    rows.append(r)
E['e933']=table(X,Y+60,cols,rows)
E['e934']=table(X,Y+1560,[('Option',70),('Option',70),('By',80),('Reason',560)],d4['excluded'])
cards={
'C0 Baseline: old SE, local path':
"**C0 Baseline: old SE, local path** (the datum for 5.1)\n- How: RUNME installs; the session hook bootstraps; the template command prints guidance; workers get tickets in worktrees; a hook gate and doors guard; the test door selects by impact; the integrator lands with a local verdict; one trigger makes retros and overhauls due.\n- Seams: MCP door to Go and Python components; tickets to workers; switches in TOML.\n- Leans on: GitHub, Claude Code first.\n- Doubts: its default path breaks C7; 24 majors in 3 weeks without a pin; slow landings (retro #2326); the Copilot path is not tried.",
'C1 Harness-native':
"**C1 Harness-native**\n- How: SE is one plugin package that both harnesses install. Session hooks start it. The state is read from the repository, with a checkpoint commit per step. The main session only talks and dispatches; harness subagents work. Guidance is Agent Skills, loaded on demand; a correction becomes a check. Tool hooks, Vale and a findings ratchet guard; the person sets severity in a guarded config. Language-native test selection and caches, in the background. A pre-push gate lands on a locally merged tree; cocogitto tags, with the switched-off rules in the tag. ccusage and a sequence miner feed a retro that also proposes removals.\n- Seams: two hook dialects; the plugin manifest; the skill format; the findings file.\n- Leans on: harness plugin and hook features (DEP1, DEP4).\n- Doubts: hook parity between harnesses is described, not built by us; Vale's hook needs Git Bash on Windows; no Copilot log parser exists; `--no-verify` skips the gate unless a hook refuses it.",
'C2 SE as one tool':
"**C2 SE as one tool**\n- How: uv installs one SE program from a tag; it serves MCP tools to both harnesses. A process model names the next step: the first whose inputs exist and outputs do not. Each step is a build target. The step tool asks the questions and writes the template; a checklist closes the step. Checks run as rules first, a model second; findings go to a SARIF file with a ratchet; the trace reads ids. The old test door becomes a tool with results by input hash. One release command checks, asks and tags. The machine factor is measured at install, for performance budgets only.\n- Seams: one MCP tool schema; the process model file; SARIF.\n- Leans on: MCP in both harnesses; uv.\n- Doubts: most code to make; guidance inside tools is only an idea; quack v3 showed MCP-only work costs tokens (29,300 a turn), though there the native tools were denied.",
'C3 Lean':
"**C3 Lean** (the lower bound)\n- How: plugin install; Copier creates projects and replays SE's updates; a checkpoint commit per step is the state; a checklist per step plus the house instruction files; one agent, no workers; prose linters and a ratchet at landing only; the whole suite under a budget; a pre-push hook; cocogitto tags; no learning loop.\n- Seams: the Copier template; the hook config.\n- Leans on: Copier, lefthook.\n- Doubts: it breaks Delegation (F19, C1 to C4) and the learning requirements (F21 to F25) by design. Kept to show what the process costs, for the benchmark. Old SE's 91-minute battery shows that 'run all' fails as projects grow. Auto memory is Claude-only (IF1).",
'C4 Buy and integrate':
"**C4 Buy and integrate**\n- How: Spec Kit, installed with uv, writes the constitution (house rules); OpenSpec's changes folder holds the state; Spec Kit commands and Superpowers skills guide the steps; MADR records decisions; Superpowers' subagent-driven development does the work. Tool hooks, the Vale plugin and OpenFastTrace check; testmon, the Go cache and Jest select tests; lefthook and cocogitto land and tag; ccusage, skill-creator and retro practice learn. SE is the glue: a method layer and a config.\n- Seams: three outside frameworks that nobody has joined; SE's chapters mapped onto their commands.\n- Leans on: the pace and interfaces of outside projects; Java for OpenFastTrace.\n- Doubts: their step models differ from SE's; Superpowers is Claude-first; three state stores."}
pos=[(X,Y+1860),(X+640,Y+1860),(X,Y+2400),(X+640,Y+2400),(X,Y+2940)]
for i,(n,t) in enumerate(cards.items()):
    E[f'e{935+i}']=shape(pos[i][0],pos[i][1],620,520,t)
E['e940']=shape(X+640,Y+2940,620,520,
"**Options no line uses** (open again at 5.3)\n"+', '.join(u.split(' ')[0] for u in d4['unused'])+": near-twins of used options (BMAD, Tessl, Bazel, changesets, release-please, StrictDoc, OTel), heavy (dev container, Container Use), shown costly (quack v3 cage), or excluded (vendored SE, no landing step).\n\n**New RAID assumptions** (to the register)\n- A6: Copilot keeps reading Claude's plugin manifest (C1 to C3).\n- A7: A hook can refuse `git push --no-verify` in both harnesses (C1, C3, C4).\n- A8: Language-native test selection gives one deterministic interface for Python, Go and TypeScript (C1, C4).\n- A9: MCP tools, with native tools still allowed, cost fewer tokens than shell for frequent work (C2).\n- A10: The outside frameworks keep stable interfaces for a year (C4).")
E['e941']=shape(X,Y+3480,1260,330,
"**4.4 findings**\n- Fit check (tool, `ch4/step44.py`): 2 exclusions, both where a trimming option removes a flow another row needs. My judgment added 3, not yet checked by the person. Flow types rarely exclude, since the options were written in the same flow words.\n- Gap found: on the first draw no line but the baseline covered f04 (Measure the machine). Fixed. A tool should check that each line covers every function: a validator for this step.\n- 19 options unused. C3 breaks requirements by design: the lower bound for the question when the process pays.\n- Effort, chapter 4 so far: about 15 minutes wall clock for 4.1 to 4.4 on this machine's clock, plus the researcher worker (5 minutes, 174k tokens, 41 tool calls). Most of 4.1 was prepared before the clock started.")
json.dump(E,open('els43_44.json','w'),ensure_ascii=False)
ops=[{"op":"set","path":f"elements/{k}","data":v} for k,v in E.items()]
json.dump(ops,open('/tmp/claude-0/s/731878506697/scratchpad/board/ops43_44.json','w'),ensure_ascii=False)
print(list(E), len(json.dumps(ops)))
