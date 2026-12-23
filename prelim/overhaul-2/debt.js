// traces: F22.g
// The part of debt.py that reads JavaScript. Two ways:
//   node debt.js lines <se-flow> <checkout> [each]   the lines of code and of tests, by the same functions as the tab Statistics
//   node --expose-internals debt.js outside <file>   for each function: its own lines, and whether it names something outside
'use strict';
const fs = require('fs');
const [, , way, a, b] = process.argv;

if (way === 'lines') {
  const N = require(a + '/src/statistics.js');
  const git = (...x) => require('child_process').execFileSync('git', ['-C', b, ...x], { maxBuffer: 1e9 }).toString();
  const out = { code: 0, tests: 0, number_of_tests: 0 }, each = {};
  for (const l of git('ls-tree', '-r', 'HEAD').trim().split('\n')) {
    const [head, path] = l.split('\t');
    const kind = N.kindOf(path);
    if (!kind) continue;
    const text = git('cat-file', 'blob', head.split(' ')[2]);
    out[kind === 'test' ? 'tests' : 'code'] += N.linesOf(text);
    each[path] = [kind === 'test' ? 'tests' : 'code', N.linesOf(text)];
    if (kind === 'test' && N.hasTests(path)) out.number_of_tests += N.testsOf(path, text);
  }
  console.log(JSON.stringify(process.argv[5] === 'each' ? each : out));
} else {
  const { parse } = require('internal/deps/acorn/acorn/dist/acorn');
  const PURE = /^(node:)?(path|assert|util|url|querystring|string_decoder|module)$/;
  const WORLD = new Set(['fetch', 'document', 'window', 'localStorage', 'sessionStorage', 'indexedDB', 'navigator', 'location', 'history', 'setTimeout', 'setInterval',
    'requestAnimationFrame', 'console', 'XMLHttpRequest', 'process']);
  const isFn = (n) => /^(FunctionDeclaration|FunctionExpression|ArrowFunctionExpression)$/.test(n.type);
  const builtin = require('module').builtinModules;
  for (const file of a.split('\n').filter(Boolean)) {
    const text = fs.readFileSync(file, 'utf8');
    let tree;
    for (const sourceType of ['script', 'module']) {
      try { tree = parse(text, { ecmaVersion: 'latest', sourceType, locations: true, allowHashBang: true, allowReturnOutsideFunction: true, allowAwaitOutsideFunction: true }); break; } catch (e) { tree = null; }
    }
    if (!tree) { console.error('not read: ' + file); continue; }
    const doors = new Set(), fns = [];
    const names = (p) => (!p ? [] : p.type === 'Identifier' ? [p.name] : (p.properties || []).flatMap((q) => names(q.value ? q.value.left || q.value : q.argument)));
    const walk = (n, me, wrap, own = []) => {   // own: the names that the functions around take as arguments
      if (Array.isArray(n)) { n.forEach((c) => walk(c, me, wrap, own)); return; }
      if (!n || typeof n.type !== 'string') return;
      if (n.type === 'VariableDeclarator' && n.init && n.init.type === 'CallExpression' && n.init.callee.name === 'require' && n.init.arguments[0]) {
        const m = String(n.init.arguments[0].value).replace(/^node:/, '');
        if (builtin.includes(m) && !PURE.test(m)) names(n.id).forEach((x) => doors.add(x));
      }
      if (isFn(n) && !wrap) {
        const f = { start: n.loc.start.line, end: n.loc.end.line, name: (n.id && n.id.name) || '', out: false };
        fns.push(f);
        me = f;
        own = own.concat(n.params.flatMap((p) => names(p.type === 'AssignmentPattern' ? p.left : p)));
      }
      if (me) {
        if (n.type === 'Identifier' && (WORLD.has(n.name) || doors.has(n.name)) && !own.includes(n.name)) me.out = me.out || n.name;
        if (n.type === 'NewExpression' && n.callee.name === 'Date' && !n.arguments.length) me.out = me.out || 'new Date()';
        if (n.type === 'MemberExpression' && !n.computed && ((n.object.name === 'Date' && n.property.name === 'now') || (n.object.name === 'Math' && n.property.name === 'random'))) me.out = me.out || 'now or random';
      }
      for (const [k, v] of Object.entries(n)) {
        if (k === 'type' || k === 'loc' || !v || typeof v !== 'object') continue;
        if ((n.type === 'MemberExpression' && k === 'property' && !n.computed) || (n.type === 'Property' && k === 'key' && !n.computed)) continue;
        walk(v, me, n.type === 'CallExpression' && k === 'callee' && !me, own);   // the wrapper of a file is no function
      }
    };
    walk(tree, null, false);
    console.log(JSON.stringify({ file, fns }));
  }
}
