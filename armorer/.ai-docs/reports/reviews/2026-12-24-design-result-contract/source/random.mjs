// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

import fs from "node:fs";

let seed = Number(process.argv[2]);
const rnd = () => {
  seed = (seed * 1103515245 + 12345) % 2147483648;
  return seed / 2147483648;
};
const pick = (l) => l[Math.floor(rnd() * l.length)];
const units = [
  "ms",
  "MiB/s",
  "s",
  "%",
  "fragments",
  "packets",
  "per second",
  "µs",
  "GiB",
];
const words = {
  fewer: {
    verb: "there are",
    ways: [
      "low",
      "high",
    ],
    words: [
      "fewer",
      "more",
    ],
  },
  less: {
    verb: "there is",
    ways: [
      "short",
      "long",
    ],
    words: [
      "less",
      "more",
    ],
  },
  slower: {
    verb: "it is",
    ways: [
      "slow",
      "fast",
    ],
    words: [
      "slower",
      "faster",
    ],
  },
};
const list = [];
for (let n = 0; n < Number(process.argv[3]); n++) {
  const better = pick([
      "less",
      "more",
      undefined,
    ]),
    unit = pick(units),
    scale = pick([
      0.001,
      0.01,
      0.1,
      1,
      10,
      1000,
      100000,
    ]),
    dec = pick([
      0,
      0,
      1,
      2,
      3,
    ]);
  const base = () =>
    pick([
      0,
      rnd(),
      rnd() * 10,
      1,
      2,
      1.1,
      0.9,
    ]) * scale;
  const things = [
    "one",
    "two",
    "three",
  ]
    .slice(
      0,
      pick([
        1,
        2,
        2,
        2,
        2,
        3,
      ]),
    )
    .map((name, i) => {
      const t = {
        name,
      };
      if (rnd() < 0.2) t.said = "the " + name;
      if (rnd() < 0.2) t.short = name[0];
      if (rnd() < 0.2) t.code = true;
      if (rnd() < 0.05)
        return {
          ...t,
          missing: "it crashed",
        };
      const mid = base(),
        spread = pick([
          0,
          0,
          0.001,
          0.02,
          0.2,
        ]);
      const count = pick([
        1,
        2,
        3,
        3,
        4,
        5,
      ]);
      return {
        ...t,
        runs: Array.from(
          {
            length: count,
          },
          () =>
            Number(Math.abs(mid * (1 + (rnd() - 0.5) * spread)).toFixed(dec)),
        ),
      };
    });
  const rule = pick([
    {
      apart: true,
      percent: 10,
    },
    {
      apart: true,
      percent: 10,
    },
    {
      apart: false,
      percent: 10,
    },
    {
      apart: true,
    },
    {
      apart: true,
      least: Number((scale / 2).toPrecision(2)),
      percent: 10,
    },
    {
      apart: false,
      least: Number((scale / 4).toPrecision(2)),
    },
  ]);
  const r = {
    conditions: pick([
      [],
      [
        {
          long: "on a bench",
          short: "bench",
        },
      ],
      [
        {
          long: "on a bench",
          short: "bench",
        },
        {
          long: "in a virtual machine",
          short: "VM",
        },
      ],
    ]),
    each: {
      many: "runs",
      one: "run",
    },
    kind: "things",
    measure: "A measure",
    phrase: "in the wait",
    rule,
    statistic: pick([
      "median",
      "median",
      "mean",
    ]),
    things,
    unit,
  };
  if (better) r.better = better;
  if (rnd() < 0.1) r.basis = "the median of 3 moves";
  if (rnd() < 0.1)
    r.digits = pick([
      0,
      1,
      2,
    ]);
  if (rnd() < 0.1)
    r.title = {
      holds: "it is [up|down]",
      unclear: "neither",
    };
  const w =
    better === "more"
      ? words[
          pick([
            "slower",
            "fewer",
            "less",
          ])
        ]
      : words[
          pick([
            "fewer",
            "less",
          ])
        ];
  r.words = {
    ...w,
    difference:
      unit === "per second" ? "{word} reads" : "{word} {unit} to wait",
    percent: "{word} waits",
    whole: "{word} waits for a card",
  };
  if (rnd() < 0.2)
    r.words.when = {
      long: "after a silence",
      short: "silence",
    };
  list.push(r);
}
fs.writeFileSync(
  process.argv[4],
  list
    .map(
      (input) =>
        `${JSON.stringify({
          input,
        })}\n`,
    )
    .join(""),
);
