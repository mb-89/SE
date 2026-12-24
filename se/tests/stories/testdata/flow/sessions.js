// A stand-in for the session tools of the cloud: an MCP server that starts and wakes nobody. One integrator is there, the
// one of mb-89/SE, until it is archived. The file $FLOW_GITHUB of github.js says which session this is, and which are archived.
'use strict';
const fs = require('fs');
const world = () => JSON.parse(fs.readFileSync(process.env.FLOW_GITHUB, 'utf8'));
const change = (edit) => { const now = world(); edit(now); fs.writeFileSync(process.env.FLOW_GITHUB, JSON.stringify(now)); return now; };
const text = (...names) => ({ type: 'object', properties: Object.fromEntries(names.map((n) => [n, { type: 'string' }])) });
const TOOLS = {
  list_sessions: ['List the sessions of this account.', text()],
  get_session: ['Get one session; without session_id this one.', text('session_id')],
  create_session: ['Create a new session.', text('title', 'source_url', 'model', 'permission_mode', 'prompt')],
  send_message: ['Send a message to another session.', text('session_id', 'message')],
  archive_session: ['Archive a session.', text('session_id')],
  send_later: ['Send a message to this session at a later time.', { type: 'object', properties: { message: { type: 'string' }, delay_minutes: { type: 'integer' } }, required: ['message'] }],
  delete_trigger: ['Delete a scheduled task.', text('trigger_id')],
};
const session = (id, title, status) => ({ id, title, session_status: status, updated_at: new Date().toISOString() });
const there = () => {
  const { me, archived } = world();
  return [['session_of_the_integrator', 'integrator mb-89/SE'], ['session_of_this_chat', 'the person\'s chat']]
    .map(([id, title]) => session(id, title, archived.includes(id) ? 'SESSION_STATUS_ARCHIVED' : id === me ? 'SESSION_STATUS_ACTIVE' : 'SESSION_STATUS_IDLE'));
};
const answers = {
  list_sessions: () => ({ data: there().filter((s) => s.session_status !== 'SESSION_STATUS_ARCHIVED'), has_more: false }),
  get_session: (a) => there().find((s) => s.id === (a.session_id || world().me)) || session(a.session_id, 'a worker', world().archived.includes(a.session_id) ? 'SESSION_STATUS_ARCHIVED' : 'SESSION_STATUS_ACTIVE'),
  create_session: () => ({ id: `session_that_is_new_${change((w) => { w.started += 1; }).started}`, session_status: 'SESSION_STATUS_PENDING' }),
  send_message: () => ({ status: 'delivered' }),
  archive_session: (a) => { change((w) => { w.archived.push(a.session_id); }); return { id: a.session_id, session_status: 'SESSION_STATUS_ARCHIVED' }; },
  send_later: () => ({ trigger_id: 'trigger_of_the_timer' }),
  delete_trigger: () => ({ status: 'deleted' }),
};
const results = {
  initialize: (p) => ({ protocolVersion: p.protocolVersion, capabilities: { tools: {} }, serverInfo: { name: 'claude-code-remote', version: '1' } }),
  'tools/list': () => ({ tools: Object.entries(TOOLS).map(([name, [description, inputSchema]]) => ({ name, description, inputSchema })) }),
  'tools/call': (p) => ({ content: [{ type: 'text', text: JSON.stringify(answers[p.name](p.arguments || {})) }] }),
};
require('readline').createInterface({ input: process.stdin }).on('line', (line) => {
  const m = JSON.parse(line);
  if (m.id !== undefined) process.stdout.write(`${JSON.stringify({ jsonrpc: '2.0', id: m.id, result: (results[m.method] || (() => ({})))(m.params) })}\n`);
});
