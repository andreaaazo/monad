// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { readFileSync, writeFileSync } from "node:fs";

const versions = JSON.parse(readFileSync("out/versions.json", "utf8"));
const set = (n) =>
  readFileSync(`set/${n}.svg`, "utf8").replace(
    /^[\s\S]*?<svg[^>]*>|<\/svg>\s*$/g,
    "",
  );
const s = (body, px) =>
  `<svg width="${px}" height="${px}" viewBox="0 0 16 16" fill="none">${body}</svg>`;
const beside = [
  "copy",
  "retry",
  "delete",
  "search",
  "check-mark",
  "cross",
];
const word = {
  error: "Not loaded",
  info: "A newer run",
  success: "Copied",
  warning: "Compare with care",
};
const css = `body{margin:0;padding:24px;width:1392px;font:500 18px/28px Inter;color:var(--color-text-primary)} p{margin:0} .r{display:flex;align-items:center;gap:20px;padding:10px 0;border-bottom:1px solid var(--color-border-control)} .n{width:210px} .big{display:flex;gap:14px} .t{display:grid;grid-template-columns:auto auto;gap:2px 24px} .t span svg{vertical-align:calc((1cap - 1em)/2);margin-right:8px}`;
const row = ([name, v]) =>
  `<div class="r"><p class="n">${name}</p><div class="big">${Object.values(v)
    .map((b) => s(b, 96))
    .join("")}</div><div class="big">${[
    ...Object.values(v),
    ...beside.map(set),
  ]
    .map((b) => s(b, 36))
    .join("")}</div><div class="t">${Object.entries(v)
    .map(
      ([k, b]) =>
        `<span style="color:var(--color-state-${k})">${s(b, 18)}${word[k]}</span>`,
    )
    .join("")}</div></div>`;
writeFileSync(
  "out/signs.html",
  `<!doctype html><!-- SPDX-FileCopyrightText: 2026 Andrea Zorzi --><!-- SPDX-License-Identifier: AGPL-3.0-or-later --><html lang="en" data-theme="light"><meta charset="utf-8"><title>Signs</title><link rel="stylesheet" href="../src/fonts.css"><link rel="stylesheet" href="../armorer.css"><style>${css}</style><body>${Object.entries(versions).map(row).join("")}</body></html>`,
);
