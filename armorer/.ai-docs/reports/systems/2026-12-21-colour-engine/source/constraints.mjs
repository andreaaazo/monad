// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

import { readFileSync } from "node:fs";
import { APCAcontrast, sRGBtoY } from "../kit/apca/package/src/apca-w3.js";
import { hexOf, neutral } from "../src/rule.mjs";

const rgb = (h) =>
  [
    1,
    3,
    5,
  ].map((i) => Number.parseInt(h.slice(i, i + 2), 16));
const lc = (f, b) =>
  Math.abs(Number(APCAcontrast(sRGBtoY(rgb(f)), sRGBtoY(rgb(b)))));
const step = (v) => Math.round(v.oklch[0] * 100);
const check = (V) => {
  const on = (k) => lc(V[k].hex, V["color.surface.page"].hex);
  const gaps = [
    ...[
      1,
      2,
      3,
    ].map((i) => [
      `series.${i} over series.${i + 1}, ΔLc`,
      on(`color.data.series.${i}`) - on(`color.data.series.${i + 1}`),
      8,
    ]),
    [
      "text.primary over text.secondary, ΔLc",
      on("color.text.primary") - on("color.text.secondary"),
      10,
    ],
    [
      "text.secondary over text.placeholder, ΔLc",
      on("color.text.secondary") - on("color.text.placeholder"),
      10,
    ],
    [
      "action.primary rest to hover, steps of L",
      Math.abs(
        step(V["color.action.primary"]) - step(V["color.action.primary.hover"]),
      ),
      4,
    ],
    [
      "action.primary hover to pressed, steps of L",
      Math.abs(
        step(V["color.action.primary.hover"]) -
          step(V["color.action.primary.pressed"]),
      ),
      4,
    ],
    [
      "mark.node on mark.ring, Lc",
      lc(V["color.mark.node"].hex, V["color.mark.ring"].hex),
      45,
    ],
    [
      "border.control on surface.pressed, Lc",
      lc(V["color.border.control"].hex, V["color.surface.pressed"].hex),
      45,
    ],
  ];
  return gaps.map(([name, got, floor]) => ({
    floor,
    got: Math.round(got * 10) / 10,
    name,
    ok: got >= floor,
  }));
};
const load = (d) =>
  JSON.parse(
    readFileSync(new URL(`../../${d}/out/views.json`, import.meta.url), "utf8"),
  );
const at = (L) => ({
  hex: hexOf(...neutral(L)),
  oklch: neutral(L),
});
const signed = load("armorer-system5");
for (const view of [
  "light",
  "dark",
])
  for (const r of check(signed[view]))
    console.log(
      `signed ${view} | ${r.name}: ${r.got}, at least ${r.floor} | ${r.ok ? "holds" : "FAILS"}`,
    );
const seeds = [
  [
    "dark series.1 made the faintest",
    "dark",
    {
      "color.data.series.1": at(0.69),
    },
  ],
  [
    "dark placeholder equal to secondary",
    "dark",
    {
      "color.text.placeholder": signed.dark["color.text.secondary"],
    },
  ],
  [
    "light ring at the lightness of the node",
    "light",
    {
      "color.mark.ring": at(0.69),
    },
  ],
  [
    "light border.control one step past its edge, neutral.66",
    "light",
    {
      "color.border.control": at(0.66),
    },
  ],
  [
    "light border.control at its edge, neutral.65 (must hold)",
    "light",
    {
      "color.border.control": at(0.65),
    },
  ],
];
for (const [name, view, change] of seeds) {
  const bad = check({
    ...signed[view],
    ...change,
  }).filter((r) => !r.ok);
  console.log(
    `seed: ${name} | ${bad.length ? "refused: " + bad.map((r) => `${r.name} ${r.got}`).join("; ") : "holds"}`,
  );
}
for (const [name, d] of [
  [
    "B, least contrast",
    "armorer-system5v",
  ],
  [
    "C, target solver",
    "armorer-system5t",
  ],
])
  for (const view of [
    "light",
    "dark",
  ])
    console.log(
      `variant ${name} ${view} | ${
        check(load(d)[view])
          .filter((r) => !r.ok)
          .map((r) => r.name + " " + r.got)
          .join("; ") || "all hold"
      }`,
    );
