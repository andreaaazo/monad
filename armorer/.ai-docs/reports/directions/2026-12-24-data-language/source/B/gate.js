// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
const middle = (runs) => {
  const s = [
    ...runs,
  ].sort((a, b) => a - b);
  return (s[(s.length - 1) >> 1] + s[s.length >> 1]) / 2;
};
const lines = (from, share = 0.1, least = 0) => {
  const m = middle(from),
    d = Math.max(m * share, least);
  return [
    m - d,
    m + d,
  ];
};
const past = (v, gate) => gate !== null && (v <= gate[0] || v >= gate[1]);
const mark = (v, max, name, gate, node, sets, full) =>
  `<i class="run${node ? " node" : full || (past(v, gate) && !sets) ? " past" : ""}" data-run="${v}" data-group="${name}" style="--v:${(v / max).toFixed(6)}"></i>`;
const printed = (g) => {
  const order = g.runs.map((_, i) => i).sort((a, b) => g.runs[a] - g.runs[b]);
  return g.runs.map((_, i) =>
    g.runs.length === 1
      ? g.median
      : [
          g.low,
          g.median,
          g.high,
        ][order.indexOf(i)],
  );
};
const grid = (max, unit, ticks) =>
  ticks
    .map(
      (v, i) =>
        `<span style="--v:${v / max}"${i && i === ticks.length - 1 ? ' class="end"' : ""}>${v}${i === ticks.length - 1 ? `\u00a0${unit}` : ""}</span>`,
    )
    .join("");
const comparison = (id, c, max, alt, ticks) => {
  const judged = !ticks && c.groups.length === 2 && c.groups[0].runs.length > 1,
    gate = judged ? lines(c.groups[0].runs) : null,
    rem = parseFloat(getComputedStyle(document.documentElement).fontSize);
  let at = 0;
  const names = [],
    rows = [];
  c.groups.forEach((g, i) => {
    names.push(
      `<p style="top:calc(1.75rem + .4375rem + var(--pitch) * ${at + (g.runs.length - 1) / 2} + (var(--pitch) - 1.75rem) / 2)"><b>${g.name}</b></p>`,
    );
    const m = middle(g.runs),
      said = printed(g);
    let lit = false;
    rows.push(
      `<div class="head"><b>${g.name}</b></div>` +
        g.runs
          .map((v, j) => {
            const mid = v === m && !lit;
            lit ||= mid;
            const text = mid ? `<b>${said[j]}</b>` : said[j];
            return `<div class="row${j ? "" : " first"}">${ticks ? "" : `<span class="says">${text}</span>`}${mark(v, max, g.name, null, c.holds === true && i === 1 && mid, false, c.holds === true && i === 1)}</div>`;
          })
          .join(""),
    );
    at += g.runs.length + 1;
  });
  const near = judged && (gate[0] / max) * reach.width < 4.25 * rem;
  const scale = ticks
    ? grid(max, "", ticks)
    : judged
      ? `${near ? "" : '<span class="nought">0</span>'}<span class="less" style="--v:${gate[0] / max}">−10%</span><span class="more" style="--v:${gate[1] / max}">+10%</span>`
      : '<span class="nought">0</span>';
  const posts = judged
    ? gate.map((v) => `<i class="line" style="--v:${v / max}"></i>`).join("")
    : (ticks ?? [])
        .slice(1)
        .map((v) => `<i class="grid" data-grid style="--v:${v / max}"></i>`)
        .join("");
  return `<div class="gate${ticks ? " many" : ""}" role="img" aria-label="${alt}" data-chart="comparison" data-case="${id}"><div class="names"><p class="unit-of">${c.unit}, ${c.better} is better</p>${names.join("")}</div><p class="from">${ticks ? c.unit : `From 0 ${c.unit}`}, ${c.better} is better</p><div class="plot"><div class="scale">${scale}</div><div class="rows"><i class="zero" data-zero data-anchor="left"></i>${posts}${rows.join("")}</div></div></div>`;
};
const reach = (runs, end, room = 60) => {
  const rem = parseFloat(getComputedStyle(document.documentElement).fontSize),
    page = document.querySelector(".page")?.clientWidth ?? innerWidth,
    width = page > 78 * rem ? page - 43.5 * rem : page - 5.75 * rem;
  reach.width = width;
  return Math.max(
    Math.max(...runs) / (1 - (0.75 * rem) / width),
    page < 14 * rem ? 0 : end / (1 - ((room / 16) * rem) / width),
  );
};
window.GATE = {
  comparison,
  grid,
  lines,
  mark,
  middle,
  past,
  reach,
};
