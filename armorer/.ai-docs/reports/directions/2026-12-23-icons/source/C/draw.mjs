// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
const n = (v) => String(Math.round(v * 1000) / 1000);
const sub = (a, b) => [
  a[0] - b[0],
  a[1] - b[1],
];
const len = (a) => Math.hypot(a[0], a[1]);
const unit = (a) => a.map((v) => v / len(a));
const inset = (points, d) => {
  const area = points.reduce((s, p, i) => {
    const q = points[(i + 1) % points.length];
    return s + p[0] * q[1] - q[0] * p[1];
  }, 0);
  const side = area > 0 ? 1 : -1;
  const lines = points.map((p, i) => {
    const u = unit(sub(points[(i + 1) % points.length], p));
    const m = [
      -u[1] * side * d,
      u[0] * side * d,
    ];
    return {
      at: [
        p[0] + m[0],
        p[1] + m[1],
      ],
      u,
    };
  });
  return lines.map((b, i) => {
    const a = lines[(i + lines.length - 1) % lines.length];
    const det = a.u[0] * b.u[1] - a.u[1] * b.u[0];
    const w = sub(b.at, a.at);
    const t = (w[0] * b.u[1] - w[1] * b.u[0]) / det;
    return [
      a.at[0] + a.u[0] * t,
      a.at[1] + a.u[1] * t,
    ];
  });
};
export const round = (points, radii, open = false) => {
  const r = (i) => (Array.isArray(radii) ? radii[i] : radii);
  const count = points.length;
  const parts = points.map((p, i) => {
    if (open && (i === 0 || i === count - 1))
      return {
        from: p,
        to: p,
      };
    const a = unit(sub(points[(i + count - 1) % count], p));
    const b = unit(sub(points[(i + 1) % count], p));
    const half = Math.acos(a[0] * b[0] + a[1] * b[1]) / 2;
    const cut = r(i) ? r(i) / Math.tan(half) : 0;
    const turn = a[0] * b[1] - a[1] * b[0] < 0 ? 1 : 0;
    return {
      from: [
        p[0] + a[0] * cut,
        p[1] + a[1] * cut,
      ],
      r: r(i),
      to: [
        p[0] + b[0] * cut,
        p[1] + b[1] * cut,
      ],
      turn,
    };
  });
  const text = parts
    .map(
      (c, i) =>
        `${i ? "L" : "M"}${n(c.from[0])} ${n(c.from[1])}${c.r ? `A${n(c.r)} ${n(c.r)} 0 0 ${c.turn} ${n(c.to[0])} ${n(c.to[1])}` : ""}`,
    )
    .join("");
  return open ? text : `${text}Z`;
};
export const LINE =
  'stroke="currentColor" stroke-width="1.5" stroke-linejoin="round"';
export const line = (d) => `<path ${LINE} d="${d}"/>`;
export const shape = (outer, radius = 1.25) =>
  line(round(inset(outer, 0.75), radius));
export const bars = (...boxes) =>
  `<path fill="currentColor" d="${boxes.map(([x, y, w, h]) => `M${n(x)} ${n(y)}h${n(w)}v${n(h)}h${n(-w)}z`).join("")}"/>`;
export const bang = (x, top, tall, gap = 1.25) =>
  bars(
    [
      x - 0.75,
      top,
      1.5,
      tall,
    ],
    [
      x - 0.75,
      top + tall + gap,
      1.5,
      1.5,
    ],
  );
export const info = (x, top, tall, gap = 1.25) =>
  bars(
    [
      x - 0.75,
      top,
      1.5,
      1.5,
    ],
    [
      x - 0.75,
      top + 1.5 + gap,
      1.5,
      tall,
    ],
  );
export const cross = (x, y, h) =>
  line(
    `M${n(x - h)} ${n(y - h)}L${n(x + h)} ${n(y + h)}M${n(x + h)} ${n(y - h)}L${n(x - h)} ${n(y + h)}`,
  );
export const check = (x, y, k = 1) =>
  line(
    `M${n(x - 2.9 * k)} ${n(y + 0.2 * k)}l${n(2 * k)} ${n(2 * k)}l${n(3.8 * k)} ${n(-4.2 * k)}`,
  );
export const diamond = (x, y, h) => [
  [
    x,
    y - h,
  ],
  [
    x + h,
    y,
  ],
  [
    x,
    y + h,
  ],
  [
    x - h,
    y,
  ],
];
export const box = (l, t, r, b) => [
  [
    l,
    t,
  ],
  [
    r,
    t,
  ],
  [
    r,
    b,
  ],
  [
    l,
    b,
  ],
];
export const turned = (points, deg, x, y) =>
  points.map(([a, b]) => {
    const t = (deg * Math.PI) / 180;
    return [
      x + (a - x) * Math.cos(t) - (b - y) * Math.sin(t),
      y + (a - x) * Math.sin(t) + (b - y) * Math.cos(t),
    ];
  });
export const arch = (l, t, r, b, air = 2) =>
  line(
    `M${n(l + 0.75)} ${n(b - 0.75)}V${n(t + air)}A${n((r - l) / 2 - 0.75)} ${n(air - 0.75)} 0 0 1 ${n(r - 0.75)} ${n(t + air)}V${n(b - 0.75)}Z`,
  );
export const leaning = (l, t, r, b, lean) => [
  [
    l + lean,
    t,
  ],
  [
    r + lean,
    t,
  ],
  [
    r,
    b,
  ],
  [
    l,
    b,
  ],
];
export const skewed = (body, x, y, lean, tall) =>
  `<g transform="matrix(1 0 ${n(-lean / tall)} 1 ${n((lean / tall) * y)} 0)">${body}</g>`;
