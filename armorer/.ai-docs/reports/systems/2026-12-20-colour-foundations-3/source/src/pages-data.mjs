// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

import { copyFileSync, readFileSync, writeFileSync } from "node:fs";
import { cmax } from "./oklch.mjs";
import { loadResolver, resolveTokens } from "./resolve.mjs";

const root = new URL("..", import.meta.url).pathname;
const views = JSON.parse(readFileSync(root + "out/views.json", "utf8")),
  matrix = JSON.parse(readFileSync(root + "out/matrix.json", "utf8"));
const light = resolveTokens(
  loadResolver(root + "tokens/armorer.resolver.json"),
  {
    context: "evidence",
    theme: "light",
  },
);
const desc = Object.fromEntries(
  [
    ...light,
  ]
    .filter(([k]) => k.startsWith("color."))
    .map(([k, t]) => [
      k.replace(".$root", ""),
      t.$description,
    ]),
);
const hues = [
  [
    "Signal Violet",
    298.81,
  ],
  [
    "Flux Blue",
    273.81,
  ],
  [
    "Resonance Ember",
    58.81,
  ],
  [
    "state.error",
    27,
  ],
];
const chroma = hues.map(([name, H]) => ({
  H,
  name,
  points: Array.from(
    {
      length: 19,
    },
    (_, i) => {
      const L = 0.05 + i * 0.05;
      return [
        Math.round(L * 100) / 100,
        Math.round(cmax(L, H) * 10000) / 10000,
      ];
    },
  ),
}));
writeFileSync(
  root + "pages/data.js",
  "// SPDX-FileCopyrightText: 2026 Andrea Zorzi\n// SPDX-License-Identifier: AGPL-3.0-or-later\nwindow.SYS = " +
    JSON.stringify({
      chroma,
      desc,
      matrix,
      views,
    }) +
    ";\n",
);
copyFileSync(root + "out/armorer.css", root + "pages/armorer.css");
console.log(
  "pages data:",
  Object.keys(desc).length,
  "roles,",
  matrix.length,
  "pairs",
);
