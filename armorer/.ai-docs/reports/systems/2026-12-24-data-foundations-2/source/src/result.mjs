// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";

const SCHEMA = JSON.parse(
  fs.readFileSync(new URL("result.schema.json", import.meta.url)),
);
const NB = "\u00a0";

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
      return `${at} does not say what the data chooses, [more|less]`;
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
const size = ([a, b]) => [
  a < 0n ? -a : a,
  b,
];
const reach = ([a, b], [c, d]) => a * d >= c * b;
const real = ([a, b]) => {
  const whole = a / b;
  return Number(whole) + Number(a - whole * b) / Number(b);
};
export const up = (runs) =>
  [
    ...runs,
  ].sort((a, b) => a - b);
const level = {
  mean: (runs) =>
    times(runs.map(exact).reduce(plus), [
      1n,
      BigInt(runs.length),
    ]),
  median: (runs) => {
    const s = up(runs),
      m = s.length >> 1;
    return s.length % 2
      ? exact(s[m])
      : times(plus(exact(s[m - 1]), exact(s[m])), [
          1n,
          2n,
        ]);
  },
};
export const at = (r, runs) => real(level[r.statistic ?? "median"](runs));

export const judge = (r, first, second) => {
  if (!first?.length || !second?.length)
    return {
      why: "missing",
    };
  const rule = r.rule,
    from = level[r.statistic](first),
    to = level[r.statistic](second),
    change = size(minus(to, from)),
    needs = [
      rule.least
        ? exact(rule.least)
        : [
            0n,
            1n,
          ],
      rule.percent
        ? times(
            size(from),
            times(exact(rule.percent), [
              1n,
              100n,
            ]),
          )
        : [
            0n,
            1n,
          ],
    ].reduce((a, b) => (reach(a, b) ? a : b));
  const said = {
    from: real(from),
    least: real(needs),
    part:
      from[0] === 0n
        ? null
        : real(
            times(change, [
              size(from)[1],
              size(from)[0],
            ]),
          ) * 100,
    to: real(to),
  };
  if (first.length < 2 || second.length < 2)
    return {
      ...said,
      why: "one run",
    };
  const apart =
      Math.max(...first) < Math.min(...second) ||
      Math.max(...second) < Math.min(...first),
    far = reach(change, needs) && change[0] !== 0n;
  if (rule.apart && !apart)
    return {
      ...said,
      why: "mixed",
    };
  return {
    ...said,
    why: far ? "holds" : "too little",
  };
};

const fixed = (x, d) =>
  (Math.round(Number(`${Math.abs(x)}e${d}`)) / 10 ** d).toLocaleString(
    "en-US",
    {
      maximumFractionDigits: d,
      minimumFractionDigits: d,
    },
  );
const sign = (x) => (x < 0 ? "−" : x > 0 ? "+" : "");
const digitsOf = (r, levels, runs) => {
  if (r.digits !== undefined) return r.digits;
  const least = Math.min(...levels.filter(Boolean));
  if (runs.every(Number.isInteger) || least >= 10) return 0;
  return least >= 0.1 ? 2 : 1 - Math.floor(Math.log10(least));
};
export const amount = (r, text) =>
  r.unit === "%" ? `${text}%` : `${text}${NB}${r.unit}`;

