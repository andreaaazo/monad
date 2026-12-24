// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { writeFileSync } from "node:fs";
import { body, box, draw, names, page, versions } from "./build.mjs";

const hang = (name, words, tag = "div", more = "") =>
  `<${tag} class="icon-hang" ${more}>${box(name, "before")}${words}</${tag}>`;
const button = '<a class="btn plain" href="#">Read the log</a>';
const path = "/nix/store/8xk2-monados-initrd/bin/init";

page(
  "places",
  "body{padding:24px;width:912px;display:grid;grid-template-columns:1fr 1fr;gap:12px 48px;align-items:start}h2{font:500 14px/20px Inter;margin:0 0 6px;color:var(--color-text-secondary)}.s{color:var(--color-state-error)}.c{width:288px;overflow-wrap:anywhere;outline:1px dashed var(--color-border-control)}ul{padding-inline-start:1.2em}.plain{display:inline-block;text-decoration:none;margin-top:7px}td:nth-child(2){white-space:normal;text-align:start}section{min-height:112px}",
  `<section><h2>1 In a flexible row, on the baseline</h2><p class="s" style="display:flex;align-items:baseline;width:220px">${box("error", "before")}<span>Not loaded: the file was not found.</span></p></section>
<section><h2>2 In a flexible row, centred</h2><p style="display:flex;align-items:center">${box("success", "before")}<span>The result is copied.</span></p></section>
<section class="s"><h2>3 A second paragraph and a control</h2>${hang("error", `Not loaded: the file stops half way.<p>It may have been moved.</p>${button}`)}</section>
<section class="s"><h2>4 A list</h2>${hang("error", "Not loaded:<ul><li>the file was not found</li><li>the copy is older</li></ul>")}</section>
<section><h2>5 A first word longer than its column</h2><div class="c s">${hang("error", `${path} is missing.`)}</div></section>
<section><h2>6 Code first, bold later, no element of its own</h2>${hang("warning", "<code>task bench</code> is <b>not</b> a task here, so nothing ran.")}</section>
<section><h2>7 In a cell: the row stands on its first line</h2><table><tr><th>Long tests</th><td>${hang("info", "Not run here: CI runs them before a release", "span")}</td><td>7</td></tr></table></section>
<section><h2>8 In a column of numbers</h2><table><tr><th>False clock</th><td style="text-align:end">${hang("warning", "accepted", "span")}</td><td>${hang("success", "refused", "span")}</td></tr><tr><th>Name looked up</th><td style="text-align:end">35&nbsp;ms</td><td>83&nbsp;ms</td></tr></table></section>`,
);

const cases = {
  "a link after": `<a href="#">The script of the benchmark, on GitHub${box("external", "after")}</a>`,
  "a link before, in a sentence": `Read the page as <a href="#">${box("download", "before")}a PDF</a>, or its source.`,
  "a long word": hang("error", `${"a".repeat(42)} is missing.`),
  "a message": hang("error", "Not loaded: the file of this run was not found."),
};
for (const [name, css] of Object.entries({
  joiner: ".icon{white-space:inherit}",
  nothing:
    ".icon{white-space:inherit}.icon-before::after,.icon-after::before{content:none}",
  nowrap: ".icon-before::after,.icon-after::before{content:none}",
  rule: "",
}))
  page(
    `tie-${name}`,
    `[data-case]{overflow-wrap:anywhere;margin:8px;width:288px}${css}`,
    Object.entries(cases)
      .map(([k, html]) => `<div data-case="${k}">${html}</div>`)
      .join(""),
  );

const bare = (name) =>
  `<svg class="bare" viewBox="0 0 16 16" fill="none" aria-hidden="true">${body(name)}</svg>`;
const faults = {
  "alone, no name": `<button class="btn" type="button">${box("close")}</button>`,
  "alone, small": `<button class="btn" type="button" aria-label="Close" style="min-width:0;min-height:0;padding:0">${box("close")}</button>`,
  "an ink of its own": `<p>${box("error", "before").replaceAll("currentcolor", "#a00")}Not loaded</p>`,
  "beside a title": `<h2 class="icon-hang">${box("info", "before")}Runs</h2>`,
  "beside bold": `<p style="font-weight:600">${box("info", "before")}Runs</p>`,
  "read aloud": `<p>${box("error", "before").replace(' aria-hidden="true"', "")}Not loaded</p>`,
  "shrunk in a row": `<p style="display:flex;width:200px">${bare("error")}<span>Not loaded: the file of this run was not found.</span></p>`,
  "state, no words": `<p data-kind="error">${box("error")}</p>`,
  "torn from its word": `<div style="width:120px;overflow-wrap:anywhere"><span class="icon-hang loose">${box("error", "before")}${"a".repeat(42)}</span></div>`,
  "word away for nothing": `<div data-row style="display:flex;flex-wrap:wrap;width:90px"><span>Monad</span><button class="btn" type="button" aria-label="Search" data-lone style="--icon-gap:0;padding:0">${box("search", "before")}<span class="w" style="display:none">Search</span></button></div>`,
  "word away with room": `<div data-row style="display:flex"><span>Monad</span><button class="btn" type="button" aria-label="Search" data-lone style="--icon-gap:0;padding:0">${box("search", "before")}<span class="w" style="display:none">Search</span></button></div>`,
  "word of another ink": `<p>${box("error", "before")}<span class="secondary">Not loaded</span></p>`,
};
page(
  "faults",
  "body{padding:24px}.bare{inline-size:1em;block-size:1em}.loose .icon{white-space:inherit}.loose .icon::after{content:none}[data-fault]{margin:8px 0}",
  Object.entries(faults)
    .map(([k, html]) => `<div data-fault="${k}">${html}</div>`)
    .join(""),
);
writeFileSync("out/faults.json", JSON.stringify(Object.keys(faults)));

