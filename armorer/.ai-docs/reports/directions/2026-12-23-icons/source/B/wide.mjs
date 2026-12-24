// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import {
  arc,
  bang,
  disc,
  eye,
  fill,
  line,
  poly,
  rect,
} from "./draw/geometry.mjs";

const square = rect(1, 1, 14, 14, 2),
  frame = square + rect(2.5, 2.5, 11, 11, 0.5);
const tri = [
    [
      8,
      0.4,
    ],
    [
      16,
      15,
    ],
    [
      0,
      15,
    ],
  ],
  solidTri = poly(tri, 1.25);
const triIn = poly(
  [
    [
      8,
      3.55,
    ],
    [
      13.45,
      13.5,
    ],
    [
      2.55,
      13.5,
    ],
  ],
  0,
);
const oct = poly(
  [
    [
      5.1,
      1,
    ],
    [
      10.9,
      1,
    ],
    [
      15,
      5.1,
    ],
    [
      15,
      10.9,
    ],
    [
      10.9,
      15,
    ],
    [
      5.1,
      15,
    ],
    [
      1,
      10.9,
    ],
    [
      1,
      5.1,
    ],
  ],
  0.75,
);
const cross =
  line([
    [
      5,
      5,
    ],
    [
      11,
      11,
    ],
  ]) +
  line([
    [
      11,
      5,
    ],
    [
      5,
      11,
    ],
  ]);
const ring = disc(7) + disc(5.5);
const checkIn = line([
  [
    4.9,
    8.2,
  ],
  [
    7.1,
    10.5,
  ],
  [
    11.1,
    5.6,
  ],
]);
const checkBig = line([
  [
    2.6,
    7.4,
  ],
  [
    6.2,
    11,
  ],
  [
    13.4,
    2.6,
  ],
]);
const E = fill(square, bang(4)),
  W = fill(solidTri, bang(6, 4, 1.25)),
  I = fill(ring, eye(4.4));
