// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { writeFileSync } from "node:fs";

const shot = (page, name, more = {}) => ({
  out: `out/${name}.png`,
  page: `out/${page}.html`,
  ...more,
});
const read = (page, name, probe, more = {}) => ({
  out: `out/${name}.json`,
  page: `out/${page}.html`,
  probe: `src/${probe}.js`,
  ...more,
});
const theme = (value) => ({
  data: {
    theme: value,
  },
});
const full = {
  full: true,
};
const pages = [
  "product",
  "evidence",
];
const themes = [
  "light",
  "dark",
];
const pictures = [
  shot("places", "places", {
    h: 580,
    w: 960,
  }),
  shot("places", "places-dark", {
    h: 580,
    w: 960,
    ...theme("dark"),
  }),
  shot("four", "signs-light", {
    h: 260,
    w: 1560,
  }),
  shot("four", "signs-dark", {
    h: 260,
    w: 1560,
    ...theme("dark"),
  }),
  shot("grey", "signs-grey", {
    h: 66,
    w: 270,
  }),
  shot("marks", "marks", {
    h: 86,
    w: 212,
  }),
  shot("arrow", "arrow", {
    full: true,
  }),
  shot("slide", "slide", {
    h: 1080,
    scale: 0.6667,
    w: 1920,
  }),
  ...[
    "a4",
    "a4-ink",
  ].map((p) =>
    shot(p, p, {
      h: 1122,
      w: 794,
    }),
  ),
  ...pages.flatMap((p) => [
    ...themes.map((t) =>
      shot(p, `${p}-${t}`, {
        ...full,
        ...theme(t),
      }),
    ),
    ...themes.map((t) =>
      shot(p, `${p}-320-${t}-2`, {
        ...full,
        ...theme(t),
        scale: 2,
        w: 320,
      }),
    ),
    shot(p, `${p}-1200`, {
      ...full,
      w: 1200,
    }),
    shot(p, `${p}-390`, {
      ...full,
      w: 390,
    }),
    shot(p, `${p}-320-text-200`, {
      ...full,
      text: 200,
      w: 320,
    }),
    ...themes.map((system) =>
      shot(p, `${p}-forced-${system}`, {
        ...full,
        forced: true,
        system,
      }),
    ),
  ]),
  ...[
    "a4",
    "a4-ink",
  ].map((p) => ({
    out: `out/${p}.pdf`,
    page: `out/${p}.html`,
    pdf: true,
    w: 794,
  })),
  ...pages.map((p) => ({
    out: `out/${p}.pdf`,
    page: `out/${p}.html`,
    pdf: true,
  })),
  {
    out: "out/tree-320.json",
    page: "out/product.html",
    tree: true,
    w: 320,
  },
];
const target = [];
for (const p of pages)
  for (const t of themes)
    for (const scale of [
      1,
      2,
    ])
      for (const text of [
        100,
        200,
      ])
        for (const w of [
          320,
          390,
          1200,
          1440,
        ])
          target.push(
            read(p, `target-${p}-${w}-${t}-${text}-at-${scale}`, "target", {
              ...theme(t),
              scale,
              text,
              w,
            }),
          );
for (const p of pages)
  for (const system of themes)
    target.push(
      read(p, `target-${p}-forced-${system}`, "target", {
        forced: true,
        system,
      }),
    );
const paper = [];
for (const chosen of [
  null,
  ...themes,
])
  for (const system of themes)
    for (const context of [
      "evidence",
      "product",
      "brand",
    ])
      for (const media of [
        "screen",
        "print",
      ])
        paper.push(
          read(
            "product",
            `paper-${chosen ?? "none"}-${system}-${context}-${media}`,
            "target",
            {
              data: {
                context,
                theme: chosen,
              },
              media,
              system,
            },
          ),
        );
const ties = [
  "nothing",
  "joiner",
  "nowrap",
  "rule",
].map((k) => read(`tie-${k}`, `tie-${k}`, "sweep"));
const checks = [
  read("faults", "faults-seen", "target"),
  read("product", "row-100", "row"),
  read("product", "row-200", "row", {
    text: 200,
  }),
  ...ties,
  read("alike-signs", "alike-signs", "alike"),
  read("alike-all", "alike-all", "alike"),
  ...[
    1,
    2,
  ].map((scale) =>
    shot("pixels", `pixels-${scale}`, {
      h: 980,
      scale,
      w: 1340,
    }),
  ),
];
const firefox = [
  ...checks.filter((job) => !/alike|row/.test(job.out)),
  ...target.filter((job) => job.data && job.text === 100 && job.scale === 1),
].map((job) => ({
  ...job,
  out: job.out
    .replace("out/target-", "out/target-firefox-")
    .replace(/out\/(faults|tie|pixels)/, "out/ff-$1"),
}));
for (const [name, jobs] of Object.entries({
  checks,
  firefox,
  paper,
  pictures,
  "target-evidence": target.filter((job) => job.page.includes("evidence")),
  "target-product": target.filter((job) => job.page.includes("product")),
}))
  writeFileSync(`out/jobs-${name}.json`, JSON.stringify(jobs));
