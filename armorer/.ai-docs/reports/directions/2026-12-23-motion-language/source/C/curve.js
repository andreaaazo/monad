// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { token } from "../kit/motion.js";
export const curve = (name) => {
  const [x1, y1, x2, y2] = token(name)
    .match(/-?[\d.]+/g)
    .map(Number);
  const along = (a, b, t) =>
    3 * (1 - t) * (1 - t) * t * a + 3 * (1 - t) * t * t * b + t * t * t;
  return (share) => {
    let [low, high] = [
      0,
      1,
    ];
    for (let turn = 0; turn < 24; turn++) {
      const middle = (low + high) / 2;
      if (along(x1, x2, middle) < share) low = middle;
      else high = middle;
    }
    return along(y1, y2, (low + high) / 2);
  };
};
