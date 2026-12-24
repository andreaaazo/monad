// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
const LANES = 3;
const ALL = 5;
const DIGIT = 0.75;
const GAP = 2.625;
const WIDTHS = [
  17.75,
  22,
  30,
  44,
  66,
];
const LEAST = 0.625;
const LINES = 8;
const CLEAR = 6 / 224;
const NB = "\u00a0";
export const up = (runs) =>
  [
    ...runs,
  ].sort((a, b) => a - b);
export const median = (runs) => {
  const s = up(runs),
    m = s.length >> 1;
  return s.length % 2 ? s[m] : (s[m - 1] + s[m]) / 2;
};
const all = (r) => r.groups.flatMap((g) => g.runs);
export const printer = (r) => {
  const least = Math.min(
    ...r.groups
      .filter((g) => g.runs.length)
      .map((g) => median(g.runs))
      .filter(Boolean),
  );
  const digits =
    r.digits ??
    (least < 10 && !r.groups.every((g) => g.runs.every(Number.isInteger))
      ? 2
      : 0);
  return (v) => v.toFixed(digits);
};
export const percent = (v, d = 0) =>
  `${v < 0 ? "−" : v > 0 ? "+" : ""}${Math.abs(v).toFixed(d)}%`;
export const verdict = ({ groups: [a, b], rule }) => {
  if (!b)
    return {
      why: "alone",
    };
  if (!a.runs.length || !b.runs.length)
    return {
      why: "missing",
    };
  if (a.runs.length < 2 || b.runs.length < 2)
    return {
      why: "one run",
    };
  const from = median(a.runs),
    to = median(b.runs),
    least = Math.max(rule.least ?? 0, (Math.abs(from) * rule.percent) / 100),
    apart =
      Math.max(...a.runs) < Math.min(...b.runs) ||
      Math.max(...b.runs) < Math.min(...a.runs),
    far = Math.abs(to - from) >= least;
  return {
    apart,
    from,
    holds: apart && far,
    least,
    to,
    why: apart ? (far ? "holds" : "too little") : "mixed",
  };
};
const named = (g) => (g.code ? `<code>${g.name}</code>` : g.name);
const n5 = (x) => Number(x.toFixed(5));
const middle = (n) => (n % 2 ? (n - 1) / 2 : n / 2 - 1);
const amount = (r, text) =>
  r.unit === "%" ? `${text}%` : `${text}${NB}${r.unit}`;
const wish = (r) => (r.better ? `, ${r.better} is better` : "");
const even = (r) => new Set(r.groups.map((g) => g.runs.length)).size === 1;
const each = (r) =>
  r.parts
    ? `, ${all(r).length} ${r.each ?? "runs"}`
    : even(r)
      ? `, ${r.groups[0].runs.length === 1 ? (r.one ?? "one run") : `${r.groups[0].runs.length}${NB}${r.each ?? "runs"}`}${r.groups.length > 1 ? `${NB}each` : ""}`
      : "";
const lanes = (r) => r.groups.map((g) => Math.max(LANES, g.runs.length));
const bucket = (need) => WIDTHS.findIndex((w) => w >= need);
const settle = (need, name, narrow) =>
  bucket(need) < 0 ? narrow : `${name}-${bucket(need)}`;
