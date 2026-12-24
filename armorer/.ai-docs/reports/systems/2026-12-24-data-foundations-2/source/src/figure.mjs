// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";
import * as R from "./result.mjs";
import { rem, WIDTHS } from "./tokens.mjs";

const NB = "\u00a0";
const TEXT = 18;
const LINE = 28;
const LANES = 3;
const ALL = 5;
const NARROWEST = 284;
const GAP = rem["data.group.gap"];
const HIGH = rem["data.plot.height"];
const near = (run, cut) =>
  (rem[`data.${run}.thickness`] + rem["data.step.thickness"]) / 2 + cut;
const CLEAR = near("run", rem["data.run.gap"]) / HIGH;
const CLEAR_ROW =
  near("run-small", rem["data.run-small.gap"]) / rem["data.row.height"];

const WIDTH = JSON.parse(
  fs.readFileSync(new URL("widths.json", import.meta.url), "utf8"),
);
const codeOf = (c) =>
  `U+${c.codePointAt(0).toString(16).toUpperCase().padStart(4, "0")}`;
const bare = (t) => t.replace(/<[^>]*>/g, "");
const wide = (text, weight = "regular") => {
  const code = text.includes("<code>");
  return (
    [
      ...bare(text),
    ].reduce((sum, c) => {
      const one = code ? WIDTH.code : WIDTH[weight][codeOf(c)];
      if (one === undefined)
        throw new Error(`"${c}" of "${text}" has no width`);
      return sum + one;
    }, 0) * TEXT
  );
};
export const claimed = (text, size) =>
  [
    ...bare(text),
  ].reduce((sum, c) => sum + WIDTH.claim[codeOf(c)] - 0.02, 0) * size;
export const rows = (text, room) => {
  let count = 1,
    used = 0;
  const code = text.startsWith("<code>") ? "<code>" : "",
    space = wide(" ");
  for (const word of bare(text).split(" ")) {
    const w = wide(code + word);
    if (used && used + space + w > room - 1.5) {
      count++;
      used = 0;
    }
    count += used ? 0 : Math.max(0, Math.ceil(w / room) - 1);
    used += (used ? space : 0) + w;
  }
  return count;
};
const n5 = (x) => Number(x.toFixed(5));
const middle = (n) => (n % 2 ? (n - 1) / 2 : n / 2);
const ownLevel = (d, k) => {
  const s = R.up(d.groups[k].runs);
  if (s.length < 2 || (d.r.statistic === "median" && s.length % 2)) return 0;
  const m = s.filter((x) => x < d.levels[k]).length,
    half = s.length / 2;
  return d.r.statistic === "median"
    ? half
    : Math.min(Math.max(m, 1), s.length - 1);
};
const gapOf = (d) =>
  d.r.kind === "outcomes"
    ? 0.125
    : d.verdicts.some((v) => v.why === "too little")
      ? 2 * GAP
      : GAP;
const bucket = (need) => WIDTHS.findIndex((w) => w >= need);
const settle = (need, name) =>
  bucket(need) < 0 ? "never" : `${name}-${bucket(need)}`;
const meets = (a, b) =>
  a.left < b.right && b.left < a.right && a.top < b.bottom && b.top < a.bottom;

const lanes = (d) => d.groups.map((g) => Math.max(LANES, g.runs.length));
const total = (count) => count.reduce((a, b) => a + b);
const needed = (count, longest, gap) =>
  total(count) * ((longest + 0.4 * TEXT) / 16) + (count.length - 1) * gap;

const wordsOf = (d, g, k) => {
  const v = d.verdicts[k - 1],
    even = new Set(d.groups.map((x) => x.runs.length)).size === 1,
    range = g.runs.length > 1 ? R.between(d, g.runs) : "",
    size =
      even && d.r.kind !== "outcomes"
        ? ""
        : g.runs.length
          ? R.sized(d.r, g)
          : "";
  return {
    name: d.r.kind === "outcomes" && k ? "" : R.named(g),
    range,
    size: g.runs.length ? size : g.missing,
    verdict:
      v &&
      (d.groups.length > 2 || v.why === "too little") &&
      ![
        "missing",
        "one run",
      ].includes(v.why)
        ? v.short
        : "",
  };
};

