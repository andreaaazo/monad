// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
const DECIMALS = {
  MiB: 1,
  s: 2,
};
const EACH = {
  fragments: "Fragments",
  "per second": "Operations per second",
  s: "Seconds",
  µs: "Microseconds",
};
const figure = (v, unit) => {
  const places = DECIMALS[unit] ?? 0;
  const scaled = v * 10 ** places;
  const even = 2 * Math.round(scaled / 2);
  return (Math.abs(scaled % 1) === 0.5 ? even / 10 ** places : v).toFixed(
    places,
  );
};
const TOP = 2.95;
const groups = () => {
  const by = new Map();
  DATA.table.forEach((r, i) => {
    const key = `${r.unit}|${r.better}`;
    if (!by.has(key)) by.set(key, []);
    by.get(key).push({
      ...r,
      id: i + 1,
    });
  });
  return [
    ...by,
  ]
    .map(([k, rows]) => [
      k.split("|"),
      rows,
    ])
    .sort((a, b) => b[1].length - a[1].length);
};
const strip = (r) => {
  const [a, b] = r.groups,
    m = GATE.middle(a.runs),
    max = m * TOP,
    gate = GATE.lines(a.runs);
  return `<div class="plot" data-chart="row" data-case="row${r.id}" role="img" aria-label="Runs: ${r.groups.map((g) => `${g.name} ${g.runs.map((v) => figure(v, r.unit)).join(", ")}`).join("; ")} ${r.unit}"><i class="zero" data-zero data-anchor="left"></i>${gate.map((v) => `<i class="line" style="--v:${v / max}"></i>`).join("")}<div class="stack">${a.runs.map((v) => `<div class="row">${GATE.mark(v, max, a.name, gate, false, true)}</div>`).join("")}${b.runs.map((v) => `<div class="row">${GATE.mark(v, max, b.name, gate, false, false)}</div>`).join("")}</div></div>`;
};
const value = (g, unit) => {
  const lo = figure(Math.min(...g.runs), unit),
    hi = figure(Math.max(...g.runs), unit),
    mid = figure(GATE.middle(g.runs), unit);
  return `<td data-of="${g.name}"><b>${mid}</b><span>${lo === hi ? `always ${lo}` : `${lo} to ${hi}`}</span></td>`;
};
const table = () =>
  `<table class="gates"><thead><tr><th scope="col">Measure</th><th scope="col" class="drawn"><div class="scale"><span>0</span><span class="less" style="--v:${0.9 / TOP}">−10%</span><span class="more" style="--v:${1.1 / TOP}">+10%</span></div></th><th scope="col">disko default</th><th scope="col">monados</th><th scope="col">Difference</th></tr></thead>${groups()
    .map(
      ([[unit, better], rows]) =>
        `<tbody><tr class="group"><th scope="rowgroup">${EACH[unit] ?? unit}, ${better} is better</th><td class="drawn"><div class="plot"><i class="zero"></i><i class="line" style="--v:${0.9 / TOP}"></i><i class="line" style="--v:${1.1 / TOP}"></i></div></td><td></td><td></td><td></td></tr>${rows
          .map(
            (r) =>
              `<tr><th scope="row">${r.measure}</th><td class="drawn">${strip(r)}</td>${r.groups.map((g) => value(g, r.unit)).join("")}<td class="diff">${r.holds ? r.change : "not clear"}</td></tr>`,
          )
          .join("")}</tbody>`,
    )
    .join("")}</table>`;
window.TABLE = {
  strip,
  table,
};