const beside = (r, count, print) => {
  const longest =
      Math.max(...all(r).map((x) => print(x).length)) + r.unit.length + 1,
    need =
      count.reduce((x, y) => x + y) * (longest * DIGIT + 0.5) +
      (count.length - 1) * GAP;
  return settle(need, "unit", "bare");
};
const room = (r, count, print) => {
  if (
    r.parts ||
    r.closer ||
    Math.max(...r.groups.map((g) => g.runs.length)) > ALL
  )
    return "ends";
  const longest = Math.max(...all(r).map((x) => print(x).length)),
    need =
      count.reduce((x, y) => x + y) * (longest * DIGIT + 0.5) +
      (count.length - 1) * GAP;
  return settle(need, "all", "ends");
};
const dense = (n, gaps) => settle(n * LEAST + gaps, "small", "small");
const draw = (r, { print, low, high, count, marks = "", foot, label }) => {
  const v = (x) => n5((x - low) / (high - low));
  const group = (g, k) => {
    const s = up(g.runs),
      mid = middle(s.length),
      floor = v(s[0] ?? 0) * LINES,
      side = k && floor >= 2 ? "below" : "above",
      words =
        1 +
        (count.length > 2 || g.missing ? 1 : 0) +
        (r.parts || (s.length > 1 && room(r, count, print) !== "all-0")
          ? count.length > 2
            ? 2
            : 1
          : even(r)
            ? 0
            : 1),
      under = floor >= words + (side === "below" ? 1 : 0);
    const cells = s
      .map((x, i) => {
        const text =
          i === mid && !r.parts
            ? `<b>${print(median(s))}<span class="d-unit">${amount(r, "")}</span></b>`
            : print(x);
        return `<td role="cell" class="d-run${i === s.length - 1 ? " last" : ""}" style="--v:${v(x)}"><span class="d-value${i === mid && !r.parts ? ` mid${i ? "" : " start"}` : ""}">${text}</span></td>`;
      })
      .join("");
    const size =
        s.length === 1 ? "one run" : `${s.length}${NB}${r.each ?? "runs"}`,
      range = between(s, print),
      whole = `<span class="d-range">${range}</span>`,
      said = r.parts || !even(r) ? `${size}, ${whole}` : whole,
      ends = s.length
        ? `${r.parts || s.length > 1 ? `<span class="d-ends" aria-hidden="true">${said}</span>` : ""}${even(r) || r.parts ? "" : `<span class="d-size">${size}</span>`}`
        : `<span class="d-size">${g.missing ?? "no result"}</span>`;
    const title =
      g.mute || (r.parts && k)
        ? `<span class="hidden">${named(g)}</span>`
        : named(g);
    return `<tr role="row" class="d-group ${side}${under ? "" : " lifted"}${s.length ? "" : " none"}" style="--n:${count[k]};--low:${v(s[0] ?? 0)};--mid:${v(s.length ? median(s) : 0)}"><th role="rowheader" scope="row" class="d-name">${title}${ends}</th>${cells}</tr>`;
  };
  return `<div class="plot-box"><div class="plot ${room(r, count, print)} ${beside(r, count, print)} ${dense(
    count.reduce((x, y) => x + y),
    (count.length - 1) * GAP,
  )}${r.parts ? " parts" : ""}${r.groups[0].mute ? " pairs" : ""}" style="--of:${count.join("fr ")}fr;--total:${count.reduce((x, y) => x + y)};--gaps:${count.length - 1};--first:${count[0]};--zero:${v(0)}"><table role="table" aria-label="${label}"><tbody role="rowgroup">${r.groups.map(group).join("")}</tbody></table><i class="d-base" aria-hidden="true"></i>${marks}<p class="d-scale">${foot}</p></div></div>`;
};
const stands = (runs, i, side, high, clear) => {
  const s = up(runs),
    m = median(runs),
    way = side ? s.slice(0, i) : s.slice(i + 1);
  return way.every((x) => Math.abs(x - m) / high >= clear);
};
const stepped = (r, d, high, count, need, clear = CLEAR) => {
  const goal = d.from + Math.sign(d.to - d.from) * d.least,
    inner = d.holds
      ? '<i class="from"></i><i class="to"></i><i class="rise"></i><i class="node"></i>'
      : `<i class="from"></i><i class="rise"></i><i class="cap"></i><span class="asked">${r.rule.percent}%</span>`;
  return `<span class="d-step${d.holds ? "" : ` need ${need}`} ${d.to > d.from ? "up" : "down"}${stands(r.groups[1].runs, middle(r.groups[1].runs.length), 1, high, clear) ? "" : " short"}" aria-hidden="true" style="--p:${n5(d.from / high)};--q:${n5((d.holds ? d.to : goal) / high)};--out:${stands(r.groups[0].runs, middle(r.groups[0].runs.length), 0, high, clear) ? count[0] - middle(r.groups[0].runs.length) - 1 : count[0] - r.groups[0].runs.length};--into:${stands(r.groups[1].runs, middle(r.groups[1].runs.length), 1, high, clear) ? middle(r.groups[1].runs.length) : 0}">${inner}</span>`;
};
const between = (runs, print) => {
  const [low, high] = [
    Math.min(...runs),
    Math.max(...runs),
  ].map(print);
  return low === high ? "all equal" : `${low} to ${high}`;
};

