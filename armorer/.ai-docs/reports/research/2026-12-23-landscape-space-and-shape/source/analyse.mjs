// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";

const { pages, tables } = JSON.parse(fs.readFileSync(process.argv[2], "utf8"));
const near = (gap, unit) => {
  const k = Math.round(gap / unit);
  return k >= 1 && Math.abs(gap - k * unit) <= 0.5;
};
const share = (gaps, unit) =>
  Math.round((100 * gaps.filter((g) => near(g, unit)).length) / gaps.length);
const median = (list) =>
  [
    ...list,
  ].sort((a, b) => a - b)[Math.floor(list.length / 2)];
const mode = (list) => {
  const t = new Map();
  for (const v of list) t.set(v, (t.get(v) || 0) + 1);
  return [
    ...t,
  ].sort((a, b) => b[1] - a[1])[0];
};
console.log(
  "gaps: page | text/line | n | % whole lines | % half lines | % of 8 px | % of 4 px | commonest gap between paragraphs, in lines",
);
const withGaps = pages.filter((p) => p.gaps && p.gaps.length >= 10);
for (const p of withGaps) {
  const pp = p.paragraphs.length ? mode(p.paragraphs) : null;
  console.log(
    `${p.name} | ${p.size}/${p.line} | ${p.gaps.length} | ${share(p.gaps, p.line)} | ${share(p.gaps, p.line / 2)} | ${share(p.gaps, 8)} | ${share(p.gaps, 4)} | ${pp ? `${pp[0]} px = ${(pp[0] / p.line).toFixed(2)}` : "none"}`,
  );
}
console.log(
  `pages with 10 gaps or more: ${withGaps.length}; half or more on whole lines: ${withGaps.filter((p) => share(p.gaps, p.line) >= 50).length}; half or more on 8 px: ${withGaps.filter((p) => share(p.gaps, 8) >= 50).length}`,
);
for (const p of pages.filter((p) => p.touching))
  console.log(
    `paragraphs that touch, with no gap: ${p.name}, ${p.touching} of ${p.paragraphPairs}`,
  );
const pp = pages
  .filter((p) => p.paragraphs?.length)
  .map((p) => mode(p.paragraphs)[0] / p.line);
console.log(
  `pages with paragraph gaps: ${pp.length}; from ${Math.min(...pp).toFixed(2)} to ${Math.max(...pp).toFixed(2)} lines; at one line: ${pp.filter((r) => Math.abs(r - 1) < 0.02).length}`,
);
console.log(
  "\nboxes: page | boxes | rounded | blurred shadow | ring drawn as shadow | full border",
);
const withBoxes = pages.filter((p) => p.boxes >= 10);
for (const p of withBoxes)
  console.log(
    `${p.name} | ${p.boxes} | ${p.rounded} | ${p.blurred} | ${p.ring} | ${p.bordered}`,
  );
console.log(
  `pages with 10 boxes or more: ${withBoxes.length}; median share rounded: ${Math.round(100 * median(withBoxes.map((p) => p.rounded / p.boxes)))}%; with no rounded box: ${withBoxes.filter((p) => !p.rounded).length}; with no blurred shadow: ${withBoxes.filter((p) => !p.blurred).length}`,
);
console.log("\ntables: system | row pitch | line | rows in lines");
for (const t of tables)
  console.log(
    `${t.name} | ${t.pitch} | ${t.text}/${t.line} | ${(t.pitch / t.line).toFixed(2)}`,
  );
