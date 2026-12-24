// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { readFileSync, writeFileSync } from "node:fs";

const routes = [
  "C",
  "A",
  "B",
];
const signs = Object.fromEntries(
  routes.map((r) => [
    r,
    JSON.parse(readFileSync(`${r}/signs.json`, "utf8")),
  ]),
);
const ORDER = {
  A: [
    "success",
    "error",
    "information",
    "warning",
  ],
  B: [
    "information",
    "warning",
    "error",
    "success",
  ],
  C: [
    "warning",
    "information",
    "success",
    "error",
  ],
};
const svg = (body, px) =>
  `<svg style="width:${px}px;height:${px}px" viewBox="0 0 16 16" fill="none">${body}</svg>`;
const page = (title, css, body) => `<!doctype html>
<!-- SPDX-FileCopyrightText: 2026 Andrea Zorzi -->
<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->
<html lang="en" data-theme="light"><head><meta charset="utf-8"><title>${title}</title><link rel="stylesheet" href="../kit/type.css"><style>body{container-type:normal;padding:24px 32px}svg{display:block}${css}</style></head><body>${body}</body></html>`;
writeFileSync(
  "compare/blind.html",
  page(
    "Four signs with no words",
    "div{display:flex;gap:40px;align-items:center;margin-bottom:28px;color:#595959}b{font:500 18px/28px Barlow;width:24px;color:#15161C}",
    routes
      .map(
        (r, i) =>
          `<div><b>${i + 1}</b>${ORDER[r].map((k) => svg(signs[r][k], 18)).join("")}</div>`,
      )
      .join(""),
  ),
);
