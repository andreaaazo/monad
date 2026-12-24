// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { bang, box, info, leaning, shape, skewed } from "./draw.mjs";
import { signs } from "./signs.mjs";

const AIR = [
  1.25,
  1.25,
  0,
  0,
];
const lean = (by, foot) =>
  shape(
    leaning(8 - (foot + by) / 2, 1.75, 8 + (foot - by) / 2, 13.75, by),
    AIR,
  ) + skewed(bang(8, 4.25, 4), 8, 7.75, by, 12);
const page = (wide) =>
  shape(box(8 - wide / 2, 1.75, 8 + wide / 2, 13.75), AIR) + info(8, 4.25, 4);
const pair = (by, foot, wide) => ({
  signs: {
    ...signs,
    information: page(wide),
    warning: lean(by, foot),
  },
});
export const versions = {
  "1 Leans 4 in 12, page 9": pair(4, 11, 9),
  "2 Leans 4 in 12, page 10.5": pair(4, 11, 10.5),
  "3 Leans 4.5 in 12, page 10.5": pair(4.5, 10.5, 10.5),
  "4 Leans 5 in 12, page 10.5": pair(5, 10, 10.5),
  "5 Leans 4.5 in 12, page 9": pair(4.5, 10.5, 9),
  "6 Leans 5 in 12, page 9": pair(5, 10, 9),
  "7 Leans 4, foot 10, page 10.5": pair(4, 10, 10.5),
  "8 Leans 5, foot 10.5, page 10.5": pair(5, 10.5, 10.5),
};
