#!/usr/bin/env node
// The writer check (DEC-U68): runs the cockpit's own item checks on one issue, before an agent writes it.
//
//   node tools/cockpit/check.cjs <issue.json> [<comments.json>]
//
// issue.json: the issue as it will be after the write, in GitHub's issue JSON (title, state, labels, body).
// comments.json: its comments as GitHub lists them (body, user), the new comment included. Needed for an answered
// state (se:input-blessed, se:sent-back, se:output-blessed). "-" reads one of the two from standard input.
// issue.json may also hold a list of issues (no comments then): each is checked, and its lines name it by its number.
// Exit 0: no problem. Exit 1: problems, one per line on standard output; do not write. Exit 2: bad input.
// The checks are the code in <script id="item-checks"> of cockpit.html; this file holds none of its own.
// The trace (TR1): ch6/i2/trace65.json of this checkout, which ch6/i2/verify65.py writes. Each work item serves
// requirement facets of it, and its O2 names only their units. The environment variable SE_TRACE names another file;
// a checkout without the file checks no trace.
'use strict';
const fs = require('fs');
const path = require('path');
const vm = require('vm');

function loadChecks() {
  const html = fs.readFileSync(path.join(__dirname, 'cockpit.html'), 'utf8');
  const m = /<script id="item-checks">([\s\S]*?)<\/script>/.exec(html);
  if (!m) throw new Error('cockpit.html has no <script id="item-checks">');
  const ctx = vm.createContext({});
  vm.runInContext(m[1] + '\n;this.SEChecks = SEChecks;', ctx, { filename: 'cockpit.html#item-checks' });
  return ctx.SEChecks;
}

function loadTrace() {
  const file = process.env.SE_TRACE || path.join(__dirname, '..', '..', 'ch6', 'i2', 'trace65.json');
  if (!fs.existsSync(file)) return null;
  return JSON.parse(fs.readFileSync(file, 'utf8'));
}

function readJson(arg) {
  const text = arg === '-' ? fs.readFileSync(0, 'utf8') : fs.readFileSync(arg, 'utf8');
  return JSON.parse(text);
}

function main(argv) {
  if (argv.length < 1 || argv.length > 2) {
    process.stderr.write('usage: node check.cjs <issue.json|-> [<comments.json|->]\n');
    return 2;
  }
  let issue, comments = null;
  try {
    issue = readJson(argv[0]);
    if (argv[1]) comments = readJson(argv[1]);
  } catch (e) {
    process.stderr.write('check: cannot read the input: ' + e.message + '\n');
    return 2;
  }
  const isIssue = (i) => i && typeof i === 'object' && Array.isArray(i.labels) && typeof i.state === 'string';
  const list = Array.isArray(issue);
  if (list ? !issue.every(isIssue) || comments !== null : !isIssue(issue) || (comments !== null && !Array.isArray(comments))) {
    process.stderr.write('check: give an issue object with state and labels, and a list of comments; or a list of issues alone\n');
    return 2;
  }
  let trace;
  try { trace = loadTrace(); } catch (e) {
    process.stderr.write('check: cannot read the trace: ' + e.message + '\n');
    return 2;
  }
  const C = loadChecks();
  let failed = 0;
  for (const one of list ? issue : [issue]) {
    const out = C.problems(one, comments, trace).slice();
    const st = C.states(C.labelNames(one))[0];
    if (!list && one.state !== 'closed' && C.ANSWERED[st] && comments === null) out.push('state ' + st + ' needs its comments to check its answer record; give comments.json');
    const name = '#' + (one.number != null ? one.number : '?') + (one.title ? ' ' + one.title : '');
    for (const p of out) process.stdout.write(name + ': ' + p + '\n');
    if (out.length) failed++;
  }
  return failed ? 1 : 0;
}

process.exitCode = main(process.argv.slice(2));
