// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { writeFileSync } from "node:fs";
import { chroma, hexOf, hueOf } from "../src/rule.mjs";

const steps = [
  13,
  16,
  19,
  20,
  24,
  30,
  38,
  41,
  52,
  60,
  63,
  70,
  77,
  84,
  86,
  90,
  91,
  93,
  95,
  96,
  99,
];
const rows = [
  [
    "pure grey, C 0",
    () => 0,
  ],
  [
    "straight line, Void to Paper",
    chroma.line,
  ],
  [
    "tent, peak 0.019 at L 0.40 (proposed)",
    chroma.tent,
  ],
];
const chip = (L, C) => {
  const H = hueOf(L),
    x = hexOf(L, C, H);
  return `<div class="c" style="background:${x};color:${L < 0.6 ? "#F3F1F4" : "#15161C"}"><b>${L.toFixed(2).slice(1)}</b><i>${C.toFixed(4)}</i></div>`;
};
const panel = (C, L1, L2, L3, Lt, Ls, label) => {
  const bg = hexOf(L1, C(L1), hueOf(L1)),
    rs = hexOf(L2, C(L2), hueOf(L2)),
    pr = hexOf(L3, C(L3), hueOf(L3)),
    t = hexOf(Lt, C(Lt), hueOf(Lt)),
    s = hexOf(Ls, C(Ls), hueOf(Ls));
  return `<div class="p" style="background:${bg};color:${t}"><div class="k" style="color:${s}">${label}</div><div class="t">Signal Violet uses 100% of the chroma sRGB allows.</div><div class="s" style="color:${s}">Share of the sRGB maximum chroma, measured 2026-12-19</div><div class="f"><span style="background:${rs};border-color:${s}">raised</span><span style="background:${pr};border-color:${s}">pressed</span></div></div>`;
};
let h = `<!DOCTYPE html><html><head><meta charset="utf-8"><link rel="stylesheet" href="../screens/route/fonts.css"><style>body{margin:0;padding:32px;background:#fff;font:400 14px/20px Inter;width:1856px}h2{font:600 16px/24px Inter;margin:20px 0 8px}.r{display:flex;gap:4px}.c{width:84px;height:96px;display:flex;flex-direction:column;justify-content:flex-end;padding:6px;box-sizing:border-box;font:500 13px/16px Mono}.c i{font-style:normal;opacity:.8}.ps{display:flex;gap:16px}.p{width:440px;padding:20px;box-sizing:border-box}.k{font:500 13px/16px Mono;margin-bottom:8px}.t{font:500 20px/28px Inter}.s{font:500 15px/22px Inter;margin-top:6px}.f{display:flex;gap:8px;margin-top:12px}.f span{border:1px solid;padding:6px 12px;font:600 14px/20px Inter}</style></head><body>`;
for (const [name, C] of rows)
  h += `<h2>${name}</h2><div class="r">${steps.map((s) => chip(s / 100, C(s / 100))).join("")}</div><div class="ps" style="margin-top:8px">${panel(C, 0.96, 0.99, 0.93, 0.2, 0.38, "light: page .96, ink .20, secondary .38")}${panel(C, 0.19, 0.24, 0.16, 0.95, 0.86, "dark: page .19, ink .95, secondary .86")}${panel(C, 0.38, 0.41, 0.3, 0.95, 0.86, "mid greys: .38 ground, the peak of the tent")}${panel(C, 0.6, 0.63, 0.52, 0.13, 0.2, "control edge .60 as a field")}</div>`;
writeFileSync(
  new URL("ramp-sheet.html", import.meta.url),
  h + "</body></html>",
);
