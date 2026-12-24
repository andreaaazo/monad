// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";
import { read } from "./result.mjs";

const here = (p) => new URL(p, import.meta.url);
const E = JSON.parse(fs.readFileSync(here("every.json"))),
  C = JSON.parse(fs.readFileSync(here("cases.json")));
const count = {};
let off = 0;
for (const { part, result } of E) {
  const d = read(result),
    v = d.verdicts;
  for (const x of v) count[x.why] = (count[x.why] ?? 0) + 1;
  count[result.kind + result.things.length] =
    (count[result.kind + result.things.length] ?? 0) + 1;
  for (const [i, x] of v.entries())
    if (x.why === "holds") {
      const n = (t) => Number(t.replace(/[^\d.-]/g, "").replace("−", "-"));
      const a = n(d.print(d.levels[0])),
        b = n(d.print(d.levels[i + 1]));
      const shown = x.number.endsWith("%")
        ? `${((Math.abs(b - a) / a) * 100).toFixed(0)}%`
        : Math.abs(b - a).toLocaleString("en-US", {
            maximumFractionDigits: d.digits,
            minimumFractionDigits: d.digits,
          });
      if (shown !== x.number) {
        off++;
        console.log(
          "written levels give",
          shown,
          "claim",
          x.number,
          part,
          result.measure,
          d.print(d.levels[0]),
          d.print(d.levels[i + 1]),
        );
      }
    }
}
console.log(count, "claims whose written levels give another number:", off);
for (const [k, r] of Object.entries(C))
  if (!Array.isArray(r)) {
    const d = read(r);
    console.log(
      k,
      d.verdicts.map((v) => v.short + " " + v.claim).join(" | "),
      d.levels.map((x) => (x === null ? "-" : d.print(x))).join(" "),
    );
  }
