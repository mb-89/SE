// A stand-in for GitHub, for the flow tool. As `node --require github.js` it answers each question to api.github.com from the
// file $FLOW_GITHUB, and keeps what the tool writes there. As a command it changes that file:
//   new             makes it from state.json; the integrator of mb-89/SE is there, and sleeps
//   happens <name>  what the person answers in the cockpit, or a worker does: the labels and the comments, from state.json
//   as <session>    the next session is this one of sessions.js
//   dies <session>  that session has ended, and nobody hears of it
'use strict';
const crypto = require('crypto');
const fs = require('fs');
const https = require('https');
const path = require('path');
const { EventEmitter } = require('events');

const file = process.env.FLOW_GITHUB;
const load = (name) => fs.readFileSync(path.join(__dirname, name), 'utf8');
const save = (hub) => fs.writeFileSync(file, JSON.stringify(hub));
const now = () => new Date().toISOString();
const OWNER = { author_association: 'OWNER', user: { login: 'person' } };
const blob = (at) => { const b = fs.readFileSync(at); return crypto.createHash('sha1').update(`blob ${b.length}\0`).update(b).digest('hex'); };
const named = (labels) => labels.split(' ').map((name) => ({ name }));

function made() {
  const state = JSON.parse(load('state.json'));
  const plain = load('work-item.md');
  const sum = (text) => crypto.createHash('sha256').update(text).digest('hex');
  // One text for all issues, but the first ones that the tool names say what they do. A yes is for the text of its issue.
  const text = (i) => (i.outcome ? plain.replace(/^Outcome: .*$/m, () => `Outcome: ${i.outcome}.`) : plain);
  const hub = { writes: [], repos: {}, me: 'session_of_this_chat', archived: [], started: 0 };
  for (const [name, { looks, issues }] of Object.entries(state.repos)) {
    const url = `https://api.github.com/repos/${name}`;
    const yes = (i) => ({ ...OWNER, id: i.number, created_at: '2026-12-20T00:00:00Z', body: state.yes.replace(sum(plain), sum(text(i))) });
    hub.repos[name.toLowerCase()] = {
      url, looks,
      comments: Object.fromEntries(issues.filter((i) => i.labels.includes('se:wait-output')).map((i) => [i.number, [yes(i)]])),
      issues: issues.map((i) => ({ ...OWNER, number: i.number, title: i.title, body: text(i), state: 'open', labels: named(i.labels), created_at: '2026-12-20T00:00:00Z', updated_at: i.updated, repository_url: url, waits_on: i.waits_on || [] })),
    };
  }
  return hub;
}

function happens(hub, name) {
  const repo = hub.repos['mb-89/se'];
  for (const c of JSON.parse(load('state.json')).happens[name]) {
    Object.assign(repo.issues.find((i) => i.number === c.number), { labels: named(c.labels), updated_at: now() });
    (repo.comments[c.number] = repo.comments[c.number] || []).push({ ...OWNER, id: Date.now(), created_at: now(), body: c.comment });
  }
  return hub;
}

