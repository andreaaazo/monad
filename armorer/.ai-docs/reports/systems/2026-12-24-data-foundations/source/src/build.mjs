// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";
import * as F from "./figure.mjs";

const D = JSON.parse(fs.readFileSync(new URL("cases.json", import.meta.url)));
const NAMES = [
  "disko default",
  "monados",
];
const LINKS = [
  "colour",
  "fonts",
  "type",
  "page",
  "measures",
  "data",
]
  .map((f) => `<link rel="stylesheet" href="../src/${f}.css">`)
  .join("");
const html = (title, attributes, body, css = "") => `<!doctype html>
<html lang="en" ${attributes}><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>${title}</title>${LINKS}<style>${css}</style></head><body>${body}</body></html>\n`;
const save = (name, text) =>
  fs.writeFileSync(new URL(`../out/${name}.html`, import.meta.url), text);
const TOP =
  '<header class="top"><p class="heading">Monad</p><nav aria-label="Site"><ul><li><a href="#work">Work</a></li><li><a href="#notes">Notes</a></li><li><a href="#cv">CV</a></li></ul></nav></header>';
const page = (title, opening, body) =>
  `<div class="frame"><div class="page">${TOP}<main><div class="opening"><h1 class="title">${title}</h1>${opening}</div>${body}</main></div></div>`;
const bound = (t) =>
  t
    .replace(
      /(\d) (?=(?:MiB\/s|µs|ms|KiB|GiB|runs|results|million|moves|steps)\b)/g,
      "$1\u00a0",
    )
    .replace("million km", "million\u00a0km");
const unit = (claim, proof, size = 3) =>
  `<p class="unit"><span class="lead"><span class="claim claim-${size}${/[a-z]/.test(claim) ? " words" : ""}">${claim}</span></span> <span class="proof">${bound(proof)}</span></p>`;
const part = (id, head, claim, proof, figure, rest = "", size = 3) =>
  `<section class="case" id="${id}"><h2 class="heading">${head}</h2>${unit(claim, proof, size)}${figure}${rest}</section>`;
export const CASES = [
  [
    "up",
    "Without AES in the processor, monados reads a large file faster",
    "+227%",
    "in the speed to read a large file: 1291 MiB/s with monados, 395 with the disko default, medians of 3 runs each. It holds: more than 10%, and no run mixes.",
  ],
  [
    "mixed",
    "Writing a large file, neither is clearly faster",
    "Not clear",
    "in the speed to write a large file: 560 MiB/s with monados, 580 with the disko default, medians of 3 runs each. It does not hold: the runs mix.",
  ],
  [
    "down",
    "monados writes the programs slower",
    "−34%",
    "in the speed to write the programs: 357 MiB/s with monados, 540 with the disko default, medians of 3 runs each. It holds: more than 10%, and no run mixes.",
  ],
  [
    "short",
    "Small reads on a SATA SSD come apart, by less than the rule asks",
    "Not clear",
    "in the median wait of a read of 4 KiB: 200 µs with monados, 214 with the disko default, medians of 3 runs each. It does not hold: 7%, and the rule asks 10%.",
  ],
  [
    "two",
    "With <code>fast</code>, the network goes silent for one of two times",
    "Two waits",
    "while moving to another access point: 15 results from 139 to 146 ms, 15 from 225 to 264. The same processor gives both. Each result is the median of 3 moves.",
  ],
  [
    "one",
    "Memory that shrinks to a third: one run of each",
    "One run",
    "of each, so nothing is claimed: 99 reads of 100 take less than 102 µs with monados, 289 with the NixOS default, in a machine with 2 GiB of RAM.",
  ],
];
const HOW =
  '<p class="body">Each value is a measurement we ran more than once. Every run is drawn: a short line, as high as its value, from the lowest to the highest. Runs that agree draw one line.</p><p class="body">A difference holds when it is at least 10%, and the runs of one are all better or all worse than those of the other. Then a step joins the two medians. A step that stops short shows the 10% it needed.</p>';
