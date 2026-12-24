// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
const EACH = {
  fragments: "Fragments",
  "per second": "Operations per second",
  s: "Seconds",
  µs: "Microseconds",
};
const whole = (r) => r.groups.every((g) => g.runs.every(Number.isInteger));
const figure = (text, r) => (whole(r) ? String(Math.round(text)) : text);
const places = (r) => figure(r.groups[0].median, r).split(".")[1]?.length ?? 0;
const TOP = 2.95;
const groups = () => {
  const by = new Map();
  DATA.table.forEach((r, i) => {
    const key = `${r.unit}|${r.better}|${places(r)}`;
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
  return `<div class="plot" data-chart="row" data-case="row${r.id}" role="img" aria-label="Runs: ${r.groups.map((g) => `${g.name} ${g.runs.join(", ")}`).join("; ")} ${r.unit}"><i class="zero" data-zero data-anchor="left"></i>${gate.map((v) => `<i class="line" style="--v:${v / max}"></i>`).join("")}<div class="stack">${a.runs.map((v) => `<div class="row">${GATE.mark(v, max, a.name, null, false)}</div>`).join("")}${b.runs.map((v) => `<div class="row">${GATE.mark(v, max, b.name, null, false, false, r.holds)}</div>`).join("")}</div></div>`;
};
const value = (g, r) =>
  `<td data-of="${g.name}"><b>${figure(g.median, r)}</b><span>${g.low === g.high ? `always ${figure(g.low, r)}` : `${figure(g.low, r)} to ${figure(g.high, r)}`}</span></td>`;
const scale = () =>
  `<div class="scale"><span>0</span><span class="less" style="--v:${0.9 / TOP}">−10%</span><span class="more" style="--v:${1.1 / TOP}">+10%</span></div>`;
const table = () =>
  `<table class="gates"><thead><tr><th scope="col">Measure</th><th scope="col" class="drawn">${scale()}</th><th scope="col">disko default</th><th scope="col">monados</th><th scope="col">Difference</th></tr></thead>${groups()
    .map(
      ([[unit, better], rows]) =>
        `<tbody><tr class="group"><th scope="rowgroup">${EACH[unit] ?? unit}, ${better} is better</th><td class="drawn">${scale()}<div class="plot"><i class="zero"></i><i class="line" style="--v:${0.9 / TOP}"></i><i class="line" style="--v:${1.1 / TOP}"></i></div></td><td></td><td></td><td></td></tr>${rows
          .map(
            (r) =>
              `<tr><th scope="row">${r.measure}</th><td class="drawn">${strip(r)}</td>${r.groups.map((g) => value(g, r)).join("")}<td class="diff">${r.holds ? r.change : "not clear"}</td></tr>`,
          )
          .join("")}</tbody>`,
    )
    .join("")}</table>`;
window.TABLE = {
  figure,
  strip,
  table,
};
