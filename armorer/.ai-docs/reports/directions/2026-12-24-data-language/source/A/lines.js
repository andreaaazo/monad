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
const joint = (a, b, top, dot, short) => {
  const p = up(a.runs)[middle(a)] / top,
    q = up(b.runs)[middle(b)] / top,
    n = Math.max(LEAST, a.runs.length);
  return `<i class="lead" style="--v:${p};left:calc(${short ? 1 : (middle(a) + 1) / n} * (100% - var(--between)) / 2);right:50%"></i><i class="lead" style="--v:${q};left:50%;right:calc(${short ? 1 : 1 - middle(b) / Math.max(LEAST, b.runs.length)} * (100% - var(--between)) / 2)"></i><i class="step" style="--low:${Math.min(p, q)};--high:${Math.max(p, q)}"></i>${dot ? `<span class="at" style="--v:${q}">${node}</span>` : ""}`;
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
    o = {
      names,
      unit: c.unit,
      values,
    },
    word = (g) =>
      g.runs.length === 1
        ? `one run of ${g.median}`
        : `${g.runs.length} runs from ${g.low} to ${g.high}, median ${g.median}`;
  return `<div class="plot ${kind}" role="img" aria-label="${c.measure}, ${c.unit}. ${a.name}: ${word(a)}. ${b.name}: ${word(b)}. ${say}" data-chart="${kind}" data-axis="y" data-case="${id}" style="--lanes:minmax(0,1fr) minmax(0,1fr)"><i class="zero" data-zero></i>${c.holds ? joint(a, b, top, dot, kind === "row") : ""}<div class="group">${slot(a, top, o)}</div><div class="group second">${slot(b, top, o)}</div>${scale ? `<span class="scale">0<span class="rest"> ${c.unit}, ${c.better} is better</span></span>` : ""}</div>`;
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
                : `<span class="label" style="--v:${v / top};--of:${p.length}">${nameOf(g.name)}, ${p.length} results</span>`),
            k && last,
          );
        })
        .join(""),
    )
    .join("");
  return `<div class="plot many" role="img" aria-label="${c.measure}, ${c.unit}. ${n} results of ${g.name}: ${parts.map((p) => `${p.length} from ${Math.round(p[0])} to ${Math.round(p.at(-1))}`).join(", ")}. ${say}" data-chart="comparison" data-axis="y" data-case="${id}" style="--lanes:repeat(${n},minmax(0,1fr))"><i class="zero" data-zero></i>${lanes}${scale ? `<span class="scale">0<span class="rest"> ${c.unit}, ${c.better} is better</span></span>` : ""}</div>`;
};
const ROOM = 11;
const SPLIT = 6;
const days = () => {
  const out = [];
  for (const r of DATA.trend.results)
    out.at(-1)?.date === r.date
      ? out.at(-1).n++
      : out.push({
          date: r.date,
          n: 1,
        });
  return out;
};
export const calendar = () => {
  const d = days(),
    fill = (x) => (x.n === 1 ? ROOM : 0),
    spare = d.reduce(
      (s, x, i) => s + fill(x) + (i < d.length - 1 ? SPLIT : 0),
      0,
    ),
    lane = `calc((100% - ${spare}px) / ${DATA.trend.results.length})`;
  let line = 1;
  const at = d.map((x) => {
    const from = line;
    line += x.n + 1;
    return {
      ...x,
      from,
      to: from + x.n,
    };
  });
  return {
    columns: d
      .map(
        (x, i) =>
          `repeat(${x.n},${lane}) ${fill(x) + (i < d.length - 1 ? SPLIT : 0)}px`,
      )
      .join(" "),
    days: at,
  };
};
export const trend = (name, top, ticks) => {
  const t = DATA.trend,
    v = t.results.map((r) => r[name]),
    c = calendar();
  let k = 0;
  return `<div class="plot trend" role="img" aria-label="${t.measure}, ${t.unit}. ${v.length} results of ${name} by date, from ${Math.round(Math.min(...v))} to ${Math.round(Math.max(...v))}" data-chart="trend" data-axis="y" data-case="trend-${name}" style="--lanes:minmax(0,1fr)">${ticks
    .map((x) =>
      x
        ? `<i class="grid-line" data-grid style="--v:${x / top}"></i><span class="value tick" style="--v:${x / top}">${x}</span>`
        : `<i class="zero" data-zero data-grid></i><span class="value tick" style="--v:0">0 ${t.unit}, ${t.better} is better</span>`,
    )
    .join(
      "",
    )}<div class="lanes" style="grid-template-columns:${c.columns}">${c.days
    .map((d) =>
      Array.from(
        {
          length: d.n,
        },
        (_, i) =>
          `<div class="lane${i === d.n - 1 ? " last" : ""}" style="grid-column:${d.from + i}">${run(name, v[k++], top)}</div>`,
      ).join(""),
    )
    .join(
      "",
    )}</div><span class="label" style="--v:1">${nameOf(name)}</span></div>`;
};
export const dates = () => {
  const c = calendar(),
    first = new Date(`${c.days[0].date}T00:00Z`);
  return `<div class="when" style="grid-template-columns:${c.columns}">${c.days.map((d) => `<span style="grid-column:${d.from}">${Number(d.date.slice(8))}</span>`).join("")}</div><p class="month">${first.toLocaleDateString(
    "en-GB",
    {
      month: "long",
      timeZone: "UTC",
      year: "numeric",
    },
  )}</p>`;
};
export const loose = (runs, name) => {
  const s = up(runs),
    top = s.at(-1),
    n = Math.max(LEAST, s.length);
  return `<div class="plot loose" role="img" aria-label="${s.length} of ${name}, from the lowest to the highest" style="--lanes:repeat(${n},minmax(0,1fr))"><i class="zero"></i>${s.map((v, i) => lane(`<i class="run" style="--v:${v / top}"></i>`, i === s.length - 1)).join("")}</div>`;
};
