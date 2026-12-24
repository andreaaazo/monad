// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { writeFileSync } from "node:fs";
import { svg } from "../src/build.mjs";

const page = (name, css, body) =>
  writeFileSync(
    `out/${name}.html`,
    `<!doctype html><!-- SPDX-FileCopyrightText: 2026 Andrea Zorzi --><!-- SPDX-License-Identifier: AGPL-3.0-or-later --><html lang="en"><meta charset="utf-8"><title>${name}</title><link rel="stylesheet" href="../src/page.css"><style>${css}</style><body>${body}</body></html>`,
  );
const before = (name) =>
  svg(name).replace('class="icon"', 'class="icon before"');
const tie = (name, word) =>
  `<span class="icon-tie">${before(name)}<span class="w">${word}</span></span>`;
const link =
  '<a class="btn" style="display:inline-block;text-decoration:none" href="#">Read the log</a>';
const cases = `<h2>1 A sentence in a flexible row, 200 px wide</h2>
<p style="display:flex;gap:8px;width:200px">${svg("error")}<span>Not loaded: the file was not found.</span></p>
<h2>2 A second paragraph, a link drawn as a button, and a list</h2>
<div class="icon-hang s">${tie("error", "Not")} loaded: the file stops half way.<p>It may have been moved.</p>${link}</div>
<div class="icon-hang s">${tie("error", "Not")} loaded:<ul><li>the file was not found</li><li>the copy is older</li></ul></div>
<h2>3 A first word longer than its column of 288 px</h2>
<div class="icon-hang s c">${tie("error", "/nix/store/8xk2-monados-initrd/bin/init")} is missing.</div>
<h2>4 The word is text, not an element</h2>
<p><span class="icon-tie">${before("success")}Copied</span></p>`;
page(
  "rule",
  `body{padding:24px;width:912px;display:grid;grid-template-columns:1fr 1fr;gap:48px}h1{font:500 18px/28px Inter;margin:0}h2{font:500 14px/20px Inter;margin:18px 0 6px;color:var(--color-text-secondary)}p{margin:0}.s{color:var(--color-state-error)}ul{margin:0;padding-inline-start:1.2em}.c{width:288px;overflow-wrap:anywhere;outline:1px dashed var(--color-border-control)}
.f .icon{flex:none}.f .icon-hang>*{text-indent:0}.f .icon-tie>.w{white-space:normal}.f .icon-tie>*+*{margin-inline-start:0}.f .icon-tie>.before{margin-inline-end:calc(var(--icon-gap)*1em)}`,
  `<section><h1>As signed</h1>${cases}</section><section class="f"><h1>With the four fixes</h1>${cases}</section>`,
);
const button = (how, size) =>
  how
    ? `<button class="btn" type="button" style="display:inline-flex;gap:.4444em;align-items:${how};font-size:${size}px;line-height:1.5556">${svg("warning")}Hold</button>`
    : `<button class="btn" type="button" style="font-size:${size}px;line-height:1.5556">${tie("warning", "Hold")}</button>`;
page(
  "line-in-a-row",
  "body{padding:24px;width:760px}table{border-collapse:collapse}th{font:400 18px/28px Inter;text-align:start;padding:8px 32px 8px 0}td{padding:8px 32px 8px 0;vertical-align:middle;text-align:start}.icon{flex:none}",
  `<table><tr><th></th><th>A line of text</th><th>A flexible row, centred</th><th>On its baseline</th></tr>${[
    16,
    18,
    36,
  ]
    .map(
      (s) =>
        `<tr><th>${s} px</th>${[
          "",
          "center",
          "baseline",
        ]
          .map((how) => `<td>${button(how, s)}</td>`)
          .join("")}</tr>`,
    )
    .join("")}</table>`,
);
const open = (name) =>
  svg(name)
    .replace("M7.25 6.25h1.5v3.25h-1.5z", "M7.25 6h1.5v3h-1.5z")
    .replace("M7.25 4.875h1.5v1.5h-1.5z", "M7.25 5h1.5v1.5h-1.5z")
    .replace("M7.25 7.375h1.5v3.75h-1.5z", "M7.25 8h1.5v3h-1.5z");
const two = (draw) =>
  [
    "warning",
    "info",
  ]
    .map(draw)
    .join("");
page(
  "marks",
  "body{padding:16px;width:180px}p{display:flex;gap:16px;margin:0 0 12px}i{width:24px}.icon{flex:none}",
  [
    16,
    18,
  ]
    .map(
      (s) => `<p style="font-size:${s}px">${two(svg)}<i></i>${two(open)}</p>`,
    )
    .join(""),
);
const leading = {
  16: 25,
  18: 28,
  36: 56,
};
for (const how of [
  "inline",
  "center",
  "baseline",
])
  page(
    `line-${how}`,
    "body{margin:0;padding:8px;width:200px;background:#fff}.icon{flex:none}.m{color:#000;height:64px;overflow:hidden}",
    [
      16,
      18,
      36,
    ]
      .flatMap((s) =>
        [
          0,
          0.25,
          0.5,
          0.75,
        ].map(
          (y) =>
            `<div class="m" style="font:500 ${s}px/${leading[s]}px Inter;margin-top:${y}px;${how === "inline" ? "" : `display:flex;gap:8px;align-items:${how}`}">${svg("error")}<span${how === "inline" ? ' style="margin-left:8px"' : ""}>H</span></div>`,
        ),
      )
      .join(""),
  );
const shot = (name, h, w) => ({
  h,
  out: `out/${name}.png`,
  page: `out/${name}.html`,
  w,
});
writeFileSync(
  "out/crit-jobs.json",
  JSON.stringify([
    shot("rule", 640, 960),
    shot("line-in-a-row", 310, 810),
    shot("marks", 86, 212),
    ...[
      "inline",
      "center",
      "baseline",
    ].map((how) => shot(`line-${how}`, 800, 220)),
  ]),
);
