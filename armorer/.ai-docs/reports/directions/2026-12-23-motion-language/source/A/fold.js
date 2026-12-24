// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
const SVG = "http://www.w3.org/2000/svg";
const bezier =
  ([a, b, c, d]) =>
  (x) => {
    let low = 0;
    let high = 1;
    const at = (t, p, q) =>
      3 * (1 - t) ** 2 * t * p + 3 * (1 - t) * t * t * q + t ** 3;
    for (let i = 0; i < 40; i++) {
      const t = (low + high) / 2;
      if (at(t, a, c) < x) low = t;
      else high = t;
    }
    return at(low, b, d);
  };
export const fold = (
  svg,
  {
    from,
    to,
    lines,
    unit,
    flat,
    run,
    curve,
    anchor = 0,
    across = true,
    weight = 1,
  },
) => {
  const eased = bezier(curve);
  const span = (value) => value * unit;
  for (let i = 0; i <= lines; i++) {
    const points = [];
    for (let s = 0; s <= run; s += 4) {
      const p =
        s <= flat[0]
          ? 0
          : s >= run - flat[1]
            ? 1
            : eased((s - flat[0]) / (run - flat[0] - flat[1]));
      const value = from + (to - from) * p;
      const shift = span(from) * anchor - span(value) * anchor;
      const place = shift + (span(value) * i) / lines;
      points.push(
        across
          ? `${s},${(span(from) - place).toFixed(2)}`
          : `${place.toFixed(2)},${s}`,
      );
    }
    const line = document.createElementNS(SVG, "polyline");
    line.setAttribute("points", points.join(" "));
    line.setAttribute("fill", "none");
    line.setAttribute("stroke", "currentColor");
    line.setAttribute("stroke-width", weight);
    svg.append(line);
  }
};
