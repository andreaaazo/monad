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
<html lang="en" ${attributes}><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>${title}</title>${LINKS}<style>${css}</style></head><body>${body}</body></html>\n`;
export const save = (name, text) =>
  fs.writeFileSync(here(`../out/${name}.html`), text);
const TOP =
  '<header class="top"><p class="heading"><a href="/">Monad</a></p><nav aria-label="Site"><ul><li><a href="#work">Work</a></li><li><a href="#notes">Notes</a></li><li><a href="#cv">CV</a></li></ul></nav></header>';
export const page = (title, opening, body) =>
  `<div class="frame"><div class="page">${TOP}<main><div class="opening"><h1 class="title">${title}</h1>${opening}</div>${body}</main></div></div>`;
const FIELD = 33 * 16,
  MEASURE = 32 * 16,
  CLAIM = {
    2: 58,
    3: 98,
    4: 138,
  };
const sized = (claim, proof) =>
  Math.max(
    2,
    ...[
      3,
      4,
    ].filter(
      (n) => n <= F.rows(proof, MEASURE) && F.claimed(claim, CLAIM[n]) <= FIELD,
    ),
  );
const unit = (claim, proof) =>
  `<p class="unit"><span class="claim claim-${sized(claim, proof)}">${claim}</span> <span class="proof">${proof}</span></p>`;
const part = (id, head, claim, proof, figure) =>
  `<section class="case" id="${id}"><h2 class="heading">${head}</h2>${claim ? unit(claim, proof) : `<p class="plain">${proof}</p>`}${figure}</section>`;
export const told = (id, r) => {
  const d = R.read(r);
  return part(
    id,
    R.title(d),
    d.verdicts[d.lead].claim,
    R.proof(d),
    F.comparison(r),
  );
};
const two = (r) => {
  const d = R.read(r),
    [low, high] = d.groups.map((g) => g.runs),
    all = low.length + high.length,
    of = (runs) =>
      `${runs.length} of ${all} ${r.each}s, from ${d.print(Math.min(...runs))} to ${d.amount(Math.max(...runs))}`;
  return `${r.phrase[0].toUpperCase()}${r.phrase.slice(1)}: ${of(low)}, and ${of(high)}, ${r.conditions.map((c) => c.long).join(", ")}. Nothing lies between. Each result is the median of 3 moves, whose runs were not kept.`;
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
      `${CASES.map((id) => told(id, D[id])).join("")}${part("two", R.title(R.read(D.two)), "", two(D.two), F.comparison(D.two))}${told("one", D.one)}`,
    ),
  ),
);
const ICE =
  "Fetterer, F., Knowles, K., Meier, W. N., Savoie, M., Windnagel, A. K. and Stafford, T. (2025). Sea Ice Index, version 4 (G02135). National Snow and Ice Data Center. Monthly extent, northern hemisphere, read on 24 December 2026.";
const ice = R.read(D.ice),
  [sept, march] = ice.verdicts,
  others = F.changes(D.ice).filter(
    (c) => !D.ice.claims.series.includes(c.name),
  );
const fast = D.trend.series.at(-1).runs,
  cut = R.read(D.two).groups[0].runs.length;
save(
  "trend",
  html(
    "Change over time",
    'data-context="evidence"',
    page(
      "Two trends",
      `${BY}<p class="body">Each line is one value, in order of date. The drawings of a trend share one scale, from zero.</p>`,
      part(
        "ice",
        R.title(ice),
        sept.claim,
        `${D.ice.phrase}: ${ice.amount(sept.to)}, from ${ice.print(sept.from)}. Medians of the last ten years and of the first ten, 1979 to 2026. In March\u00a0${march.short}; in ${others.map((c) => `${c.name}\u00a0${c.word}`).join(", in ")}.`,
        `<div class="d-figure full">${F.trend(D.ice)}<p class="d-note">${ICE}</p></div>`,
      ) +
        part(
          "fast",
          "The silence of <code>fast</code> falls in two, and the date does not say which",
          "",
          `${cut} of ${fast.length} results of <code>fast</code> are ${Math.round(Math.max(...R.read(D.two).groups[0].runs))} ms or less, with simulated radios. The other ${fast.length - cut} are ${Math.round(Math.min(...R.read(D.two).groups[1].runs))} or more, like nearly all of the NixOS default and <code>saving</code>. Each is the median of 3 moves, whose runs were not kept.`,
          `<div class="d-figure full">${F.trend(D.trend)}</div>`,
        ),
    ),
  ),
);
const count = F.held(D.table);
const RULE = `<p class="body">${R.ruled(D.up)} Then a step joins the medians.</p>`;
save(
  "table",
  html(
    "Desktop, NVMe",
    'data-context="evidence"',
    page(
      "Fifteen measures of a disk",
      BY + RULE,
      `<section class="case" id="disks"><h2 class="heading">Desktop, NVMe</h2>${unit(`${count.yes} of ${count.of}`, `differences hold between monados and the disko default, with a simulated disk: ${count.yes - count.against} in favour of monados, ${count.against} against. Medians of 3 runs each.`)}${F.table(
        D.table,
        {
          label: "Desktop, NVMe",
        },
      ).replace(
        'class="plot-box"',
        'class="plot-box full"',
      )}</section><section class="case" id="sound"><h2 class="heading">Sound</h2><p class="plain">Two settings of monados against the NixOS default, with a simulated sound card.</p>${F.table(
        D.sound,
        {
          label: "Sound",
        },
      )}</section>`,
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
      `${told("short", D.short)}<section class="case" id="disks"><h2 class="heading">Desktop, NVMe: ${count.yes} of ${count.of} differences hold</h2>${F.table(
        D.table,
        {
          label: "Desktop, NVMe",
        },
      )}</section>`,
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
      `<div class="page shot"><p class="strong">${D.up.measure}: ${R.read(D.up).verdicts[0].short}</p>${F.comparison(
        D.up,
        {
          alone: true,
        },
      )}</div>`,
      "html{width:288px}",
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
    .map(([k, r, f]) => `<div><p class="strong">${k}</p>${f(r)}</div>`)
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
      `<div class="frame"><div class="page" style="--page-margin:40px;--page-widest:none;padding-top:40px"><div style="display:grid;gap:48px;grid-template-columns:repeat(${cols},${w}px)">${made.map(([k, , f]) => `<div><p class="data">${k}</p>${f}</div>`).join("")}</div></div></div>`,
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
            `<section class="case"><h2 class="heading">${k}</h2>${F.table(
              list.map((e) => e.result),
              {
                label: k,
              },
            ).replace('class="plot-box"', 'class="plot-box full"')}</section>`,
        )
        .join(""),
    ),
  ),
);
const share = R.read(D.share);
save(
  "specimen",
  html(
    "The colours of data",
    'data-context="evidence"',
    page(
      "The colours of data",
      "",
      part(
        "share",
        "Signal Violet is as vivid as sRGB allows",
        "100%",
        `of the largest chroma that sRGB shows at the lightness and hue of Signal Violet. Resonance Ember uses ${share.print(share.levels[1])}%, Flux Blue ${share.print(share.levels[2])}%. Each is computed, so it has one value.`,
        F.comparison(D.share),
      ) +
        part(
          "chroma",
          "Each hue is most vivid at a lightness of its own",
          "",
          "Signal Violet reaches a chroma of 0.29 in sRGB, near a lightness of 0.55. Resonance Ember reaches 0.18, near 0.75. Computed at 19 steps of lightness.",
          `<div class="d-figure full">${F.trend(D.chroma)}</div>`,
        ),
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