const Wline = fill(solidTri, triIn, bang(6.2, 3.4, 1.1));
const Oline = fill(
  oct,
  poly(
    [
      [
        5.7,
        2.5,
      ],
      [
        10.3,
        2.5,
      ],
      [
        13.5,
        5.7,
      ],
      [
        13.5,
        10.3,
      ],
      [
        10.3,
        13.5,
      ],
      [
        5.7,
        13.5,
      ],
      [
        2.5,
        10.3,
      ],
      [
        2.5,
        5.7,
      ],
    ],
    0,
  ),
  checkIn,
);
const Isq = fill(frame, eye(4.4));
const underlined = fill(
  line([
    [
      3.2,
      6.2,
    ],
    [
      6.6,
      9.6,
    ],
    [
      12.8,
      2.4,
    ],
  ]),
  rect(1, 13.5, 14, 1.5),
);
const first = {
  "1 two steps, known outlines": {
    signs: {
      error: fill(oct, bang(4)),
      information: Isq,
      success: fill(ring, checkIn),
      warning: W,
    },
  },
  "2 two steps, error alone": {
    signs: {
      error: E,
      information: I,
      success: Oline,
      warning: Wline,
    },
  },
  "3 three steps, warning in line": {
    signs: {
      error: E,
      information: I,
      success: underlined,
      warning: Wline,
    },
  },
  "4 four steps, a line under": {
    signs: {
      error: E,
      information: I,
      success: underlined,
      warning: W,
    },
  },
  "5 one square, filled by level": {
    signs: {
      error: E,
      information: Isq,
      success: fill(
        line([
          [
            4.4,
            7.4,
          ],
          [
            7.1,
            10.1,
          ],
          [
            12,
            4.2,
          ],
        ]),
        "M1 10v3a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2v-3h-1.5v3a.5.5 0 0 1-.5.5H3a.5.5 0 0 1-.5-.5v-3z",
      ),
      warning: fill(
        square,
        "M2.5 8V3a.5.5 0 0 1 .5-.5h10a.5.5 0 0 1 .5.5v5z",
        rect(7.25, 4, 1.5, 4),
        rect(7.25, 8, 1.5, 1),
        rect(7.25, 10.5, 1.5, 1.5),
      ),
    },
  },
  "6 warning with a solid foot": {
    signs: {
      error: E,
      information: I,
      success: fill(
        arc(7, 0, 180),
        line([
          [
            4.6,
            6.6,
          ],
          [
            7.2,
            9.3,
          ],
          [
            12.6,
            2.6,
          ],
        ]),
      ),
      warning: fill(
        solidTri,
        poly(
          [
            [
              8,
              3.55,
            ],
            [
              11.6,
              10.1,
            ],
            [
              4.4,
              10.1,
            ],
          ],
          0,
        ),
        rect(7.25, 6, 1.5, 3),
        rect(7.25, 11.6, 1.5, 1.5),
      ),
    },
  },
  "7 less ink, smaller too": {
    signs: {
      error: fill(rect(0, 0, 16, 16, 2), bang(3.75, 5.25)),
      information: fill(disc(6) + disc(4.5), eye(5, 3.5, 1)),
      success: fill(
        line([
          [
            4.4,
            8,
          ],
          [
            7,
            10.6,
          ],
          [
            11.8,
            5,
          ],
        ]),
      ),
      warning: fill(
        poly(
          [
            [
              8,
              1.4,
            ],
            [
              15,
              14,
            ],
            [
              1,
              14,
            ],
          ],
          1.25,
        ),
        bang(6.2, 3.6, 1.1),
      ),
    },
  },
  "8 a cross for the error": {
    signs: {
      error: fill(
        square,
        line([
          [
            4.6,
            4.6,
          ],
          [
            11.4,
            11.4,
          ],
        ]).replace("Z", "Z"),
        line([
          [
            11.4,
            4.6,
          ],
          [
            8.53,
            7.47,
          ],
        ]),
        line([
          [
            7.47,
            8.53,
          ],
          [
            4.6,
            11.4,
          ],
        ]),
      ),
      information: I,
      success: fill(
        arc(7, 20, 160),
        line([
          [
            4,
            6.6,
          ],
          [
            7,
            9.6,
          ],
          [
            12.6,
            2.8,
          ],
        ]),
      ),
      warning: W,
    },
  },
  "9 solid circle, line square": {
    signs: {
      error: fill(disc(7.25), bang(4)),
      information: Isq,
      success: fill(
        line([
          [
            4,
            6.4,
          ],
          [
            6.9,
            9.3,
          ],
          [
            12.6,
            2.6,
          ],
        ]),
        "M1 7v6a2 2 0 0 0 2 2h6v-1.5H3a.5.5 0 0 1-.5-.5V7z",
      ),
      warning: W,
    },
  },
  "10 success in brackets": {
    signs: {
      error: E,
      information: I,
      success: fill(
        "M4 2H1v12h3v-1.5H2.5v-9H4zM12 2h3v12h-3v-1.5h1.5v-9H12z",
        checkIn,
      ),
      warning: W,
    },
  },
  "11 success in parentheses": {
    signs: {
      error: E,
      information: I,
      success: fill(arc(7, 135, 225), arc(7, -45, 45), checkIn),
      warning: W,
    },
  },
  "12 as many lines as it asks": {
    signs: {
      error: E,
      information: fill(frame, eye(4.4)),
      success: fill(checkBig),
      warning: fill(
        ring,
        disc(7.9),
        disc(7.9),
        arc(3.9, 0, 359.9, 0.9),
        rect(7.25, 5.4, 1.5, 3),
        rect(7.25, 9.2, 1.5, 1.4),
      ),
    },
  },
  "13 broken ring for success": {
    signs: {
      error: E,
      information: Isq,
      success: fill(
        ...[
          0,
          60,
          120,
          180,
          240,
          300,
        ].map((a) => arc(7, a + 14, a + 46)),
        checkIn,
      ),
      warning: W,
    },
  },
  "14 marks alone when nothing is asked": {
    signs: {
      error: E,
      information: fill(eye(2, 8, 2)),
      success: fill(checkBig),
      warning: W,
    },
  },
  "15 half a square for the warning": {
    signs: {
      error: E,
      information: I,
      success: fill(
        arc(7, 0, 180),
        line([
          [
            4.6,
            6.6,
          ],
          [
            7.2,
            9.3,
          ],
          [
            12.6,
            2.6,
          ],
        ]),
      ),
      warning: fill(
        rect(1, 5, 14, 7, 2),
        rect(4, 7.75, 4.5, 1.5),
        rect(10.25, 7.75, 1.5, 1.5),
      ),
    },
  },
  "16 four steps, half a ring": {
    signs: {
      error: E,
      information: I,
      success: fill(
        arc(7, 0, 180),
        line([
          [
            4.6,
            6.6,
          ],
          [
            7.2,
            9.3,
          ],
          [
            12.6,
            2.6,
          ],
        ]),
      ),
      warning: W,
    },
  },
};

