// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";
import * as F from "./figure.mjs";

const here = (p) => new URL(p, import.meta.url);
const D = JSON.parse(fs.readFileSync(here("cases.json")));
const LINKS = [
  "colour",
  "fonts",
  "type",
  "measures",
  "canvas",
]
  .map((f) => `<link rel="stylesheet" href="../src/${f}.css">`)
  .join("");
const LAYOUT = {
  cover: {
    claim: {
      2: 158,
    },
    h: 630,
    line: 70,
    margin: 56,
    node: 36,
    ring: 4,
    size: 56,
    thing: 366,
    tie: 3,
    w: 1200,
  },
  sheet: {
    claim: {
      2: 53,
    },
    h: 1123,
    line: 25,
    margin: 50,
    node: 12,
    ring: 2,
    size: 16,
    thing: 296,
    tie: 1,
    w: 794,
  },
  slide: {
    claim: {
      3: 197,
      4: 277,
    },
    h: 1080,
    line: 56,
    margin: 84,
    node: 24,
    ring: 3,
    size: 36,
    thing: 1064,
    tie: 2,
    w: 1920,
  },
};
const px = (t) => ({
  gap: t.gap.$value.value,
  thickness: t.thickness.$value.value,
});
const tokens = (m) =>
  JSON.parse(fs.readFileSync(here(`tokens/medium/${m}.data.tokens.json`))).data;
const one = (p, medium, top, floor, L, { mark = true, small } = {}) => {
  const t = tokens(medium),
    size = L.claim[p.proof.length],
    lead = (L.line - 0.7273 * L.size) / 2,
    begins =
      top +
      L.line * p.proof.length +
      (medium === "cover" ? L.line / 2 : L.line) +
      t.run.thickness.$value.value / 2,
    s = F.shape(p.r, {
      height: floor - begins,
      line: L.line,
      medium,
      names: medium !== "cover",
      runs: px(t.run),
      small: small ?? px(t["run-small"]),
      text: L.size,
      width: L.thing,
    }),
    axis = L.margin + L.thing + 1.5 * L.node,
    end = top + L.line * (p.proof.length - 0.5),
    [a, b] = s.levels.map((l) => begins + l.y),
    [high, low] = [
      Math.min(a, b),
      Math.max(a, b),
    ],
    line = (x, y, w, h, c) =>
      `<i class="${c}" style="left:${x}px;top:${y}px;width:${w}px;height:${h}px"></i>`;
  return `${s.levels.map((l) => line(L.margin + l.x, begins + l.y - L.tie / 2, axis - L.margin - l.x, L.tie, "c-line")).join("")}${line(axis - L.tie / 2, end, L.tie, low - end, "c-line")}${s.holds ? `${line(axis - 2 * L.tie, high - L.tie / 2, 4 * L.tie, low - high + L.tie, "c-thick")}${mark ? `<i class="c-node" style="left:${axis - L.node / 2}px;top:${end - L.node / 2}px;width:${L.node}px;height:${L.node}px;border-width:${L.ring}px"></i>` : ""}` : ""}<h1 class="c-claim${s.holds && mark ? " c-tied" : ""}" style="left:${L.margin}px;width:${axis - L.margin}px;top:${top + lead}px;font-size:${size}px;line-height:${0.7 * size}px;--tie:${L.tie}px;--down:${end - top - lead - L.tie / 2}px;--off:${0.7273 * L.size}px">${p.claim}</h1><div class="c-shape" style="left:${L.margin}px;top:${begins}px">${s.html}</div><div class="c-label" style="left:${axis + 1.5 * L.node}px;top:${top}px"><p>${p.proof.join("<br>")}</p>${(p.label ?? []).map((g) => `<p style="margin-top:${L.line}px">${g.join("<br>")}</p>`).join("")}</div>`;
};
const save = (
  name,
  medium,
  body,
  { context = "evidence", theme = "light" } = {},
) => {
  const L = LAYOUT[medium];
  fs.writeFileSync(
    here(`../out/${name}.html`),
    `<!doctype html>
<html lang="en" data-context="${context}" data-theme="${theme}"><head><meta charset="utf-8"><title>${name}</title>${LINKS}</head><body><main class="page ${medium} canvas" style="width:${L.w}px;height:${L.h}px">${body(L)}<p class="c-who" style="left:${L.margin + L.thing + 3 * L.node}px;bottom:${L.margin}px">Monad</p></main></body></html>\n`,
  );
};
const UP = {
  claim: "+227%",
  label: [
    [
      "Reading a large file from a cold cache,",
      "on a virtual disk. Each line is a run,",
      "from the lowest.",
    ],
    [
      "monados benchmarks, disks",
    ],
  ],
  proof: [
    "in the speed to read a large file:",
    "1291 MiB/s with monados, not 395.",
    "3 runs each, and no run mixes.",
  ],
  r: D.up,
};
const MIX = {
  claim: "Not clear",
  label: [
    [
      "The runs mix: one of monados is slower",
      "than all the others, two are not.",
    ],
    [
      "monados benchmarks, disks",
    ],
  ],
  proof: [
    "if monados writes a large file slower:",
    "560 MiB/s, not 580.",
    "3 runs each.",
  ],
  r: D.mixed,
};
const TEN = {
  claim: "0%",
  label: [
    [
      "10 runs each",
    ],
  ],
  proof: [
    "between the waits:",
    "22 ms in both",
  ],
  r: D.ten,
};
save("c-slide", "slide", (L) => one(UP, "slide", L.margin, L.h - L.margin, L));
save(
  "c-slide-dark",
  "slide",
  (L) => one(UP, "slide", L.margin, L.h - L.margin, L),
  {
    theme: "dark",
  },
);
save("c-slide-mixed", "slide", (L) =>
  one(MIX, "slide", L.margin, L.h - L.margin, L),
);
save(
  "c-cover",
  "cover",
  (L) =>
    one(
      {
        ...UP,
        claim: "×3.3",
        label: [
          [
            "3 runs each,",
            "no AES, simulated",
          ],
        ],
        proof: [
          "to read a large file:",
          "1291 MiB/s, not 395",
        ],
      },
      "cover",
      L.margin,
      L.h - L.margin,
      L,
    ),
  {
    context: "brand",
  },
);
for (const [n, small] of [
  [
    "ten",
  ],
  [
    "six",
    {
      gap: 2,
      thickness: 6,
    },
  ],
])
  save(
    `c-cover-${n}`,
    "cover",
    (L) =>
      one(TEN, "cover", L.margin, L.h - L.margin, L, {
        small,
      }),
    {
      context: "brand",
    },
  );
