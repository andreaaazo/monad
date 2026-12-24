// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";

const rd = (p) => fs.readFileSync(`out/${p}.html`, "utf8");
const all = (a, b) => (h) => h.replaceAll(a, b);
const S = [
  [
    "median-text",
    "cases",
    (h) => h.replace("<b>1291", "<b>1921"),
  ],
  [
    "names-swapped",
    "cases",
    (h) =>
      h.replace(
        /(id="up".*?)disko default(<span class="d-ends.*?class="d-name">)monados/s,
        "$1monados$2disko default",
      ),
  ],
  [
    "claim-number",
    "cases",
    all(">+227%<", ">+722%<"),
  ],
  [
    "claim-sign",
    "cases",
    all(">−34%<", ">+34%<"),
  ],
  [
    "proof-number",
    "cases",
    (h) => h.replace("1291\u00a0MiB/s with", "1921\u00a0MiB/s with"),
  ],
  [
    "better-flipped",
    "cases",
    (h) => h.replace("MiB/s, more is better", "MiB/s, less is better"),
  ],
  [
    "row-median",
    "table",
    (h) => h.replace("<b>540</b>", "<b>450</b>"),
  ],
  [
    "row-range",
    "table",
    (h) => h.replace("484 to 564", "484 to 654"),
  ],
  [
    "count-claim",
    "table",
    all("7 of 15", "9 of 15"),
  ],
  [
    "grid-label",
    "trend",
    (h) => h.replace("<span>200</span>", "<span>250</span>"),
  ],
  [
    "date-label",
    "trend",
    (h) => h.replace('aria-hidden="true">18<', 'aria-hidden="true">20<'),
  ],
  [
    "run-colour",
    "cases",
    (h) =>
      h.replace(
        "</head>",
        "<style>.d-run::before{border-color:#ddd!important}</style></head>",
      ),
  ],
  [
    "c-step-half",
    "c-slide",
    (h) =>
      h.replace(
        /(class="c-thick" style="[^"]*height:)([\d.]+)/,
        (_, a, y) => a + y / 2,
      ),
  ],
  [
    "c-value-text",
    "c-slide",
    (h) => h.replace("<b>1291", "<b>1921"),
  ],
  [
    "c-names-swapped",
    "c-slide",
    (h) =>
      h.replace(
        /(s-name"[^>]*>)disko default(.*?s-name"[^>]*>)monados/s,
        "$1monados$2disko default",
      ),
  ],
  [
    "c-claim-number",
    "c-slide",
    (h) => h.replace("+227%", "+722%"),
  ],
];
const jobs = [];
for (const [n, p, f] of S) {
  const a = rd(p),
    b = f(a);
  if (a === b) throw Error(n + " changes nothing");
  fs.writeFileSync(`out/x-${n}.html`, b);
  const c = p.startsWith("c-");
  jobs.push({
    eval: c ? `out/check-${p}.js` : "out/check-page.js",
    h: c ? 1080 : 900,
    name: "x-" + n,
    page: `out/x-${n}.html`,
    theme: "light",
    w: c ? 1920 : 1440,
  });
}
for (const p of [
  "cases",
  "table",
  "trend",
])
  jobs.push({
    eval: "out/check-page.js",
    h: 900,
    name: "base-" + p,
    page: `out/${p}.html`,
    theme: "light",
    w: 1440,
  });
fs.writeFileSync(
  "out/vars.js",
  `JSON.stringify({out:[],vars:Object.fromEntries(["--data-step-thickness","--data-plot-height","--data-group-gap","--data-row-height","--data-run-thickness"].map(k=>[k,getComputedStyle(document.querySelector(".canvas")).getPropertyValue(k)]))})`,
);
for (const p of [
  "c-slide",
  "c-cover",
])
  jobs.push({
    eval: "out/vars.js",
    h: 1080,
    name: "vars-" + p,
    page: `out/${p}.html`,
    w: 1920,
  });
fs.writeFileSync("jobs/x.json", JSON.stringify(jobs));