const share = (part, need) => {
  let d = 0;
  while (
    d < 4 &&
    ((Number(part.toFixed(d)) === 0 && part > 0) ||
      (need && Number(part.toFixed(d)) >= need))
  )
    d++;
  return part.toFixed(d);
};
const differ = (r, v, digits) => {
  const way = v.to - v.from;
  if (r.unit !== "%" && v.part !== null && Number(share(v.part)) < 100)
    return {
      number: `${share(v.part, v.why === "too little" ? r.rule.percent : 0)}%`,
      sign: sign(way),
      unit: "",
    };
  const [from, to] = [
    v.from,
    v.to,
  ].map((x) => exact(Number(fixed(x, digits).replaceAll(",", ""))));
  return {
    number: fixed(real(minus(to, from)), digits),
    sign: sign(way),
    unit: r.unit === "%" ? "points" : r.unit,
  };
};
export const LONGEST = 6;
const wording = (r, v, digits) => {
  if (v.why === "holds") {
    const d = differ(r, v, digits),
      joined = d.unit ? ` ${d.unit}` : "";
    return {
      ...d,
      claim: `${d.sign}${d.number}${d.unit.length <= LONGEST ? joined : ""}`,
      left: d.unit.length <= LONGEST ? "" : d.unit,
      short: `${d.sign}${d.number}${d.unit.length > LONGEST ? joined : joined.replace(" ", NB)}`,
      word: v.to > v.from ? "more" : "less",
    };
  }
  if (v.why === "mixed" || v.why === "too little") {
    const d = v.why === "mixed" ? null : differ(r, v, digits);
    return {
      claim: "Not clear",
      left: "",
      short: d
        ? `${d.sign}${d.number}${d.unit ? `${NB}${d.unit}` : ""}`
        : "not clear",
      word: "",
    };
  }
  return {
    claim: "",
    left: "",
    short: v.why,
    word: "",
  };
};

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
      `${r.measure}: the ${r.each}s of ${r.thing.name} do not fall in two groups`,
    );
  return [
    low,
    high,
  ];
};
const ends = (r, s) => {
  const known = s.runs.filter((x) => x !== null);
  if (known.length < 2 * r.claims.ends)
    throw new Error(
      `${r.measure}: ${s.name} has ${known.length} values, and its ends ask ${2 * r.claims.ends}`,
    );
  return [
    known.slice(0, r.claims.ends),
    known.slice(-r.claims.ends),
  ];
};

const KINDS = {
  answers: (r) => ({
    groups: r.things.map((t) => ({
      ...t,
      runs: [],
    })),
  }),
  outcomes: (r) => ({
    groups: parted(r).map((runs) => ({
      ...r.thing,
      runs,
    })),
  }),
  pairs: (r) => {
    const [a, b] = r.things;
    if (a.runs?.length !== b.runs?.length)
      throw new Error(`${r.measure}: a pair has only one side`);
    return {
      groups: [
        {
          name: `${b.name} less ${a.name}`,
          runs: a.runs.map((x, i) => real(minus(exact(b.runs[i]), exact(x)))),
        },
      ],
    };
  },
  things: (r) => ({
    groups: r.things.map((t) => ({
      ...t,
      runs: t.runs ?? [],
    })),
  }),
  trend: (r) => ({
    groups: [],
  }),
};

export const read = (r) => {
  const name = r?.measure ?? "a result",
    known = SCHEMA.$defs[r?.kind],
    fault = known
      ? wrong(known, r, name)
      : `${name} is of no kind this draws: ${r?.kind}`;
  if (fault) throw new Error(`${name}: ${fault}`);
  const { groups } = KINDS[r.kind](r),
    list = r.things ?? r.series ?? [];
  if (new Set(list.map((t) => t.name)).size !== list.length)
    throw new Error(`${name}: two things have one name`);
  for (const t of r.things ?? []) {
    const parts = [
      "runs",
      "missing",
      "answer",
    ].filter((k) => k in t);
    if (parts.length !== 1)
      throw new Error(
        `${name}: ${t.name} has ${parts.join(" and ") || "no runs, and does not say why"}`,
      );
  }
  if (r.kind === "trend")
    for (const s of r.series)
      if (s.runs.length !== r.marks.length)
        throw new Error(
          `${name}: ${s.name} has ${s.runs.length} values for ${r.marks.length} marks`,
        );
  const levels = groups.map((g) => (g.runs.length ? at(r, g.runs) : null)),
    every =
      r.kind === "trend"
        ? r.series.flatMap((s) => s.runs.filter((x) => x !== null))
        : groups.flatMap((g) => g.runs),
    digits =
      r.kind === "answers" || !every.length
        ? 0
        : digitsOf(
            r,
            r.kind === "trend"
              ? every
              : levels.filter((x) => x !== null).map(Math.abs),
            every,
          ),
    print = (x) =>
      `${x < 0 && Number(fixed(x, digits).replaceAll(",", "")) ? "−" : ""}${fixed(x, digits)}`;
  const verdicts =
    r.kind === "things"
      ? groups.slice(1).map((g) => {
          const v = judge(r, groups[0].runs, g.runs);
          return {
            ...v,
            ...wording(r, v, digits),
          };
        })
      : r.kind === "trend" && r.claims
        ? r.claims.series.map((n) => {
            const s = r.series.find((x) => x.name === n);
            if (!s)
              throw new Error(`${name}: it claims ${n}, which has no series`);
            const v = judge(r, ...ends(r, s));
            return {
              name: n,
              ...v,
              ...wording(r, v, digits),
            };
          })
        : [];
  if (r.claims?.most) {
    const [first, ...others] = [
      r.claims.series[0],
      ...r.series.map((s) => s.name).filter((n) => n !== r.claims.series[0]),
    ].map((n) => {
      const v = judge(
        r,
        ...ends(
          r,
          r.series.find((s) => s.name === n),
        ),
      );
      return {
        n,
        part: v.part,
        size: Math.abs(v.to - v.from),
      };
    });
    const over = others.find(
      (o) => o.size >= first.size || o.part >= first.part,
    );
    if (over)
      throw new Error(
        `${name}: ${over.n} changes as much as ${first.n}, which is said to change most`,
      );
  }
  const main = verdicts.findIndex((v) => v.why === "holds"),
    lead = main < 0 ? 0 : main;
  return {
    amount: (x) => amount(r, print(x)),
    digits,
    groups,
    lead,
    levels,
    print,
    r,
    verdicts,
  };
};

