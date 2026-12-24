// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
// Lc of the grids, rules and series read in this research, by apca-w3 0.1.9.
// Run: npm install apca-w3@0.1.9 in a scratch copy, then node contrast.mjs
import { calcAPCA } from "apca-w3";

const W = "#ffffff",
  L = "#F3F1F4",
  D = "#121319";
const pairs = [
  [
    "black grid at alpha 0.1 on white",
    "#e6e6e6",
    W,
  ],
  [
    "black grid at alpha 0.2 on white",
    "#cccccc",
    W,
  ],
  [
    "black grid at alpha 0.4 on white",
    "#999999",
    W,
  ],
  [
    "black grid at alpha 0.45 on white",
    "#8c8c8c",
    W,
  ],
  [
    "NPR grid",
    "#eeeeee",
    W,
  ],
  [
    "ONS bulletin grid",
    "#e6e6e6",
    W,
  ],
  [
    "Carbon grid",
    "#e0e0e0",
    W,
  ],
  [
    "Cloudscape grid",
    "#dedee3",
    W,
  ],
  [
    "OWID grid, dashed",
    "#dddddd",
    W,
  ],
  [
    "Vega grid",
    "#dddddd",
    W,
  ],
  [
    "ABC grid",
    "#d6dde4",
    W,
  ],
  [
    "ONS guide grid",
    "#d9d9d9",
    W,
  ],
  [
    "bbplot grid",
    "#cbcbcb",
    W,
  ],
  [
    "FT web grid, dotted",
    "#c3bcb0",
    "#fff1e5",
  ],
  [
    "Guardian grid, 0.5 px",
    "#bababa",
    W,
  ],
  [
    "Reuters grid on dark, 0.5 px",
    "#aaaaaa",
    "#13101a",
  ],
  [
    "Guardian base line",
    "#121212",
    W,
  ],
  [
    "ABC zero line",
    "#68788e",
    W,
  ],
  [
    "ONS guide zero line",
    "#b3b3b3",
    W,
  ],
  [
    "NPR zero line",
    "#666666",
    W,
  ],
  [
    "OWID axis",
    "#999999",
    W,
  ],
  [
    "Carbon axis",
    "#8d8d8d",
    W,
  ],
  [
    "GOV.UK table rule",
    "#cecece",
    W,
  ],
  [
    "ONS table rule",
    "#d0d2d3",
    W,
  ],
  [
    "Armorer light, border.structure",
    "#7883B2",
    L,
  ],
  [
    "Armorer light, data.series and series.1",
    "#4A4954",
    L,
  ],
  [
    "Armorer light, series.2",
    "#63626C",
    L,
  ],
  [
    "Armorer light, series.3",
    "#7B7982",
    L,
  ],
  [
    "Armorer light, series.4",
    "#939199",
    L,
  ],
  [
    "Armorer dark, border.structure",
    "#9AA3C5",
    D,
  ],
  [
    "Armorer dark, data.series and series.4",
    "#9F9DA5",
    D,
  ],
  [
    "Armorer dark, series.1",
    "#D2D0D5",
    D,
  ],
  [
    "Armorer dark, series.2",
    "#C2BFC6",
    D,
  ],
  [
    "Armorer dark, series.3",
    "#B2B0B6",
    D,
  ],
];
for (const [name, line, ground] of pairs)
  console.log(
    `${name}: ${line} on ${ground}, Lc ${calcAPCA(line, ground).toFixed(1)}`,
  );
