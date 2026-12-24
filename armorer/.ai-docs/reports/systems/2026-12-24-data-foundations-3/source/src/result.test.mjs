// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import assert from "node:assert/strict";
import fs from "node:fs";
import { test } from "node:test";
import * as F from "./figure.mjs";
import * as R from "./result.mjs";

const { judge, proof, read, title } = R;

const of = (a, b, o = {}) => ({
  conditions: [],
  each: {
    many: "runs",
    one: "run",
  },
  kind: "things",
  measure: "m",
  phrase: "in the wait",
  rule: {
    apart: true,
    percent: 10,
  },
  statistic: "median",
  things: [
    {
      name: "one",
      runs: a,
    },
    {
      name: "two",
      runs: b,
    },
  ],
  unit: "ms",
  ...o,
});
const claim = (...x) =>
  read(of(...x)).verdicts[0].claim.replaceAll("\u00a0", " ");
const why = (...x) => read(of(...x)).verdicts[0].why;

test("exactly 10% holds, whatever its digits", () => {
  for (const [a, b] of [
    [
      100,
      110,
    ],
    [
      1.1,
      1.21,
    ],
    [
      1,
      0.9,
    ],
    [
      0.3,
      0.27,
    ],
    [
      100,
      90,
    ],
  ])
    assert.equal(
      why(
        [
          a,
          a,
        ],
        [
          b,
          b,
        ],
      ),
      "holds",
      `${a} ${b}`,
    );
  let held = 0;
  for (let n = 1; n <= 1000; n++)
    held +=
      why(
        [
          n / 100,
          n / 100,
        ],
        [
          (n * 9) / 1000,
          (n * 9) / 1000,
        ],
      ) === "holds";
  assert.equal(held, 1000);
  assert.equal(
    why(
      [
        100,
        100,
      ],
      [
        90.001,
        90.001,
      ],
    ),
    "too little",
  );
});
test("an even number of runs has its median between two of them", () => {
  assert.equal(
    read(
      of(
        [
          10,
          20,
          30,
          40,
        ],
        [
          60,
          70,
          80,
          90,
        ],
      ),
    ).levels[0],
    25,
  );
});
test("under 100% a difference is said in percent, from there in its unit", () => {
  assert.equal(
    claim(
      [
        540,
        541,
      ],
      [
        357,
        358,
      ],
    ),
    "−34%",
  );
  assert.equal(
    claim(
      [
        394.6,
        395,
      ],
      [
        1291,
        1292,
      ],
    ),
    "+896.7 ms",
  );
  assert.equal(
    claim(
      [
        86778,
        86778,
      ],
      [
        2,
        2,
      ],
    ),
    "−86,776 ms",
  );
  assert.equal(
    claim(
      [
        0,
        0,
      ],
      [
        5,
        5,
      ],
    ),
    "+5 ms",
  );
  assert.equal(
    claim(
      [
        90,
        90,
      ],
      [
        45,
        45,
      ],
      {
        unit: "%",
      },
    ),
    "−45 points",
  );
});
test("a difference short of the rule never reads as the rule", () => {
  assert.equal(
    read(
      of(
        [
          1000,
          1000,
        ],
        [
          1099.06,
          1099.06,
        ],
      ),
    ).verdicts[0].short,
    "+9.9%",
  );
  assert.equal(
    read(
      of(
        [
          1000,
          1000,
        ],
        [
          1099.96,
          1099.96,
        ],
      ),
    ).verdicts[0].short,
    "+9.996%",
  );
});
test("the mean and a rule with no apart are honoured", () => {
  assert.equal(
    read(
      of(
        [
          1,
          2,
          6,
        ],
        [
          7,
          8,
          9,
        ],
        {
          statistic: "mean",
        },
      ),
    ).levels[0],
    3,
  );
  assert.throws(
    () =>
      read(
        of(
          [
            1,
            2,
          ],
          [
            3,
            4,
          ],
          {
            statistic: "sum",
          },
        ),
      ),
    /sum, not median or mean/,
  );
  assert.equal(
    why(
      [
        1,
        5,
        9,
      ],
      [
        6,
        7,
        8,
      ],
    ),
    "mixed",
  );
  assert.equal(
    why(
      [
        1,
        5,
        9,
      ],
      [
        6,
        7,
        8,
      ],
      {
        rule: {
          apart: false,
          percent: 10,
        },
      },
    ),
    "holds",
  );
  assert.equal(
    why(
      [
        10,
        10,
      ],
      [
        15,
        15,
      ],
      {
        rule: {
          apart: true,
          least: 20,
          percent: 10,
        },
      },
    ),
    "too little",
  );
});
test("each thing is judged against the first, and the claim takes the one that holds", () => {
  const three = read({
    ...of(
      [
        10,
        10,
      ],
      [
        10,
        11,
      ],
    ),
    things: [
      {
        name: "a",
        runs: [
          10,
          10,
        ],
      },
      {
        name: "b",
        runs: [
          10,
          11,
        ],
      },
      {
        name: "c",
        runs: [
          2,
          2,
        ],
      },
    ],
  });
  assert.deepEqual(
    three.verdicts.map((v) => v.why),
    [
      "mixed",
      "holds",
    ],
  );
  assert.equal(three.lead, 1);
  assert.match(proof(three), /2\.0 ms with c, 10\.0 with a/);
});
test("what cannot be drawn is refused by name", () => {
  const four = [
    "a",
    "b",
    "c",
    "d",
  ].map((name) => ({
    name,
    runs: [
      1,
      2,
      3,
    ],
  }));
  for (const [r, say] of [
    [
      of(
        [
          -1,
          2,
        ],
        [
          3,
          4,
        ],
      ),
      /under 0/,
    ],
    [
      {
        ...of(
          [
            1,
          ],
          [
            2,
          ],
        ),
        things: four,
      },
      /holds 4, over 3/,
    ],
    [
      {
        ...of(
          [
            1,
            1,
          ],
          [
            2,
            2,
          ],
        ),
        conditions: undefined,
      },
      /conditions/,
    ],
    [
      {
        ...of(
          [
            1,
            1,
          ],
          [
            2,
            2,
          ],
        ),
        colour: "red",
      },
      /nobody reads/,
    ],
    [
      of(
        [
          Number.NaN,
          2,
        ],
        [
          3,
          4,
        ],
      ),
      /number/,
    ],
    [
      {
        ...of(
          [
            1,
            1,
          ],
          [
            2,
            2,
          ],
        ),
        things: [
          {
            name: "a",
            runs: [
              1,
            ],
          },
          {
            name: "a",
            runs: [
              1,
            ],
          },
        ],
      },
      /one name/,
    ],
    [
      {
        ...of(
          [
            1,
            1,
          ],
          [
            2,
            2,
          ],
        ),
        things: [
          {
            name: "a",
            runs: [
              1,
            ],
          },
          {
            name: "b",
          },
        ],
      },
      /b is not this/,
    ],
    [
      {
        conditions: [],
        each: {
          many: "runs",
          one: "run",
        },
        kind: "outcomes",
        measure: "m",
        thing: {
          name: "a",
          runs: [
            1,
            2,
            3,
            4,
            5,
            6,
          ],
        },
        unit: "s",
      },
      /do not fall in two/,
    ],
    [
      {
        kind: "pie",
        measure: "m",
      },
      /no kind/,
    ],
  ])
    assert.throws(() => read(r), say);
});
test("a title takes its word from the data", () => {
  const t = {
    title: {
      holds: "two is [slower|faster]",
      unclear: "neither",
    },
  };
  assert.equal(
    title(
      read(
        of(
          [
            10,
            10,
          ],
          [
            20,
            20,
          ],
          t,
        ),
      ),
    ),
    "two is slower",
  );
  assert.equal(
    title(
      read(
        of(
          [
            20,
            20,
          ],
          [
            10,
            10,
          ],
          t,
        ),
      ),
    ),
    "two is faster",
  );
  assert.equal(
    title(
      read(
        of(
          [
            20,
            20,
          ],
          [
            20,
            20,
          ],
          t,
        ),
      ),
    ),
    "neither",
  );
});
test("a word of comparison typed by hand is refused", () => {
  assert.throws(
    () =>
      proof(
        read(
          of(
            [
              10,
              10,
            ],
            [
              20,
              20,
            ],
            {
              phrase: "faster than 3",
            },
          ),
        ),
      ),
    /typed by hand/,
  );
});
test("the judge agrees with the rule of the study on its own data", () => {
  assert.equal(
    judge(
      {
        rule: {
          apart: true,
          percent: 10,
        },
        statistic: "median",
      },
      [
        1,
      ],
      [
        2,
        2,
      ],
    ).why,
    "one run",
  );
});