const plural = (n, noun) => (n === 1 ? `one ${noun}` : `${n}${NB}${noun}s`);
export const counts = ({ groups, r }) => {
  const sizes = groups.map((g) => g.runs.length);
  if (r.kind === "outcomes" || r.kind === "pairs")
    return plural(
      sizes.reduce((a, b) => a + b),
      r.kind === "pairs" ? "pair" : r.each,
    );
  if (new Set(sizes).size > 1) return "";
  return `${plural(sizes[0], r.each)}${groups.length > 1 ? `${NB}each` : ""}`;
};
export const sized = (r, g) => plural(g.runs.length, r.each);
export const wish = (r) => (r.better ? `${r.better} is better` : "");
export const sorted = ({ groups }) =>
  groups.some((g) => new Set(g.runs).size > 1) ? "lowest first" : "";
export const between = (d, runs) => {
  const [low, high] = [
    Math.min(...runs),
    Math.max(...runs),
  ];
  return d.print(low) === d.print(high)
    ? `all ${d.print(low)}`
    : `${d.print(low)} to ${d.print(high)}`;
};
export const asked = (d) => {
  const { least, percent } = d.r.rule,
    v = d.verdicts[d.lead];
  return percent && v.from * percent >= (least ?? 0) * 100
    ? `${percent}%`
    : amount(d.r, String(least));
};

export const named = (g) => (g.code ? `<code>${g.name}</code>` : g.name);
export const says = (g) =>
  g.code ? `<code>${g.name}</code>` : (g.said ?? g.name);

export const title = (d) => {
  const v = d.verdicts[d.lead],
    t = d.r.title;
  if (!t) return d.r.measure;
  if (v && v.why !== "holds") {
    if (t.unclear) return t.unclear;
    throw new Error(
      `${d.r.measure}: it does not hold, and has no title for that`,
    );
  }
  if (!v) return t.unclear ?? d.r.measure;
  if (!t.holds)
    throw new Error(`${d.r.measure}: it holds, and has no title for that`);
  return t.holds.replace(
    /\[([^|\]]+)\|([^|\]]+)\]/g,
    v.to > v.from ? "$1" : "$2",
  );
};
const TYPED =
  /\b(more|less|fewer|better|worse|faster|slower|higher|lower|twice|half|all|every|most)\b/i;
const never = (r) => `no ${r.each} of one passes a ${r.each} of the other`;
export const ruled = (r) =>
  `A difference holds when ${[
    r.rule.percent ? `it is ${r.rule.percent}% or more` : "",
    r.rule.least ? `it is ${amount(r, String(r.rule.least))} or more` : "",
    r.rule.apart ? never(r) : "",
  ]
    .filter(Boolean)
    .join(", and ")}.`;