const freeOf = (d, k) =>
  d.r.kind === "outcomes" ||
  [
    "holds",
    "too little",
  ].includes(d.verdicts[k]?.why)
    ? 0.5
    : 1;
const place = (d, count, scale, blocks, extra = []) => {
  const own = d.groups.some(
      (g, k) => blocks[k].value !== false && ownLevel(d, k),
    ),
    tries = [];
  for (const lifts of own
    ? [
        false,
        true,
      ]
    : [
        true,
      ])
    for (let tall = HIGH * 16; tall <= 3 * HIGH * 16; tall += LINE)
      tries.push({
        lifts,
        tall,
      });
  for (const { lifts, tall } of tries) {
    const between = gapOf(d) * 16,
      lane = (NARROWEST - (count.length - 1) * between) / total(count),
      y = (x) => (1 - scale(x)) * tall;
    let start = 0;
    const taken = extra.map((f) => f(y)),
      out = [];
    const spots = d.groups.map((g, k) => {
      const x = start;
      start += count[k] * lane + between;
      return x;
    });
    d.groups.forEach((g, k) =>
      R.up(g.runs).forEach((v, i) =>
        taken.push({
          bottom: y(v) + 7,
          left: spots[k] + i * lane,
          right: spots[k] + (i + 1) * lane,
          top: y(v) - 7,
        }),
      ),
    );
    const fits = d.groups.every((g, k) => {
      const x = spots[k],
        s = R.up(g.runs),
        b = blocks[k],
        room =
          d.r.kind === "outcomes"
            ? count[k] * lane - 8
            : count[k] * lane +
              (k < count.length - 1 ? GAP * 16 * freeOf(d, k) - 8 : 0),
        lines =
          (b.name ? rows(b.name, room) : 0) +
          [
            b.range,
            b.size,
            b.verdict,
          ]
            .filter(Boolean)
            .reduce((sum, t) => sum + rows(t, room), 0),
        shown = {
          lift: 0,
          over: false,
          start: false,
        };
      let top = s.length ? y(s.at(-1)) - 3 : tall;
      if (s.length && b.value !== false) {
        const w = wide(d.print(d.levels[k]), "strong") + 4,
          end = (ownLevel(d, k) || middle(s.length) + 1) * lane;
        let base = y(d.levels[k]),
          left = x + end - Math.max(w, lane);
        if (w + 2 > end) {
          left = x;
          shown.start = true;
          shown.fits = ((w + 2) / end) * lane;
          if (lifts || !ownLevel(d, k))
            for (const v of s.slice(0, Math.ceil(w / lane)))
              base = Math.min(base, y(v));
          shown.lift = n5(scale(d.levels[k]) + (y(d.levels[k]) - base) / tall);
        }
        const value = {
          bottom: base - 3 - 6,
          left,
          right: left + w,
          top: base - 3 - 22,
        };
        if (taken.some((t) => meets(t, value))) return false;
        taken.push(value);
        top = base - 3 - LINE;
      }
      const widest = Math.min(
          room,
          Math.max(
            ...[
              b.name,
              b.range,
              b.size,
              b.verdict,
            ]
              .filter(Boolean)
              .map((t) => wide(t)),
            0,
          ),
        ),
        box = (at) => ({
          bottom: at + lines * LINE - 7,
          left: x,
          right: x + widest,
          top: at + 7,
        }),
        under = s.length ? y(s[0]) + 3 : tall - lines * LINE - 4,
        over = top - lines * LINE,
        free = (at) => !taken.some((t) => meets(t, box(at)));
      if (under + lines * LINE <= tall + 1 && free(under))
        taken.push(box(under));
      else if (s.length && over >= -LINE && free(over)) {
        taken.push(box(over));
        shown.over = true;
      } else return false;
      out.push(shown);
      return true;
    });
    if (fits)
      return {
        lines: n5(tall / LINE),
        out,
      };
  }
  throw new Error(
    `${d.r.measure}: its words do not fit a drawing three times as tall`,
  );
};

