// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { readFileSync, writeFileSync } from "node:fs";
import { dirname } from "node:path";
import { fileURLToPath } from "node:url";
import { box, info, shape } from "./draw.mjs";
import { signs } from "./signs.mjs";

const here = dirname(fileURLToPath(import.meta.url));
const svg = (kind) =>
  `<svg class="i" viewBox="0 0 16 16" fill="none" aria-hidden="true">${signs[kind]}</svg>`;
const state = (kind, words) =>
  `<span class="state" data-kind="${kind}">${svg(kind)}<span class="w">${words}</span></span>`;
const set = (name, word) =>
  `<button class="btn"><span class="icon"><svg class="i" viewBox="0 0 16 16" fill="none">${readFileSync(
    `${here}/../kit/icons/${name}.svg`,
    "utf8",
  )
    .replace(/^[\s\S]*?<svg[^>]*>|<\/svg>\s*$/g, "")
    .replace(
      /currentcolor/g,
      "currentColor",
    )}</svg><span class="w">${word}</span></span></button>`;
const rows = `<h3>Audio</h3><p>Wait for the sound card</p>${state("warning", "Another processor than Boot.")}
<h3>Disks</h3><p>Space, reading and writing</p>${state("success", "Same processor as Boot.")}
<h3>Memory</h3><p>Reads of a larger program</p>${state("error", "Not loaded: the file of this run stops half way, after the cable.")}
<h3>Network</h3><p>By cable and by Wi-Fi</p>${state("information", "A newer run exists.")}
<table><tr><th>False clock</th><td>${state("warning", "accepted")}</td><td>${state("success", "refused")}</td></tr></table><p class="acts">${set("copy", "Copy")}${set("retry", "Try again")}${set("delete", "Delete")}${set("search", "Search")}</p>`;
const ways = {
  "1 A word space, 0.26 of the text": ".state .i,.icon .i{margin-right:.26em}",
  "2 With the side of a letter, 0.34":
    ".state .i,.icon .i{margin-right:.337em}",
  "3 Half a line, 0.44": ".state .i,.icon .i{margin-right:.444em}",
  "4 As 2, information wider": ".state .i,.icon .i{margin-right:.337em}",
};
const own = (id, css) => css.replace(/\.(state|icon) /g, `#w${id} .$1 `);
writeFileSync(
  `${here}/place-2.html`,
  `<!doctype html>
<!-- SPDX-FileCopyrightText: 2026 Andrea Zorzi -->
<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->
<html lang="en" data-theme="light"><head><meta charset="utf-8"><title>The place of a sign</title><link rel="stylesheet" href="../kit/type.css"><link rel="stylesheet" href="../kit/icons.css"><style>
body{container-type:normal;width:1600px;padding:24px 40px;display:grid;grid-template-columns:repeat(4,1fr);gap:40px 48px}article{border-top:1px solid var(--color-border-structure);padding-top:10px}h2{font:500 18px/28px Barlow;margin-bottom:14px;color:var(--color-text-secondary)}h3{font:500 24px/28px Barlow;margin:10px 0 0}h3:first-of-type{margin-top:0}table{margin-top:14px}
.state,.icon{display:inline}.state .i,.icon .i{display:inline-block;width:1em;height:1em;margin:0;translate:none;vertical-align:-.140625em}.acts{margin-top:14px}
${Object.values(ways)
  .map((css, i) => own(i + 1, css))
  .join("\n")}</style></head><body>${Object.keys(ways)
    .map(
      (name, i) =>
        `<article id="w${i + 1}"><h2>${name}</h2>${
          i === 3
            ? rows.replaceAll(
                signs.information,
                shape(
                  box(2.75, 1.75, 13.25, 13.75),
                  [
                    1.25,
                    1.25,
                    0,
                    0,
                  ],
                ) + info(8, 4.25, 4),
              )
            : rows
        }</article>`,
    )
    .join("")}</body></html>`,
);