export const comparison = (r, { need = "gap", node = true } = {}) => {
  const count = lanes(r),
    high = Math.max(...all(r)),
    d = verdict(r),
    marks = r.parts
      ? ""
      : d.holds || (need && d.why === "too little")
        ? stepped(r, d, high, count, need)
        : "";
  return draw(r, {
    count,
    foot: `${amount(r, "0")}${wish(r)}${each(r)}`,
    high,
    label: `${r.measure}, ${r.unit}`,
    low: 0,
    marks,
    print: printer(r),
  }).replace(node ? "\0" : '<i class="node"></i>', "");
};
export const closer = (r) => {
  const d = verdict(r),
    part = (x) => (x / d.from - 1) * 100,
    ask = Math.sign(d.to - d.from) * (d.least / d.from) * 100,
    c = {
      ...r,
      closer: true,
      groups: r.groups.map((g) => ({
        ...g,
        runs: g.runs.map(part),
      })),
      unit: "",
    },
    every = [
      ...all(c),
      ask,
      0,
    ],
    low = Math.min(...every),
    high = Math.max(...every),
    v = (x) => n5((x - low) / (high - low));
  return draw(c, {
    count: lanes(r),
    foot: `The long lines: the median of the ${r.groups[0].name}, and ${percent(ask)} from it, where the difference would hold`,
    high,
    label: `${r.measure}, per cent from the median of the ${r.groups[0].name}`,
    low,
    marks: `<i class="d-limit" aria-hidden="true" style="--v:${v(ask)}"></i>`,
    print: (x) => percent(x, 1),
  });
};
export const row = (r) => {
  const count = lanes(r),
    high = Math.max(...all(r)),
    d = verdict(r),
    v = (x) => n5(high ? x / high : 0);
  return `<div class="plot row small" aria-hidden="true" style="--of:${count.join("fr ")}fr;--total:${count.reduce((x, y) => x + y)};--gaps:${count.length - 1};--first:${count[0]}"><div class="d-body">${r.groups
    .map(
      (g, k) =>
        `<div class="d-group" style="--n:${count[k]}">${up(g.runs)
          .map(
            (x, i, s) =>
              `<i class="d-run${i === s.length - 1 ? " last" : ""}" style="--v:${v(x)}"></i>`,
          )
          .join("")}</div>`,
    )
    .join(
      "",
    )}</div>${d.holds ? stepped(r, d, high, count, "", 4 / 42).replace('<i class="node"></i>', "") : ""}</div>`;
};
const nice = (high) => {
  const raw = high / 4 - 1e-9,
    p = 10 ** Math.floor(Math.log10(raw)),
    by = [
      1,
      2,
      5,
      10,
    ]
      .map((m) => m * p)
      .find((s) => high / s <= 4 + 1e-6);
  return {
    by,
    top: Math.ceil(high / by - 1e-6) * by,
  };
};
export const trend = (r, { note = "" } = {}) => {
  const { by, top } = nice(
      Math.max(...r.series.flatMap((s) => s.runs.filter((x) => x !== null))),
    ),
    lines = Array.from(
      {
        length: Math.round(top / by) + 1,
      },
      (_, i) => i * by,
    ),
    n = r.lanes.length,
    print = (x) => x.toFixed(r.digits ?? 0);
  const end = r.lanes.findLastIndex((l) => l.mark),
    space = (l, w) => (l.mark.length * 0.78 + 0.2) / ((w - 2.75) / n),
    back = (w) => n - end < space(r.lanes[end], w),
    marked = r.lanes.flatMap((l, i) =>
      l.mark
        ? [
            i,
          ]
        : [],
    ),
    dates = (w, from) => {
      const starts = (j) =>
          j === end && back(w) ? n - space(r.lanes[j], w) : j,
        fits = (set) =>
          set.every(
            (i, k) =>
              k === set.length - 1 ||
              i + space(r.lanes[i], w) <= starts(set[k + 1]),
          ),
        widest = (set) => Math.max(...set.slice(1).map((i, k) => i - set[k])),
        sets = marked
          .reduce(
            (some, i) =>
              from.includes(i)
                ? some.map((set) => [
                    ...set,
                    i,
                  ])
                : some.flatMap((set) => [
                    set,
                    [
                      ...set,
                      i,
                    ],
                  ]),
            [
              [],
            ],
          )
          .filter(fits);
      return new Set(
        sets.toSorted(
          (x, y) => widest(x) - widest(y) || x.length - y.length,
        )[0],
      );
    },
    least = dates(WIDTHS[0], [
      marked[0],
      end,
    ]),
    more = dates(WIDTHS[1] + 2, [
      ...least,
    ]),
    tier = (i) =>
      i === marked[0] || i === end ? "" : least.has(i) ? " d-least" : " d-more";
  const track = (s) =>
    `<div class="d-track"><div class="${dense(n, 2.75)}"><p class="d-head">${named(s)}</p><div class="d-field">${lines.map((x) => `<i class="d-line" aria-hidden="true" style="--v:${n5(x / top)}"><span>${Number(x.toFixed(6))}</span></i>`).join("")}<table role="table" aria-label="${s.name}, ${r.unit}"><tbody role="rowgroup">${s.runs
      .map(
        (x, i) =>
          `<tr role="row"><th role="rowheader" scope="row" class="d-date${more.has(i) ? tier(i) : ""}"${i === end && back(WIDTHS[0]) ? ` style="left:auto;right:${(i + 1 - n) * 100}%"` : ""}><span class="hidden">${r.lanes[i].full}</span>${more.has(i) ? `<span aria-hidden="true">${r.lanes[i].mark}</span>` : ""}</th><td role="cell"${x === null ? "" : ` class="d-run${i === n - 1 ? " last" : ""}" style="--v:${n5(x / top)}"`}><span class="hidden">${x === null ? "no value" : print(x)}</span></td></tr>`,
      )
      .join("")}</tbody></table></div></div></div>`;
  return `<div class="d-trend" style="--n:${n}">${r.series.map(track).join("")}</div><p class="d-note">${note}</p>`;
};

