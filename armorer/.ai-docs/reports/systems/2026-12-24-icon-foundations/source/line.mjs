// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { writeFileSync } from "node:fs";
import { svg } from "./build.mjs";

const faces = [
  [
    "Inter",
    400,
    18,
    28,
  ],
  [
    "Inter",
    500,
    18,
    28,
  ],
  [
    "Inter",
    500,
    16,
    25,
  ],
  [
    "JetBrains Mono",
    400,
    18,
    28,
  ],
  [
    "Literata",
    400,
    24,
    36,
  ],
  [
    "Barlow",
    500,
    24,
    28,
  ],
  [
    "Barlow",
    500,
    58,
    64,
  ],
  [
    "Inter",
    500,
    36,
    56,
  ],
];
const ways = [
  [
    "Signed: the capitals, to the pixel",
    "round((1cap - 1em) / 2, 1px)",
  ],
  [
    "vertical-align: middle",
    "middle",
  ],
  [
    "By hand, -0.125em",
    "-0.125em",
  ],
];
const row = ([f, w, s, l]) =>
  `<tr><th>${f} ${w}, ${s}/${l}</th>${ways
    .map(
      ([, v]) =>
        `<td style="font:${w} ${s}px/${l}px '${f}'"><span class="line" style="display:inline-block;background:linear-gradient(var(--color-border-control),var(--color-border-control)) 0 0/0 0 no-repeat">${[
          "error",
          "success",
          "info",
        ]
          .map((i) =>
            svg(i).replace("<svg ", `<svg style="vertical-align:${v}" `),
          )
          .join(
            "",
          )}<b style="font-weight:inherit;margin-left:8px">HExif</b></span></td>`,
    )
    .join("")}</tr>`;
writeFileSync(
  "out/line.html",
  `<!doctype html><!-- SPDX-FileCopyrightText: 2026 Andrea Zorzi --><!-- SPDX-License-Identifier: AGPL-3.0-or-later --><html lang="en" data-theme="light"><meta charset="utf-8"><title>Line</title><link rel="stylesheet" href="../src/fonts.css"><link rel="stylesheet" href="../armorer.css"><link rel="stylesheet" href="../src/icon.css"><style>body{margin:24px;font:400 18px/28px Inter;color:var(--color-text-primary)}th{font-weight:400;text-align:start;padding-right:32px;white-space:nowrap}td{padding:8px 28px 8px 0;white-space:nowrap}thead th{font-weight:500}</style><table><thead><tr><th>Face, weight, size</th>${ways
    .map(([k]) => `<th>${k}</th>`)
    .join("")}</tr></thead>${faces.map(row).join("")}</table></html>`,
);
