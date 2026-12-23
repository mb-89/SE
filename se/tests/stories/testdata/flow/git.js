// The Git part of the stand-in for GitHub (github.js): branches, commits and pull requests of a repository, by name only.
// git(repo, method, p, body) gives the answer, and undefined where GitHub has none. A new commit has the next number.
// What a worker pushes to its branch stands in repo.pushed, by the name of the branch (fronts.js).
'use strict';
module.exports = function git(repo, method, p, body) {
  const heads = repo.heads = repo.heads || { main: 'c1' };
  const next = () => { repo.last = (repo.last || 1) + 1; return `c${repo.last}`; };
  const [, what, name] = /^(git\/ref\/heads|git\/refs|git\/commits|branches|compare|pulls)\/?(.*)$/.exec(p) || [];
  switch (`${method} ${what}`) {
    case 'GET git/ref/heads': return heads[name] && { object: { sha: heads[name] } };
    case 'GET git/commits': return { sha: name, tree: { sha: `tree-${name}` } };
    case 'POST git/commits': return { sha: next() };
    case 'POST git/refs': heads[body.ref.replace('refs/heads/', '')] = body.sha; return {};
    case 'GET branches': return heads[name] && { commit: { sha: heads[name] } };
    case 'GET compare': return { files: ((repo.pushed || {})[decodeURIComponent(name.split('...')[1])] || []).map((filename) => ({ filename })) };
    case 'GET pulls': return [];
    case 'POST pulls': return { number: Number(next().slice(1)), html_url: `https://github.com/mb-89/rig/pull/${body.head}` };
    default: return undefined;
  }
};
