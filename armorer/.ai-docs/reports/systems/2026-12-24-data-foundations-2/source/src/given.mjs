// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";
import * as R from "./result.mjs";

const load = (p) => JSON.parse(fs.readFileSync(new URL(p, import.meta.url)));
const plain = (t) => t.replaceAll("\u00a0", " ");
export const given = (r) => {
  const d = R.read(r),
    v = d.verdicts[d.lead];
  return {
    better: r.better ?? "",
    claim: plain(v.claim),
    conditions: r.conditions,
    digits: d.digits,
    each: r.each,
    groups: d.groups.map((g, k) => ({
      level: d.levels[k],
      name: g.name,
      runs: g.runs,
      said: plain(R.says(g)),
      value: g.runs.length ? d.print(d.levels[k]) : "",
    })),
    left: v.left,
    measure: r.measure,
    needs: R.needs(d).map((n) => ({
      ...n,
      or: n.or && plain(n.or),
      say: plain(n.say),
    })),
    phrase: r.phrase ?? "",
    statistic: r.statistic,
    unit: r.unit,
    why: v.why,
    word: v.word,
  };
};
const D = load("cases.json");
const every = load("every.json").filter(
  ({ result: r }) => r.kind === "things" && r.things.length === 2,
);
fs.writeFileSync(
  new URL("../canvas/given.json", import.meta.url),
  JSON.stringify({
    cases: Object.fromEntries(
      [
        "up",
        "mixed",
        "down",
        "short",
      ].map((k) => [
        k,
        given(D[k]),
      ]),
    ),
    every: every.map(({ part, result }) => ({
      part,
      ...given(result),
    })),
  }),
);