const draw = (
  d,
  {
    blocks,
    extra,
    foot,
    high,
    label,
    low = 0,
    marks = () => "",
    print = d.print,
    words = "",
  },
) => {
  const { groups, r } = d,
    count = lanes(d),
    span = high - low || 1,
    v = (x) => n5((x - low) / span),
    gap = gapOf(d),
    apart = groups.some((g, k) => ownLevel(d, k) && blocks[k].value !== false),
    plan = place(d, count, v, blocks, extra),
    longest = Math.max(
      ...groups.flatMap((g) => g.runs).map((x) => wide(print(x), "strong")),
    ),
    all =
      apart ||
      r.kind === "outcomes" ||
      r.kind === "pairs" ||
      d.closer ||
      Math.max(...count) > ALL
        ? "never"
        : settle(needed(count, longest, gap), "all"),
    unit =
      d.closer || r.kind === "pairs"
        ? "never"
        : settle(
            needed(
              count,
              longest +
                wide(d.amount(0), "strong") -
                wide(d.print(0), "strong"),
              gap,
            ),
            "unit",
          ),
    unitWords = d.closer ? "" : R.amount(r, "");
  const lifted = (at) =>
      at.start
        ? ` ${settle((at.fits * total(count)) / 16 + (count.length - 1) * gap, "lift").replace("never", "lift")}`
        : "",
    lift = (at, back, x) =>
      at.start ? ` style="--back:${back};--lift:${at.lift || v(x)}"` : "";
  const group = (g, k) => {
    const s = R.up(g.runs),
      own = blocks[k].value !== false ? ownLevel(d, k) : 0,
      m = own || middle(s.length),
      at = plan.out[k],
      b = blocks[k],
      above = v(s[0] ?? 0) * plan.lines < 1;
    const value = (x, say) =>
      `<b>${say}<span class="d-unit">${unitWords}</span></b>`;
    const cells = s
      .map((x, i) => {
        const main = !own && i === m && b.value !== false,
          lowly = k && i < m && !above;
        return `<td role="cell" class="d-run${i === s.length - 1 ? " last" : ""}${lowly ? " d-low" : ""}" style="--v:${v(x)};grid-column:${i + 1}"><span class="d-value${main ? ` mid${lifted(at)}` : ""}"${main ? lift(at, m, x) : ""}>${main ? value(x, print(x)) : print(x)}</span></td>`;
      })
      .join("");
    const level = own
      ? `<td role="cell" class="d-level" style="--v:${v(d.levels[k])};grid-column:${m} / span 2"><span class="d-value mid${lifted(at)}"${lift(at, n5((m - 1) / 2), d.levels[k])}><span class="hidden">${r.statistic} </span>${value(d.levels[k], print(d.levels[k]))}</span></td>`
      : "";
    const line = (kind, text) =>
      text ? `<span class="d-${kind}">${text}</span>` : "";
    return `<tr role="row" class="d-group${at.over ? ` d-over${b.value === false ? " d-bare" : ""}` : ""}${s.length ? "" : " d-none"}" style="--n:${count[k]};--free:${freeOf(d, k)};--low:${v(s[0] ?? 0)};--mid:${b.value === false ? v(s.at(-1) ?? 0) : at.lift || v(d.levels[k] ?? 0)}"><th role="rowheader" scope="row" class="d-name${b.hidden ? " hidden" : ""}">${b.name || `<span class="hidden">${R.named(g)}</span>`}${line("ends", b.range)}${line("size", b.size)}${line("verdict", b.verdict)}</th>${cells}${level}</tr>`;
  };
  return `<div class="plot-box"><div class="plot${d.verdicts.some((x) => x.why === "too little" && x.to > x.from) ? " d-tall" : ""} ${all} ${unit} ${settle(total(count) * 0.625 + (count.length - 1) * gap, "d-small").replace("never", "d-small")}${r.kind === "outcomes" ? " d-parts" : ""}" style="--of:${count.join("fr ")}fr;--total:${total(count)};--gaps:${count.length - 1};--apart:${gap}rem;--zero:${v(0)};--lines:${plan.lines}"><table role="table" aria-label="${label}"><tbody role="rowgroup">${groups.map(group).join("")}</tbody></table><i class="d-base" aria-hidden="true"></i>${marks(v, count, plan)}${words}<p class="d-scale">${foot}</p></div></div>`;
};

