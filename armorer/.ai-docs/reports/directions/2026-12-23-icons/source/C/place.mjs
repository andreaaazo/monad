// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { writeFileSync } from "node:fs";
import { dirname } from "node:path";
import { fileURLToPath } from "node:url";
import { signs } from "./signs.mjs";

const here = dirname(fileURLToPath(import.meta.url));
const svg = (kind) =>
  `<svg class="i" viewBox="0 0 16 16" fill="none" aria-hidden="true">${signs[kind]}</svg>`;
const state = (kind, words) =>
  `<span class="state" data-kind="${kind}">${svg(kind)}<span class="w">${words}</span></span>`;
const rows = `<h3>Audio</h3><p>Wait for the sound card</p>${state("warning", "Another processor than Boot.")}
<h3>Disks</h3><p>Space, reading and writing</p>${state("success", "Same processor as Boot.")}
<h3>Memory</h3><p>Reads of a larger program</p>${state("error", "Not loaded: the file of this run stops half way, after the cable.")}
<h3>Network</h3><p>By cable and by Wi-Fi</p>${state("information", "A newer run exists.")}
<table><tr><th>False clock</th><td>${state("warning", "accepted")}</td><td>${state("success", "refused")}</td></tr></table>`;
const ways = {
  "1 On the baseline, a word space": "",
  "2 On the baseline, half an em": ".state{column-gap:.444em}",
  "3 As a letter, no space": ".state{column-gap:.06em}",
  "4 In the run of the sentence":
    ".state{display:inline}.state .i{display:inline-block;translate:none;vertical-align:-.140625em;margin-right:.26em}",
  "5 After its word":
    ".state{display:inline}.state .i{display:inline-block;translate:none;vertical-align:-.140625em;margin-left:.26em}.state{direction:ltr}",
  "6 On the middle of the line": ".state .i{translate:0 .28em}",
  "7 A hair under the line": ".state .i{translate:0 .2em}",
  "8 Hung in the margin": ".state{margin-left:-1.26em}",
};
const own = (id, css) => css.replace(/\.state/g, `#w${id} .state`);
writeFileSync(
  `${here}/place.html`,
  `<!doctype html>
<!-- SPDX-FileCopyrightText: 2026 Andrea Zorzi -->
<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->
<html lang="en" data-theme="light"><head><meta charset="utf-8"><title>The place of a sign</title><link rel="stylesheet" href="../kit/type.css"><link rel="stylesheet" href="../kit/icons.css"><style>
body{container-type:normal;width:1600px;padding:24px 40px;display:grid;grid-template-columns:repeat(4,1fr);gap:40px 48px}article{border-top:1px solid var(--color-border-structure);padding-top:10px}h2{font:500 18px/28px Barlow;margin-bottom:14px;color:var(--color-text-secondary)}h3{font:500 24px/28px Barlow;margin:10px 0 0}h3:first-of-type{margin-top:0}table{margin-top:14px}
.state{display:inline-grid;grid-template-columns:1em auto;column-gap:.26em;align-items:baseline;vertical-align:baseline}.state .i{width:1em;height:1em;margin:0;translate:0 .140625em}.state>.w{align-self:auto}td .state{justify-content:end}
${Object.values(ways)
  .map((css, i) => own(i + 1, css))
  .join("\n")}</style></head><body>${Object.keys(ways)
    .map(
      (name, i) =>
        `<article id="w${i + 1}"><h2>${name}</h2>${i === 4 ? rows.replace(/(<svg[\s\S]*?<\/svg>)(<span class="w">[\s\S]*?<\/span>)/g, "$2$1") : rows}</article>`,
    )
    .join("")}</body></html>`,
);