const swell = (h) =>
  h.replace(
    /(class="s-run" style="left:[\d.]+px;width:[\d.]+px;top:)([\d.]+)px;height:8px/g,
    (_, a, y) => `${a}${Number(y) - 2}px;height:12px`,
  );
fs.writeFileSync(
  here("../out/c-cover-twelve.html"),
  swell(fs.readFileSync(here("../out/c-cover-ten.html"), "utf8")),
);
const DOWN = {
  claim: "−34%",
  label: [
    [
      "The programs are 1.5 GiB of small files.",
    ],
    [
      "monados benchmarks, disks",
    ],
  ],
  proof: [
    "in the speed to write the programs:",
    "357 MiB/s with monados, not 540.",
  ],
  r: D.down,
};
save(
  "c-sheet",
  "sheet",
  (L) =>
    one(
      {
        ...UP,
        label: [
          [
            "3 runs each. Each line is a run,",
            "from the lowest.",
          ],
        ],
        proof: [
          "in the speed to read a large file:",
          "1291 MiB/s with monados, not 395.",
        ],
      },
      "sheet",
      L.margin,
      511,
      L,
    ) +
    one(DOWN, "sheet", 611, L.h - L.margin, L, {
      mark: false,
    }),
);

const T = D.trend.series,
  P = {
    digits: 0,
    groups: [
      T[0],
      T[2],
    ].map((s) => ({
      code: s.code,
      name: s.name,
      runs: s.runs,
    })),
    measure: "Silence while moving to another access point",
    pair: "<code>fast</code> less the NixOS default",
    unit: "ms",
    zero: "0 ms: <code>fast</code> waits as long as the NixOS default. Each line is a pair, <code>fast</code> less the default in one test",
  };
const diff = P.groups[0].runs.map((x, i) => P.groups[1].runs[i] - x);
console.log(
  "pairs",
  diff.filter((x) => x < 0).length,
  "lower of",
  diff.length,
  F.up(diff)
    .map((x) => x.toFixed(0))
    .join(" "),
);
const TWO = {
  ...D.trend,
  better: "less",
  each: "results",
  groups: P.groups,
  measure: P.measure,
  rule: {
    apart: true,
    percent: 10,
  },
  unit: "ms",
};
fs.writeFileSync(
  here("../out/pairs.html"),
  `<!doctype html>
<html lang="en" data-context="evidence" data-theme="light"><head><meta charset="utf-8"><title>Pairs</title>${[
    "colour",
    "fonts",
    "type",
    "page",
    "measures",
    "data",
  ]
    .map((f) => `<link rel="stylesheet" href="../src/${f}.css">`)
    .join(
      "",
    )}<style>.g{display:grid;gap:4rem;grid-template-columns:repeat(2,40rem) 354px;padding:40px}.g .strong{margin:0 0 .5rem}</style></head><body><div class="frame"><div class="page" style="padding:0"><div class="g"><div><p class="strong">Each group from its lowest: the pairs are lost</p>${F.comparison(TWO)}</div><div><p class="strong">The pairs, each as its difference</p>${F.pairs(P)}</div><div><p class="strong">On a phone</p>${F.pairs(P)}</div></div></div></div></body></html>\n`,
);
const spare = {
  cover: 420,
  sheet: 330,
  slide: 690,
};
const every = Object.values(D)
  .flat()
  .filter(
    (r) =>
      r.groups?.length > 1 &&
      r.rule &&
      r.groups.every((g) => g.runs.length > 1),
  );
const short = [],
  fits = {
    cover: [],
    sheet: [],
    slide: [],
  };
const refused = every.flatMap((r) =>
  Object.keys(LAYOUT).flatMap((medium) => {
    const L = LAYOUT[medium],
      t = tokens(medium);
    try {
      const s = F.shape(r, {
        height: spare[medium],
        line: L.line,
        medium,
        names: medium !== "cover",
        runs: px(t.run),
        small: px(t["run-small"]),
        text: L.size,
        width: L.thing,
      });
      fits[medium].push(r);
      if (s.left.length)
        short.push(`${r.measure} on a ${medium}: ${s.left.join(", ")}`);
      return [];
    } catch (e) {
      return [
        e.message,
      ];
    }
  }),
);
console.log(
  "shapes",
  3 * every.length,
  "refused",
  refused.length,
  refused.join(" | "),
  "| words left to the proof",
  short.length,
  short.join(" | "),
);
for (const medium of Object.keys(LAYOUT)) {
  const list = fits[medium];
  const L = LAYOUT[medium],
    t = tokens(medium),
    h = spare[medium],
    cols = {
      cover: 5,
      sheet: 6,
      slide: 3,
    }[medium],
    w = L.thing + 3 * L.size,
    rows = Math.ceil(list.length / cols);
  fs.writeFileSync(
    here(`../out/c-every-${medium}.html`),
    `<!doctype html>
<html lang="en" data-context="evidence" data-theme="light"><head><meta charset="utf-8"><title>Every result on a ${medium}</title>${LINKS}</head><body><main class="page ${medium} canvas" style="width:${cols * w + 2 * L.size}px;height:${rows * (h + 3 * L.line) + L.line}px">${list
      .map(
        (r, i) =>
          `<div class="c-shape" style="left:${L.size + (i % cols) * w}px;top:${L.line + Math.floor(i / cols) * (h + 3 * L.line)}px">${
            F.shape(r, {
              height: h,
              line: L.line,
              medium,
              names: medium !== "cover",
              runs: px(t.run),
              small: px(t["run-small"]),
              text: L.size,
              width: L.thing,
            }).html
          }</div>`,
      )
      .join("")}</main></body></html>\n`,
  );
}
const checks = [
  [
    "c-slide",
    [
      D.up,
    ],
  ],
  [
    "c-slide-dark",
    [
      D.up,
    ],
  ],
  [
    "c-slide-mixed",
    [
      D.mixed,
    ],
  ],
  [
    "c-cover",
    [
      D.up,
    ],
  ],
  [
    "c-cover-ten",
    [
      D.ten,
    ],
  ],
  [
    "c-sheet",
    [
      D.up,
      D.down,
    ],
  ],
  ...Object.keys(LAYOUT).map((m) => [
    `c-every-${m}`,
    fits[m],
  ]),
];
fs.writeFileSync(
  here("../jobs/c6.json"),
  JSON.stringify(
    checks.map(([name, list]) => {
      const medium = name.split("-").find((w) => w in LAYOUT),
        whole = name.includes("every");
      fs.writeFileSync(
        here(`../out/check-${name}.js`),
        `const PAGE=${!whole},RUNS=${JSON.stringify(
          list.map((r) => ({
            groups: r.groups.map((g) => g.runs),
            holds: F.verdict(r).holds,
          })),
        )},LEAST=${
          {
            cover: 56,
            sheet: 16,
            slide: 36,
          }[medium]
        };${fs.readFileSync(here("check-canvas.js"), "utf8")}`,
      );
      return {
        eval: `out/check-${name}.js`,
        h: LAYOUT[medium].h,
        name,
        page: `out/${name}.html`,
        w: whole ? 3600 : LAYOUT[medium].w,
      };
    }),
  ),
);
