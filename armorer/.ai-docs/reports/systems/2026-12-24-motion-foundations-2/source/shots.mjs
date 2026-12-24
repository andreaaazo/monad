// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";
import { begin, near } from "./acts.mjs";
import { at, each, end } from "./lab.mjs";

const [part, out] = process.argv.slice(2);
fs.mkdirSync(out, {
  recursive: true,
});
const LEAVES = [
  0,
  17,
  33,
  50,
  83,
  160,
];
const COMES = [
  0,
  33,
  67,
  120,
  200,
  240,
];
const LOOKS = [
  [
    "light",
    {
      theme: "light",
    },
  ],
  [
    "dark",
    {
      theme: "dark",
    },
  ],
  [
    "less",
    {
      motion: "reduced",
      theme: "light",
    },
  ],
];
const double = ":root { font-size: 200% }";
const margin = (px) =>
  `.page { padding-left: ${px}px !important; padding-right: ${px}px !important; }`;
const phone = {
  h: 844,
  scale: 2,
  w: 390,
};
const old = `:root, [data-context] { --motion-line-rest-2: 5px !important; }`;
const PARTS = {
  acts: [
    ...LOOKS.flatMap(([look, options]) => [
      [
        "remove",
        look,
        options,
        LEAVES,
      ],
      [
        "restore",
        look,
        options,
        COMES,
      ],
      [
        "choose",
        look,
        options,
        COMES,
      ],
      [
        "fail",
        look,
        options,
        COMES,
      ],
    ]),
    ...LOOKS.slice(1, 3).map(([look, options]) => [
      "note-brand-close",
      look,
      options,
      LEAVES,
    ]),
    [
      "add",
      "light",
      {},
      [
        0,
        33,
      ],
    ],
    [
      "wrong",
      "dark",
      {
        theme: "dark",
      },
      [
        0,
        33,
      ],
    ],
    [
      "add",
      "less",
      {
        motion: "reduced",
      },
      [
        0,
      ],
    ],
  ],
  forced: [
    "light",
    "dark",
  ].flatMap((system) =>
    [
      "choose",
      "remove",
      "dialog",
      "note-evidence",
    ].map((act) => [
      act,
      `forced-${system}`,
      {
        forced: true,
        reach: act === "note-evidence" ? near("[data-note]") : undefined,
        system,
      },
      [
        act === "dialog" || act === "note-evidence" ? 240 : 0,
      ],
    ]),
  ),
  phone: [
    [
      "remove",
      "phone",
      {
        ...phone,
        reach: near("[data-ask]"),
      },
      [
        0,
      ],
    ],
    [
      "remove",
      "phone-near",
      {
        ...phone,
        reach: near('[data-run="boot"]'),
      },
      [
        0,
      ],
    ],
    [
      "remove",
      "phone-double",
      {
        ...phone,
        css: double,
        reach: near("[data-ask]"),
      },
      [
        0,
      ],
    ],
    [
      "remove",
      "phone-less",
      {
        ...phone,
        motion: "reduced",
        reach: near('[data-run="boot"]'),
      },
      [
        0,
      ],
    ],
    [
      "add",
      "phone",
      {
        ...phone,
        reach: near("[data-add]"),
      },
      [
        0,
      ],
    ],
    ...[
      16,
      12,
      11,
      10,
      8,
      4,
    ].map((px) => [
      "choose",
      `room-${px}`,
      {
        ...phone,
        css: margin(px),
        reach: near('[data-run="disks"]'),
      },
      [
        0,
        33,
      ],
    ]),
    [
      "dialog",
      "phone",
      phone,
      [
        0,
        240,
      ],
    ],
  ],
  rest: [
    1,
    2,
  ].flatMap((scale) =>
    [
      "light",
      "dark",
    ].flatMap((theme) =>
      [
        [
          "now",
          {},
        ],
        [
          "old",
          {
            css: old,
          },
        ],
      ].flatMap(([when, more]) => [
        [
          "dialog",
          `${when}-${theme}-${scale}`,
          {
            scale,
            theme,
            ...more,
          },
          [
            240,
          ],
        ],
        [
          "note-evidence",
          `${when}-${theme}-${scale}`,
          {
            reach: near("[data-note]"),
            scale,
            theme,
            ...more,
          },
          [
            240,
          ],
        ],
      ]),
    ),
  ),
};
const told = [];
await each(
  PARTS[part],
  async ([act, look, options, times]) => {
    const page = await begin(act, options);
    const box = await page.evaluate(() => {
      const list =
        document.querySelector(".runs, form") ??
        document.querySelector("[data-note]");
      const { left, top } = list.getBoundingClientRect();
      return {
        left: Math.round(left),
        top: Math.round(top),
      };
    });
    for (const time of times) {
      await at(page, time);
      await page.screenshot({
        path: `${out}/${act}-${look}-${time}.png`,
      });
    }
    told.push({
      act,
      box,
      look,
    });
    await page.close();
  },
  3,
);
fs.writeFileSync(`${out}/${part}.json`, JSON.stringify(told));
await end();
