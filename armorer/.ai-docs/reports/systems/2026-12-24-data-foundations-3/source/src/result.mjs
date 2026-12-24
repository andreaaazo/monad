// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";

const SCHEMA = JSON.parse(
  fs.readFileSync(new URL("result.schema.json", import.meta.url)),
);
const NB = "\u00a0";
const MARKS = {
  "'": "&#39;",
  '"': "&quot;",
  "&": "&amp;",
  "<": "&lt;",
  ">": "&gt;",
};
export const esc = (t) => String(t).replace(/[&<>"']/g, (c) => MARKS[c]);
export const plain = (html) =>
  Object.entries(MARKS).reduceRight(
    (t, [c, e]) => t.replaceAll(e, c),
    html.replace(/<[^>]*>/g, ""),
  );
const upper = (t) => t.replace(/^./u, (c) => c.toUpperCase());

const kindOf = (x) =>
  x === null
    ? "null"
    : Array.isArray(x)
      ? "array"
      : Number.isInteger(x)
        ? "integer"
        : typeof x;
const wrong = (s, x, at) => {
  if (s.$ref) return wrong(SCHEMA.$defs[s.$ref.split("/").at(-1)], x, at);
  const kind = kindOf(x),
    types = [
      s.type ?? [],
    ].flat();
  if (
    types.length &&
    !types.includes(kind) &&
    !(kind === "integer" && types.includes("number"))
  )
    return `${at} is ${kind}, not ${types.join(" or ")}`;
  if ("const" in s && x !== s.const) return `${at} is not ${s.const}`;
  if (s.enum && !s.enum.includes(x))
    return `${at} is ${x}, not ${s.enum.join(" or ")}`;
  if (typeof x === "number") {
    if (!Number.isFinite(x)) return `${at} is not a number`;
    if (x < s.minimum) return `${at} is ${x}, under ${s.minimum}`;
    if (x > s.maximum) return `${at} is ${x}, over ${s.maximum}`;
    if (x <= s.exclusiveMinimum)
      return `${at} is ${x}, not over ${s.exclusiveMinimum}`;
  }
  if (typeof x === "string") {
    if (x.length < s.minLength) return `${at} is empty`;
    if (s.pattern && !new RegExp(s.pattern).test(x))
      return `${at}, "${x}", has no ${s.pattern.includes("word") ? "{word}" : "[more|less]"} for the data to choose`;
  }
  if (kind === "array") {
    if (x.length < s.minItems)
      return `${at} holds ${x.length}, under ${s.minItems}`;
    if (x.length > s.maxItems)
      return `${at} holds ${x.length}, over ${s.maxItems}`;
    for (const [i, y] of x.entries()) {
      const fault = s.items && wrong(s.items, y, `${at} ${i + 1}`);
      if (fault) return fault;
    }
  }
  if (kind === "object") {
    for (const k of s.required ?? []) if (!(k in x)) return `${at} has no ${k}`;
    for (const [k, asks] of Object.entries(s.dependentRequired ?? {}))
      if (k in x)
        for (const other of asks)
          if (!(other in x)) return `${at} has ${k}, and no ${other}`;
    for (const [k, y] of Object.entries(x)) {
      if (!s.properties?.[k]) {
        if (s.additionalProperties === false)
          return `${at} has a ${k} nobody reads`;
        continue;
      }
      const fault = wrong(s.properties[k], y, k);
      if (fault) return fault;
    }
  }
  const forms = s.anyOf ?? s.oneOf,
    met = forms?.filter((o) => !wrong(o, x, at)).length;
  if (forms && (!met || (s.oneOf && met > 1)))
    return `${x.name ?? at} is not this: ${s.description}`;
  return "";
};

const exact = (x) => {
  const [, sign, whole, part = "", power = "0"] = String(x).match(
      /^(-?)(\d+)(?:\.(\d+))?(?:e([+-]?\d+))?$/,
    ),
    lift = Number(power) - part.length,
    n = BigInt(`${sign}${whole}${part}`);
  return lift >= 0
    ? [
        n * 10n ** BigInt(lift),
        1n,
      ]
    : [
        n,
        10n ** BigInt(-lift),
      ];
};
const NONE = [
  0n,
  1n,
];
const plus = ([a, b], [c, d]) => [
  a * d + c * b,
  b * d,
];
const times = ([a, b], [c, d]) => [
  a * c,
  b * d,
];
const minus = (x, y) =>
  plus(
    x,
    times(y, [
      -1n,
      1n,
    ]),
  );
const over = (x, [a, b]) =>
  times(x, [
    b,
    a,
  ]);
const size = ([a, b]) => [
  a < 0n ? -a : a,
  b,
];
const reach = ([a, b], [c, d]) => a * d >= c * b;
const same = (x, y) => reach(x, y) && reach(y, x);
const real = ([a, b]) => {
  const whole = a / b;
  return Number(whole) + Number(a - whole * b) / Number(b);
};
const rounded = (q, d) => {
  const [n, b] = size(q),
    p = 10n ** BigInt(d);
  return [
    (2n * n * p + b) / (2n * b),
    p,
  ];
};
const written = (q, d) => {
  const [n, p] = rounded(q, d);
  return `${(n / p).toLocaleString("en-US")}${d ? `.${String(n % p).padStart(d, "0")}` : ""}`;
};
const signed = (q, d) =>
  `${q[0] < 0n && rounded(q, d)[0] ? "−" : ""}${written(q, d)}`;
const places = (x) => exact(x)[1].toString().length - 1;
const figure = (x) => written(exact(x), places(x));

export const up = (runs) =>
  [
    ...runs,
  ].sort((a, b) => a - b);
const level = {
  mean: (runs) =>
    over(runs.map(exact).reduce(plus), [
      BigInt(runs.length),
      1n,
    ]),
  median: (runs) => {
    const s = up(runs),
      m = s.length >> 1;
    return s.length % 2
      ? exact(s[m])
      : over(plus(exact(s[m - 1]), exact(s[m])), [
          2n,
          1n,
        ]);
  },
};
const levelOf = (r, runs) => level[r.statistic ?? "median"](runs);

export const judge = (r, first, second) => {
  if (!first?.length || !second?.length)
    return {
      why: "missing",
    };
  const { apart, least, percent } = r.rule,
    from = levelOf(r, first),
    to = levelOf(r, second),
    way = minus(to, from),
    change = size(way),
    unit = least ? exact(least) : NONE,
    share = percent
      ? times(
          size(from),
          over(exact(percent), [
            100n,
            1n,
          ]),
        )
      : NONE,
    by = percent && reach(share, unit) ? "percent" : least ? "least" : "",
    needs = by === "percent" ? share : unit,
    said = {
      by,
      change,
      exact: {
        from,
        to,
      },
      from: real(from),
      least: real(needs),
      needs,
      part: from[0]
        ? times(over(change, size(from)), [
            100n,
            1n,
          ])
        : null,
      sign: way[0] < 0n ? "−" : way[0] ? "+" : "",
      to: real(to),
    };
  if (first.length < 2 || second.length < 2)
    return {
      ...said,
      why: "one run",
    };
  const mixed =
    Math.max(...first) >= Math.min(...second) &&
    Math.max(...second) >= Math.min(...first);
  if (apart && mixed)
    return {
      ...said,
      why: "mixed",
    };
  return {
    ...said,
    why: reach(change, needs) && change[0] ? "holds" : "too little",
  };
};

const digitsOf = (levels, runs) => {
  const least = Math.min(
    ...levels.map((q) => Math.abs(real(q))).filter(Boolean),
  );
  if (runs.every(Number.isInteger) || least >= 10) return 0;
  return Math.min(
    least >= 0.1 ? 2 : 1 - Math.floor(Math.log10(least)),
    Math.max(...runs.map(places)),
  );
};
const alike = (a, b, digits) => same(rounded(a, digits), rounded(b, digits));
const precision = (asked, runs, levels, held) => {
  if (asked !== undefined)
    return {
      base: asked,
      digits: asked,
    };
  if (!runs.length)
    return {
      base: 0,
      digits: 0,
    };
  const least = digitsOf(
      levels.length ? levels.map(([q]) => q) : runs.map(exact),
      runs,
    ),
    needs = levels.some(
      ([q, own]) =>
        !own.some((x) => same(exact(x), q)) &&
        !same(rounded(q, least), rounded(q, least + 1)),
    );
  let digits = needs ? least + 1 : least;
  while (digits < 12 && held.some(([a, b]) => alike(a, b, digits))) digits++;
  return {
    base: runs.some((x) => places(x) > least) ? digits : least,
    digits,
  };
};
const pointed = (r, text) =>
  r.unit === "%" ? `${text}${NB}points` : amount(r, text);
export const amount = (r, text) =>
  r.unit === "%" ? `${text}%` : `${text}${NB}${r.unit}`;

const short = (q, need) => {
  let d = 0;
  while (
    d < 6 &&
    ((!rounded(q, d)[0] && q[0]) || (need && reach(rounded(q, d), need)))
  )
    d++;
  return written(q, d);
};
const gapOf = (r, v, digits) => {
  const [from, to] = [
      v.exact.from,
      v.exact.to,
    ].map((q, i) => rounded(q, digits[i])),
    d = Math.max(...digits),
    gap = size(minus(to, from));
  return {
    gap,
    text: written(gap, d),
  };
};
const differ = (r, v, digits) => {
  const { gap, text } = gapOf(r, v, digits),
    share = r.unit !== "%" && v.part ? short(v.part) : "",
    unit = r.unit === "%" ? "points" : r.unit;
  if (share && Number(share) < 100)
    return {
      gap: text,
      number: `${share}%`,
      share: `${share}%`,
      unit: "",
    };
  if (!gap[0])
    throw new Error(
      `${r.measure}: with ${decimals(digits)} the difference that holds is written as none`,
    );
  return {
    gap: text,
    number: text,
    share: "",
    unit,
  };
};
const decimals = (digits) => `${Math.max(...digits)} decimals`;
export const LONGEST = 6;
const wording = (r, v, digits) => {
  if (v.why === "holds") {
    const d = differ(r, v, digits),
      long = d.unit.length > LONGEST,
      joined = d.unit ? ` ${d.unit}` : "";
    return {
      ...d,
      claim: `${v.sign}${d.number}${long ? "" : joined}`,
      left: long ? d.unit : "",
      short: `${v.sign}${d.number}${long ? joined : joined.replace(" ", NB)}`,
      word: v.sign === "+" ? "more" : "less",
    };
  }
  if (v.why === "too little") {
    const miss =
      v.by === "percent" && v.part
        ? `${short(v.part, exact(r.rule.percent))}%`
        : pointed(r, v.by ? short(v.change, v.needs) : "0");
    return {
      claim: "Not clear",
      left: "",
      short: `${v.sign}${miss}`,
      word: "",
    };
  }
  if (v.why === "mixed")
    return {
      claim: "Not clear",
      left: "",
      short: "not clear",
      word: "",
    };
  return {
    claim: "",
    left: "",
    short: v.why,
    word: "",
  };
};

const noun = (r, n) =>
  n === 1 ? `one ${r.each.one}` : `${n}${NB}${r.each.many}`;
const parted = (r) => {
  const s = up(r.thing.runs),
    gaps = s.slice(1).map((x, i) => x - s[i]),
    cut = gaps.indexOf(Math.max(...gaps)) + 1,
    [low, high] = [
      s.slice(0, cut),
      s.slice(cut),
    ],
    wide = Math.max(low.at(-1) - low[0], high.at(-1) - high[0]);
  if (low.length < 3 || high.length < 3 || gaps[cut - 1] <= wide)
    throw new Error(
      `${r.measure}: the ${r.each.many} of ${r.thing.name} do not fall in two groups`,
    );
  return [
    low,
    high,
  ];
};
const known = (s) => s.runs.filter((x) => x !== null);
const ends = (r, s) => {
  const all = known(s);
  if (all.length < 2 * r.claims.ends)
    throw new Error(
      `${r.measure}: ${s.name} has ${all.length} values, and its ends ask ${2 * r.claims.ends}`,
    );
  return [
    all.slice(0, r.claims.ends),
    all.slice(-r.claims.ends),
  ];
};

const KINDS = {
  answers: (r) =>
    r.things.map((t) => ({
      ...t,
      runs: [],
    })),
  outcomes: (r) =>
    parted(r).map((runs) => ({
      ...r.thing,
      runs,
    })),
  pairs: (r) => {
    const [a, b] = r.things;
    if (a.runs.length !== b.runs.length)
      throw new Error(`${r.measure}: a pair has only one side`);
    return [
      {
        name: `${b.name} less ${a.name}`,
        runs: a.runs.map((x, i) => real(minus(exact(b.runs[i]), exact(x)))),
      },
    ];
  },
  things: (r) =>
    r.things.map((t) => ({
      ...t,
      runs: t.runs ?? [],
    })),
  trend: () => [],
};
const apartNames = (name, list, of) => {
  if (new Set(list.map((t) => of(t).toLowerCase())).size !== list.length)
    throw new Error(`${name}: two things have one name`);
};
const shortOf = (t) => t.short ?? t.name;

const FIRST = [
  "holds",
  "mixed",
  "too little",
  "one run",
  "missing",
];
export const read = (r, { digits: asked } = {}) => {
  const name = r?.measure ?? "a result",
    shape = SCHEMA.$defs[r?.kind],
    fault = shape?.properties?.kind
      ? wrong(shape, r, name)
      : `${name} is of no kind this draws: ${r?.kind}`;
  if (fault) throw new Error(`${name}: ${fault}`);
  const list = r.things ?? r.series ?? [];
  apartNames(name, list, (t) => t.name);
  apartNames(name, list, shortOf);
  if (r.kind === "trend")
    for (const s of r.series)
      if (s.runs.length !== r.marks.length)
        throw new Error(
          `${name}: ${s.name} has ${s.runs.length} values for ${r.marks.length} marks`,
        );
  const groups = KINDS[r.kind](r),
    levels = groups.map((g) => (g.runs.length ? levelOf(r, g.runs) : null)),
    every =
      r.kind === "trend"
        ? r.series.flatMap(known)
        : groups.flatMap((g) => g.runs);
  const found = (n) => {
      const s = r.series.find((x) => x.name === n);
      if (!s) throw new Error(`${name}: it claims ${n}, which has no series`);
      return s;
    },
    ended = (s) => {
      const [first, last] = ends(r, s);
      return {
        first,
        last,
        series: s,
        v: judge(r, first, last),
      };
    },
    judged =
      r.kind === "things"
        ? groups.slice(1).map((g) => ({
            first: groups[0].runs,
            last: g.runs,
            v: judge(r, groups[0].runs, g.runs),
          }))
        : r.kind === "trend" && r.claims
          ? r.claims.series.map((n) => ended(found(n)))
          : [],
    rest = r.claims?.most
      ? r.series.filter((s) => s.name !== r.claims.series[0]).map(ended)
      : [],
    levelled =
      r.kind === "trend"
        ? [
            ...judged,
            ...rest,
          ].flatMap(({ first, last, v }) => [
            [
              v.exact.from,
              first,
            ],
            [
              v.exact.to,
              last,
            ],
          ])
        : r.kind === "outcomes"
          ? []
          : groups.flatMap((g, k) =>
              levels[k]
                ? [
                    [
                      levels[k],
                      g.runs,
                    ],
                  ]
                : [],
            ),
    { base, digits } = precision(
      asked ?? r.digits,
      every,
      levelled,
      [
        ...judged,
        ...rest,
      ].flatMap(({ v }) =>
        v.why === "holds"
          ? [
              [
                v.exact.from,
                v.exact.to,
              ],
            ]
          : [],
      ),
    ),
    worded = ({ series, v }) => ({
      ...v,
      ...(series
        ? {
            series,
          }
        : {}),
      digits: [
        digits,
        digits,
      ],
      ...wording(r, v, [
        digits,
        digits,
      ]),
    }),
    verdicts = judged.map(worded),
    most = rest.map(worded);
  for (const o of most)
    if (
      reach(o.change, verdicts[0].change) ||
      (o.part && verdicts[0].part && reach(o.part, verdicts[0].part))
    )
      throw new Error(
        `${name}: ${o.series.name} changes as much as ${r.claims.series[0]}, which is said to change most`,
      );
  const lead = Math.max(
      0,
      verdicts.findIndex(
        (v) =>
          v.why === FIRST.find((why) => verdicts.some((o) => o.why === why)),
      ),
    ),
    print = (x) => signed(exact(x), base);
  return {
    amount: (x) => amount(r, print(x)),
    digits,
    groups,
    lead,
    level: (k) => (levels[k] ? signed(levels[k], digits) : ""),
    levels: levels.map((q) => q && real(q)),
    most,
    print,
    r,
    verdicts,
  };
};

export const counts = ({ groups, r }) => {
  const sizes = groups.map((g) => g.runs.length);
  if (r.kind === "outcomes" || r.kind === "pairs")
    return r.kind === "outcomes"
      ? noun(
          r,
          sizes.reduce((a, b) => a + b),
        )
      : sizes[0] === 1
        ? "one pair"
        : `${sizes[0]}${NB}pairs`;
  if (new Set(sizes).size > 1) return "";
  return `${noun(r, sizes[0])}${groups.length > 1 ? `${NB}each` : ""}`;
};
export const sized = (r, g) => noun(r, g.runs.length);
export const wish = (r) => (r.better ? `${r.better} is better` : "");
export const sorted = ({ groups }) =>
  groups.some((g) => new Set(g.runs).size > 1) ? "lowest first" : "";
export const between = (d, runs) => {
  const [low, high] = [
    Math.min(...runs),
    Math.max(...runs),
  ].map(d.print);
  return low === high ? `all ${low}` : `${low} to ${high}`;
};
const asks = (r, v) =>
  v.by === "least" ? pointed(r, figure(r.rule.least)) : `${r.rule.percent}%`;
export const asked = (d, k = d.lead) => asks(d.r, d.verdicts[k]);

export const named = (g) =>
  g.code ? `<code>${esc(g.name)}</code>` : esc(g.name);
export const says = (g) =>
  g.code ? `<code>${esc(g.name)}</code>` : esc(g.said ?? g.name);

const prose = (t) => esc(t).replace(/`([^`]+)`/g, "<code>$1</code>");
export const title = (d) => {
  const v = d.verdicts[d.lead],
    t = d.r.title;
  if (!t) return esc(d.r.measure);
  if (v && v.why !== "holds") {
    if (t.unclear) return prose(t.unclear);
    throw new Error(
      `${d.r.measure}: it does not hold, and has no title for that`,
    );
  }
  if (!v) return prose(t.unclear ?? d.r.measure);
  if (!t.holds)
    throw new Error(`${d.r.measure}: it holds, and has no title for that`);
  return prose(
    t.holds.replace(/\[([^|\]]+)\|([^|\]]+)\]/g, v.sign === "+" ? "$1" : "$2"),
  );
};

const TYPED =
  /\b(more|less|fewer|better|worse|faster|slower|higher|lower|twice|half|all|every|most|wins?|winner|beats?|loses?|loser)\b/i;
const phrased = (r) => {
  if (!r.phrase)
    throw new Error(`${r.measure}: it has no phrase for a sentence`);
  const own = new Set(r.measure.match(/\d+/g)),
    typed =
      r.phrase.match(TYPED)?.[0] ??
      r.phrase.match(/\d+/g)?.find((n) => !own.has(n));
  if (typed)
    throw new Error(`${r.measure}: "${typed}" is typed by hand in its phrase`);
  return esc(r.phrase);
};
const limits = (r) => r.conditions.map((c) => c.long).join(", ");
const on = (r) => (r.conditions.length ? `, ${esc(limits(r))}` : "");
const based = (r) =>
  r.basis ? ` Each ${esc(r.each.one)} is ${esc(r.basis)}.` : "";
const rules = (r, never, it) =>
  [
    r.rule.apart ? never : "",
    r.rule.percent ? `${it} is ${r.rule.percent}% or more` : "",
    r.rule.least ? `${it} is ${pointed(r, figure(r.rule.least))} or more` : "",
  ].filter(Boolean);
const never = (r) =>
  `no ${r.each.one} of one passes a ${r.each.one} of the other`;
export const ruled = (r) =>
  esc(
    `A difference holds when ${rules(r, never(r), "it").toReversed().join(", and ")}.`,
  );
const reason = (d, v, alone) => {
  const { r } = d;
  if (v.why === "mixed")
    return `It does not hold: the ${esc(r.each.many)} mix.`;
  if (v.why === "too little")
    return `It does not hold: ${esc(v.short.replace(/^[−+]/, ""))}, and the rule asks ${esc(asks(r, v))}.`;
  return alone
    ? esc(`It holds: ${rules(r, never(r), "the difference").join(", and ")}.`)
    : "It holds.";
};
const taken = (r, a, b) =>
  a === b
    ? `${r.statistic}s of ${noun(r, a)} each`
    : `${r.statistic}s of ${noun(r, a)} and of ${b}`;

const series = (s) => esc(s.said ?? `for ${s.name}`);
const listed = (names) =>
  names.length < 2
    ? names.join("")
    : `${names.slice(0, -1).join(", ")} and ${names.at(-1)}`;
const whys = (d) => {
  const { r } = d,
    one = r.each.one,
    many = r.each.many;
  return {
    holds: () =>
      rules(
        r,
        `no ${one} of one end passes a ${one} of the other`,
        "the change",
      ).join(", and "),
    mixed: () => `the ${many} of one end mix with those of the other`,
    "too little": (v) =>
      `the change is less than the ${asks(r, v)} the rule asks`,
  };
};
export const verdict = (d) => {
  const why = whys(d),
    all = d.verdicts.length,
    sets = Map.groupBy(d.verdicts, (v) => `${v.why} ${why[v.why](v)}`);
  return [
    ...sets.values(),
  ]
    .map((of) => {
      const holds = of[0].why === "holds",
        who =
          of.length < all
            ? `${listed(of.map((v) => v.series.name))} ${holds ? (of.length > 1 ? "hold" : "holds") : of.length > 1 ? "do not hold" : "does not hold"}`
            : all === 1
              ? holds
                ? "It holds"
                : "It does not hold"
              : all === 2
                ? holds
                  ? "Both hold"
                  : "Neither holds"
                : holds
                  ? "All hold"
                  : "None holds";
      return `${who}: ${why[of[0].why](of[0])}`;
    })
    .join(". ");
};
const dated = ({ full }) => full.replaceAll(" ", NB);
export const under = (d, alone = false) => {
  const { groups, r } = d;
  if (r.kind === "trend") {
    const missing = (
        r.claims ? d.verdicts.map((v) => v.series) : r.series
      ).flatMap((s) =>
        s.runs.flatMap((x, j) =>
          x === null
            ? [
                `${s.name} ${dated(r.marks[j])}`,
              ]
            : [],
        ),
      ),
      n = r.claims?.ends,
      many = r.each.many;
    return esc(
      [
        [
          `In ${r.unit}`,
          wish(r),
          `one mark a ${r.each.one}, ${dated(r.marks[0])} to ${dated(r.marks.at(-1))}`,
        ]
          .filter(Boolean)
          .join(", "),
        !n
          ? ""
          : d.verdicts.some((v) => v.why === "holds")
            ? `The step goes from the ${r.statistic} of the first ${n} ${many} to that of the last ${n}`
            : `Over each drawing, the ${r.statistic}s of the first ${n} ${many} and of the last ${n}`,
        n ? verdict(d) : "",
        r.conditions.length && alone ? upper(limits(r)) : "",
        r.basis && alone ? `Each ${r.each.one} is ${r.basis}` : "",
        missing.length ? `No value for ${listed(missing)}` : "",
      ]
        .filter(Boolean)
        .map((t) => `${t}.`)
        .join(" "),
    );
  }
  if (r.kind === "pairs") {
    const [a, b] = r.things,
      { runs } = groups[0];
    return `${says(b)} less ${says(a)}: ${esc(
      [
        `${signs(Math.min(...runs), d.digits)} to ${amount(r, signs(Math.max(...runs), d.digits))}`,
        counts(d),
        wish(r),
        sorted(d),
      ]
        .filter(Boolean)
        .join(", "),
    )}`;
  }
  const from =
      groups.length > 2 &&
      d.verdicts.some((v) =>
        [
          "holds",
          "too little",
        ].includes(v.why),
      )
        ? `. Each step is from ${says(groups[0])}`
        : "",
    count = counts(d),
    parts = [
      amount(r, "0"),
      wish(r),
      alone && r.statistic && count && !count.startsWith("one ")
        ? `${r.statistic} of ${count}`
        : count,
      sorted(d),
    ];
  return `${esc(parts.filter(Boolean).join(", "))}${from}${alone && r.conditions.length ? `. ${esc(upper(limits(r)))}` : ""}`;
};
export const signs = (x, digits) => {
  const text = signed(exact(x), digits);
  return /[1-9]/.test(text) ? text.replace(/^(?!−)/, "+") : "0";
};
export const near = (d) =>
  `0% is the ${d.r.statistic} of ${says(d.groups[0])}, ${esc(counts(d))}, lowest first`;
export const outcome = (d, k) => {
  const { groups, r } = d,
    v = d.verdicts[k - 1];
  if (r.kind === "answers") {
    const [a, b] = [
      r.things[0].answer,
      r.things[k].answer,
    ];
    if (a === b) return "the same";
    return r.better
      ? b === (r.better === "more")
        ? "better"
        : "worse"
      : "not the same";
  }
  if (v.why === "missing") return "no result";
  if (v.why === "one run")
    return new Set(groups.map((g) => g.runs.length)).size === 1
      ? esc(`${noun(r, 1)} each`)
      : `${esc(noun(r, 1))} of ${named(groups[0].runs.length === 1 ? groups[0] : groups[k])}`;
  if (v.why !== "holds")
    return esc(v.why === "too little" ? `not clear, ${v.short}` : "not clear");
  return esc(
    `${v.short}${r.better ? `, ${(v.sign === "−") === (r.better === "less") ? "better" : "worse"}` : ""}`,
  );
};
export const leads = (list) => {
  const [d] = list,
    sizes = new Set(
      list.flatMap((x) => x.groups.map((g) => g.runs.length)).filter(Boolean),
    ),
    one =
      sizes.size === 1
        ? [
            ...sizes,
          ][0]
        : 0,
    each = d.r.each ?? list.find((x) => x.r.each).r.each;
  return [
    esc(
      upper(
        [
          one
            ? `${noun(
                {
                  each,
                },
                one,
              )} each`
            : "",
          one === 1
            ? "so no difference is claimed"
            : `each short line is one ${each.one}, lowest first, on the zero of its row`,
        ]
          .filter(Boolean)
          .join(", "),
      ),
    ),
    steps(list),
  ]
    .filter(Boolean)
    .map((t) => `${t}.`)
    .join(" ");
};
const steps = (list) => {
  const [d] = list;
  return d.groups.length > 2 &&
    list.some((x) => x.verdicts.some((v) => v.why === "holds"))
    ? `Each step is from ${says(d.groups[0])}`
    : "";
};

const PROOF = {
  answers: (d) => {
    throw new Error(
      `${d.r.measure}: a yes or a no is a row of a table, and has no sentence`,
    );
  },
  outcomes: (d) => {
    const { groups, r } = d,
      [low, high] = groups.map((g) => g.runs),
      all = low.length + high.length,
      of = (runs) =>
        `${runs.length} of ${all} ${r.each.many}, from ${d.print(runs[0])} to ${amount(r, d.print(runs.at(-1)))}`;
    return `${upper(phrased(r))} with ${says(r.thing)}: ${esc(`${of(low)}, and ${of(high)}`)}${on(r)}. Nothing lies between.${based(r)}`;
  },
  pairs: (d) => {
    const { groups, r } = d,
      [a, b] = r.things,
      [g] = groups,
      low = signs(Math.min(...g.runs), d.digits),
      high = signs(Math.max(...g.runs), d.digits);
    return `${upper(phrased(r))}, ${says(b)} less ${says(a)}: ${esc(`${amount(r, signs(d.levels[0], d.digits))}, the ${r.statistic} of ${counts(d)}, from ${low} to ${high}`)}${on(r)}.${based(r)}`;
  },
  things: (d, alone) => {
    const { groups, r } = d,
      start = phrased(r),
      v = d.verdicts[d.lead],
      value = (k, unit = true) =>
        esc(unit ? amount(r, d.level(k)) : d.level(k));
    if (!v)
      return `${upper(start)}: ${value(0)} with ${says(groups[0])}${on(r)}. ${upper(groups[0].runs.length === 1 ? `one ${esc(r.each.one)}` : `${r.statistic} of ${esc(noun(r, groups[0].runs.length))}`)}.${based(r)}`;
    const k = d.lead + 1,
      [a, b] = [
        groups[0],
        groups[k],
      ];
    if (v.why === "missing") {
      const there = groups.flatMap((g, i) =>
          g.runs.length
            ? [
                `${value(i)} with ${says(g)}`,
              ]
            : [],
        ),
        gone = groups.filter((g) => !g.runs.length);
      return `${upper(start)}: ${there.join(", ") || "no result"}${on(r)}. ${gone.map((g) => `No result with ${says(g)}: ${esc(g.missing)}`).join(". ")}. Nothing is compared.${based(r)}`;
    }
    if (v.why === "one run") {
      const rest = r.basis
          ? based(r).trim()
          : `${a.runs.length === 1 && b.runs.length === 1 ? `One ${esc(r.each.one)} of each` : `Only one ${esc(r.each.one)} of ${says(a.runs.length === 1 ? a : b)}`}, so nothing is claimed.`,
        rows =
          groups.length > 2
            ? groups.map((g, i) => [
                i,
                g,
              ])
            : [
                [
                  k,
                  b,
                ],
                [
                  0,
                  a,
                ],
              ];
      return `${upper(start)}: ${rows.map(([i, g], q) => `${value(i, !q)}${q && r.unit === "%" ? "%" : ""} with ${says(g)}`).join(", ")}${on(r)}. ${rest}`;
    }
    return `${v.left ? `${esc(v.left)} ` : ""}${start}: ${value(k)} with ${says(b)}, ${value(0, false)} with ${says(a)}${on(r)}. ${upper(esc(taken(r, a.runs.length, b.runs.length)))}. ${reason(d, v, alone)}${based(r)}`;
  },
  trend: (d) => {
    const { r } = d,
      v = d.verdicts[d.lead];
    if (!v) {
      const each = r.series.map((s) => {
        const all = known(s);
        return `${d.print(Math.min(...all))} to ${d.print(Math.max(...all))} ${s.said ?? `for ${s.name}`}, highest at ${dated(r.marks[s.runs.indexOf(Math.max(...all))])}`;
      });
      return `${esc(`${r.measure}${holdsWord(r.measure, r.unit) ? "" : `, in ${r.unit}`}: ${each.join("; ")}`)}${on(r)}. Nothing is claimed.${based(r)}`;
    }
    const [from, to] = levelsOf(v),
      n = r.claims.ends,
      gap = v.share
        ? `${amount(r, v.gap)} ${v.word} ${r.phrase}`
        : `${v.left ? `${v.left} ` : ""}${r.phrase}`,
      others = d.most.toSorted((a, b) => real(b.change) - real(a.change));
    phrased(r);
    return `${esc(`${gap} `)}${series(v.series)}: ${esc(`${v.share ? to : amount(r, to)}, from ${from}`)}${on(r)}. ${esc(`${upper(r.statistic)}s of the last ${n} ${r.each.many} and of the first ${n}, ${dated(r.marks[0])} to ${dated(r.marks.at(-1))}`)}. ${v.why === "holds" ? "It holds." : esc(`It does not hold: ${whys(d)[v.why](v)}.`)}${
      others.length
        ? ` The others changed less: ${others.map((o) => `${esc(both(o))} ${series(o.series)}`).join(", ")}.`
        : ""
    }${based(r)}`;
  },
};
const levelsOf = (v) => [
  written(v.exact.from, v.digits[0]),
  written(v.exact.to, v.digits[1]),
];
const both = (v) =>
  v.why !== "holds"
    ? "not clear"
    : v.share
      ? `${v.sign}${v.gap}${NB}(${v.sign}${v.share})`
      : v.short;
export const headed = (d, k) => {
  const v = d.verdicts[k],
    [from, to] = levelsOf(v);
  return esc(`${from} to ${to}, ${both(v)}`);
};
export const proof = (d, { alone = false } = {}) => PROOF[d.r.kind](d, alone);

export const tally = (list) => {
  const every = list.filter((d) => d.r.kind === "things"),
    [d] = list,
    [first, ...others] = d.groups,
    all = every.flatMap((x) =>
      x.verdicts.map((v) => ({
        ...v,
        r: x.r,
      })),
    ),
    held = all.filter((v) => v.why === "holds"),
    good = held.filter(
      (v) => v.r.better && (v.sign === "+") === (v.r.better === "more"),
    ).length,
    bad = held.filter((v) => v.r.better).length - good,
    shared = d.r.conditions.filter((c) =>
      list.every((x) => x.r.conditions.some((o) => o.long === c.long)),
    ),
    limit = shared.length
      ? `, ${esc(shared.map((c) => c.long).join(", "))}`
      : "",
    sizes = new Set(every.flatMap((x) => x.groups.map((g) => g.runs.length))),
    kinds = new Set(every.map((x) => x.r.statistic)),
    how =
      sizes.size === 1 && kinds.size === 1
        ? ` ${upper(esc(taken(every[0].r, ...sizes, ...sizes)))}.`
        : "",
    apart = list
      .filter((d) => d.r.kind === "answers")
      .reduce((n, d) => n + d.r.things.length - 1, 0),
    answers = apart
      ? ` The ${apart === 1 ? "one" : apart} with a yes or a no ${apart === 1 ? "is" : "are"} not counted.`
      : "";
  return others.length === 1
    ? {
        claim: `${held.length} of ${all.length}`,
        proof: `differences hold${held.length === 1 ? "s" : ""} between ${says(others[0])} and ${says(first)}${limit}: ${good} in favour of ${says(others[0])}, ${bad} against.${answers}${how}`,
      }
    : {
        claim: "",
        proof: `${upper(listed(others.map(says)))} against ${says(first)}${limit}: ${held.length} of ${all.length} differences hold${held.length === 1 ? "s" : ""}, ${good} for the better, ${bad} for the worse.${answers}${how}`,
      };
};
export const image = (d) => ({
  foot: under(d, true),
  head: esc(`${d.r.measure}: ${d.verdicts[d.lead].short}`),
});
export const told = (d, ...between) =>
  [
    d.r.measure,
    ...between,
    d.r.unit,
    ...d.r.conditions.map((c) => c.long),
  ].join(", ");

export const heard = (d) =>
  [
    told(d),
    ...d.groups.map(
      (g, k) =>
        `${g.name}${sorted(d) ? `, ${sorted(d)}` : ""}: ${up(g.runs).map(d.print).join("; ")}; ${d.r.statistic} ${d.level(k)}`,
    ),
  ]
    .map((t) => `${t}.`)
    .join(" ");

const cuts = (items) =>
  [
    [
      items.join(", "),
    ],
    ...items
      .slice(1)
      .map((_, i) => [
        `${items.slice(0, i + 1).join(", ")},`,
        items.slice(i + 1).join(", "),
      ])
      .toSorted(
        (a, b) =>
          Math.max(...a.map((t) => t.length)) -
          Math.max(...b.map((t) => t.length)),
      ),
  ].map((rows) => [
    upper(rows[0]),
    ...rows.slice(1),
  ]);
const ROWS = 4;
const spoken = (d) => {
  const { groups, r } = d,
    [v] = d.verdicts,
    w = r.words;
  if (r.kind !== "things" || groups.length !== 2)
    throw new Error(`${r.measure}: a canvas compares two things`);
  if (v.why === "one run" || v.why === "missing")
    throw new Error("a result with one run claims nothing");
  if (!w) throw new Error(`${r.measure}: it has no words for a canvas`);
  const rate = r.unit.startsWith("per "),
    inside = !w.difference.includes("{unit}"),
    up_ = v.sign === "+" ? 1 : 0,
    word = w.words[up_],
    more = [
      w.words[0] === "fewer" ? "fewer" : "less",
      "more",
    ][up_],
    fill = (t, said) =>
      t.replaceAll("{word}", said).replaceAll("{unit}", r.unit);
  if (inside && !rate && !w.difference.includes(r.unit))
    throw new Error(
      `${r.measure}: "${w.difference}" names neither {unit} nor ${r.unit}`,
    );
  return {
    fill,
    holds: v.why === "holds",
    inside,
    mine: shortOf(groups[1]),
    more,
    other: shortOf(groups[0]),
    rate,
    up: up_,
    v,
    value: (k, unit = true) =>
      unit && !inside ? amount(r, d.level(k)) : d.level(k),
    w,
    word,
  };
};
const zeros = (d, unit, asides) => {
  const none = d.groups.some((_, k) => !/[1-9]/.test(d.level(k))),
    figure = none ? unit : unit ? amount(d.r, "0") : "0";
  return asides.map((aside) =>
    [
      figure,
      aside,
    ]
      .filter(Boolean)
      .join(", "),
  );
};
const CANVAS = {
  cover: (d) => {
    const { r } = d,
      s = spoken(d),
      { holds, v, w } = s,
      gap = s.fill(w.difference, s.more),
      row = `${s.mine} ${s.value(1, false)}, ${s.other} ${s.value(0, false)}`,
      apart = [
        `${s.mine} ${s.value(1)},`,
        `${s.other} ${s.value(0)}`,
      ],
      unit = holds && !v.share,
      open = holds ? "" : "if ",
      claim = holds ? v.number : v.claim,
      phrase = s.fill(w.percent, s.word),
      tail = s.inside ? "" : `, ${r.unit}`,
      own = [
        [
          `${open}${phrase}${tail}:`,
          row,
        ],
        [
          `${open}${phrase}:`,
          ...apart,
        ],
      ],
      plainly = [
        [
          `${open}${gap}:`,
          row,
        ],
        [
          `${open}${gap}:`,
          ...apart,
        ],
      ],
      proofs = unit
        ? plainly
        : w.words[0] === "slower"
          ? [
              ...own,
              ...plainly,
            ]
          : [
              own[0],
              plainly[0],
              own[1],
              plainly[1],
            ],
      n = new Set(d.groups.map((g) => g.runs.length)),
      runs =
        n.size === 1
          ? `${
              [
                ...n,
              ][0]
            } ${r.each.many}`
          : "",
      limit = [
        ...(w.when
          ? [
              w.when.short,
            ]
          : []),
        ...r.conditions.map((c) => c.short),
      ],
      first = s.rate
        ? [
            r.unit,
          ]
        : [],
      zero = zeros(
        d,
        "",
        sorted(d)
          ? [
              sorted(d),
              "",
            ]
          : [
              "",
            ],
      ),
      labels = [
        ...(runs
          ? [
              [
                ...first,
                `${r.statistic} of ${runs}`,
                ...limit,
              ],
            ]
          : []),
        ...(runs
          ? [
              [
                ...first,
                runs,
                ...limit,
              ],
            ]
          : []),
        [
          ...first,
          ...limit,
        ],
      ].filter((items) => items.length);
    return labels.flatMap((items) =>
      cuts(items).flatMap((label) =>
        proofs
          .filter((p) => p.length + label.length <= ROWS)
          .map((p) => ({
            claim,
            label: [
              label,
            ],
            proof: p,
            zero,
          })),
      ),
    );
  },
  sheet: (d) => pageOf(d),
  slide: (d) => pageOf(d),
};
const pageOf = (d) => {
  const { r } = d,
    s = spoken(d),
    { holds, v, w } = s,
    pair =
      d.level(0) === d.level(1)
        ? `${s.value(1)} with both`
        : `${s.value(1)}, not ${s.value(0, false)}`,
    whole = s.fill(w.whole, s.word),
    [word, ...rest] = whole.split(" "),
    against = `with ${s.mine} than with ${s.other}`,
    unit = v.share || s.inside || !holds ? "" : r.unit,
    n = d.groups.map((g) => g.runs.length),
    claims = !holds
      ? [
          [
            v.claim,
            `if ${w.verb} ${whole}`,
          ],
        ]
      : [
          [
            `${v.number}${unit ? ` ${unit}` : ""} ${word}`,
            rest.join(" "),
          ],
          [
            `${v.number}${unit ? ` ${unit}` : ""}`,
            whole,
          ],
          ...(unit
            ? [
                [
                  v.number,
                  `${unit} ${whole}`,
                ],
              ]
            : []),
        ],
    why = holds
      ? r.rule.apart
        ? `No ${r.each.one} of ${s.other} is as ${w.ways[s.up]}.`
        : `The rule asks ${asks(r, v)}.`
      : v.why === "mixed"
        ? `The ${r.each.many} of the two mix.`
        : `They are less than ${asks(r, v)} apart.`,
    each = `Each line is a ${r.each.one}, from the lowest; each value is the ${r.statistic} of ${n[0] === n[1] ? `the ${n[0]}` : `its ${r.each.many}, ${n[0]} and ${n[1]}`}.`,
    limit = [
      ...(w.when
        ? [
            w.when.long,
          ]
        : []),
      ...r.conditions.map((c) => c.long),
    ],
    where = limit.length
      ? [
          `${upper(limit.join(", "))}.`,
        ]
      : [],
    better = wish(r);
  return [
    [
      zeros(d, r.unit, [
        better,
      ]),
      each,
    ],
    ...(better
      ? [
          [
            zeros(d, r.unit, [
              "",
            ]),
            `${each} ${upper(better)}.`,
          ],
        ]
      : []),
  ].flatMap(([zero, how]) =>
    claims.map(([claim, text]) => ({
      claim,
      label: [
        how,
        ...where,
      ],
      proof: `${text} ${against}: ${pair}. ${why}`,
      zero,
    })),
  );
};
export const canvas = (d, medium) => {
  if (!CANVAS[medium]) throw new Error(`no canvas is a ${medium}`);
  return CANVAS[medium](d);
};
const seen = (html) =>
  plain(html.replace(/<[^>]*>/g, " "))
    .replaceAll(NB, " ")
    .replace(/\s+/g, " ")
    .trim();
const holdsWord = (text, word) =>
  new RegExp(
    `(?<![\\p{L}\\p{N}])${seen(word).replace(/[.*+?^${}()|[\]\\]/g, "\\$&")}(?![\\p{L}\\p{N}])`,
    "iu",
  ).test(text);
export const HEADS = [
  "How it was measured",
  "The conditions",
];
const FORMS = {
  cover: (d) =>
    canvas(d, "cover").map((t) =>
      [
        t.claim,
        ...t.proof,
        ...t.label.flat(),
      ].map(esc),
    ),
  image: (d) => [
    Object.values(image(d)),
  ],
  page: (d) => [
    [
      d.verdicts[d.lead]?.claim,
      proof(d),
    ],
    [
      d.verdicts[d.lead]?.claim,
      proof(d, {
        alone: true,
      }),
    ],
  ],
  sheet: (d) =>
    canvas(d, "sheet").map((t) =>
      [
        t.claim,
        t.proof,
        ...t.label.flatMap((text, i) => [
          HEADS[i],
          text,
        ]),
      ].map(esc),
    ),
  slide: (d) =>
    canvas(d, "slide").map((t) =>
      [
        t.claim,
        t.proof,
        ...t.label,
      ].map(esc),
    ),
};
const PARTS = (d) => [
  ...d.groups.map((g) => [
    `the name "${g.name}"`,
    [
      g.name,
      shortOf(g),
    ],
  ]),
  ...d.r.conditions.map((c) => [
    `the condition "${c.long}"`,
    [
      c.long,
      c.short,
    ],
  ]),
  ...(d.r.unit === "%"
    ? []
    : [
        [
          `the unit "${d.r.unit}"`,
          [
            d.r.unit,
          ],
        ],
      ]),
  ...(d.r.statistic
    ? [
        [
          `the statistic "${d.r.statistic}"`,
          [
            d.r.statistic,
            `${d.r.statistic}s`,
          ],
        ],
      ]
    : []),
];
export const gate = (d, html, medium) => {
  const text = seen(html),
    forms = FORMS[medium]?.(d);
  if (!forms) throw new Error(`no piece is a ${medium}`);
  const told = forms.map((form) => form.filter(Boolean).map(seen)),
    lost = PARTS(d)
      .filter(([, words]) => !words.some((w) => holdsWord(text, w)))
      .map(([what]) => what),
    whole = told.some((form) => form.every((part) => text.includes(part))),
    alone = medium in CANVAS && !told.some((form) => form.join(" ") === text);
  if (whole && !alone && !(medium === "image" && lost.length)) return html;
  throw new Error(
    `${d.r.measure}: the words of this ${medium} are not those of its reading${
      lost.length
        ? `; it leaves out ${lost.join(", ")}`
        : whole
          ? "; it adds words of its own"
          : `, "${told[0].join(" ")}"`
    }`,
  );
};
