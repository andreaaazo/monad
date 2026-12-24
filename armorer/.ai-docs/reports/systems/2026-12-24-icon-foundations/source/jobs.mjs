// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { writeFileSync } from "node:fs";

const shot = (page, name, more = {}) => ({
  out: `out/${name}.png`,
  page: `out/${page}.html`,
  ...more,
});
const read = (page, name, more = {}) => ({
  out: `out/${name}.json`,
  page: `out/${page}.html`,
  probe: "src/inks.js",
  ...more,
});
const dark = {
  data: {
    theme: "dark",
  },
};
const pictures = [
  shot("four", "signs-light", {
    h: 260,
    w: 1560,
  }),
  shot("four", "signs-dark", {
    h: 260,
    system: "dark",
    w: 1560,
  }),
  shot("four-wide", "signs-tried", {
    h: 800,
    w: 1560,
  }),
  shot("grey", "signs-grey", {
    h: 66,
    w: 270,
  }),
  shot("line", "line", {
    h: 560,
    scale: 2,
    w: 1400,
  }),
  shot("signs", "signs-beside-the-set", {
    full: true,
  }),
  shot("size", "size", {
    h: 420,
    w: 1300,
  }),
  shot("gap", "gap", {
    h: 420,
    w: 1300,
  }),
  shot("slide", "slide", {
    h: 1080,
    scale: 0.6667,
    w: 1920,
  }),
  ...[
    "product",
    "evidence",
  ].flatMap((p) => [
    shot(p, `${p}-light`, {
      full: true,
    }),
    shot(p, `${p}-dark`, {
      full: true,
      ...dark,
    }),
    shot(p, `${p}-390`, {
      full: true,
      w: 390,
    }),
    shot(p, `${p}-320-text-200`, {
      full: true,
      text: 200,
      w: 320,
    }),
  ]),
  shot("product", "product-forced", {
    forced: true,
    full: true,
  }),
  shot("product", "product-forced-dark", {
    forced: true,
    full: true,
    system: "dark",
  }),
  ...[
    "light",
    "dark",
  ].map((system) =>
    shot("forms", `forms-${system}`, {
      h: 300,
      system,
      w: 1100,
    }),
  ),
  shot("forms", "forms-forced", {
    forced: true,
    h: 300,
    w: 1100,
  }),
  {
    out: "out/forms.pdf",
    page: "out/forms.html",
    pdf: true,
  },
  ...[
    "a4",
    "a4-ink",
  ].map((p) => ({
    h: 1122,
    out: `out/${p}.pdf`,
    page: `out/${p}.html`,
    pdf: true,
    w: 794,
  })),
  {
    data: {
      theme: null,
    },
    h: 1122,
    out: "out/a4-dark-system.pdf",
    page: "out/a4.html",
    pdf: true,
    system: "dark",
    w: 794,
  },
  {
    out: "out/tree-product.json",
    page: "out/product.html",
    tree: true,
  },
  {
    out: "out/tree-product-390.json",
    page: "out/product.html",
    tree: true,
    w: 390,
  },
  {
    out: "out/tree-evidence.json",
    page: "out/evidence.html",
    tree: true,
  },
];
const checks = [];
for (const theme of [
  null,
  "light",
  "dark",
])
  for (const system of [
    "light",
    "dark",
  ])
    for (const context of [
      "evidence",
      "product",
    ])
      for (const media of [
        "",
        "print",
      ])
        checks.push(
          read(
            "product",
            `combo-${theme ?? "none"}-${system}-${context}-${media || "screen"}`,
            {
              data: {
                context,
                theme,
              },
              media,
              system,
            },
          ),
        );
for (const w of [
  320,
  390,
  1440,
])
  for (const text of [
    100,
    200,
  ])
    for (const page of [
      "product",
      "evidence",
    ])
      checks.push(
        read(page, `wide-${page}-${w}-${text}`, {
          text,
          w,
        }),
      );
for (const system of [
  "light",
  "dark",
])
  checks.push(
    read("product", `forced-${system}`, {
      forced: true,
      probe: "src/forced.js",
      system,
    }),
  );
const pixels = [
  ...[
    1,
    1.25,
    1.5,
    2,
  ].map((scale) =>
    shot("middle", `middle-${scale}`, {
      h: 560,
      scale,
      w: 2200,
    }),
  ),
  shot("grow", "grow", {
    h: 360,
    w: 2200,
  }),
];
for (const [name, jobs] of Object.entries({
  checks,
  pictures,
  pixels,
}))
  writeFileSync(`out/jobs-${name}.json`, JSON.stringify(jobs));