// The answer to one request; undefined where GitHub has none.
function answer(method, url, body) {
  const hub = JSON.parse(fs.readFileSync(file, 'utf8'));
  const [, name, p] = /^\/repos\/([^/]+\/[^/]+)\/?(.*)$/.exec(url.pathname) || [null, '', ''];
  const repo = hub.repos[name.toLowerCase()];
  if (!repo) return undefined;
  if (method !== 'GET') {
    hub.writes.push({ method, path: `${name}/${p}`, body });
    // A look of the merge is done at once, and merges what has its yes.
    if (/flow-merge\.yml\/dispatches$/.test(p)) {
      repo.looks.unshift({ id: hub.writes.length, status: 'completed', conclusion: 'success', created_at: now(), run_started_at: now(), updated_at: now() });
      for (const i of repo.issues) if (i.labels.some((l) => l.name === 'se:output-blessed')) i.state = 'closed';
    }
    const [, n, what, label] = /^issues\/(\d+)\/(labels|comments)\/?(.*)$/.exec(p) || [];
    const issue = repo.issues.find((i) => i.number === Number(n));
    if (what === 'comments') (repo.comments[n] = repo.comments[n] || []).push({ ...OWNER, id: Date.now(), created_at: now(), body: body.body });
    if (what === 'labels') issue.labels = issue.labels.filter((l) => l.name !== decodeURIComponent(label)).concat(((body || {}).labels || []).map((l) => ({ name: l })));
    save(hub);
    return { workflow_run_id: hub.writes.length };
  }
  const shown = (i) => {
    const { waits_on: on, ...rest } = i;
    return { ...rest, comments: (repo.comments[i.number] || []).length, issue_dependencies_summary: { blocked_by: on.length, total_blocked_by: on.length, blocking: repo.issues.filter((x) => x.waits_on.includes(i.number)).length } };
  };
  if (!p) return { default_branch: 'main' };
  // The folder of the flow tool on the main branch: each project of the story holds the copy of this repository, so its tool is not old.
  if (p === 'contents/.flow') return [{ name: 'flow.html', type: 'file', sha: blob(path.join(__dirname, '../../../../../.flow/flow.html')) }];
  if (p === 'issues') {
    // As GitHub: with no labels each issue, open ones alone unless the question names another state.
    const [labels, state, page] = [(url.searchParams.get('labels') || '').split(',').filter(Boolean), url.searchParams.get('state') || 'open', Number(url.searchParams.get('page') || 1)];
    return repo.issues.filter((i) => (state === 'all' || i.state === state) && labels.every((name) => i.labels.some((l) => l.name === name))).slice((page - 1) * 100, page * 100).map(shown);
  }
  if (p === 'issues/comments') return Object.values(repo.comments).flat().filter((c) => c.created_at >= url.searchParams.get('since'));
  // The project has the flow's workflows, and no Claude sign-in for their runs: each worker is a session.
  if (/^actions\/workflows\/flow-merge\.yml\/runs$/.test(p)) return { workflow_runs: repo.looks };
  if (/^actions\/workflows\/flow-\w+\.yml\/runs$/.test(p)) return { workflow_runs: [] };
  if (/^actions\/(variables|secrets)$/.test(p)) return { variables: [], secrets: [] };
  const run = /^actions\/runs\/(\d+)(\/jobs)?$/.exec(p);
  if (run) return run[2] ? { jobs: [] } : repo.looks.find((r) => r.id === Number(run[1]));
  const one = /^issues\/(\d+)\/?(.*)$/.exec(p);
  const issue = one && repo.issues.find((i) => i.number === Number(one[1]));
  if (!issue) return undefined;
  const of = (list) => repo.issues.filter(list).map(shown);
  return { '': shown(issue), comments: repo.comments[issue.number] || [], events: [],
    'dependencies/blocked_by': of((i) => issue.waits_on.includes(i.number)), 'dependencies/blocking': of((i) => i.waits_on.includes(issue.number)) }[one[2]];
}

// The tool's own runs load this file first, so a command is known by the name of the script.
const [, script, command, name] = process.argv;
if (script && path.resolve(script) === __filename) {
  const hub = () => JSON.parse(fs.readFileSync(file, 'utf8'));
  save({ new: made, happens: () => happens(hub(), name), dies: () => ({ ...hub(), archived: [...hub().archived, name] }), as: () => ({ ...hub(), me: name }) }[command]());
} else if (file) {
  process.env.GH_TOKEN = 'stand-in';
  const real = https.request;
  https.request = (target, init, done) => {
    const url = new URL(target.href || target);
    if (url.hostname !== 'api.github.com') return real(target, init, done);
    const req = Object.assign(new EventEmitter(), { text: '', write(t) { this.text += t; }, destroy() {}, setTimeout() {} });
    req.end = (t) => setImmediate(() => {
      const text = req.text + (t || '');
      const a = answer(init.method, url, text && JSON.parse(text));
      const res = Object.assign(new EventEmitter(), { statusCode: a === undefined ? 404 : 200, headers: {} });
      done(res);
      res.emit('data', Buffer.from(JSON.stringify(a === undefined ? { message: 'Not Found' } : a)));
      res.emit('end');
    });
    return req;
  };
}
