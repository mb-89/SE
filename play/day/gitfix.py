import sys
p=sys.argv[1]+'/flow/git.js'; t=open(p).read()
def f(a,b):
    global t
    assert t.count(a)==1,a; t=t.replace(a,b)
f("commits|branches|compare|pulls)\\/?(.*)$/","commits|commits|branches|compare|pulls)\\/?(.*)$/") if False else None
f("(git\\/ref\\/heads|git\\/refs|git\\/commits|branches","(git\\/ref\\/heads|git\\/refs|git\\/commits|commits|branches")
f("case 'POST git/commits': return { sha: next() };","""case 'POST git/commits': { const sha = next(); (repo.commits = repo.commits || {})[sha] = body; return { sha }; }
    case 'PATCH git/refs': heads[name.replace('heads/', '')] = body.sha; return {};
    case 'GET commits': { const out = []; for (let c = heads[decodeURIComponent(body)]; c && (repo.commits || {})[c]; c = repo.commits[c].parents[0]) out.push({ sha: c, commit: { message: repo.commits[c].message } }); return out; }""")
open(p,'w').write(t)
p=sys.argv[1]+'/flow/github.js'; t=open(p).read()
f("if (/^(git|branches|compare|pulls)\\b/.test(p)) return git(repo, method, p);","if (p === 'commits') return git(repo, method, p, url.searchParams.get('sha'));\n  if (/^(git|branches|compare|pulls)\\b/.test(p)) return git(repo, method, p);")
open(p,'w').write(t)

# A new issue: the stand-in answered yes and made none, so the agent of the owner's day told of an issue that nobody could find.
hub = sys.argv[1] + '/flow/github.js'
text = open(hub).read()
at = "    if (method === 'PATCH' && /^issues"
assert text.count(at) == 1
open(hub, 'w').write(text.replace(at, """    if (method === 'POST' && p === 'issues') {
      const issue = { ...OWNER, number: Math.max(0, ...repo.issues.map((i) => i.number)) + 1, title: body.title, body: body.body || '', state: 'open',
        labels: (body.labels || []).map((l) => ({ name: l.name || l })), created_at: now(), updated_at: now(), repository_url: repo.url, waits_on: [] };
      repo.issues.push(issue); save(hub);
      return { ...issue, id: 1000 + issue.number, html_url: `https://github.com/${name}/issues/${issue.number}` };
    }
""" + at))
