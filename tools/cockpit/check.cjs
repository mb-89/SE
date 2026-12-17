#!/usr/bin/env node
// The writer check (DEC-U68): runs the cockpit's own item checks on one issue, before an agent writes it.
//
//   node tools/cockpit/check.cjs <issue.json> [<comments.json>]
//
// issue.json: the issue as it will be after the write, in GitHub's issue JSON (title, state, labels, body).
// comments.json: its comments as GitHub lists them (body, user), the new comment included. Needed for an answered
// state (se:input-blessed, se:sent-back, se:output-blessed). "-" reads one of the two from standard input.
// Exit 0: no problem. Exit 1: problems, one per line on standard output; do not write. Exit 2: bad input.
// The checks are the code in <script id="item-checks"> of cockpit.html; this file holds none of its own.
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
  const isIssue = issue && typeof issue === 'object' && Array.isArray(issue.labels) && typeof issue.state === 'string';
  if (!isIssue || (comments !== null && !Array.isArray(comments))) {
    process.stderr.write('check: give an issue object with state and labels, and a list of comments\n');
    return 2;
  }
  const C = loadChecks();
  const out = C.problems(issue, comments).slice();
  const st = C.states(C.labelNames(issue))[0];
  if (issue.state !== 'closed' && C.ANSWERED[st] && comments === null) out.push('state ' + st + ' needs its comments to check its answer record; give comments.json');
  const name = '#' + (issue.number != null ? issue.number : '?') + (issue.title ? ' ' + issue.title : '');
  for (const p of out) process.stdout.write(name + ': ' + p + '\n');
  return out.length ? 1 : 0;
}

process.exitCode = main(process.argv.slice(2));