const text = (html) =>
  R.plain(html.replace(/></g, "> <"))
    .replaceAll("\u00a0", " ")
    .replace(/\s+/g, " ")
    .trim();
const named = (
  a,
  b,
  runs = [
    [
      10,
      10,
    ],
    [
      20,
      20,
    ],
  ],
) => ({
  things: [
    {
      ...a,
      runs: runs[0],
    },
    {
      ...b,
      runs: runs[1],
    },
  ],
});
const shown = (...x) => {
  const d = read(of(...x));
  return [
    d.level(0),
    d.level(1),
    text(d.verdicts[0].short),
  ];
};
test("a level that no run holds is written with the digits it needs", () => {
  assert.deepEqual(
    shown(
      [
        1,
        2,
      ],
      [
        4,
        5,
      ],
    ),
    [
      "1.5",
      "4.5",
      "+3.0 ms",
    ],
  );
  assert.deepEqual(
    shown(
      [
        10,
        11,
      ],
      [
        20,
        21,
      ],
    ),
    [
      "10.5",
      "20.5",
      "+95%",
    ],
  );
  assert.deepEqual(
    shown(
      [
        1,
        2,
        2,
      ],
      [
        4,
        4,
        5,
      ],
      {
        statistic: "mean",
      },
    ),
    [
      "1.7",
      "4.3",
      "+2.6 ms",
    ],
  );
  assert.deepEqual(
    shown(
      [
        5e-7,
        5e-7,
      ],
      [
        2e-7,
        2e-7,
      ],
    ),
    [
      "0.0000005",
      "0.0000002",
      "−60%",
    ],
  );
});
test("a level is never printed under its own lowest run", () => {
  const d = read(
    of(
      [
        21.8,
        21.86,
        21.9,
        22,
      ],
      [
        30,
        31,
        32,
        33,
      ],
    ),
  );
  assert.equal(R.between(d, d.groups[0].runs), "21.8 to 22.0");
  assert.equal(d.level(0), "21.9");
});
test("a difference that holds is never written as none", () => {
  assert.deepEqual(
    shown(
      [
        10.001,
        10.001,
      ],
      [
        10.002,
        10.002,
      ],
      {
        rule: {
          apart: true,
        },
      },
    ),
    [
      "10.001",
      "10.002",
      "+0.01%",
    ],
  );
  assert.throws(
    () =>
      read(
        of(
          [
            0.2,
            0.2,
          ],
          [
            0.45,
            0.45,
          ],
          {
            digits: 0,
          },
        ),
      ),
    /is written as none/,
  );
});
test("a miss is written in the unit of its rule, and under it", () => {
  const least = {
    rule: {
      apart: true,
      least: 5,
    },
  };
  assert.match(
    text(
      proof(
        read(
          of(
            [
              100,
              101,
            ],
            [
              103,
              104,
            ],
            least,
          ),
        ),
      ),
    ),
    /It does not hold: 3 ms, and the rule asks 5 ms\.$/,
  );
  assert.match(
    text(
      proof(
        read(
          of(
            [
              0,
              0,
            ],
            [
              4.96,
              4.96,
            ],
            {
              ...least,
              digits: 0,
            },
          ),
        ),
      ),
    ),
    /4\.96 ms, and the rule asks 5 ms\.$/,
  );
  assert.match(
    text(
      proof(
        read(
          of(
            [
              100,
              101,
            ],
            [
              113,
              114,
            ],
            {
              rule: {
                apart: false,
                least: 5,
              },
            },
          ),
        ),
        {
          alone: true,
        },
      ),
    ),
    /It holds: the difference is 5 ms or more\.$/,
  );
});
test("a rule that asks nothing is refused", () => {
  assert.throws(
    () =>
      read(
        of(
          [
            1,
            1,
          ],
          [
            2,
            2,
          ],
          {
            rule: {
              apart: false,
            },
          },
        ),
      ),
    /rule/,
  );
});
test("a share is said in points", () => {
  assert.equal(
    shown(
      [
        2,
        2,
      ],
      [
        3,
        3,
      ],
      {
        unit: "%",
      },
    )[2],
    "+1 points",
  );
});
test("a thing that is missing says why, and claims nothing", () => {
  const gone = of([], [], {
    things: [
      {
        name: "one",
        runs: [
          1,
          2,
        ],
      },
      {
        missing: "it crashed",
        name: "two",
      },
    ],
  });
  assert.equal(
    text(proof(read(gone))),
    "In the wait: 1.5 ms with one. No result with two: it crashed. Nothing is compared.",
  );
  assert.match(text(F.comparison(gone)), /two ?it crashed/);
  const {
    rule: _,
    things,
    ...rest
  } = of(
    [
      1,
    ],
    [
      2,
    ],
  );
  for (const [r, say] of [
    [
      {
        ...rest,
        kind: "pairs",
        things: [
          things[0],
          gone.things[1],
        ],
      },
      /no runs/,
    ],
    [
      {
        conditions: [],
        each: rest.each,
        kind: "outcomes",
        measure: "m",
        thing: gone.things[1],
        unit: "s",
      },
      /no runs/,
    ],
  ])
    assert.throws(() => read(r), say);
});
test("one thing alone is said, and compared with nothing", () => {
  const d = read(
    of([], [], {
      things: [
        {
          name: "one",
          runs: [
            1,
            2,
          ],
        },
      ],
    }),
  );
  assert.equal(
    text(proof(d)),
    "In the wait: 1.5 ms with one. Median of 2 runs.",
  );
});
test("two short names must differ", () => {
  assert.throws(
    () =>
      read(
        of(
          [],
          [],
          named(
            {
              name: "monados fast",
              short: "monados",
            },
            {
              name: "monados saving",
              short: "monados",
            },
          ),
        ),
      ),
    /one name/,
  );
});
test("each thing counted has its own plural", () => {
  assert.deepEqual(
    [
      [
        "query",
        "queries",
      ],
      [
        "batch",
        "batches",
      ],
      [
        "process",
        "processes",
      ],
    ].map(([one, many]) =>
      text(
        R.counts(
          read(
            of(
              [
                1,
                1,
              ],
              [
                2,
                2,
              ],
              {
                each: {
                  many,
                  one,
                },
              },
            ),
          ),
        ),
      ),
    ),
    [
      "2 queries each",
      "2 batches each",
      "2 processes each",
    ],
  );
});
test("no word of the data opens the markup", () => {
  const r = of([], [], {
    ...named(
      {
        name: "a <4 KiB>",
      },
      {
        name: "R&amp;D",
      },
    ),
    conditions: [
      {
        long: 'x" onclick="y',
        short: "x",
      },
    ],
    measure: 'Reads of "fast"',
  });
  const html =
    F.comparison(r) +
    proof(read(r)) +
    F.table(
      [
        r,
      ],
      {
        label: "<i>",
      },
    );
  assert.doesNotMatch(html, /<4|" onclick="|R&amp;D|label="<i>/);
  assert.match(html, /a &lt;4 KiB&gt;/);
  assert.match(html, /R&amp;amp;D/);
  assert.match(html, /aria-label="Reads of &quot;fast&quot;/);
});
const time = (series, o = {}) => ({
  claims: {
    ends: 3,
    series: [
      "S0",
    ],
  },
  conditions: [],
  each: {
    many: "days",
    one: "day",
  },
  kind: "trend",
  marks: series[0].map((_, i) => ({
    full: `day ${i + 1}`,
    mark: `${i + 1}`,
  })),
  measure: "T",
  phrase: "in the time",
  rule: {
    apart: true,
  },
  series: series.map((runs, i) => ({
    name: `S${i}`,
    runs,
  })),
  statistic: "median",
  unit: "ms",
  ...o,
});
const foot = (...x) => text(R.under(read(time(...x))));
test("the foot of a trend says what each series is found to do", () => {
  const mixed = [
      5,
      6,
      7,
      6,
      5,
      7,
      6,
      8,
    ],
    up = [
      1,
      1,
      1,
      5,
      9,
      9,
      9,
      9,
    ],
    both = {
      claims: {
        ends: 3,
        series: [
          "S0",
          "S1",
        ],
      },
    };
  assert.match(
    foot([
      mixed,
    ]),
    /It does not hold: the days of one end mix with those of the other\.$/,
  );
  assert.doesNotMatch(
    foot([
      mixed,
    ]),
    /step/,
  );
  assert.match(
    foot([
      up,
    ]),
    /The step goes .* It holds: no day of one end passes a day of the other\.$/,
  );
  assert.match(
    foot(
      [
        mixed,
        mixed,
      ],
      both,
    ),
    /Neither holds: /,
  );
  assert.match(
    foot(
      [
        up,
        up,
      ],
      both,
    ),
    /Both hold: /,
  );
  assert.match(
    foot(
      [
        mixed,
        up,
      ],
      both,
    ),
    /S0 does not hold: the days of one end mix .* S1 holds: no day/,
  );
  assert.match(
    foot(
      [
        [
          100,
          100,
          100,
          101,
          102,
          102,
          102,
        ],
      ],
      {
        rule: {
          apart: true,
          percent: 10,
        },
      },
    ),
    /It does not hold: the change is less than the 10% the rule asks\.$/,
  );
});
test("the node of a trend stands on the first that holds", () => {
  const html = F.trend(
    time(
      [
        [
          5,
          6,
          7,
          6,
          5,
          7,
          6,
          8,
        ],
        [
          1,
          1,
          1,
          5,
          9,
          9,
          9,
          9,
        ],
      ],
      {
        claims: {
          ends: 3,
          series: [
            "S0",
            "S1",
          ],
        },
      },
    ),
  );
  assert.equal(html.match(/class="node"/g).length, 1);
  assert.ok(html.indexOf('class="node"') > html.indexOf(">S1<"));
});
test("a trend that claims needs a rule and a statistic", () => {
  for (const k of [
    "rule",
    "statistic",
    "phrase",
  ]) {
    const r = time([
      [
        1,
        2,
        3,
        4,
        5,
        6,
      ],
    ]);
    delete r[k];
    assert.throws(() => read(r), new RegExp(`no ${k}`));
  }
});
test("a trend that is said to change most is refused when it does not", () => {
  assert.throws(
    () =>
      read(
        time(
          [
            [
              1,
              1,
              1,
              2,
              2,
              2,
            ],
            [
              1,
              1,
              1,
              9,
              9,
              9,
            ],
          ],
          {
            claims: {
              ends: 3,
              most: true,
              series: [
                "S0",
              ],
            },
          },
        ),
      ),
    /S1 changes as much as S0/,
  );
});
test("the difference in a table is that of the numbers beside it", () => {
  const cells = text(
    F.table(
      [
        of(
          [
            10.4,
            10.4,
          ],
          [
            35.6,
            35.6,
          ],
        ),
        of(
          [
            0.5,
            0.5,
          ],
          [
            0.9,
            0.9,
          ],
          {
            measure: "n",
          },
        ),
      ],
      {
        label: "x",
      },
    ),
  );
  assert.match(cells, /10\.4 .*35\.6 .*\+25\.2 ms/);
});
const words = {
  difference: "{word} {unit} to read",
  percent: "{word} to read",
  verb: "it is",
  ways: [
    "slow",
    "fast",
  ],
  whole: "{word} to read a file",
  words: [
    "slower",
    "faster",
  ],
};
const pieces = of(
  [
    10,
    11,
    12,
  ],
  [
    30,
    31,
    32,
  ],
  {
    ...named(
      {
        name: "one",
      },
      {
        name: "two",
      },
      [
        [
          10,
          11,
          12,
        ],
        [
          30,
          31,
          32,
        ],
      ],
    ),
    conditions: [
      {
        long: "on a test bench",
        short: "bench",
      },
    ],
    words,
  },
);
test("a canvas takes its words from the reading, and no others", () => {
  const d = read(pieces),
    [slide] = R.canvas(d, "slide"),
    said = (o = {}) => {
      const p = {
        ...slide,
        ...o,
      };
      return `${p.claim} ${p.proof} ${p.label.join(" ")}`;
    };
  assert.equal(
    text(said()),
    "20 ms faster to read a file with two than with one: 31 ms, not 11. No run of one is as fast. Each line is a run, from the lowest; each value is the median of the 3. On a test bench.",
  );
  R.gate(d, R.esc(said()), "slide");
  for (const [o, lost] of [
    [
      {
        proof: slide.proof.replace("31", "11").replace("not 11", "not 31"),
      },
      "",
    ],
    [
      {
        proof: slide.proof.replace(/No run.*/, "The runs of the two mix."),
      },
      "",
    ],
    [
      {
        proof: `${slide.proof} two wins.`,
      },
      null,
    ],
    [
      {
        claim: "20 ms slower",
      },
      "",
    ],
    [
      {
        label: [
          slide.label[0],
          "Not only on a bench.",
        ],
      },
      "",
    ],
    [
      {
        label: [
          slide.label[0].replace("median", "middle"),
          slide.label[1],
        ],
      },
      "the statistic",
    ],
    [
      {
        proof: slide.proof.replaceAll("one", "it"),
      },
      'the name "one"',
    ],
  ])
    if (lost === null)
      assert.throws(() => R.gate(d, R.esc(said(o)), "slide"), /adds/);
    else
      assert.throws(
        () => R.gate(d, R.esc(said(o)), "slide"),
        new RegExp(lost || "are not those of its reading"),
      );
});
test("a cover names the measure, or is refused", () => {
  const d = read(pieces),
    { words: _, ...mute } = pieces;
  for (const { proof: rows } of R.canvas(d, "cover"))
    assert.match(rows[0], /to read/);
  assert.throws(() => R.canvas(read(mute), "cover"), /no words for a canvas/);
  assert.throws(
    () =>
      read({
        ...pieces,
        words: {
          ...words,
          percent: "slower to read",
        },
      }),
    /\{word\}/,
  );
});
test("an image without its statistic is refused", () => {
  const d = read(pieces),
    whole = `${R.image(d).head} ${F.comparison(pieces, {
      alone: true,
    })}`;
  R.gate(d, whole, "image");
  assert.throws(
    () => R.gate(d, whole.replace("median of ", ""), "image"),
    /leaves out the statistic "median"/,
  );
  assert.throws(
    () => R.gate(d, whole.replaceAll(">two", ">2"), "image"),
    /leaves out the name "two"/,
  );
});
test("a count over a table says that a yes or a no is not in it", () => {
  const { sound, table } = JSON.parse(
      fs.readFileSync(`${import.meta.dirname}/cases.json`),
    ),
    said = (list) => R.tally(list.map((r) => read(r))).proof;
  assert.match(
    said(sound),
    /1 of 6 differences holds.*The 2 with a yes or a no are not counted\./,
  );
  assert.doesNotMatch(said(table), /yes or a no/);
});