const reason = (d, v, alone) => {
  const { apart, percent } = d.r.rule;
  if (v.why === "mixed") return `It does not hold: the ${d.r.each}s mix.`;
  if (v.why === "too little")
    return `It does not hold: ${v.short.slice(1)}, and the rule asks ${asked(d)}.`;
  if (!alone) return "It holds.";
  return `It holds: ${[
    apart ? never(d.r) : "",
    percent ? `it is ${asked(d)} or more` : "",
  ]
    .filter(Boolean)
    .join(", and ")}.`;
};
export const proof = (d, { alone: whole = false } = {}) => {
  const { groups, r } = d,
    typed = (r.phrase ?? "").match(TYPED);
  if (typed)
    throw new Error(
      `${r.measure}: "${typed[0]}" is typed by hand in its phrase`,
    );
  const own = new Set(r.measure.match(/\d+/g)),
    loose = (r.phrase ?? "").match(/\d+/g)?.find((n) => !own.has(n));
  if (loose)
    throw new Error(`${r.measure}: "${loose}" is typed by hand in its phrase`);
  if (!r.phrase)
    throw new Error(`${r.measure}: it has no phrase for a sentence`);
  const v = d.verdicts[d.lead],
    a = groups[0],
    b = groups[d.lead + 1],
    on = r.conditions.length
      ? `, ${r.conditions.map((c) => c.long).join(", ")}`
      : "",
    taken =
      a.runs.length === b.runs.length
        ? `${r.statistic}s of ${plural(a.runs.length, r.each)} each`
        : `${r.statistic}s of ${plural(b.runs.length, r.each)} and of ${a.runs.length}`,
    lead = v.left ? `${v.left} ` : "",
    alone = v.why === "one run",
    start = alone
      ? `${r.phrase[0].toUpperCase()}${r.phrase.slice(1)}`
      : `${lead}${r.phrase}`;
  return `${start}: ${d.amount(v.to)} with ${says(b)}, ${d.print(v.from)} with ${says(a)}${on}. ${
    alone
      ? `${a.runs.length === 1 && b.runs.length === 1 ? `One ${r.each} of each` : `Only one ${r.each} of ${says(a.runs.length === 1 ? a : b)}`}, so nothing is claimed.`
      : `${taken[0].toUpperCase()}${taken.slice(1)}. ${reason(d, v, whole)}`
  }`;
};

export const needs = (d) => {
  const { groups, r } = d,
    v = d.verdicts[d.lead];
  return [
    ...groups.map((g) => ({
      must: true,
      or: g.name.split(" ")[0],
      say: g.name,
      what: "a name",
    })),
    ...r.conditions.map((c) => ({
      must: true,
      or: c.short,
      say: c.long,
      what: "a condition",
    })),
    {
      must: true,
      say: r.unit,
      what: "the unit",
    },
    {
      must: true,
      say: r.statistic,
      spare: "cover",
      what: "the statistic",
    },
    ...[
      ...new Set(groups.map((g) => g.runs.length)),
    ].map((n) => ({
      must: true,
      or: n === 1 ? `one ${r.each}` : `of ${n}`,
      say: `${n} ${r.each}`,
      spare: "cover",
      what: "how many",
    })),
    ...(v?.claim
      ? [
          {
            must: true,
            or: v.word ? v.claim.slice(1) : undefined,
            say: v.claim,
            what: "the claim",
          },
        ]
      : []),
    ...(v?.word
      ? [
          {
            must: true,
            or: v.sign,
            say: v.word,
            what: "which way",
          },
        ]
      : []),
    ...(r.better
      ? [
          {
            say: wish(r),
            what: "which way is better",
          },
        ]
      : []),
    ...(sorted(d)
      ? [
          {
            say: sorted(d),
            what: "the order",
          },
        ]
      : []),
  ];
};
const plain = (t) =>
  t
    .replace(/<[^>]*>/g, " ")
    .replaceAll(NB, " ")
    .replace(/\s+/g, " ")
    .toLowerCase();
export const lacks = (d, words, medium = "page") => {
  const text = plain(words),
    out = needs(d).filter(
      (n) =>
        ![
          n.say,
          n.or,
        ]
          .filter(Boolean)
          .some((w) => text.includes(plain(w).trim())),
    ),
    fatal = out.filter((n) => n.must && n.spare !== medium);
  if (fatal.length)
    throw new Error(
      `${d.r.measure}: the piece leaves out ${fatal.map((n) => `${n.what}, "${n.say}"`).join("; ")}`,
    );
  return out.map((n) => n.say);
};
export const told = (d) =>
  `${d.r.measure}, ${d.r.unit}${d.r.conditions.length ? `, ${d.r.conditions.map((c) => c.long).join(", ")}` : ""}`;
