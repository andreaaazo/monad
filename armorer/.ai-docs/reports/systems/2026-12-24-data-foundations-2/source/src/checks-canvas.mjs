// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { execFileSync } from "node:child_process";
import fs from "node:fs";

const at = (p) => new URL(`../${p}`, import.meta.url).pathname;
for (const f of [
  "canvas-base",
  "canvas-seeds",
])
  fs.mkdirSync(at(`checks/${f}`), {
    recursive: true,
  });
execFileSync("python3", [
  at("src/expect_canvas.py"),
  at("out/expect-canvas.json"),
]);
const EXPECT = JSON.parse(fs.readFileSync(at("out/expect-canvas.json"))),
  BODY = fs
    .readFileSync(at("src/check-canvas.js"), "utf8")
    .replace(/^\/\/.*\n/gm, "")
    .trim(),
  SIZE = {
    cover: [
      1200,
      630,
    ],
    sheet: [
      794,
      1123,
    ],
    slide: [
      1920,
      1080,
    ],
  };
const job = (set, name, piece, page) => {
  fs.writeFileSync(
    at(`checks/${set}/${name}.js`),
    `(()=>{const EXPECT=${JSON.stringify(EXPECT[piece])};return ${BODY}})()`,
  );
  const [w, h] = SIZE[piece.split("-")[0]];
  return {
    eval: `checks/${set}/${name}.js`,
    h,
    name,
    page,
    shot: false,
    w,
  };
};
const base = Object.keys(EXPECT).map((p) =>
  job("canvas-base", p, p, `canvas/${p}.html`),
);
const SEEDS = [
  [
    "crit-c-step-half",
    "slide-holds",
    (h) =>
      h.replace(/(class="step" [^>]*height=")([\d.]+)/, (_, a, y) => a + y / 2),
  ],
  [
    "crit-c-value-text",
    "slide-holds",
    (h) => h.replace('class="value">1,291', 'class="value">1,921'),
  ],
  [
    "crit-c-names-swapped",
    "slide-holds",
    (h) =>
      h.replace(
        /(class="name">)disko default(.*?class="name">)monados/s,
        "$1monados$2disko default",
      ),
  ],
  [
    "crit-c-claim-number",
    "slide-holds",
    (h) => h.replace("<span>896 MiB/s", "<span>986 MiB/s"),
  ],
  [
    "c-condition-dropped",
    "slide-holds",
    (h) => h.replace(/On a processor.*?disk\./s, ""),
  ],
  [
    "c-order-dropped",
    "slide-unclear",
    (h) => h.replace(", from the lowest;", ";"),
  ],
  [
    "c-direction",
    "slide-holds",
    (h) => h.replace("more to read", "less to read"),
  ],
  [
    "c-proof-number",
    "slide-holds",
    (h) => h.replace("1,291 with", "1,921 with"),
  ],
  [
    "c-run-off",
    "slide-holds",
    (h) =>
      h.replace(
        /(class="run" x="[\d.]+" y=")([\d.]+)/,
        (_, a, y) => a + (Number(y) - 12),
      ),
  ],
  [
    "c-node-on-a-tie",
    "slide-unclear",
    (h) => h.replace("</h1>", '<i class="node"></i></h1>'),
  ],
  [
    "c-node-on-the-second",
    "sheet-two",
    (h) => h.replace(/(.*)<\/h2>/s, '$1<i class="node"></i></h2>'),
  ],
  [
    "c-unclear-at-158",
    "cover-unclear",
    (h) => h.replace("--claim-size:112px", "--claim-size:158px"),
  ],
  [
    "c-cover-names",
    "cover-holds",
    (h) => h.replace("monados 357, disko 540", "357, not 540"),
  ],
  [
    "c-run-colour",
    "slide-holds",
    (h) =>
      h.replace("</head>", "<style>.run{fill:#ddd!important}</style></head>"),
  ],
];
const seeds = SEEDS.map(([n, p, f]) => {
  const a = fs.readFileSync(at(`canvas/${p}.html`), "utf8"),
    b = f(a);
  if (a === b) throw new Error(`${n} changes nothing`);
  fs.writeFileSync(at(`canvas/x-${n}.html`), b);
  return job("canvas-seeds", n, p, `canvas/x-${n}.html`);
});
for (const [set, list] of [
  [
    "canvas-base",
    base,
  ],
  [
    "canvas-seeds",
    seeds,
  ],
]) {
  fs.writeFileSync(at(`checks/${set}/list-0.json`), JSON.stringify(list));
  execFileSync(
    at("shots.sh"),
    [
      `checks/${set}/list-0.json`,
      `checks/${set}/found`,
      "9411",
    ],
    {
      stdio: "inherit",
    },
  );
}
