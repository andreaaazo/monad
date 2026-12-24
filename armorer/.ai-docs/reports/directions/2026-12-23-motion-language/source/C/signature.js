// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { token } from "../kit/motion.js";
import { curve } from "./curve.js";

const gathers = curve("curve-gathers");
const leaves = curve("curve-leaves");
const between = (share, from, to) =>
  Math.min(1, Math.max(0, (share - from) / (to - from)));
export const signature = {
  at(share) {
    const way = gathers(between(share, 0, 0.55));
    const gone = leaves(between(share, 0.3, 0.8));
    return {
      line: () => ({
        lift: way,
        light: way,
      }),
      over: "field",
      picture: gathers(between(share, 0.6, 1)),
      trace: () => ({
        ink: 1 - gone,
        lift: 0,
        light: 0,
      }),
    };
  },
  duration: parseFloat(token("duration-signature")),
  first: "field",
};
