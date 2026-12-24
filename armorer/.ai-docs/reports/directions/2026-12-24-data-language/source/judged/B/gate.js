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
const mark = (v, max, name, gate, node, sets) =>
  `<i class="run${node ? " node" : past(v, gate) && !sets ? " past" : ""}" data-run="${v}" data-group="${name}" style="--v:${(v / max).toFixed(6)}"></i>`;
const label = (g, unit) =>
  `<b>${g.name}</b>${g.median ? ` ${g.median}\u00a0${unit}` : ""}`;
const comparison = (id, c, max, alt, against) => {
  const judged =
      against || (c.groups.length === 2 && c.groups[0].runs.length > 1),
    gate = against ?? (judged ? lines(c.groups[0].runs) : null);
  let at = 0;
  const names = [],
    rows = [];
  c.groups.forEach((g, i) => {
    names.push(
      `<p style="top:calc(1.75rem + .4375rem + var(--pitch) * ${at + (g.runs.length - 1) / 2} + (var(--pitch) - 1.75rem) / 2)">${label(g, c.unit)}</p>`,
    );
    const m = middle(g.runs);
    let lit = false;
    rows.push(
      `<div class="head">${label(g, c.unit)}</div>` +
        g.runs
          .map((v, j) => {
            const node = c.holds === true && i === 1 && v === m && !lit;
            lit ||= node;
            return `<div class="row${j ? "" : " first"}">${mark(v, max, g.name, gate, node, i === 0 && judged && !against)}</div>`;
          })
          .join(""),
    );
    at += g.runs.length + 1;
  });
  const zero =
    judged &&
    !against &&
    document.querySelector(".page") &&
    (gate[0] / max) * reach.width < 76
      ? ""
      : "<span>0</span>";
  const scale = against
    ? `<span>0</span><span class="less" style="--v:${gate[0] / max}">−100&nbsp;ms</span><span class="more in" style="--v:${gate[1] / max}">+100&nbsp;ms</span>`
    : judged
      ? `${zero}<span class="less" style="--v:${gate[0] / max}">−10%</span><span class="more" style="--v:${gate[1] / max}">+10%</span>`
      : `<span>0</span>`;
  const posts = judged
    ? gate.map((v) => `<i class="line" style="--v:${v / max}"></i>`).join("")
    : "";
  return `<div class="gate" role="img" aria-label="${alt}" data-chart="comparison" data-case="${id}"><div class="names">${names.join("")}</div><div class="plot"><div class="scale">${scale}</div><div class="rows"><i class="zero" data-zero data-anchor="left"></i>${posts}${rows.join("")}</div></div></div>`;
};
const reach = (runs, end, room = 60) => {
  const rem = parseFloat(getComputedStyle(document.documentElement).fontSize),
    page = document.querySelector(".page")?.clientWidth ?? innerWidth,
    width = page > 78 * rem ? page - 43.5 * rem : page - 2 * rem;
  reach.width = width;
  return Math.max(
    Math.max(...runs) / (1 - (0.75 * rem) / width),
    end / (1 - ((room / 16) * rem) / width),
  );
};
window.GATE = {
  comparison,
  label,
  lines,
  mark,
  middle,
  past,
  reach,
};
