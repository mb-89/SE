// 5.5 Propose: cluster the seed elements by IGTA-plus (dsm.ts), deterministic.
import { readFileSync, writeFileSync } from "node:fs";
import { clusterDsm } from "../ch4/dsm.ts";
const s = JSON.parse(readFileSync(new URL("./seed.json", import.meta.url), "utf8"));
const fixed: Record<string, string> = s.fixed ?? {};
const d = clusterDsm(s.elements, s.edges, fixed);
const groups: Record<string, string[]> = {};
for (const e of d.order) (groups[d.cluster[e] || e] ??= []).push(e);
writeFileSync(new URL("./step55.out.json", import.meta.url), JSON.stringify({ order: d.order, groups }, null, 1));
console.log(Object.keys(groups).length, "groups");
