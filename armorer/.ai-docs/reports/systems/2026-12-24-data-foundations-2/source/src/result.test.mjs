// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import assert from "node:assert/strict";
import { test } from "node:test";
import { judge, lacks, proof, read, title } from "./result.mjs";

const of = (a, b, o = {}) => ({
  conditions: [],
  each: "run",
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
    "+897 ms",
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
  assert.match(proof(three), /with c, 10 with a/);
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
      /does not say why/,
    ],
    [
      {
        conditions: [],
        each: "run",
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
test("a piece that leaves out a name or a condition is refused", () => {
  const d = read(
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
        conditions: [
          {
            long: "on a processor without AES",
            short: "no AES",
          },
        ],
      },
    ),
  );
  assert.throws(
    () => lacks(d, "+10 ms: two 20, median of 2"),
    /"one".*without AES/,
  );
  assert.deepEqual(lacks(d, "+10 ms: two 20, one 10, median of 2, no AES"), []);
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
