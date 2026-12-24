// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { execFileSync } from "node:child_process";
import fs from "node:fs";

const ROOT = new URL("../", import.meta.url).pathname,
  at = (p) => `${ROOT}${p}`;
const only = process.argv[2] ?? "base";
fs.mkdirSync(at(`checks/${only}`), {
  recursive: true,
});
execFileSync("python3", [
  at("src/expect.py"),
  at(`checks/${only}/expect.json`),
]);
const EXPECT = JSON.parse(fs.readFileSync(at(`checks/${only}/expect.json`))),
  BODY = fs.readFileSync(at("src/check.js"), "utf8");
const jobs = [];
const job = (page, w, o = {}) => {
  const name = `${o.seed ?? page}-${w}${o.theme ? `-${o.theme}` : ""}${o.zoomtext ? `-${o.zoomtext}` : ""}${o.spacing ? "-spacing" : ""}`,
    wide = w / ((o.zoomtext ?? 100) / 100) >= 1200;
  fs.writeFileSync(
    at(`checks/${only}/${name}.js`),
    `(()=>{const EXPECT=${JSON.stringify(EXPECT[page])},CTX=${JSON.stringify({
      least: 18 * ((o.zoomtext ?? 100) / 100),
      spacing: Boolean(o.spacing),
      view: o.view ? 900 : 0,
      wide: wide && !o.spacing,
    })};return ${BODY.replace(/^\/\/.*\n/gm, "").trim()}})()`,
  );
  jobs.push({
    css: o.css,
    eval: `checks/${only}/${name}.js`,
    name,
    page: o.file ?? `out/${page}.html`,
    shot: false,
    spacing: o.spacing,
    theme: o.theme,
    w,
    zoomtext: o.zoomtext,
  });
};
const heard = (page, o = {}) =>
  jobs.push({
    ax: true,
    css: o.css,
    figures: page,
    name: `ax-${o.seed ?? page}`,
    page: o.file ?? `out/${page}.html`,
    shot: false,
    theme: "light",
    w: 1440,
  });
const PAGES = [
    "cases",
    "trend",
    "table",
    "specimen",
  ],
  WIDTHS = [
    1920,
    1440,
    1280,
    1200,
    1199,
    1024,
    896,
    895,
    768,
    390,
    360,
    320,
  ];
if (only === "base") {
  for (const p of PAGES) {
    for (const w of WIDTHS)
      job(p, w, {
        theme: "light",
        view: true,
      });
    for (const w of [
      1440,
      390,
    ])
      job(p, w, {
        theme: "dark",
      });
    for (const w of [
      1440,
      780,
    ])
      job(p, w, {
        zoomtext: 200,
      });
    for (const w of [
      1440,
      390,
    ])
      job(p, w, {
        spacing: true,
      });
  }
  for (const [p, w] of [
    [
      "states-phone",
      1720,
    ],
    [
      "states-phone-dark",
      1720,
    ],
    [
      "states-least",
      1760,
    ],
    [
      "states-wide",
      2300,
    ],
    [
      "states-wide-dark",
      2300,
    ],
    [
      "edges-phone",
      1720,
    ],
    [
      "edges-least",
      1760,
    ],
    [
      "edges-wide",
      1560,
    ],
    [
      "every-least",
      2700,
    ],
    [
      "every-phone",
      3260,
    ],
    [
      "every-wide",
      3780,
    ],
    [
      "every-full",
      4500,
    ],
    [
      "readme-light",
      332,
    ],
    [
      "readme-dark",
      332,
    ],
    [
      "every-table",
      1440,
    ],
    [
      "every-table",
      1024,
    ],
    [
      "every-table",
      768,
    ],
    [
      "every-table",
      390,
    ],
    [
      "every-table",
      320,
    ],
    [
      "guides",
      1240,
    ],
    [
      "sheet",
      1440,
    ],
    [
      "sheet",
      390,
    ],
  ])
    job(p, w);
  for (const p of Object.keys(EXPECT)) heard(p);
}
if (only === "seeds") {
  const { SEEDS } = await import("./seeds.mjs");
  fs.mkdirSync(at("out/seeds"), {
    recursive: true,
  });
  for (const s of SEEDS) {
    const page = fs.readFileSync(at(`out/${s.page}.html`), "utf8");
    let text = page;
    for (const [from, to, nth = 0] of s.swaps ?? []) {
      const parts = text.split(from);
      if (parts.length < nth + 2)
        throw new Error(`${s.name}: "${from}" is not on ${s.page}`);
      text =
        parts.slice(0, nth + 1).join(from) +
        to +
        parts.slice(nth + 1).join(from);
    }
    if (text === page && !s.css) throw new Error(`${s.name} changes nothing`);
    fs.writeFileSync(
      at(`out/seeds/${s.name}.html`),
      text.replaceAll('href="../src/', 'href="../../src/'),
    );
    if (s.heard)
      heard(s.page, {
        file: `out/seeds/${s.name}.html`,
        seed: s.name,
      });
    else
      job(s.page, s.w ?? 1440, {
        css: s.css,
        file: `out/seeds/${s.name}.html`,
        seed: s.name,
        theme: "light",
      });
  }
}
const lists = [
  [],
  [],
  [],
];
jobs.forEach((j, i) => lists[i % lists.length].push(j));
const { spawn } = await import("node:child_process");
await Promise.all(
  lists.map(
    (l, i) =>
      new Promise((done) => {
        fs.writeFileSync(
          at(`checks/${only}/list-${i}.json`),
          JSON.stringify(l),
        );
        const c = spawn(
          at("shots.sh"),
          [
            `checks/${only}/list-${i}.json`,
            `checks/${only}/found`,
            String((only === "base" ? 9400 : 9430) + i),
          ],
          {
            stdio: "inherit",
          },
        );
        c.on("exit", done);
      }),
  ),
);