const half = (check, ...more) => fill(arc(7, 0, 180), check, ...more);
const with4 = (success, warning = W, error = E, information = I) => ({
  signs: {
    error,
    information,
    success,
    warning,
  },
});
const second = {
  "17 half ring, check inside": with4(
    half(
      line([
        [
          4.9,
          6.4,
        ],
        [
          7.3,
          8.9,
        ],
        [
          11.3,
          4,
        ],
      ]),
    ),
  ),
  "18 half ring, long check": with4(
    half(
      line([
        [
          4.6,
          6.4,
        ],
        [
          7.4,
          9.3,
        ],
        [
          13,
          2.2,
        ],
      ]),
    ),
  ),
  "19 half ring, large check": with4(
    half(
      line([
        [
          3.6,
          5.4,
        ],
        [
          7.2,
          9.2,
        ],
        [
          13.2,
          1.8,
        ],
      ]),
    ),
  ),
  "20 a quarter of the ring": with4(
    fill(
      arc(7, 45, 135),
      line([
        [
          3.4,
          6.4,
        ],
        [
          6.8,
          10,
        ],
        [
          13,
          2.4,
        ],
      ]),
    ),
  ),
  "21 half ring on the left": with4(
    fill(
      arc(7, 90, 270),
      line([
        [
          5,
          8,
        ],
        [
          7.6,
          10.7,
        ],
        [
          13.6,
          3.4,
        ],
      ]),
    ),
  ),
  "22 a line under, large check": with4(
    fill(
      line([
        [
          2.8,
          6,
        ],
        [
          6.6,
          9.9,
        ],
        [
          13.4,
          1.8,
        ],
      ]),
      rect(1, 13.5, 14, 1.5),
    ),
  ),
  "23 a short line under": with4(
    fill(
      line([
        [
          2.8,
          6,
        ],
        [
          6.6,
          9.9,
        ],
        [
          13.4,
          1.8,
        ],
      ]),
      rect(3.5, 13.5, 9, 1.5),
    ),
  ),
  "24 lines above and under": with4(
    fill(
      line([
        [
          4.4,
          8,
        ],
        [
          7,
          10.6,
        ],
        [
          11.8,
          5,
        ],
      ]),
      rect(1, 1, 14, 1.5),
      rect(1, 13.5, 14, 1.5),
    ),
  ),
  "25 half a square in line": with4(
    fill(
      "M1 8v5a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8h-1.5v5a.5.5 0 0 1-.5.5H3a.5.5 0 0 1-.5-.5V8z",
      line([
        [
          4.6,
          6.4,
        ],
        [
          7.4,
          9.3,
        ],
        [
          13,
          2.2,
        ],
      ]),
    ),
    W,
    E,
    Isq,
  ),
  "26 warning, half on the diagonal": with4(
    half(
      line([
        [
          4.6,
          6.4,
        ],
        [
          7.4,
          9.3,
        ],
        [
          13,
          2.2,
        ],
      ]),
    ),
    fill(
      poly(
        [
          [
            1,
            0,
          ],
          [
            16,
            15,
          ],
          [
            1,
            15,
          ],
        ],
        1.25,
      ),
      bang(6.2, 3.8, 1.2, 4),
    ),
  ),
  "27 warning, half circle solid": with4(
    half(
      line([
        [
          4.6,
          6.4,
        ],
        [
          7.4,
          9.3,
        ],
        [
          13,
          2.2,
        ],
      ]),
    ),
    fill("M.5 13.5V11a7.5 7.5 0 0 1 15 0v2.5z", bang(5.2, 3.6, 1.2)),
  ),
  "28 warning in the same 14": with4(
    half(
      line([
        [
          4.6,
          6.4,
        ],
        [
          7.4,
          9.3,
        ],
        [
          13,
          2.2,
        ],
      ]),
    ),
    fill(
      poly(
        [
          [
            8,
            1,
          ],
          [
            15,
            15,
          ],
          [
            1,
            15,
          ],
        ],
        1,
      ),
      bang(6.8, 3.6, 1.1),
    ),
  ),
};
export const versions = process.env.SHEET === "2" ? second : first;
