// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
const LEAST = 100;
const END = 372;
const trend = (series = DATA.trend.series, from = 0, to = 26) => {
  const all = DATA.trend.results,
    kept = all.slice(from, to),
    gate = GATE.lines(
      all.map((t) => t["NixOS default"]),
      0.1,
      LEAST,
    );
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
      const label = `<div class="scale"><span>0</span><span class="less" style="--v:${gate[0] / END}">−100&nbsp;ms</span><span class="more in" style="--v:${gate[1] / END}">+100&nbsp;ms</span></div>`;
      return `<div class="panel"><p class="of"><b>${s}</b></p>${label}<div class="plot rows" role="img" aria-label="${s}: ${kept.length} results, each the median of 3 moves, ${kept.filter((t) => GATE.past(t[s], gate)).length} of them at least 100 ms from the middle result of the NixOS default" data-chart="trend" data-case="trend-${s}"><i class="zero" data-zero data-anchor="left"></i>${gate.map((v) => `<i class="line" style="--v:${v / END}"></i>`).join("")}${kept.map((t) => `<div class="row">${GATE.mark(t[s], END, s, gate, false, s === "NixOS default")}</div>`).join("")}</div></div>`;
    })
    .join("")}</div>`;
};
window.TREND = {
  trend,
};
