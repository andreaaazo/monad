// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

import {
  hexOf,
  neutral,
} from "../../../systems/2026-12-21-colour-foundations/source/src/rule.mjs";
import { APCAcontrast, sRGBtoY } from "./apca-w3.js";

const rgb = (h) =>
  [
    1,
    3,
    5,
  ].map((i) => Number.parseInt(h.slice(i, i + 2), 16));
const lc = (fg, bg) =>
  Number(APCAcontrast(sRGBtoY(rgb(hexOf(...fg))), sRGBtoY(rgb(hexOf(...bg)))));
const steps = [
  ...new Array(100).keys(),
]
  .map((i) => i / 100)
  .filter((L) => L >= 0.11 && L <= 0.99);
for (const [name, page, signed, target] of [
  [
    "light text.primary",
    0.96,
    0.2,
    75,
  ],
  [
    "light text.secondary",
    0.96,
    0.38,
    75,
  ],
  [
    "dark text.primary",
    0.19,
    0.95,
    75,
  ],
  [
    "dark text.secondary",
    0.19,
    0.86,
    75,
  ],
]) {
  const bg = neutral(page);
  const ok = steps.filter((L) => Math.abs(lc(neutral(L), bg)) >= target);
  const pick =
    page > 0.5
      ? Math.max(...ok.filter((L) => L < page))
      : Math.min(...ok.filter((L) => L > page));
  console.log(
    `${name}: signed neutral.${Math.round(signed * 100)} Lc ${lc(neutral(signed), bg).toFixed(1)}; lightest-contrast step meeting Lc ${target}: neutral.${Math.round(pick * 100)} Lc ${lc(neutral(pick), bg).toFixed(1)}`,
  );
}