const beyond = (d, k, side, span, clear) => {
  const s = R.up(d.groups[k].runs),
    own = ownLevel(d, k),
    last = own || middle(s.length),
    way = side ? s.slice(0, own ? own - 1 : last) : s.slice(last + 1);
  return way.every((x) => Math.abs(x - d.levels[k]) / span >= clear)
    ? way.length
    : 0;
};
const stepped = (d, k, { clear, count, high, node, plan }) => {
  const v = d.verdicts[k - 1],
    span = high || 1,
    from = d.groups[0].runs,
    to = d.groups[k].runs,
    before = count.slice(0, k).reduce((a, b) => a + b),
    goal = v.from + Math.sign(v.to - v.from) * v.least,
    end = v.why === "holds" ? v.to : goal,
    out = k > 1 ? 0 : count[0] - from.length + beyond(d, 0, 0, span, clear),
    roomy = !plan || (Math.min(...to) / span) * plan.lines >= 1,
    into = roomy ? beyond(d, k, 1, span, clear) : 0,
    way = v.to > v.from ? "up" : "down";
  return `<span class="d-step ${v.why === "holds" ? "" : "need "}${way}" aria-hidden="true" style="--before:${before};--k:${k};--p:${n5(v.from / span)};--q:${n5(end / span)};--out:${out};--into:${into}"><i class="from"></i><i class="rise"></i>${
    v.why === "holds"
      ? `<i class="to"></i>${node ? '<i class="node"></i>' : ""}`
      : `<i class="cap"></i>${
          node === null
            ? ""
            : `<span class="asked">needs ${R.asked({
                ...d,
                lead: k - 1,
              })}</span>`
        }`
  }</span>`;
};
const drawn = (d) =>
  d.verdicts.flatMap((v, i) =>
    v.why === "holds" || v.why === "too little"
      ? [
          i + 1,
        ]
      : [],
  );

const said = (list) => list.filter(Boolean).join(", ");
const under = (d, alone) => {
  const { r } = d,
    limits = r.conditions.map((c) => c.long).join(", "),
    from =
      d.groups.length > 2 && drawn(d).length
        ? `. Each step is from ${R.says(d.groups[0])}`
        : "";
  return `${said([
    R.amount(r, "0"),
    R.wish(r),
    R.counts(d),
    R.sorted(d),
  ])}${from}${alone && limits ? `. ${limits[0].toUpperCase()}${limits.slice(1)}` : ""}`;
};

export const comparison = (r, { alone = false, node = true } = {}) => {
  const d = R.read(r);
  if (
    ![
      "things",
      "outcomes",
    ].includes(r.kind)
  )
    throw new Error(`${r.measure}: a comparison does not draw ${r.kind}`);
  const high = Math.max(...d.groups.flatMap((g) => g.runs), 0);
  return draw(d, {
    blocks: d.groups.map((g, k) => ({
      ...wordsOf(d, g, k),
      value: r.kind !== "outcomes",
    })),
    foot: under(d, alone),
    high,
    label: R.told(d),
    marks: (v, count, plan) =>
      drawn(d)
        .map((k) =>
          stepped(d, k, {
            clear: CLEAR,
            count,
            high,
            node: node && k === d.lead + 1,
            plan,
          }),
        )
        .join(""),
  });
};

