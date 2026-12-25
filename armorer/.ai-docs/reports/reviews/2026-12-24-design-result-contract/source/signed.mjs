// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

import fs from "node:fs";
import { pathToFileURL } from "node:url";

const [, , reading, file, mode] = process.argv;
if (
  !file ||
  ![
    "check",
    "write",
  ].includes(mode)
) {
  console.error(
    "usage: node signed.mjs <result.mjs of the signed trial> <signed.jsonl> check|write",
  );
  process.exit(64);
}
const R = await import(pathToFileURL(reading));
const text = (html) => R.plain(String(html).replace(/<\/?code>/g, "`"));
const tried = (make) => {
  try {
    return make();
  } catch {
    return "REFUSED";
  }
};
const joined = (parts) =>
  [
    parts,
  ]
    .flat(2)
    .join("/");
const forms = (d, medium) =>
  tried(() =>
    R.canvas(d, medium).map((p) =>
      [
        p.claim,
        joined(p.proof),
        joined(p.label),
        joined(p.zero),
      ].join(" | "),
    ),
  );
const told = (input) => {
  const d = tried(() => R.read(input));
  if (d === "REFUSED")
    return {
      input,
      refused: true,
    };
  return {
    alone: tried(() =>
      text(
        R.proof(d, {
          alone: true,
        }),
      ),
    ),
    cover: forms(d, "cover"),
    foot: input.kind === "answers" ? "" : text(R.under(d)),
    input,
    lead: d.verdicts.length ? d.lead : -1,
    page: tried(() => text(R.proof(d))),
    slide: forms(d, "slide"),
    title: tried(() => text(R.title(d))),
    verdicts: d.verdicts.map((v) =>
      [
        v.why,
        v.claim,
        v.short,
      ].join(" | "),
    ),
  };
};
const lines = fs
  .readFileSync(file, "utf8")
  .split("\n")
  .filter(Boolean)
  .map((line) => JSON.parse(line));
const made = lines.map(({ input }) => told(input));
if (mode === "write") {
  fs.writeFileSync(file, `${made.map((x) => JSON.stringify(x)).join("\n")}\n`);
  console.log(`${made.length} results written`);
} else {
  const other = made.filter(
    (x, i) => JSON.stringify(x) !== JSON.stringify(lines[i]),
  );
  for (const { input } of other) console.log(`differs: ${input.measure}`);
  console.log(`${made.length} results, ${other.length} different`);
  process.exitCode = other.length ? 1 : 0;
}
