// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { execFileSync } from "node:child_process";
import fs from "node:fs";
import { html, save } from "./build.mjs";
import * as F from "./figure.mjs";

const at = (p) => new URL(`../${p}`, import.meta.url).pathname,
  D = JSON.parse(fs.readFileSync(at("src/cases.json"))),
  EVERY = JSON.parse(fs.readFileSync(at("src/every.json"))),
  PLACES = JSON.parse(fs.readFileSync(at("src/places.json"))),
  rows = EVERY.map((e) => e.result ?? e).filter(
    (r) => r.things?.length === 2 && r.kind === "things",
  ),
  first = rows[0].things.map((t) => t.name).join(),
  FORMS = {
    comparison: () => F.comparison(D.down),
    pairs: () => F.pairs(Object.values(D).find((r) => r.kind === "pairs")),
    table: () =>
      F.table(
        rows
          .filter((r) => r.things.map((t) => t.name).join() === first)
          .slice(0, 4),
        {
          label: "Four measures",
        },
      ),
    trend: () => F.trend(D.ice),
  };
const body = PLACES.map(
  ({ place, put }, i) =>
    `<section class="place" data-place="${i}" style="margin-bottom:3rem"><p style="margin:0 0 1rem"><b>${place}</b></p>${put.replaceAll(/\{(\w+)\}/g, (_, f) => `<div class="form" data-form="${f}" style="display:contents">${FORMS[f]()}</div>`)}</section>`,
).join("");
const page = (name, css = "") =>
  save(
    name,
    html(
      "The forms where a product may put them",
      'data-context="evidence" data-theme="light"',
      `<div class="frame"><div class="page" style="--page-widest:none;padding:40px">${body}</div></div>`,
      css,
    ),
  );
const CHECK = `(() => {
  const EXPECT = ${JSON.stringify(PLACES)}, out = [];
  const bad = (rule, where, what) => out.push({ rule, what, where });
  EXPECT.forEach(({ least, place }, i) => {
    const s = document.querySelector('[data-place="' + i + '"]');
    for (const [form, w] of Object.entries(least)) {
      const e = s.querySelector('[data-form="' + form + '"]').querySelector(".plot, .d-trend, .d-table"),
        r = e.getBoundingClientRect();
      if (r.width < w - 1) bad("a drawing keeps its least width", place, form + " " + Math.round(r.width) + " for " + w);
      if (form === "table" && e.parentElement.scrollWidth > e.parentElement.clientWidth + 1) bad("a table fits its box", place, String(e.parentElement.scrollWidth));
      for (const t of e.querySelectorAll(".d-name, .d-value.mid")) {
        const b = t.getBoundingClientRect();
        if (b.width > 1 && (b.left < r.left - 1 || b.right > r.right + 1)) bad("words inside their drawing", place, t.textContent.trim());
      }
    }
    for (const f of s.querySelectorAll("figure")) {
      const all = [...f.querySelectorAll(".d-trend")].map((x) => x.getBoundingClientRect()),
        n = f.querySelector("figcaption").getBoundingClientRect(),
        left = Math.min(...all.map((r) => r.left)), low = Math.max(...all.map((r) => r.bottom));
      if (!all.length || Math.abs(n.left - left) > 1 || n.top < low - 1 || n.top > low + 40) bad("the foot of a trend stays under it", place, Math.round(n.left - left) + ", " + Math.round(n.top - low));
    }
  });
  return JSON.stringify({ facts: [], out });
})()`;
page("places");
page(
  "x-places-collapse",
  ".plot-box,.d-track{contain-intrinsic-inline-size:none!important}",
);
page("x-places-foot", "figure{display:contents!important}");
fs.writeFileSync(
  at("src/x-data.css"),
  fs
    .readFileSync(at("src/data.css"), "utf8")
    .replace(
      "@container plot (width < 53.75rem)",
      "@container page (width < 56rem)",
    ),
);
fs.writeFileSync(
  at("out/x-places-fold.html"),
  fs
    .readFileSync(at("out/places.html"), "utf8")
    .replace("src/data.css", "src/x-data.css"),
);
const list = (name) => ({
  eval: `checks/${name}.js`,
  h: 900,
  name,
  page: `out/${name}.html`,
  shot: false,
  w: 1000,
});
for (const [set, names] of [
  [
    "places-base",
    [
      "places",
    ],
  ],
  [
    "places-seeds",
    [
      "x-places-collapse",
      "x-places-fold",
      "x-places-foot",
    ],
  ],
]) {
  fs.mkdirSync(at(`checks/${set}`), {
    recursive: true,
  });
  for (const n of names) fs.writeFileSync(at(`checks/${n}.js`), CHECK);
  fs.writeFileSync(
    at(`checks/${set}/list-0.json`),
    JSON.stringify(names.map(list)),
  );
  execFileSync(
    at("shots.sh"),
    [
      `checks/${set}/list-0.json`,
      `checks/${set}/found`,
      "9461",
    ],
    {
      stdio: "inherit",
    },
  );
}