const mono = (set, size) =>
  Object.values(set)
    .map(
      (inside) =>
        `<span class="icon" style="font-size:${size}px">${draw(inside)}</span>`,
    )
    .join("");
const words = {
  error: "Not loaded",
  info: "A newer run",
  success: "Copied",
  warning: "Compare with care",
};
const row = (title, set) =>
  `<div class="r"><p>${title}</p>${[
    96,
    36,
    18,
    16,
  ]
    .map((s) => `<div class="big">${mono(set, s)}</div>`)
    .join("")}<div class="t">${Object.entries(set)
    .map(
      ([k, inside]) =>
        `<span class="state icon-hang" data-kind="${k}"><span class="icon icon-before" aria-hidden="true">${draw(inside)}</span>${words[k]}</span>`,
    )
    .join("")}</div></div>`;
page(
  "four",
  "body{padding:16px 32px}p{width:150px;flex:none}.r{display:flex;align-items:center;gap:36px;padding:16px 0}.big{display:flex;gap:14px;align-items:center}.t{display:grid;grid-template-columns:auto auto;gap:4px 32px;white-space:nowrap}",
  row("Before: a gap of 1", versions.before) +
    row("Now: a gap of 1.5", versions.now),
);
page(
  "grey",
  "body{padding:24px;display:flex;gap:32px;background:#f2f2f2;color:#555;font-size:18px}",
  [
    "info",
    "error",
    "success",
    "warning",
  ]
    .map((k) => `<span class="icon">${draw(versions.now[k])}</span>`)
    .join(""),
);
page(
  "marks",
  "body{padding:16px;width:180px}p{display:flex;gap:16px;margin:0 0 12px}i{width:24px}",
  [
    16,
    18,
  ]
    .map(
      (s) =>
        `<p style="font-size:${s}px">${[
          "before",
          "now",
        ]
          .map((v) =>
            [
              "warning",
              "info",
            ]
              .map((k) => `<span class="icon">${draw(versions[v][k])}</span>`)
              .join(""),
          )
          .join("<i></i>")}</p>`,
    )
    .join(""),
);
for (const [name, set] of Object.entries({
  all: Object.fromEntries(
    names.map((n) => [
      n,
      body(n),
    ]),
  ),
  signs: versions.now,
}))
  page(
    `alike-${name}`,
    "",
    `<script id="signs" type="application/json">${JSON.stringify(set)}</script>`,
  );

const rows = [
  [
    "Clock one hour ahead",
    "0.34&nbsp;s",
    "5.26&nbsp;s",
    "15",
  ],
  [
    "Name looked up",
    "35&nbsp;ms",
    "83&nbsp;ms",
    "2.4",
  ],
  [
    "Upload to a far server",
    "119&nbsp;Mbit/s",
    "273&nbsp;Mbit/s",
    "2.3",
  ],
];
const heads = [
  "Measure, median",
  "NixOS default",
  "monados",
  "Times",
];
const table = (side, kind, at) =>
  `<table class="${kind}"><thead><tr>${heads
    .map((h, i) => {
      if (i !== at) return `<th>${h}</th>`;
      return side === "before"
        ? `<th>${box("descending", "before")}${h}</th>`
        : `<th>${h}${box("descending", "after")}</th>`;
    })
    .join("")}</tr></thead><tbody>${rows
    .map(
      (r) =>
        `<tr>${r.map((c, i) => (i ? `<td${i === at ? ' class="sorted"' : ""}>${c}</td>` : `<th>${c}</th>`)).join("")}</tr>`,
    )
    .join("")}</tbody></table>`;
page(
  "arrow",
  "body{padding:24px;width:1440px;display:grid;grid-template-columns:1fr 1fr;gap:32px 72px}h2{font:500 14px/20px Inter;margin:0 0 6px;color:var(--color-text-secondary)}th{white-space:nowrap}.out .icon-after{margin-inline-end:calc((1 + var(--icon-gap)) * -1em)}.slot .sorted{padding-inline-end:calc(1.5rem + 1.4444em)}.slot .sorted:last-child{padding-inline-end:1.4444em}",
  [
    [
      "As signed: after, on the edge",
      "after",
      "",
    ],
    [
      "After, outside the edge",
      "after",
      "out",
    ],
    [
      "After, with a slot in each row",
      "after",
      "slot",
    ],
    [
      "Before, on the free side",
      "before",
      "",
    ],
  ]
    .map(
      ([title, side, kind]) =>
        `<section><h2>${title}</h2>${table(side, kind, 3)}</section><section><h2>&nbsp;</h2>${table(side, kind, 2)}</section>`,
    )
    .join(""),
);
