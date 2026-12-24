// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { writeFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { signs } from "./signs.mjs";

const svg = (k) =>
  `<svg class="i" viewBox="0 0 16 16" fill="none" aria-hidden="true">${signs[k]}</svg>`;
const rows = [
  [
    "Formats",
    "success",
    "Passed",
  ],
  [
    "Lints",
    "success",
    "Passed",
  ],
  [
    "Licences",
    "error",
    "Failed: one file",
  ],
  [
    "Messages",
    "success",
    "Passed",
  ],
  [
    "Locks",
    "warning",
    "Passed: two are old",
  ],
  [
    "Unit tests",
    "success",
    "Passed",
  ],
  [
    "Long tests",
    "information",
    "Not run here",
  ],
];
const notes = [
  [
    "error",
    "The change cannot enter. Give the file a licence, then run the checks again.",
  ],
  [
    "success",
    "The result of Boot is copied.",
  ],
];
const last = (t) => {
  const i = t.lastIndexOf(" ") + 1;
  return [
    t.slice(0, i),
    t.slice(i),
  ];
};
const state = (k, t, p, gap) => {
  const s =
    p === "after"
      ? `<span class="after">${last(t)[0]}<span class="last">${last(t)[1]}${svg(k)}</span></span>`
      : `<span class="${p}">${svg(k)}<span>${t}</span></span>`;
  return `<span class="s" data-kind="${k}" style="--g:${gap}px">${s}</span>`;
};
const plans = {
  "P1 all before, 9 px": () => [
    "before",
    9,
  ],
  "P2 success after its word": (k) => [
    k === "success" ? "after" : "before",
    9,
  ],
  "P3 only what asks before": (k) => [
    k === "success" || k === "information" ? "after" : "before",
    9,
  ],
  "P4 in the margin, success after": (k) => [
    k === "success" ? "after" : "hang",
    9,
  ],
  "P5 all in the margin": () => [
    "hang",
    9,
  ],
  "P6 all after": () => [
    "after",
    9,
  ],
  "P7 farther when it asks": (k) => [
    "before",
    {
      error: 14,
      information: 7,
      success: 4,
      warning: 11,
    }[k],
  ],
  "P8 all before, 5 px": () => [
    "before",
    5,
  ],
};
const cell = ([name, f]) =>
  `<article><h2>${name}</h2><table>${rows.map(([h, k, t]) => `<tr><th scope="row">${h}</th><td>${state(k, t, ...f(k))}</td></tr>`).join("")}</table>${notes.map(([k, t]) => `<p>${state(k, t, ...f(k))}</p>`).join("")}</article>`;
writeFileSync(
  fileURLToPath(new URL("../place.html", import.meta.url)),
  `<!doctype html>
<!-- SPDX-FileCopyrightText: 2026 Andrea Zorzi -->
<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->
<html lang="en" data-theme="light"><head><meta charset="utf-8"><title>Place of the sign</title><link rel="stylesheet" href="../kit/type.css"><link rel="stylesheet" href="../kit/icons.css"><style>
body{container-type:normal;width:1664px;padding:24px 32px;display:grid;grid-template-columns:repeat(4,1fr);gap:36px 40px}article{border-top:1px solid var(--color-border-structure);padding-top:10px}h2{font:500 18px/28px Barlow;margin-bottom:6px}article p{margin:14px 0 0 32px;max-width:330px}
td,th{text-align:left;padding:8px 32px 8px 0;white-space:nowrap}th{font:500 20px/28px Barlow}.s{font-weight:500}.before{display:flex;column-gap:var(--g)}.hang{position:relative;display:block}.hang .i{position:absolute;right:calc(100% + var(--g))}.before .i,.hang .i{margin-top:5px}.last{white-space:nowrap}.last .i{display:inline-block;margin-left:var(--g);vertical-align:-2px}
.s[data-kind="error"]{color:var(--color-state-error)}.s[data-kind="warning"]{color:var(--color-state-warning)}.s[data-kind="success"]{color:var(--color-state-success)}</style></head><body>${Object.entries(plans).map(cell).join("")}</body></html>`,
);