const signed = (x, digits) => {
  const text = Math.abs(x).toLocaleString("en-US", {
    maximumFractionDigits: digits,
    minimumFractionDigits: digits,
  });
  return Number(text.replaceAll(",", "")) === 0
    ? "0"
    : `${x < 0 ? "−" : "+"}${text}`;
};

export const closer = (r) => {
  const d = R.read(r),
    v = d.verdicts[0];
  if (
    r.kind !== "things" ||
    d.groups.length !== 2 ||
    v.why !== "too little" ||
    !r.rule.percent
  )
    throw new Error(
      `${r.measure}: a closer look serves two things apart by less than the rule asks`,
    );
  const part = (x) => (x / v.from - 1) * 100,
    ask = Math.sign(v.to - v.from) * (v.least / v.from) * 100,
    near = {
      ...d,
      closer: true,
      groups: d.groups.map((g) => ({
        ...g,
        runs: g.runs.map(part),
      })),
      levels: d.levels.map(part),
      print: (x) => (signed(x, 1) === "0" ? "0%" : `${signed(x, 1)}%`),
      verdicts: [],
    },
    every = [
      ...near.groups.flatMap((g) => g.runs),
      ask,
      0,
    ],
    low = Math.min(...every),
    high = Math.max(...every),
    held = `${ask < 0 ? "−" : "+"}${R.asked(d)}, needed`,
    none = "0%",
    word = (text, x, right) => (y) => ({
      bottom: y(x) - 6,
      left: right ? NARROWEST - wide(text) : 0,
      right: right ? NARROWEST : wide(text),
      top: y(x) - LINE + 6,
    }),
    about = `0% is the ${r.statistic} of ${R.says(d.groups[0])}, ${R.counts(d)}, lowest first`;
  return draw(near, {
    blocks: near.groups.map((g, k) => ({
      name: R.named(g),
      range: `${near.print(Math.min(...g.runs))} to ${near.print(Math.max(...g.runs))}`,
      value: k > 0,
    })),
    extra: [
      word(none, 0, true),
      word(held, ask, false),
    ],
    foot: about,
    high,
    label: `${r.measure}, per cent from the ${r.statistic} of ${d.groups[0].name}`,
    low,
    marks: (y) =>
      `<i class="d-limit" aria-hidden="true" style="--v:${y(ask)}"></i><span class="d-word d-right" style="--v:${y(0)}">${none}</span><span class="d-word" style="--v:${y(ask)}">${held}</span>`,
  });
};

export const pairs = (r) => {
  const d = R.read(r),
    [g] = d.groups,
    [a, b] = r.things,
    print = (x) => signed(x, d.digits),
    low = Math.min(...g.runs, 0),
    high = Math.max(...g.runs, 0),
    word = `${R.amount(r, "0")}, no difference`,
    below = Math.min(...g.runs) >= 0;
  return draw(
    {
      ...d,
      print,
    },
    {
      blocks: [
        {
          hidden: true,
          name: "",
        },
      ],
      extra: [
        (y) => ({
          bottom: y(0) + (below ? LINE - 6 : -6),
          left: 0,
          right: wide(word),
          top: y(0) + (below ? 6 : -LINE + 6),
        }),
      ],
      foot: `${R.says(b)} less ${R.says(a)}: ${said([
        `${print(Math.min(...g.runs))} to ${print(Math.max(...g.runs))}${NB}${r.unit}`,
        R.counts(d),
        R.wish(r),
        R.sorted(d),
      ])}`,
      high,
      label: `${r.measure}, ${b.name} less ${a.name}, ${r.unit}`,
      low,
      marks: (v) =>
        `<span class="d-word${below ? " d-under" : ""}" style="--v:${v(0)}">${word}</span>`,
      print,
    },
  );
};