const BY = '<p class="body secondary">Andrea Zorzi, 24 December 2026</p>';
save(
  "cases",
  html(
    "Where monados is faster, slower, or neither",
    'data-context="evidence"',
    page(
      "Where monados is faster, slower, or neither",
      BY + HOW,
      CASES.map(([id, h, c, p]) => part(id, h, c, p, F.comparison(D[id]))).join(
        "",
      ),
    ),
  ),
);
const WRONG = {
  down: [
    "monados writes the programs faster",
    "+51%",
  ],
  up: [
    "Without AES in the processor, monados reads a large file slower",
    "−69%",
  ],
};
save(
  "wrong",
  html(
    "wrong title",
    'data-context="evidence" data-theme="light"',
    page(
      "Disks",
      BY,
      [
        [
          "up",
          ...WRONG.up,
        ],
        [
          "mixed",
          CASES[1][1],
          CASES[1][2],
        ],
        [
          "down",
          ...WRONG.down,
        ],
      ]
        .map(([id, h, c]) =>
          part(
            id,
            h,
            c,
            "in the speed of the disk, medians of 3 runs each.",
            F.comparison(D[id]),
          ),
        )
        .join(""),
    ),
  ),
);
save(
  "covered",
  html(
    "covered",
    'data-context="evidence" data-theme="light"',
    `<div class="frame"><div class="page"><main>${CASES.filter(
      ([id]) => id !== "one",
    )
      .map(
        ([id], i) =>
          `<section class="case"><p class="strong">Drawing ${i + 1}</p>${F.comparison(
            D[id],
            {
              need: id === "short" ? "gap" : "",
            },
          )}</section>`,
      )
      .join("")}</main></div></div>`,
    ".d-value,.d-scale,.d-ends,.asked,.node{visibility:hidden}.d-name{font-size:0!important}.d-name::before{font:var(--data);content:'A'}.d-group+.d-group .d-name::before{content:'B'}.parts .d-group .d-name::before{content:''}",
  ),
);
save(
  "covered-plain",
  fs
    .readFileSync(new URL("../out/covered.html", import.meta.url), "utf8")
    .replace(/<span class="d-step need.*?<\/span><\/span>/s, ""),
);
const ICE =
  "Fetterer, F., Knowles, K., Meier, W. N., Savoie, M., Windnagel, A. K. and Stafford, T. (2025). Sea Ice Index, version 4 (G02135). National Snow and Ice Data Center. Monthly extent, northern hemisphere, read on 24 December 2026.";
save(
  "trend",
  html(
    "Change over time",
    'data-context="evidence"',
    page(
      "Two trends",
      `${BY}<p class="body">Each line is one value, in order of date. All the drawings of a trend share one scale, from zero.</p>`,
      part(
        "fast",
        "The silence of <code>fast</code> falls in two, and the date does not say which",
        "15 of 30",
        "results of <code>fast</code> are 146 ms or less. The other 15 are 225 or more, like nearly all of the NixOS default and <code>saving</code>. Each is the median of 3 moves, whose runs were not kept.",
        `<div class="d-figure full">${F.trend(D.trend, {
          note: "ms, less is better. 14 to 23 December 2026, 30 results for each setting.",
        })}</div>`,
      ) +
        part(
          "ice",
          "Arctic sea ice lost as much in March as in September",
          "−2.2",
          "million km² of extent from 1979 to 2026, in March as in September: 16.34 to 14.13, and 7.05 to 4.81. For September that is a third.",
          `<div class="d-figure full">${F.trend(D.ice, {
            note: `Million km², one value a year from 1979 to 2026; December has none for 1987 and 2026. ${ICE}`,
          })}</div>`,
        ),
    ),
  ),
);
const tie = D.table.map(F.verdict),
  held = tie.filter((d) => d.holds).length;
save(
  "table",
  html(
    "Desktop, NVMe",
    'data-context="evidence"',
    page(
      "Fifteen measures of a disk",
      BY,
      `<section class="case" id="disks"><h2 class="heading">Desktop, NVMe</h2>${unit(`${held} of ${D.table.length}`, "differences hold between monados and the disko default: 5 in favour of monados, 2 against. 3 runs of each. The disks are simulated, so only the difference has a meaning.")}<p class="rule">A difference holds when it is at least 10%, and the runs of one are all better or all worse than those of the other. Each short line is one run, on the zero of its row. A step joins the medians where the difference holds.</p>${F.table(
        D.table,
        {
          label: "Desktop, NVMe: 15 measures, 3 runs each",
          names: NAMES,
        },
      ).replace('class="plot-box"', 'class="plot-box full"')}</section>`,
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
      part(
        "short",
        CASES[3][1],
        CASES[3][2],
        CASES[3][3],
        F.comparison(D.short),
        "",
        2,
      ) +
        `<section class="case" id="disks"><h2 class="heading">Desktop, NVMe: ${held} of ${D.table.length} differences hold</h2>${F.table(
          D.table,
          {
            label: "Desktop, NVMe: 15 measures, 3 runs each",
            names: NAMES,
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
      "Large file, read",
      `data-context="evidence" data-theme="${theme}"`,
      `<div class="page shot"><p class="strong">Large file, read</p>${F.comparison(D.up)}</div>`,
      "html{width:288px}",
    ),
  );
const near = D.shorts.at(-1);
const missing = {
  ...D.one,
  groups: [
    {
      ...D.one.groups[0],
      missing: "stopped for want of memory",
      runs: [],
    },
    D.one.groups[1],
  ],
};
const uneven = {
  ...D.five,
  groups: [
    D.five.groups[0],
    {
      ...D.five.groups[1],
      runs: D.five.groups[1].runs.slice(0, 3),
    },
  ],
};
export const STATES = [
  [
    "Holds, more is better",
    D.up,
  ],
  [
    "Holds, a loss",
    D.down,
  ],
  [
    "Holds, less is better",
    D.less,
  ],
  [
    "Holds, runs that cannot vary",
    D.still,
  ],
  [
    "Holds, one run far from its group",
    D.upload,
  ],
  [
    "Not clear, the runs mix",
    D.mixed,
  ],
  [
    "Not clear, too little",
    D.short,
  ],
  [
    "Not clear, too little, upwards",
    near,
  ],
  [
    "Five runs",
    D.five,
  ],
  [
    "Ten runs",
    D.ten,
  ],
  [
    "Thirty results",
    D.many,
  ],
  [
    "Two outcomes",
    D.two,
  ],
  [
    "Three groups, one at zero",
    D.three,
  ],
  [
    "Groups of unequal size",
    uneven,
  ],
  [
    "One run",
    D.one,
  ],
  [
    "No result",
    missing,
  ],
  [
    "A closer look",
    D.short,
    F.closer,
  ],
];
const list = STATES.map(
  ([k, r, f = F.comparison]) => `<div><p class="strong">${k}</p>${f(r)}</div>`,
).join("");
for (const [n, w, cols, theme] of [
  [
    "phone",
    354,
    4,
    "light",
  ],
  [
    "phone-dark",
    354,
    4,
    "dark",
  ],
  [
    "least",
    284,
    5,
    "light",
  ],
  [
    "wide",
    1068,
    2,
    "light",
  ],
  [
    "wide-dark",
    1068,
    2,
    "dark",
  ],
])
  save(
    `states-${n}`,
    html(
      "The states of a comparison",
      `data-context="evidence" data-theme="${theme}"`,
      `<div class="frame"><div class="page" style="padding:40px"><div style="display:grid;gap:64px;grid-template-columns:repeat(${cols},${w}px)">${list}</div></div></div>`,
      ".strong{margin-bottom:.5rem}",
    ),
  );
const S = JSON.parse(
  fs.readFileSync(new URL("specimen.json", import.meta.url)),
);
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
        "of the largest chroma that sRGB shows at the lightness and hue of Signal Violet. Resonance Ember uses 60%, Flux Blue 35%. Each is computed, so it has one value.",
        F.comparison(S.share),
      ) +
        part(
          "chroma",
          "Each hue is most vivid at a lightness of its own",
          "0.29",
          "is the largest chroma of Signal Violet in sRGB, near a lightness of 0.55. Resonance Ember reaches 0.18, near 0.75. Computed at 19 steps of lightness.",
          `<div class="d-figure full">${F.trend(S.chroma, {
            note: "Largest chroma in sRGB, by lightness from 0.05 to 0.95.",
          })}</div>`,
          "",
          3,
        ),
    ),
  ),
);
