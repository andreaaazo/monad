// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";
import * as F from "./k/src/figure.mjs";

const D = JSON.parse(fs.readFileSync("k/src/cases.json"));
const R = (a, b, o = {}) => ({
  better: "less",
  groups: [
    {
      name: "A",
      runs: a,
    },
    {
      name: "B",
      runs: b,
    },
  ],
  measure: "m",
  rule: {
    apart: true,
    percent: 10,
  },
  unit: "ms",
  ...o,
});
const vals = (h) =>
  [
    ...h.matchAll(/<tr role="row" class="d-group.*?<\/tr>/gs),
  ].map((t) =>
    [
      ...t[0].matchAll(
        /--v:([-\w.]+)"><span class="d-value[^>]*>(.*?)<\/span>(?:<\/b><\/span>)?<\/td>/gs,
      ),
    ].map(
      (m) => m[1] + "=" + m[2].replace(/<[^>]*>/g, "").replace(/\u00a0/g, " "),
    ),
  );
const foot = (h) => h.match(/d-scale">(.*?)<\/p>/)[1];
console.log(
  "even 4",
  vals(
    F.comparison(
      R(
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
    ),
  ),
);
console.log(
  "even 2",
  vals(
    F.comparison(
      R(
        [
          100,
          200,
        ],
        [
          300,
          500,
        ],
      ),
    ),
  ),
);
for (const k of [
  "ten",
  "many",
  "three",
])
  for (const g of D[k].groups) {
    const s = F.up(g.runs),
      m = (s.length >> 1) - 1;
    console.log(k, g.name, "run", m + 1, "is", s[m], "written", F.median(s));
  }
for (const [a, b] of [
  [
    1,
    0.9,
  ],
  [
    100,
    90,
  ],
  [
    100,
    110,
  ],
  [
    1,
    1.1,
  ],
  [
    0.3,
    0.27,
  ],
  [
    0.7,
    0.63,
  ],
  [
    66,
    59.4,
  ],
  [
    7,
    6.3,
  ],
  [
    3,
    2.7,
  ],
  [
    2.3,
    2.07,
  ],
  [
    4.1,
    3.69,
  ],
  [
    33,
    36.3,
  ],
  [
    540,
    486,
  ],
]) {
  const v = F.verdict(
    R(
      [
        a,
        a,
        a,
      ],
      [
        b,
        b,
        b,
      ],
    ),
  );
  console.log(
    "10% exact",
    a,
    b,
    v.why,
    F.change(
      R(
        [
          a,
          a,
          a,
        ],
        [
          b,
          b,
          b,
        ],
      ),
    ),
  );
}
let n = 0,
  bad = 0;
for (let i = 1; i <= 1000; i++) {
  const a = i / 100,
    b = Number((a * 0.9).toFixed(3));
  n++;
  if (
    !F.verdict(
      R(
        [
          a,
          a,
        ],
        [
          b,
          b,
        ],
      ),
    ).holds
  )
    bad++;
}
console.log("exact 10% down on 0.01..10.00:", bad, "of", n, "refused");
bad = 0;
for (let i = 1; i <= 1000; i++) {
  const a = i / 100,
    b = Number((a * 1.1).toFixed(3));
  if (
    !F.verdict(
      R(
        [
          a,
          a,
        ],
        [
          b,
          b,
        ],
      ),
    ).holds
  )
    bad++;
}
console.log("exact 10% up:", bad, "of 1000 refused");
console.log(
  "zero base",
  F.change(
    R(
      [
        0,
        0,
        0,
      ],
      [
        5,
        5,
        5,
      ],
    ),
  ),
  "|",
  F.change(
    R(
      [
        0,
        0,
        0,
      ],
      [
        0,
        0,
        0,
      ],
    ),
  ),
);
console.log(
  "all zero",
  F.comparison(
    R(
      [
        0,
        0,
        0,
      ],
      [
        0,
        0,
        0,
      ],
    ),
  ).match(/--v:[^"]*/g),
);
console.log(
  "negative",
  vals(
    F.comparison(
      R(
        [
          -5,
          -4,
          -3,
        ],
        [
          4,
          5,
          6,
        ],
      ),
    ),
  ),
  vals(
    F.comparison(
      R(
        [
          -5,
          -4,
          -3,
        ],
        [
          -9,
          -8,
          -7,
        ],
      ),
    ),
  ),
);
console.log(
  "no better",
  F.change(
    R(
      [
        1,
        1,
        1,
      ],
      [
        2,
        2,
        2,
      ],
      {
        better: undefined,
      },
    ),
  ),
  F.change(
    R(
      [
        2,
        2,
        2,
      ],
      [
        1,
        1,
        1,
      ],
      {
        better: undefined,
      },
    ),
  ),
);
console.log(
  "one v many",
  F.change(
    R(
      [
        5,
      ],
      [
        9,
        9,
        9,
      ],
    ),
  ),
  foot(
    F.comparison(
      R(
        [
          5,
        ],
        [
          9,
          9,
          9,
        ],
      ),
    ),
  ),
);
console.log(
  "apart false",
  F.verdict(
    R(
      [
        1,
        2,
        3,
      ],
      [
        2.5,
        9,
        10,
      ],
      {
        rule: {
          apart: false,
          percent: 10,
        },
      },
    ),
  ).why,
);
const three = {
  ...R(
    [
      10,
      10,
      10,
    ],
    [
      10,
      10,
      10,
    ],
  ),
  groups: [
    {
      name: "A",
      runs: [
        10,
        10,
        10,
      ],
    },
    {
      name: "B",
      runs: [
        10,
        10,
        11,
      ],
    },
    {
      name: "C",
      runs: [
        2,
        2,
        2,
      ],
    },
  ],
};
console.log(
  "three: C is 80% less",
  F.verdict(three).why,
  /d-step/.test(F.comparison(three)),
);
console.log(
  "fragments",
  F.change(D.table.find((r) => /fragments/.test(r.unit))),
);
console.log(
  "no percent",
  F.verdict(
    R(
      [
        1,
        1,
      ],
      [
        9,
        9,
      ],
      {
        rule: {
          apart: true,
        },
      },
    ),
  ).why,
  "| no rule",
);
try {
  F.verdict(
    R(
      [
        1,
        1,
      ],
      [
        9,
        9,
      ],
      {
        rule: undefined,
      },
    ),
  );
} catch (e) {
  console.log(e.message);
}
console.log(
  "quote",
  F.comparison(
    R(
      [
        1,
        1,
      ],
      [
        9,
        9,
      ],
      {
        measure: 'a "b" <c>',
      },
    ),
  ).match(/aria-label="[^>]*>/)[0],
);
const U = [
  R(
    [
      1,
      2,
      3,
    ],
    [
      4,
      5,
      6,
    ],
  ),
  R(
    [
      1,
      2,
      3,
      4,
      5,
      6,
      7,
      8,
      9,
      10,
    ],
    [
      14,
      15,
      16,
    ],
    {
      measure: "n",
    },
  ),
];
console.log(
  "table head",
  F.table(U, {
    label: "l",
    names: [
      "A",
      "B",
    ],
  }).match(/[^>]*runs each/)[0],
);
for (const m of [
  "slide",
  "cover",
  "sheet",
]) {
}
const L = {
  cover: [
    366,
    420,
    70,
    56,
    18,
    6,
    8,
    3,
  ],
  sheet: [
    296,
    330,
    25,
    16,
    5.333,
    1.778,
    3.556,
    1,
  ],
  slide: [
    1064,
    690,
    56,
    36,
    12,
    4,
    8,
    2,
  ],
};
const S = (r, m) => {
  const [w, h, l, t, a, b, c, d] = L[m];
  try {
    const s = F.shape(r, {
      height: h,
      line: l,
      medium: m,
      names: m != "cover",
      runs: {
        gap: b,
        thickness: a,
      },
      small: {
        gap: d,
        thickness: c,
      },
      text: t,
      width: w,
    });
    return `ok ${s.why} levels ${s.levels.map((x) => x.value + "@" + x.y)} left ${s.left}`;
  } catch (e) {
    return "REFUSED " + e.message;
  }
};
const long = (o) => {
  const r = R(
    [
      1000000,
      1100000,
      1200000,
    ],
    [
      2000000,
      2100000,
      2200000,
    ],
    {
      unit: "MiB/s",
      ...o,
    },
  );
  r.groups[0].name = "disko default with LUKS2 and Btrfs";
  r.groups[1].name = "monados with the hibernation profile";
  return r;
};
const T = {
  empty: R(
    [],
    [
      50,
      51,
      52,
    ],
  ),
  equal: R(
    [
      5,
      5,
      5,
    ],
    [
      5,
      5,
      5,
    ],
  ),
  even: R(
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
  long: long(),
  neg: R(
    [
      -5,
      -4,
      -3,
    ],
    [
      4,
      5,
      6,
    ],
  ),
  one: R(
    [
      100,
    ],
    [
      50,
      51,
      52,
    ],
  ),
  seven: R(
    [
      1000000,
      1234567,
      1300000,
    ],
    [
      2000000,
      2100000,
      2200000,
    ],
    {
      unit: "per second",
    },
  ),
  three,
  tie: R(
    [
      10,
      10,
      10,
    ],
    [
      9,
      9,
      9,
    ],
  ),
  zero: R(
    [
      0,
      0,
      0,
    ],
    [
      0,
      0,
      0,
    ],
  ),
};
for (const [k, r] of Object.entries(T))
  for (const m in L) console.log(k, m, S(r, m));
