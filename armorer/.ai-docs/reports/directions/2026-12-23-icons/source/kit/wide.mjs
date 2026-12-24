// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { writeFileSync } from "node:fs";
import { resolve } from "node:path";
import { pathToFileURL } from "node:url";

const route = resolve(process.argv[2]);
const { versions } = await import(pathToFileURL(`${route}/wide.mjs`));
const four = [
  "error",
  "warning",
  "success",
  "information",
];
const words = {
  error: "Not loaded: no file.",
  information: "A newer run exists.",
  success: "Same processor.",
  warning: "Another processor.",
};
const svg = (body, px) =>
  `<svg class="i" style="width:${px}px;height:${px}px" viewBox="0 0 16 16" fill="none" aria-hidden="true">${body}</svg>`;
writeFileSync(
  `${route}/wide.json`,
  JSON.stringify(
    Object.fromEntries(
      Object.entries(versions).map(([k, v]) => [
        k,
        v.signs,
      ]),
    ),
  ),
);
const cell = ([name, v]) =>
  `<article><h2>${name}</h2><p class="big">${four.map((k) => svg(v.signs[k], 64)).join("")}</p><p class="row">${four.map((k) => svg(v.signs[k], 18)).join("")}<span class="soft">${four.map((k) => svg(v.signs[k], 18)).join("")}</span></p>${v.list ?? four.map((k) => `<p class="state" data-kind="${k}">${svg(v.signs[k], 18)}<span class="w">${words[k]}</span></p>`).join("")}</article>`;
writeFileSync(
  `${route}/wide.html`,
  `<!doctype html>
<!-- SPDX-FileCopyrightText: 2026 Andrea Zorzi -->
<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->
<html lang="en" data-theme="light"><head><meta charset="utf-8"><title>Wide sheet</title><link rel="stylesheet" href="../kit/type.css"><link rel="stylesheet" href="../kit/icons.css"><style>
body{container-type:normal;width:1600px;padding:24px 32px;display:grid;grid-template-columns:repeat(4,1fr);gap:28px 32px}article{border-top:1px solid var(--color-border-structure);padding-top:10px}h2{font:500 18px/28px Barlow;margin-bottom:10px}.big,.row,.soft{display:flex;gap:14px;align-items:center}.row{margin:12px 0 8px}.soft{filter:blur(1px);margin-left:14px}article .state{display:flex}</style></head><body>${Object.entries(versions).map(cell).join("")}</body></html>`,
);
console.log(Object.keys(versions).length, "versions");
