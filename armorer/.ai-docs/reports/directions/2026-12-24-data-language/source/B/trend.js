// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
const TICKS = [
  0,
  100,
  200,
  300,
];
const END = TICKS.at(-1);
const trend = (series = DATA.trend.series, from = 0, to = 26) => {
  const kept = DATA.trend.results.slice(from, to);
  const days = kept
    .map((t, i) => {
      const day = Number(t.date.slice(8));
      if (i && kept[i - 1].date === t.date) return "";
      const near = i && kept[i - 2]?.date !== kept[i - 1].date;
      return `<span class="day${near ? " near" : ""}" style="--i:${i}">${day}</span>`;
    })
    .join("");
  return `<div class="trend" style="--n:${series.length}"><div class="days"><b>December</b>${days}</div>${series
    .map((s) => {
      const values = kept.map((t) => Math.round(t[s]));
      return `<div class="panel"><p class="of"><b>${s}</b></p><div class="scale">${GATE.grid(END, "ms", TICKS)}</div><div class="plot rows" role="img" aria-label="${s}: ${kept.length} results in ms, each the median of 3 moves, from ${Math.min(...values)} to ${Math.max(...values)}" data-chart="trend" data-case="trend-${s}"><i class="zero" data-zero data-anchor="left"></i>${TICKS.slice(
        1,
      )
        .map((v) => `<i class="grid" data-grid style="--v:${v / END}"></i>`)
        .join(
          "",
        )}${kept.map((t) => `<div class="row">${GATE.mark(t[s], END, s, null, false)}</div>`).join("")}</div></div>`;
    })
    .join("")}</div>`;
};
window.TREND = {
  trend,
};