const TIES = {
  holds: "",
  mixed: "not clear",
  "one run": "one run each",
  "too little": "not clear",
};
export const change = (r) => {
  const d = verdict(r);
  if (!d.holds) return TIES[d.why];
  const part = (d.to / d.from - 1) * 100,
    better = d.to < d.from === (r.better === "less");
  return `${percent(part)}, ${better ? "better" : "worse"}`;
};
export const table = (rows, { label, names }) => {
  const units = new Map();
  for (const r of rows) {
    const k = `${r.unit}, ${r.better}`;
    units.set(k, [
      ...(units.get(k) ?? []),
      r,
    ]);
  }
  const body = [
    ...units,
  ].map(([unit, list]) => {
    const least = Math.min(
        ...list
          .flatMap((r) => r.groups.map((g) => median(g.runs)))
          .filter(Boolean),
      ),
      print = (x) =>
        x.toFixed(
          least < 10 && !list.every((r) => all(r).every(Number.isInteger))
            ? 2
            : 0,
        );
    return `<tbody role="rowgroup">${list
      .map((r, i) => {
        const cell = (g) =>
          `<td role="cell" class="t-mid"><b>${print(median(g.runs))}</b></td><td role="cell" class="t-range">${between(g.runs, print)}</td>`;
        return `<tr role="row" class="t-row">${i ? "" : `<th role="rowheader" scope="rowgroup" rowspan="${list.length}" class="t-unit">${unit}<span> is better</span></th>`}<th role="rowheader" scope="row" class="t-what">${r.measure}<span class="t-with" aria-hidden="true">${unit}</span></th>${r.groups.map((g, k) => cell(g).replace('class="t-mid"', `class="t-mid t-${k}" data-of="${names[k]}"`).replace('class="t-range"', `class="t-range t-${k}"`)).join("")}<td role="cell" class="t-runs">${row(r)}</td><td role="cell" class="t-change">${change(r)}</td></tr>`;
      })
      .join("")}</tbody>`;
  });
  return `<div class="plot-box"><table role="table" class="d-table" aria-label="${label}"><thead role="rowgroup"><tr role="row"><th role="columnheader" scope="col">Unit, better if</th><th role="columnheader" scope="col">Measure<span class="t-with" aria-hidden="true">unit, better if</span></th>${names.map((n) => `<th role="columnheader" scope="col" class="t-mid">${n}</th><th role="columnheader" scope="col" class="t-range">range</th>`).join("")}<th role="columnheader" scope="col" class="t-runs">${rows[0].groups[0].runs.length} runs each</th><th role="columnheader" scope="col" class="t-change">Difference</th></tr></thead>${body.join("")}</table></div>`;
};