const row = (d) => {
  const count = lanes(d),
    every = d.groups.flatMap((g) => g.runs),
    high = Math.max(...every, 0),
    v = (x) => n5(high ? x / high : 0);
  return `<div class="plot row d-small" aria-hidden="true" style="--of:${count.join("fr ")}fr;--total:${total(count)};--gaps:${count.length - 1}"><div class="d-body">${d.groups
    .map(
      (g, k) =>
        `<div class="d-group" style="--n:${count[k]}">${R.up(g.runs)
          .map(
            (x, i, s) =>
              `<i class="d-run${i === s.length - 1 ? " last" : ""}" style="--v:${v(x)}"></i>`,
          )
          .join("")}</div>`,
    )
    .join("")}</div>${drawn(d)
    .filter((k) => d.verdicts[k - 1].why === "holds")
    .map((k) =>
      stepped(d, k, {
        clear: CLEAR_ROW,
        count,
        high,
        node: false,
      }),
    )
    .join("")}</div>`;
};

const nice = (high) => {
  if (!high)
    return {
      by: 1,
      top: 1,
    };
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
export const trend = (r) => {
  const d = R.read(r);
  if (r.kind !== "trend")
    throw new Error(`${r.measure}: a trend does not draw ${r.kind}`);
  const shown = r.claims
      ? r.claims.series.map((n) => r.series.find((s) => s.name === n))
      : r.series,
    { by, top } = nice(
      Math.max(...r.series.flatMap((s) => s.runs.filter((x) => x !== null))),
    ),
    lines = Array.from(
      {
        length: Math.round(top / by) + 1,
      },
      (_, i) => Number((i * by).toFixed(6)),
    ),
    gutter = n5(
      Math.max(...lines.map((x) => wide(x.toLocaleString("en-US")))) / 16 + 0.5,
    ),
    n = r.marks.length,
    end = r.marks.findLastIndex((l) => l.mark),
    space = (l, w) => (wide(l.mark) / 16 + 0.5) / ((w - gutter) / n),
    back = (w) => n - end < space(r.marks[end], w),
    marked = r.marks.flatMap((l, i) =>
      l.mark
        ? [
            i,
          ]
        : [],
    ),
    dates = (w, from) => {
      const starts = (j) =>
          j === end && back(w) ? n - space(r.marks[j], w) : j,
        fits = (set) =>
          set.every(
            (i, k) =>
              k === set.length - 1 ||
              i + space(r.marks[i], w) <= starts(set[k + 1]),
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
  const step = (s, i) => {
    const v = d.verdicts[i];
    if (v?.why !== "holds") return "";
    const at = s.runs.flatMap((x, j) =>
        x === null
          ? []
          : [
              j,
            ],
      ),
      a = at[r.claims.ends - 1] + 1,
      b = at.at(-r.claims.ends);
    return `<span class="d-turn" aria-hidden="true" style="--a:${n5(a / n)};--b:${n5(b / n)};--p:${n5(v.from / top)};--q:${n5(v.to / top)}"><i class="from"></i><i class="rise"></i><i class="to"></i>${i === d.lead ? '<i class="node"></i>' : ""}</span>`;
  };
  const head = (s, i) => {
    const v = d.verdicts[i];
    return `${R.named(s)}${v ? `<span class="d-said">${d.print(v.from)} to ${d.print(v.to)}, ${v.why === "holds" ? v.short : "not clear"}</span>` : ""}`;
  };
  const track = (s, i) =>
    `<div class="d-track"><div class="${settle(n * 0.625 + gutter, "d-small").replace("never", "d-small")}"><p class="d-head">${head(s, i)}</p><div class="d-field">${lines.map((x) => `<i class="d-line" aria-hidden="true" style="--v:${n5(x / top)}"><span>${x.toLocaleString("en-US")}</span></i>`).join("")}${step(s, i)}<table role="table" aria-label="${r.measure}, ${s.name}, ${r.unit}"><tbody role="rowgroup">${s.runs
      .map(
        (x, j) =>
          `<tr role="row"><th role="rowheader" scope="row" class="d-date${more.has(j) ? tier(j) : ""}"${j === end && back(WIDTHS[0]) ? ` style="left:auto;right:${(j + 1 - n) * 100}%"` : ""}><span class="hidden">${r.marks[j].full}</span>${more.has(j) ? `<span aria-hidden="true">${r.marks[j].mark}</span>` : ""}</th><td role="cell"${x === null ? "" : ` class="d-run${j === n - 1 ? " last" : ""}" style="--v:${n5(x / top)}"`}><span class="hidden">${x === null ? "no value" : d.print(x)}</span></td></tr>`,
      )
      .join("")}</tbody></table></div></div></div>`;
  const missing = shown.flatMap((s) =>
      s.runs.flatMap((x, j) =>
        x === null
          ? [
              `${s.name} ${r.marks[j].full}`,
            ]
          : [],
      ),
    ),
    foot = [
      said([
        `In ${r.unit}`,
        R.wish(r),
        `one mark a ${r.each}, ${r.marks[0].full} to ${r.marks.at(-1).full}`,
      ]),
      r.claims
        ? `The step goes from the ${r.statistic} of the first ${r.claims.ends} ${r.each}s to that of the last ${r.claims.ends}. It holds: no ${r.each} of one passes a ${r.each} of the other`
        : "",
      missing.length ? `No value for ${missing.join(", ")}` : "",
    ]
      .filter(Boolean)
      .join(". ");
  return `<div class="d-trend${d.verdicts.some((v) => v.why === "holds") ? " d-held" : ""}" style="--n:${n};--gutter:${gutter}rem">${shown.map(track).join("")}</div><p class="d-note">${foot}.</p>`;
};
export const changes = (r) => {
  const d = R.read(r);
  return r.series.map((s) => {
    const known = s.runs.filter((x) => x !== null),
      v = R.judge(
        r,
        known.slice(0, r.claims.ends),
        known.slice(-r.claims.ends),
      );
    return {
      name: s.name,
      part: v.part,
      why: v.why,
      word: `${v.to < v.from ? "−" : "+"}${v.part.toFixed(0)}%`,
    };
  });
};

const verdictWords = (d, k) => {
  const v = d.verdicts[k - 1];
  if (d.r.kind === "answers") {
    const [a, b] = [
      d.r.things[0].answer,
      d.r.things[k].answer,
    ];
    if (a === b) return "the same";
    return d.r.better
      ? b === (d.r.better === "more")
        ? "better"
        : "worse"
      : "not the same";
  }
  if (v.why === "missing") return "no result";
  if (v.why === "one run")
    return new Set(d.groups.map((g) => g.runs.length)).size === 1
      ? `one ${d.r.each} each`
      : `one ${d.r.each} of ${R.named(d.groups[0].runs.length === 1 ? d.groups[0] : d.groups[k])}`;
  if (v.why !== "holds")
    return v.why === "too little" ? `not clear, ${v.short}` : "not clear";
  return `${v.short}${d.r.better ? `, ${v.to < v.from === (d.r.better === "less") ? "better" : "worse"}` : ""}`;
};
export const table = (list, { label }) => {
  const every = list.map(R.read),
    names = every[0].r.things;
  for (const d of every)
    if (
      ![
        "things",
        "answers",
      ].includes(d.r.kind) ||
      d.r.things.map((t) => t.name).join() !== names.map((t) => t.name).join()
    )
      throw new Error(
        `${d.r.measure}: a table compares the same things in each row`,
      );
  const units = new Map(),
    each = new Set(
      every.flatMap((d) => d.groups.map((g) => g.runs.length)).filter(Boolean),
    ),
    one =
      each.size === 1
        ? [
            ...each,
          ][0]
        : 0,
    many = names.length > 2;
  for (const d of every) {
    const k =
      d.r.kind === "answers"
        ? "yes or no"
        : `${d.r.unit}${d.r.better ? `, ${d.r.better}` : ""}`;
    units.set(k, [
      ...(units.get(k) ?? []),
      d,
    ]);
  }
  const body = [
    ...units,
  ].map(([unit, group]) => {
    const digits = Math.max(...group.map((d) => d.digits)),
      better = group[0].r.better && group[0].r.kind !== "answers";
    return `<tbody role="rowgroup">${group
      .map((found, i) => {
        const print = (x) =>
            x.toLocaleString("en-US", {
              maximumFractionDigits: digits,
              minimumFractionDigits: digits,
            }),
          d = {
            ...found,
            print,
          },
          runs = d.groups.map((g) => g.runs.length).filter(Boolean),
          cell = (g, k) => {
            const answer = d.r.things[k].answer,
              value =
                answer === undefined
                  ? g.runs.length
                    ? print(d.levels[k])
                    : "none"
                  : answer
                    ? "yes"
                    : "no",
              range = [
                g.runs.length > 1 ? R.between(d, g.runs) : "",
                g.runs.length && !one ? R.sized(d.r, g) : "",
                g.missing ?? "",
              ]
                .filter(Boolean)
                .join(", ");
            return `<td role="cell" class="t-mid t-${k}"><span class="t-of" aria-hidden="true">${R.named(g)} </span><b>${value}</b></td><td role="cell" class="t-range t-${k}">${range}${many && k && d.verdicts[k - 1]?.why !== "one run" ? `<span class="t-each">${verdictWords(d, k)}</span>` : ""}</td>`;
          };
        return `<tr role="row" class="t-row">${i ? "" : `<th role="rowheader" scope="rowgroup" rowspan="${group.length}" class="t-unit">${unit}${better ? "<span> is better</span>" : ""}</th>`}<th role="rowheader" scope="row" class="t-what">${d.r.measure.replace(/(\d) (?=[A-Za-zµ]{1,3}\b)/g, `$1${NB}`)}<span class="t-with" aria-hidden="true">${unit}</span></th>${d.groups.map(cell).join("")}<td role="cell" class="t-runs">${runs.length ? row(d) : ""}</td>${many ? "" : `<td role="cell" class="t-change">${verdictWords(d, 1)}</td>`}</tr>`;
      })
      .join("")}</tbody>`;
  });
  return `<div class="plot-box${many ? " t-many" : ""}">${
    each.size
      ? `<p class="t-lead">${said([
          one
            ? `${one === 1 ? `One ${every[0].r.each}` : `${one}${NB}${every[0].r.each}s`} each`
            : "",
          one === 1
            ? "so no difference is claimed"
            : "each short line is one run, lowest first, on the zero of its row",
        ]).replace(/^./, (c) => c.toUpperCase())}.</p>`
      : ""
  }<table role="table" class="d-table${many ? " many" : ""}" aria-label="${label}"><thead role="rowgroup"><tr role="row"><th role="columnheader" scope="col">Unit, better if</th><th role="columnheader" scope="col">Measure<span class="t-with" aria-hidden="true">unit, better if</span></th>${names.map((n) => `<th role="columnheader" scope="col" class="t-mid">${R.named(n)}</th><th role="columnheader" scope="col" class="t-range">range</th>`).join("")}<th role="columnheader" scope="col" class="t-runs"><span class="t-things" style="grid-template-columns:repeat(${names.length},minmax(0,1fr))">${names.map((n) => `<span>${R.named(n)}</span>`).join("")}</span></th>${many ? "" : '<th role="columnheader" scope="col" class="t-change">Difference</th>'}</tr></thead>${body.join("")}</table></div>`;
};
export const held = (list) => {
  const all = list.map(R.read).flatMap((d) =>
    d.r.kind === "things"
      ? d.verdicts.map((v) => ({
          good: v.why === "holds" && v.to < v.from === (d.r.better === "less"),
          why: v.why,
        }))
      : [],
  );
  return {
    against: all.filter((v) => v.why === "holds" && !v.good).length,
    of: all.length,
    yes: all.filter((v) => v.why === "holds").length,
  };
};
