// Step 4.1 tools: checks on the function structure, the function DSM, and its clusters.
// Run: node --experimental-strip-types step41.ts > step41.out.json
import { readFileSync } from "node:fs";
import { clusterDsm } from "../dsm.ts";

type Fn = { id: string; name: string; reqs: string[]; in: string[]; out: string[] };
const d = JSON.parse(readFileSync(new URL("./functions.json", import.meta.url), "utf8"));
const fns: Fn[] = d.functions;
const flows: Record<string, { kind: string; type: string; from?: string; to?: string }> = d.flows;

const findings: string[] = [];
// Closure: each flow has a producer and a consumer (a function or an outside end).
for (const [id, f] of Object.entries(flows)) {
  const prod = fns.filter((x) => x.out.includes(id)).length + (f.from ? 1 : 0);
  const cons = fns.filter((x) => x.in.includes(id)).length + (f.to ? 1 : 0);
  if (!prod) findings.push(`flow ${id}: no producer`);
  if (!cons) findings.push(`flow ${id}: no consumer`);
}
// Every flow a function names exists and is typed.
for (const x of fns) for (const id of [...x.in, ...x.out]) if (!flows[id]) findings.push(`${x.id}: unknown flow ${id}`);
// Output differs from input: a function must give out something it does not take in.
for (const x of fns) if (!x.out.some((o) => !x.in.includes(o))) findings.push(`${x.id}: no new output`);
// Every F requirement in force has a function (F47 is backlogged).
const fr = ["F1","F4","F7","F8","F10","F11","F13","F15","F17","F22","F26","F29","F31","F32","F33","F37","F43","F44","F51","F53","F54","F55","F56","F57","F58","F59","F60","F61","F62","F63","F64"];
for (const r of fr) if (!fns.some((x) => x.reqs.some((q) => q === r || q.startsWith(r + ".")))) findings.push(`${r}: no function`);
// No function names a technology.
const tech = /\b(git|claude|copilot|winget|apt|python|node|markdown|yaml|html|go|obsidian|github|hooks?)\b/i;
for (const x of fns) if (tech.test(x.name)) findings.push(`${x.id}: names a technology`);

// Shared stores: a store read or written by more than a quarter of the functions is a bus.
// It becomes an interface in 5.5, and it would glue every cluster together, so the DSM leaves it out.
const users = (id: string) => fns.filter((x) => x.in.includes(id) || x.out.includes(id)).length;
const bus = Object.entries(flows).filter(([id, f]) => f.kind === "T" && users(id) > fns.length / 4).map(([id]) => id);

// The function DSM: a mark where one function's output is another's input, bus stores left out.
const edges: Record<string, string[]> = {};
for (const a of fns) edges[a.id] = fns.filter((b) => b.id !== a.id && a.out.some((o) => !bus.includes(o) && b.in.includes(o))).map((b) => b.id);
const dsm = clusterDsm(fns.map((x) => x.id), edges);
const clusters: Record<string, string[]> = {};
for (const x of fns) (clusters[dsm.cluster[x.id]] ??= []).push(x.id);

const renames = fns.filter((x) => x.reqs.filter((r) => r.startsWith("F")).length === 1 && x.reqs.length === 1).map((x) => x.id);
const enabling = fns.filter((x) => x.reqs.length === 0).map((x) => x.id);
console.log(JSON.stringify({ findings, bus: bus.map((b) => ({ store: b, users: users(b) })), clusters, order: dsm.order, edges, renames, enabling }, null, 1));

// Level two: the clusters themselves, clustered by the flows between them.
const of: Record<string, string> = dsm.cluster;
const cl = Object.keys(clusters);
const cEdges: Record<string, string[]> = {};
for (const c of cl) cEdges[c] = [...new Set(clusters[c].flatMap((f) => edges[f]).map((f) => of[f]).filter((x) => x !== c))];
const top = clusterDsm(cl, cEdges);
const level2: Record<string, string[]> = {};
for (const c of cl) (level2[top.cluster[c]] ??= []).push(...clusters[c]);
console.error(JSON.stringify(level2));
