// The players have no network but this machine: node takes no proxy variable, so each connection to another host is refused here.
'use strict';
const net = require('net');
const local = (h) => !h || /^(localhost|127\.|::1$|\[::1\]$|0\.0\.0\.0$)/.test(h);
const real = net.Socket.prototype.connect;
net.Socket.prototype.connect = function (...a) {
  const o = Array.isArray(a[0]) ? a[0][0] : a[0];
  const host = o && typeof o === 'object' ? (o.path ? '' : o.host) : (typeof a[1] === 'string' ? a[1] : '');
  if (local(host)) return real.apply(this, a);
  process.nextTick(() => this.destroy(Object.assign(new Error(`connect ECONNREFUSED ${host}: this machine has no network`), { code: 'ECONNREFUSED' })));
  return this;
};
