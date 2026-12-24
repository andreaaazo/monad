// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";
import * as R from "./result.mjs";

const load = (p) => JSON.parse(fs.readFileSync(new URL(p, import.meta.url)));
const plain = (x) =>
  typeof x === "string"
    ? x.replaceAll("\u00a0", " ")
    : Array.isArray(x)
      ? x.map(plain)
      : x && typeof x === "object"
        ? Object.fromEntries(
            Object.entries(x).map(([k, v]) => [
              k,
              plain(v),
            ]),
          )
        : x;
export const MEDIA = [
  "cover",
  "sheet",
  "slide",
];
export const given = (r) => {
  const d = R.read(r);
  return plain({
    alt: R.heard(d),
    groups: d.groups.map((g, k) => ({
      level: d.levels[k],
      name: g.name,
      runs: g.runs,
      value: d.level(k),
    })),
    heads: R.HEADS,
    holds: d.verdicts[d.lead].why === "holds",
    measure: r.measure,
    tries: Object.fromEntries(
      MEDIA.map((m) => [
        m,
        R.canvas(d, m),
      ]),
    ),
  });
};
const D = load("cases.json"),
  every = load("every.json").filter(
    ({ result: r }) => r.kind === "things" && r.things.length === 2,
  ),
  refused = [],
  told = every.flatMap(({ part, result }) => {
    try {
      return [
        {
          part,
          ...given(result),
        },
      ];
    } catch (why) {
      refused.push(`${part}, ${result.measure}: ${why.message}`);
      return [];
    }
  });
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
    every: told,
    refused,
  }),
);
