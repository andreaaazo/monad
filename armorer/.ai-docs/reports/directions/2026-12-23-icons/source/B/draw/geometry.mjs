// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
const n = (v) => String(Math.round(v * 1000) / 1000);
export const poly = (points, radius) => {
  const count = points.length;
  const parts = points.map((p, i) => {
    const r = Array.isArray(radius) ? radius[i] : radius;
    const a = points[(i + count - 1) % count],
      b = points[(i + 1) % count];
    const la = Math.hypot(a[0] - p[0], a[1] - p[1]),
      lb = Math.hypot(b[0] - p[0], b[1] - p[1]);
    const u = [
        (a[0] - p[0]) / la,
        (a[1] - p[1]) / la,
      ],
      v = [
        (b[0] - p[0]) / lb,
        (b[1] - p[1]) / lb,
      ];
    const half = Math.acos(u[0] * v[0] + u[1] * v[1]) / 2,
      t = r / Math.tan(half);
    const turn = u[0] * v[1] - u[1] * v[0] < 0 ? 1 : 0;
    const from = `${n(p[0] + u[0] * t)} ${n(p[1] + u[1] * t)}`,
      to = `${n(p[0] + v[0] * t)} ${n(p[1] + v[1] * t)}`;
    return r === 0
      ? `${i ? "L" : "M"}${n(p[0])} ${n(p[1])}`
      : `${i ? "L" : "M"}${from}A${n(r)} ${n(r)} 0 0 ${turn} ${to}`;
  });
  return `${parts.join("")}Z`;
};
export const rect = (x, y, w, h, r = 0) =>
  poly(
    [
      [
        x,
        y,
      ],
      [
        x + w,
        y,
      ],
      [
        x + w,
        y + h,
      ],
      [
        x,
        y + h,
      ],
    ],
    r,
  );
export const disc = (r, cx = 8, cy = 8) =>
  `M${n(cx - r)} ${n(cy)}A${n(r)} ${n(r)} 0 0 1 ${n(cx + r)} ${n(cy)}A${n(r)} ${n(r)} 0 0 1 ${n(cx - r)} ${n(cy)}Z`;
export const arc = (r, from, to, w = 1.5, cx = 8, cy = 8) => {
  const at = (q, d) =>
    [
      cx + q * Math.cos((d * Math.PI) / 180),
      cy + q * Math.sin((d * Math.PI) / 180),
    ]
      .map(n)
      .join(" ");
  const long = to - from > 180 ? 1 : 0,
    i = r - w;
  return `M${at(r, from)}A${n(r)} ${n(r)} 0 ${long} 1 ${at(r, to)}L${at(i, to)}A${n(i)} ${n(i)} 0 ${long} 0 ${at(i, from)}Z`;
};
export const line = (points, w = 1.5) => {
  const off = (a, b) => {
    const l = Math.hypot(b[0] - a[0], b[1] - a[1]);
    return [
      ((a[1] - b[1]) / l) * (w / 2),
      ((b[0] - a[0]) / l) * (w / 2),
    ];
  };
  const side = (s) =>
    points.map((p, i) => {
      const o1 = i ? off(points[i - 1], p) : off(p, points[i + 1]),
        o2 = i < points.length - 1 ? off(p, points[i + 1]) : o1;
      const m = [
          o1[0] + o2[0],
          o1[1] + o2[1],
        ],
        k = (w * w) / 2 / (m[0] ** 2 + m[1] ** 2);
      return [
        p[0] + s * m[0] * k,
        p[1] + s * m[1] * k,
      ];
    });
  return `M${[
    ...side(1),
    ...side(-1).reverse(),
  ]
    .map((p) => p.map(n).join(" "))
    .join("L")}Z`;
};
export const fill = (...d) =>
  `<path fill="currentColor" fill-rule="evenodd" d="${d.join("")}"/>`;
export const bang = (y, bar = 5, gap = 1.5, x = 7.25) =>
  rect(x, y, 1.5, bar) + rect(x, y + bar + gap, 1.5, 1.5);
export const eye = (y, bar = 4.25, gap = 1.25, x = 7.25) =>
  rect(x, y, 1.5, 1.5) + rect(x, y + 1.5 + gap, 1.5, bar);
