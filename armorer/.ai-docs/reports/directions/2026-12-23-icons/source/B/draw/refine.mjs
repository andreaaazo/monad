// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { readFileSync, writeFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { arc, bang, disc, eye, fill, line, poly, rect } from "./geometry.mjs";

const here = (p) => fileURLToPath(new URL(p, import.meta.url));
const ck = (...p) => fill(arc(7, 0, 180), line(p));
const sets = {
  error: {
    "E1 as built": fill(rect(1, 1, 14, 14, 2), bang(4)),
    "E2 larger mark": fill(rect(1, 1, 14, 14, 2), bang(3.5, 5.75, 1.75)),
    "E3 larger, closer dot": fill(rect(1, 1, 14, 14, 2), bang(3.5, 6, 1.5)),
    "E4 whole box": fill(rect(0.5, 0.5, 15, 15, 2), bang(3.5, 6, 1.5)),
  },
  information: {
    "I1 as built": fill(disc(7), disc(5.5), eye(4.4)),
    "I2 larger mark": fill(disc(7), disc(5.5), eye(4, 5, 1.5)),
    "I3 ring 7.25": fill(disc(7.25), disc(5.75), eye(4.1, 4.8, 1.5)),
  },
  success: {
    "S1 as built": ck(
      [
        4.6,
        6.4,
      ],
      [
        7.4,
        9.3,
      ],
      [
        13,
        2.2,
      ],
    ),
    "S2 raised": ck(
      [
        4.2,
        5.2,
      ],
      [
        7.2,
        8.3,
      ],
      [
        12.8,
        1.5,
      ],
    ),
    "S3 raised, smaller": ck(
      [
        4.6,
        5,
      ],
      [
        7.2,
        7.7,
      ],
      [
        11.9,
        1.9,
      ],
    ),
    "S4 raised, centred": ck(
      [
        3.6,
        4.7,
      ],
      [
        7,
        8.2,
      ],
      [
        12.4,
        1.5,
      ],
    ),
    "S5 ring lower, 150": fill(
      arc(7, 15, 165),
      line([
        [
          4.2,
          5.2,
        ],
        [
          7.2,
          8.3,
        ],
        [
          12.8,
          1.5,
        ],
      ]),
    ),
    "S6 a line under": fill(
      line([
        [
          2.8,
          6,
        ],
        [
          6.6,
          9.9,
        ],
        [
          13.4,
          1.8,
        ],
      ]),
      rect(1, 13.5, 14, 1.5),
    ),
  },
  warning: {
    "W1 as built": fill(
      poly(
        [
          [
            8,
            0.5,
          ],
          [
            15.5,
            15,
          ],
          [
            0.5,
            15,
          ],
        ],
        1.25,
      ),
      bang(6.25, 4, 1.25),
    ),
    "W2 taller, corner 1": fill(
      poly(
        [
          [
            8,
            -0.3,
          ],
          [
            15.75,
            15,
          ],
          [
            0.25,
            15,
          ],
        ],
        1,
      ),
      bang(5.75, 4.5, 1.25),
    ),
    "W3 corner .75": fill(
      poly(
        [
          [
            8,
            0,
          ],
          [
            15.5,
            15,
          ],
          [
            0.5,
            15,
          ],
        ],
        0.75,
      ),
      bang(5.75, 4.5, 1.25),
    ),
    "W4 exact half of the square": fill(
      poly(
        [
          [
            8,
            1,
          ],
          [
            15,
            15,
          ],
          [
            1,
            15,
          ],
        ],
        0.5,
      ),
      bang(6.25, 4, 1.25),
    ),
    "W5 wide, corner 1.5": fill(
      poly(
        [
          [
            8,
            -0.5,
          ],
          [
            16.25,
            15,
          ],
          [
            -0.25,
            15,
          ],
        ],
        1.5,
      ),
      bang(5.75, 4.5, 1.25),
    ),
  },
};
const svg = (b, px) =>
  `<svg class="i" style="width:${px}px;height:${px}px" viewBox="0 0 16 16" fill="none">${b}</svg>`;
const words = {
  error: "Not loaded.",
  information: "A newer run exists.",
  success: "Same processor as Boot.",
  warning: "Another processor.",
};
const dl = readFileSync(here("../../kit/icons/download.svg"), "utf8")
  .replace(/^[\s\S]*?<svg[^>]*>|<\/svg>\s*$/g, "")
  .replace("currentcolor", "currentColor");
const cell =
  (k) =>
  ([n, b]) =>
    `<article><h2>${n}</h2><p class="big">${svg(b, 112)}${svg(b, 36)}${svg(b, 20)}${svg(b, 18)}${svg(b, 16)}<span>${svg(dl, 18)}</span></p><p class="state" data-kind="${k}">${svg(b, 18)}<span class="w">${words[k]}</span></p></article>`;
writeFileSync(
  here("../refine.html"),
  `<!doctype html>
<!-- SPDX-FileCopyrightText: 2026 Andrea Zorzi -->
<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->
<html lang="en" data-theme="light"><head><meta charset="utf-8"><title>Refining</title><link rel="stylesheet" href="../kit/type.css"><link rel="stylesheet" href="../kit/icons.css"><style>
body{container-type:normal;width:1664px;padding:24px 32px;display:grid;gap:24px}section{display:grid;grid-template-columns:repeat(6,1fr);gap:20px}h2{font:500 18px/28px Barlow}.big{display:flex;gap:10px;align-items:center;margin:8px 0}</style></head><body>${Object.entries(
    sets,
  )
    .map(
      ([k, s]) =>
        `<section>${Object.entries(s).map(cell(k)).join("")}</section>`,
    )
    .join("")}</body></html>`,
);
