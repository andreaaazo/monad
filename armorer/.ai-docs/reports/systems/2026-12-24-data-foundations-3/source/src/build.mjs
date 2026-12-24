// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";
import * as F from "./figure.mjs";
import * as R from "./result.mjs";

const here = (p) => new URL(p, import.meta.url);
const D = JSON.parse(fs.readFileSync(here("cases.json"))),
  E = JSON.parse(fs.readFileSync(here("every.json")));
const LINKS = [
  "colour",
  "fonts",
  "type",
  "space",
  "page",
  "data",
  "measures",
]
  .map((f) => `<link rel="stylesheet" href="../src/${f}.css">`)
  .join("");
export const html = (title, attributes, body, css = "") => `<!doctype html>
<html lang="en" ${attributes}><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>${R.esc(title)}</title>${LINKS}<style>${css}</style></head><body>${body}</body></html>\n`;
const BROKEN = /\b(undefined|null|NaN|Infinity)\b|\[object|\{\w+\}|\[\w+\|/;
export const save = (name, text) => {
  const words = R.plain(text.replace(/<style>.*?<\/style>/s, "")),
    broken = words.match(BROKEN) ?? text.match(/="[^"]*\b(undefined|NaN)\b/);
  if (broken)
    throw new Error(
      `${name}: "${words.slice(Math.max(0, broken.index - 40), broken.index + 40)}"`,
    );
  fs.writeFileSync(here(`../out/${name}.html`), text);
};
const TOP =
  '<header class="top"><p class="heading"><a href="/">Monad</a></p><nav aria-label="Site"><ul><li><a href="#work">Work</a></li><li><a href="#notes">Notes</a></li><li><a href="#cv">CV</a></li></ul></nav></header>';
export const page = (title, opening, body) =>
  `<div class="frame"><div class="page">${TOP}<main><div class="opening"><h1 class="title">${title}</h1>${opening}</div>${body}</main></div></div>`;
const unit = (claim, proof) =>
  `<p class="unit"><span class="claim claim-${F.sized(claim, proof)}">${claim}</span> <span class="proof">${proof}</span></p>`;
const part = (id, head, claim, proof, figure) =>
  `<section class="case" id="${id}"><h2 class="heading">${head}</h2>${claim ? unit(claim, proof) : `<p class="plain">${proof}</p>`}${figure}</section>`;
const full = (figure) =>
  figure.replace(/class="(d-figure|plot-box)/, 'class="$1 full');
export const told = (id, r) => {
  const d = R.read(r),
    figure = r.kind === "trend" ? full(F.trend(r)) : F.comparison(r);
  return R.gate(
    d,
    part(
      id,
      R.title(d),
      R.esc(d.verdicts[d.lead]?.claim ?? ""),
      R.proof(d),
      figure,
    ),
    "page",
  );
};
const counted = (id, head, list) => {
  const { claim, proof } = R.tally(list.map((r) => R.read(r)));
  return part(
    id,
    head,
    claim,
    proof,
    full(
      F.table(list, {
        label: head,
      }),
    ),
  );
};
const HOW = `<p class="body">Every run is drawn: a short line, as high as its value, from the lowest to the highest. Runs that agree draw one line.</p><p class="body">${R.ruled(D.up)} Then a step joins the two medians. A step that stops short shows how far the rule asked.</p>`;
const BY = '<p class="label secondary">Andrea Zorzi, 24 December 2026</p>';
export const CASES = [
  "up",
  "mixed",
  "down",
  "short",
];
save(
  "cases",
  html(
    "Where monados is faster, slower, or neither",
    'data-context="evidence"',
    page(
      "Where monados is faster, slower, or neither",
      BY + HOW,
      `${[
        ...CASES,
        "two",
        "one",
      ]
        .map((id) => told(id, D[id]))
        .join("")}`,
    ),
  ),
);
save(
  "trend",
  html(
    "Change over time",
    'data-context="evidence"',
    page(
      "Three trends",
      `${BY}<p class="body">Each line is one value, in order of date. The drawings of a trend share one scale, from zero.</p>`,
      `${told("ice", D.ice)}${part("fast", R.title(R.read(D.trend)), "", R.proof(R.read(D.two)), full(F.trend(D.trend)))}${told("drift", D.drift)}`,
    ),
  ),
);
const RULE = `<p class="body">${R.ruled(D.up)} Then a step joins the medians.</p>`;
save(
  "table",
  html(
    "Desktop, NVMe",
    'data-context="evidence"',
    page(
      "Fifteen measures of a disk",
      BY + RULE,
      `${counted("disks", "Desktop, NVMe", D.table)}${counted("sound", "Sound", D.sound)}`,
    ),
  ),
);
save(
  "sheet",
  html(
    "Disks: what holds and what does not",
    'data-context="evidence" data-theme="light"',
    page(
      "Disks: what holds and what does not",
      BY + HOW,
      `${told("short", D.short)}${counted("disks", "Desktop, NVMe", D.table)}`,
    ),
  ),
);
for (const theme of [
  "light",
  "dark",
])
  save(
    `readme-${theme}`,
    html(
      D.up.measure,
      `data-context="evidence" data-theme="${theme}"`,
      R.gate(
        R.read(D.up),
        `<div class="page shot"><p class="strong">${R.image(R.read(D.up)).head}</p>${F.comparison(
          D.up,
          {
            alone: true,
          },
        )}</div>`,
        "image",
      ),
      "html{width:332px}",
    ),
  );

const S = JSON.parse(fs.readFileSync(here("states.json")));
const listed = (list) =>
  list.map((s) => [
    s.say,
    typeof s.result === "string" ? D[s.result] : s.result,
    F[s.form],
  ]);
const STATES = listed(S.states),
  EDGES = listed(S.edges);
const sheet = (list) =>
  list
    .map(([k, r, f]) => `<div><p class="strong">${R.esc(k)}</p>${f(r)}</div>`)
    .join("");
for (const [n, w, cols, theme, list] of [
  [
    "states-phone",
    354,
    4,
    "light",
    STATES,
  ],
  [
    "states-phone-dark",
    354,
    4,
    "dark",
    STATES,
  ],
  [
    "states-least",
    284,
    5,
    "light",
    STATES,
  ],
  [
    "states-wide",
    1068,
    2,
    "light",
    STATES,
  ],
  [
    "states-wide-dark",
    1068,
    2,
    "dark",
    STATES,
  ],
  [
    "edges-phone",
    354,
    4,
    "light",
    EDGES,
  ],
  [
    "edges-least",
    284,
    5,
    "light",
    EDGES,
  ],
  [
    "edges-wide",
    700,
    2,
    "light",
    EDGES,
  ],
])
  save(
    n,
    html(
      "The states of a comparison",
      `data-context="evidence" data-theme="${theme}"`,
      `<div class="frame"><div class="page" style="--page-margin:40px;--page-widest:none;padding-top:40px"><div style="display:grid;gap:64px;grid-template-columns:repeat(${cols},${w}px)">${sheet(list)}</div></div></div>`,
      ".strong{margin-bottom:.5rem}",
    ),
  );
const made = [],
  refused = [];
for (const { part: p, result } of E) {
  if (result.kind !== "things") continue;
  try {
    made.push([
      `${p}: ${result.measure}`,
      result,
      F.comparison(result),
    ]);
  } catch (e) {
    refused.push(e.message);
  }
}
for (const [n, w, cols] of [
  [
    "every-least",
    284,
    8,
  ],
  [
    "every-phone",
    354,
    8,
  ],
  [
    "every-wide",
    700,
    5,
  ],
  [
    "every-full",
    1068,
    4,
  ],
])
  save(
    n,
    html(
      "Every result",
      'data-context="evidence" data-theme="light"',
      `<div class="frame"><div class="page" style="--page-margin:40px;--page-widest:none;padding-top:40px"><div style="display:grid;gap:48px;grid-template-columns:repeat(${cols},${w}px)">${made.map(([k, , f]) => `<div><p class="data">${R.esc(k)}</p>${f}</div>`).join("")}</div></div></div>`,
    ),
  );
const parts = Map.groupBy(
  E,
  (e) => `${e.from}, ${e.part}, ${e.result.things.map((t) => t.name).join()}`,
);
save(
  "every-table",
  html(
    "Every result, in tables",
    'data-context="evidence"',
    page(
      "Every result",
      "",
      [
        ...parts,
      ]
        .map(
          ([k, list]) =>
            `<section class="case"><h2 class="heading">${R.esc(k)}</h2>${full(
              F.table(
                list.map((e) => e.result),
                {
                  label: k,
                },
              ),
            )}</section>`,
        )
        .join(""),
    ),
  ),
);
save(
  "specimen",
  html(
    "The colours of data",
    'data-context="evidence"',
    page(
      "The colours of data",
      "",
      `${told("share", D.share)}${told("chroma", D.chroma)}`,
    ),
  ),
);
console.log(
  "results drawn on a page:",
  made.length,
  "refused:",
  refused.length,
  refused.join(" | "),
);
