// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { cross, diamond, shape } from "./draw.mjs";
import { signs } from "./signs.mjs";

const error = (foot, y, arm, point = 0) => ({
  signs: {
    ...signs,
    error:
      shape(diamond(8, y, foot / Math.SQRT2), [
        1.25,
        1.25,
        point,
        1.25,
      ]) + cross(8, y, arm),
  },
});
export const versions = {
  "1 Page 10.5, 0.9 under the line": error(10.5, 7.55, 2.05),
  "2 Page 10, 0.5 under": error(10, 7.5, 1.9),
  "3 Page 10.25, 0.7 under": error(10.25, 7.5, 2),
  "4 Page 10.5, a round point, 0.4": error(10.5, 7.55, 2.05, 1.25),
};
