// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
export const { DATA } = window;
export const up = (runs) =>
  [
    ...runs,
  ].sort((a, b) => a - b);
const LEAST = 3;
const REACH = 4;
const node = '<i class="node"></i>';
export const nameOf = (name) =>
  name === "fast" || name === "saving" ? `<code>${name}</code>` : name;
const run = (g, v, top) =>
  `<i class="run" style="--v:${v / top}" data-run="${v}" data-group="${g}"></i>`;
const lane = (inner, last) =>
  `<div class="lane${last ? " last" : ""}">${inner}</div>`;
const printed = (g, i) =>
  g.runs.length === 1
    ? g.median
    : [
        g.low,
        g.median,
        g.high,
      ][i];
const middle = (g) => (g.runs.length === 1 ? 0 : 1);
const slot = (g, top, { values, names, unit }) => {
  const runs = up(g.runs),
    n = Math.max(LEAST, runs.length);
  return Array.from(
    {
      length: n,
    },
    (_, i) => {
      if (i >= runs.length) return lane("", i === n - 1);
      const v = runs[i],
        mid = i === middle(g);
      return lane(
        run(g.name, v, top) +
          (values
            ? `<span class="value${mid ? " median" : ""}" style="--v:${v / top};--clear:${runs.at(-1) / top}">${printed(g, i)}${mid ? `<span class="${runs.length > 1 ? "unit-of" : ""}"> ${unit}</span>` : ""}</span>`
            : "") +
          (names && !i
            ? `<span class="label" style="--v:${v / top}">${nameOf(g.name)}</span>`
            : ""),
        i === n - 1 || i === runs.length - 1,
      );
    },
  ).join("");
};
const step = (a, b, top, holds, dot) => {
  if (!holds) return '<div class="between"></div>';
  const p = up(a.runs).at(-1) / top,
    q = up(b.runs)[0] / top;
  return `<div class="between"><i class="step ${q > p ? "up" : "down"}" style="--low:${Math.min(p, q)};--high:${Math.max(p, q)}"></i><i class="step-end" style="--v:${q}"></i>${dot ? `<span style="--v:${q}">${node}</span>` : ""}</div>`;
};
export const comparison = (
  c,
  id,
  {
    values = true,
    names = true,
    dot = true,
    scale = true,
    kind = "comparison",
    say = "",
  } = {},
) => {
  const [a, b] = c.groups,
    top = Math.max(...a.runs, ...b.runs),
    n = (g) => Math.max(LEAST, g.runs.length),
    o = {
      names,
      unit: c.unit,
      values,
    },
    word = (g) =>
      g.runs.length === 1
        ? `one run of ${g.median}`
        : `${g.runs.length} runs from ${g.low} to ${g.high}, median ${g.median}`;
  return `<div class="plot ${kind}" role="img" aria-label="${c.measure}, ${c.unit}. ${a.name}: ${word(a)}. ${b.name}: ${word(b)}. ${say}" data-chart="${kind}" data-axis="y" data-case="${id}" style="--lanes:repeat(${n(a)},minmax(0,1fr)) var(--between) repeat(${n(b)},minmax(0,1fr))"><i class="zero" data-zero></i>${slot(a, top, o)}${step(a, b, top, c.holds, dot)}${slot(b, top, o)}${scale ? `<span class="scale">0<span class="rest"> ${c.unit}, ${c.better} is better</span></span>` : ""}</div>`;
};
export const falls = (runs) => {
  const s = up(runs);
  let at = 1;
  for (let i = 1; i < s.length; i++)
    if (s[i] - s[i - 1] > s[at] - s[at - 1]) at = i;
  return [
    s.slice(0, at),
    s.slice(at),
  ];
};
export const many = (c, id, { say = "", scale = true } = {}) => {
  const [g] = c.groups,
    parts = falls(g.runs),
    top = Math.max(...g.runs),
    n = g.runs.length;
  const end = (v, unit, clear = v) =>
    `<span class="value${unit ? " end" : " start"}" style="--v:${v / top};--clear:${clear / top}">${Math.round(v)}${unit ? ` ${unit}` : ""}</span>`;
  const lanes = parts
    .map((p, k) =>
      p
        .map((v, i) => {
          const last = i === p.length - 1;
          return lane(
            run(g.name, v, top) +
              (i ? "" : end(v, "", p[Math.min(REACH, p.length) - 1])) +
              (last ? end(v, c.unit) : "") +
              (i
                ? ""
                : `<span class="label" style="--v:${v / top}">${k ? "" : `${nameOf(g.name)}, `}${p.length} results</span>`),
            k && last,
          );
        })
        .join(""),
    )
    .join("");
  return `<div class="plot many" role="img" aria-label="${c.measure}, ${c.unit}. ${n} results of ${g.name}: ${parts.map((p) => `${p.length} from ${Math.round(p[0])} to ${Math.round(p.at(-1))}`).join(", ")}. ${say}" data-chart="comparison" data-axis="y" data-case="${id}" style="--lanes:repeat(${n},minmax(0,1fr))"><i class="zero" data-zero></i>${lanes}${scale ? `<span class="scale">0<span class="rest"> ${c.unit}, ${c.better} is better</span></span>` : ""}</div>`;
};
export const trend = (name, top, ticks) => {
  const t = DATA.trend,
    v = t.results.map((r) => r[name]);
  return `<div class="plot trend" role="img" aria-label="${t.measure}, ${t.unit}. ${v.length} results of ${name} by date, from ${Math.round(Math.min(...v))} to ${Math.round(Math.max(...v))}" data-chart="trend" data-axis="y" data-case="trend-${name}" style="--lanes:minmax(0,1fr)">${ticks
    .map((k) =>
      k
        ? `<i class="grid-line" data-grid style="--v:${k / top}"></i><span class="value tick" style="--v:${k / top}">${k}</span>`
        : `<i class="zero" data-zero data-grid></i><span class="value tick" style="--v:0">0 ${t.unit}, ${t.better} is better</span>`,
    )
    .join(
      "",
    )}<div class="lanes" style="--n:${v.length}">${v.map((x, i) => lane(run(name, x, top), i === v.length - 1)).join("")}</div><span class="label" style="--v:1">${nameOf(name)}</span></div>`;
};
export const loose = (runs, name) => {
  const s = up(runs),
    top = s.at(-1),
    n = Math.max(LEAST, s.length);
  return `<div class="plot loose" role="img" aria-label="${s.length} of ${name}, from the lowest to the highest" style="--lanes:repeat(${n},minmax(0,1fr))"><i class="zero"></i>${s.map((v, i) => lane(`<i class="run" style="--v:${v / top}"></i>`, i === s.length - 1)).join("")}</div>`;
};