const CAP = 0.38;
const covers = (a, b) =>
  a.left < b.right && b.left < a.right && a.top < b.bottom && b.top < a.bottom;
const EM = (c) => (/\d/.test(c) ? 0.64 : /[ .,:/]/.test(c) ? 0.31 : 0.54);
const wide = (words, text) =>
  Math.max(
    ...words.map((w) =>
      [
        ...w.replace(/<[^>]*>/g, "").replaceAll("&nbsp;", " "),
      ].reduce((sum, c) => sum + EM(c), 0),
    ),
  ) * text;
export const shape = (r, frame) => {
  const { line, medium, runs, small, text, width } = frame,
    size =
      width /
        (r.groups.reduce((sum, g) => sum + g.runs.length, 0) +
          r.groups.length -
          1) -
      small.gap;
  if (size < 1.3 * small.thickness)
    throw new Error(
      `${r.measure}: too many runs for a ${medium}, each would be a dot`,
    );
  let why;
  for (const [head, reach] of [
    [
      0,
      0,
    ],
    [
      line,
      0,
    ],
    [
      0,
      line,
    ],
    [
      line,
      line,
    ],
  ])
    try {
      return shaped(
        r,
        frame,
        head,
        reach || text - runs.thickness / 2 - text / 4 - CAP * text,
      );
    } catch (e) {
      why = e;
    }
  throw why;
};
const shaped = (
  r,
  { medium, width, height, runs, small, line, text, names = true },
  head,
  reach,
) => {
  const high = Math.max(...all(r)),
    print = printer(r),
    d = verdict(r),
    n =
      r.groups.reduce((sum, g) => sum + g.runs.length, 0) + r.groups.length - 1,
    lane = width / n,
    size = lane - runs.gap >= 2.25 * runs.thickness ? runs : small,
    half = size.thickness / 2,
    lift = text / 4,
    y = (v) => head + Math.round((1 - v / high) * (height - head));
  let from = 0;
  const groups = r.groups.map((g) => {
    const start = from,
      s = up(g.runs);
    from += s.length + 1;
    return {
      bars: s.map((v, i) => ({
        bottom: y(v) + half,
        left: (start + i) * lane,
        right: (start + i + 1) * lane - (i < s.length - 1 ? size.gap : 0),
        top: y(v) - half,
      })),
      end: from * lane - lane,
      g,
      level: y(median(s)),
      s,
      start: start * lane,
    };
  });
  const feet = names
      ? [
          `${amount(r, "0")}${wish(r)}${each(r)}`,
          `${amount(r, "0")}${wish(r)}`,
          amount(r, "0"),
        ]
      : [
          "0",
        ],
    taken = groups.flatMap((g) => [
      ...g.bars,
      {
        bottom: g.level + 1,
        left: g.start,
        right: width,
        top: g.level - 1,
      },
    ]),
    free = (b) =>
      b.left >= -0.5 &&
      b.right <= width + (names ? 0.5 : lift) &&
      b.top >= -half &&
      b.bottom <= height - lift / 2 &&
      !taken.some((t) =>
        covers(
          {
            bottom: b.bottom + lift / 2,
            left: b.left - lift / 2,
            right: b.right + lift / 2,
            top: b.top - lift / 2,
          },
          t,
        ),
      ),
    put = (words, x, middle, kind = "") => {
      const b = {
        bottom: middle + (words.length - 1) * line + CAP * text,
        left: x,
        right: x + wide(words, text),
        top: middle - CAP * text,
      };
      return free(b)
        ? {
            b,
            html: `<p class="s-name${kind}" style="left:${x.toFixed(2)}px;top:${(middle - line / 2).toFixed(2)}px">${words.join("<br>")}</p>`,
          }
        : null;
    },
    keep = (found, what) => {
      if (!found)
        throw new Error(`${r.measure}: no room for ${what} on a ${medium}`);
      taken.push({
        ...found.b,
        bottom: found.b.bottom + line / 2 - CAP * text - lift / 2,
        top: found.b.top - line / 2 + CAP * text + lift / 2,
      });
      return found.html;
    },
    first = (tries) => {
      for (const t of tries) {
        const found = t();
        if (found) return found;
      }
    },
    steps = (count) =>
      Array.from(
        {
          length: count,
        },
        (_, i) => i,
      );
  const values = groups.map((g) => {
    const words = [
        `<b>${names ? amount(r, print(median(g.s))) : print(median(g.s))}</b>`,
      ],
      w = wide(words, text),
      centre =
        g.start + ((g.s.length / 2) * (g.end - g.start)) / g.s.length - w / 2,
      away = half + lift + CAP * text;
    return keep(
      first(
        steps(Math.floor(reach / 2) + 1).flatMap((j) =>
          steps(Math.ceil(width / 4)).flatMap((i) =>
            [
              [
                -4 * i,
                -away - 2 * j,
              ],
              [
                4 * i,
                away + 2 * j,
              ],
              [
                4 * i,
                -away - 2 * j,
              ],
              [
                -4 * i,
                away + 2 * j,
              ],
            ].map(
              ([dx, dy]) =>
                () =>
                  centre + dx > g.end || centre + dx + w < g.start
                    ? null
                    : put(words, centre + dx, g.level + dy, " s-value"),
            ),
          ),
        ),
      ),
      `the value of ${g.g.name}`,
    );
  });
  const said = names
    ? groups.map((g) => {
        const words = [
            named(g.g),
            between(g.s, print),
          ],
          under = g.bars[0].bottom + lift + CAP * text,
          over = g.bars[0].top - lift - CAP * text - line;
        return keep(
          first([
            ...steps(Math.ceil(height / 4)).map(
              (i) => () => put(words, g.start, under + 4 * i),
            ),
            ...steps(Math.ceil(height / 4)).map(
              (i) => () => put(words, g.start, over - 4 * i),
            ),
          ]),
          g.g.name,
        );
      })
    : [];
  let foot;
  const last = keep(
    first(
      feet.flatMap((f) =>
        [
          width -
            wide(
              [
                f,
              ],
              text,
            ),
          0,
          ...groups.map((g) => g.start),
        ].map((x, i) => () => {
          foot = f;
          const found = put(
            [
              f,
            ],
            x,
            height - line / 2,
            " s-foot",
          );
          return i || !found
            ? found
            : {
                ...found,
                html: found.html.replace(/left:[\d.-]+px/, "right:0"),
              };
        }),
      ),
    ),
    "the zero",
  );
  const alone = `${r.measure}, ${r.unit}: ${r.groups.map((g) => `${g.name} ${up(g.runs).map(print).join(", ")}`).join("; ")}.`;
  return {
    foot,
    holds: d.holds,
    html: `<div class="shape" role="img" aria-label="${alone}" style="width:${width}px;height:${height}px">${groups.map((g) => g.bars.map((b) => `<i class="s-run" style="left:${b.left.toFixed(2)}px;width:${(b.right - b.left).toFixed(2)}px;top:${b.top}px;height:${size.thickness}px"></i>`).join("")).join("")}${values.join("")}${said.join("")}<i class="s-zero"></i>${last}</div>`,
    left: feet[0] === foot ? [] : feet[0].slice(foot.length + 2).split(", "),
    levels: groups.map((g) => ({
      name: g.g.name,
      value: median(g.s),
      x: g.start,
      y: g.level,
    })),
    medium,
    statistic: "median",
    text: alone,
    why: d.why,
  };
};
export const pairs = (r) => {
  const [a, b] = r.groups,
    runs = a.runs.map((x, i) => b.runs[i] - x),
    c = {
      ...r,
      each: "pairs",
      groups: [
        {
          mute: true,
          name: r.pair,
          runs,
        },
      ],
      parts: true,
    },
    low = Math.min(...runs, 0),
    high = Math.max(...runs, 0);
  return draw(c, {
    count: lanes(c),
    foot: r.zero,
    high,
    label: `${r.measure}, ${b.name} less ${a.name}, ${r.unit}`,
    low,
    print: (x) =>
      Math.abs(x) < 0.5 * 10 ** -(r.digits ?? 0)
        ? "0"
        : `${x < 0 ? "−" : "+"}${Math.abs(x).toFixed(r.digits ?? 0)}`,
  });
};
