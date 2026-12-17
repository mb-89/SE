// bench.mjs: wall time per hook call on this machine, as the harness (Node) makes it.
// Usage: node bench.mjs <dir with fwd and se-hook> <project dir>
import { spawnSync } from "node:child_process";
const [dir, proj] = process.argv.slice(2);
const ev = JSON.stringify({ session_id: "s1", hook_event_name: "PreToolUse", tool_name: "Bash", cwd: proj,
  tool_input: { command: "echo hi" }, transcript_path: "/dev/null", permission_mode: "default" });
const ms = (t) => Number(process.hrtime.bigint() - t) / 1e6;
function stats(name, xs) {
  xs.sort((a, b) => a - b);
  const mean = xs.reduce((a, b) => a + b, 0) / xs.length;
  console.log(`${name}: n=${xs.length} median=${xs[xs.length >> 1].toFixed(2)} ms p90=${xs[Math.floor(xs.length * 0.9)].toFixed(2)} ms mean=${mean.toFixed(2)} ms`);
}
async function http(n) {
  const xs = [];
  for (let i = 0; i < n; i++) {
    const t = process.hrtime.bigint();
    const r = await fetch("http://127.0.0.1:18431/pass", { method: "POST", headers: { "content-type": "application/json" }, body: ev });
    await r.text();
    xs.push(ms(t));
  }
  return xs;
}
function proc(n, cmd, args, env) {
  const xs = [];
  for (let i = 0; i < n; i++) {
    const t = process.hrtime.bigint();
    spawnSync(cmd, args, { input: ev, cwd: proj, env: { ...process.env, ...env } });
    xs.push(ms(t));
  }
  return xs;
}
await http(20); stats("http POST (node fetch)", await http(300));
proc(5, `${dir}/fwd`, ["pass"]); stats("process forwarder (Go, posts to server)", proc(200, `${dir}/fwd`, ["pass"]));
proc(5, `${dir}/se-hook`, []); stats("se-hook process (today, hub running)", proc(100, `${dir}/se-hook`, []));
stats("se-hook process (SE_HUB_OFF=1, in-process)", proc(30, `${dir}/se-hook`, [], { SE_HUB_OFF: "1" }));
