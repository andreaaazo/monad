// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { execFileSync, spawn } from "node:child_process";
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
  at("canvas"),
  at("out/expect-canvas.json"),
]);
const EXPECT = JSON.parse(fs.readFileSync(at("out/expect-canvas.json"))),
  BODY = fs
    .readFileSync(at("src/check-canvas.js"), "utf8")
    .replace(/^\/\/.*\n/gm, "")
    .trim(),
  EVERY = {
    "every-cover": [
      3950,
      2150,
    ],
    "every-sheet": [
      3440,
      7600,
    ],
    "every-slide": [
      4720,
      3370,
    ],
  },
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
  const [w, h] = EVERY[piece] ?? SIZE[piece.split("-")[0]];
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
    (h) => h.replace(/<p class="limits">With a simulated NVMe.*?<\/p>/s, ""),
  ],
  [
    "c-order-dropped",
    "slide-unclear",
    (h) => h.replace(", from the lowest;", ";"),
  ],
  [
    "c-direction",
    "slide-holds",
    (h) => h.replace("faster to read", "slower to read"),
  ],
  [
    "c-proof-number",
    "slide-holds",
    (h) => h.replace("1,291 MiB/s, not", "1,921 MiB/s, not"),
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
  [
    "second-medians-swapped",
    "slide-holds",
    (h) => h.replace("1,291 MiB/s, not 395", "395 MiB/s, not 1,291"),
  ],
  [
    "second-wrong-reason",
    "slide-holds",
    (h) => h.replace("No run of disko is as fast.", "The runs of the two mix."),
  ],
  [
    "second-condition-denied",
    "slide-holds",
    (h) => h.replace("With a simulated NVMe", "Not only with a simulated NVMe"),
  ],
  [
    "second-winner",
    "slide-unclear",
    (h) =>
      h.replace(
        "The runs of the two mix.",
        "The runs of the two mix: monados wins.",
      ),
  ],
  [
    "second-cover-measure",
    "cover-holds",
    (h) => h.replace(" to write apps:", ":"),
  ],
  [
    "second-cover-order",
    "cover-holds",
    (h) => h.replace("0, lowest first", "0, day by day"),
  ],
  [
    "second-of-three",
    "cover-holds",
    (h) => h.replace("Median of 3 runs,", "Median of 3,"),
  ],
  [
    "second-value-elsewhere",
    "slide-holds",
    (h) =>
      h.replace(
        /<text x="([\d.]+)"([^>]*><tspan class="value">1,291)/,
        (_, x, t) => `<text x="${x - 420}"${t}`,
      ),
  ],
  [
    "third-values-side-by-side",
    "cover-holds",
    (h) =>
      h.replace(
        /<text x="[\d.]+" y="[\d.]+"([^>]*><tspan class="value">540)/,
        (_, t) => `<text x="53" y="208.9"${t}`,
      ),
  ],
  [
    "third-heard",
    "sheet-two",
    (h) => h.replace("median 1,291.", "median 1,921."),
  ],
  [
    "third-word-on-a-word",
    "slide-holds",
    (h) =>
      h.replace(
        /<text x="([\d.]+)" y="([\d.]+)"([^>]*><tspan class="name">disko)/,
        (_, x, y, t) => `<text x="${Number(x) + 152}" y="${y - 58}"${t}`,
      ),
  ],
  [
    "third-last-word",
    "slide-holds",
    (h) => h.replace("virtual machine.</p>", "virtual<br>machine.</p>"),
  ],
  [
    "third-every-one",
    "every-slide",
    (h) => h.replace(/(.*)not 319\./s, "$1not 391."),
  ],
  [
    "third-every-cover",
    "every-cover",
    (h) => h.replace(/(.*)monados 80, disko 103/s, "$1monados 103, disko 80"),
  ],
  [
    "third-every-sheet",
    "every-sheet",
    (h) =>
      h.replace(/(.*)On a simulated hard disk/s, "$1On a simulated fast disk"),
  ],
  [
    "third-heads",
    "sheet-two",
    (h) => h.replace("The conditions", "Where it wins"),
  ],
];
const seeds = SEEDS.map(([n, p, f]) => {
  const a = fs.readFileSync(at(`canvas/${p}.html`), "utf8"),
    b = f(a);
  if (a === b) throw new Error(`${n} changes nothing`);
  fs.writeFileSync(at(`canvas/x-${n}.html`), b);
  return job("canvas-seeds", n, p, `canvas/x-${n}.html`);
});
for (const [set, list, ports] of [
  [
    "canvas-base",
    base,
    2,
  ],
  [
    "canvas-seeds",
    seeds,
    3,
  ],
]) {
  const parts = Array.from(
    {
      length: ports,
    },
    (_, i) => list.filter((_, k) => k % ports === i),
  );
  await Promise.all(
    parts.map(
      (part, i) =>
        new Promise((done, fail) => {
          fs.writeFileSync(
            at(`checks/${set}/list-${i}.json`),
            JSON.stringify(part),
          );
          spawn(
            at("shots.sh"),
            [
              `checks/${set}/list-${i}.json`,
              `checks/${set}/found`,
              `${9411 + i}`,
            ],
            {
              stdio: "inherit",
            },
          ).on("exit", (code) =>
            code ? fail(new Error(`${set} ended with ${code}`)) : done(),
          );
        }),
    ),
  );
}
