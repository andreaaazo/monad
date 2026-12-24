// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { readFileSync, writeFileSync } from "node:fs";

const versions = JSON.parse(readFileSync("out/versions.json", "utf8"));
const s = (body, px) =>
  `<svg width="${px}" height="${px}" viewBox="0 0 16 16" fill="none">${body}</svg>`;
const words = {
  error: "Not loaded",
  info: "A newer run",
  success: "Copied",
  warning: "Compare with care",
};
const row = ([name, v]) =>
  `<div class="r"><p>${name}</p><div class="big">${Object.values(v)
    .map((b) => s(b, 96))
    .join("")}</div><div class="big">${Object.values(v)
    .map((b) => s(b, 36))
    .join("")}</div><div class="big">${Object.values(v)
    .map((b) => s(b, 18))
    .join("")}</div><div class="t">${Object.entries(v)
    .map(
      ([k, b]) =>
        `<span style="color:var(--color-state-${k})"><span class="icon-tie">${b ? `<svg class="icon" viewBox="0 0 16 16" fill="none">${b}</svg>` : ""}<span>${words[k]}</span></span></span>`,
    )
    .join("")}</div></div>`;
const shown = [
  "The route, as chosen",
  "Signed: corners and check of the set",
];
const two = [
  versions["0 route A, as chosen"],
  versions["5 signed"],
].map((v, i) => [
  shown[i],
  v,
]);
const all = [
  [
    "Corners of 0.75",
    "1",
  ],
  [
    "The check of the set",
    "2",
  ],
  [
    "The check, larger",
    "3",
  ],
  [
    "A longer cross",
    "4",
  ],
].map(([t, k]) => [
  t,
  versions[Object.keys(versions).find((n) => n.startsWith(k))],
]);
const page = (rows) =>
  `<!doctype html><!-- SPDX-FileCopyrightText: 2026 Andrea Zorzi --><!-- SPDX-License-Identifier: AGPL-3.0-or-later --><html lang="en"><meta charset="utf-8"><title>The four signs</title><link rel="stylesheet" href="../src/fonts.css"><link rel="stylesheet" href="../armorer.css"><link rel="stylesheet" href="../src/icon.css"><style>body{margin:0;padding:16px 32px;font:500 18px/28px Inter;color:var(--color-text-primary);background:var(--color-surface-page)}p{margin:0;width:180px;flex:none}.t{flex:none}.r{display:flex;align-items:center;gap:40px;padding:16px 0}.big{display:flex;gap:16px;align-items:center}.t{display:grid;grid-template-columns:auto auto;gap:4px 32px;white-space:nowrap}</style><body>${rows.map(row).join("")}</body></html>`;
writeFileSync("out/four.html", page(two));
writeFileSync(
  "out/four-wide.html",
  page([
    two[0],
    ...all,
    two[1],
  ]),
);
writeFileSync(
  "out/grey.html",
  `<!doctype html><!-- SPDX-FileCopyrightText: 2026 Andrea Zorzi --><!-- SPDX-License-Identifier: AGPL-3.0-or-later --><html lang="en"><meta charset="utf-8"><title>Grey</title><style>body{margin:0;padding:24px;display:flex;gap:32px;background:#f2f2f2;color:#555}</style><body>${[
    "info",
    "error",
    "success",
    "warning",
  ]
    .map((k) => s(versions["5 signed"][k], 18))
    .join("")}</body></html>`,
);
