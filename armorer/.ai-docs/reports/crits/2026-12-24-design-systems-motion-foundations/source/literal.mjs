// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { end, open } from "./lab.mjs";

const A = "cubic-bezier(0.2, 0.7, 0.2, 1)";
const G = "cubic-bezier(0.25, 0, 0.2, 1)";
const always = {
  "fade-curve": A,
  "fade-delay": "0ms",
  "fade-duration": "100ms",
  "line-rest-1": "1px",
  "line-rest-2": "5px",
  "line-rest-3": "10px",
  "line-width": "1px",
};
const none = Object.fromEntries(
  [
    "gather",
    "light",
    "settle",
  ].flatMap((p) => [
    [
      `signature-${p}-duration`,
      "0ms",
    ],
    [
      `signature-${p}-delay`,
      "0ms",
    ],
    [
      `signature-${p}-curve`,
      G,
    ],
  ]),
);
const still = {
  ...always,
  ...none,
  "arrive-curve": A,
  "arrive-delay": "0ms",
  "arrive-duration": "100ms",
  "leave-curve": A,
  "leave-delay": "0ms",
  "leave-duration": "0ms",
  "line-start-1": "1px",
  "line-start-2": "5px",
  "line-start-3": "10px",
};
const moving = {
  ...still,
  "arrive-duration": "240ms",
  "leave-duration": "160ms",
  "line-start-1": "8px",
  "line-start-2": "17px",
  "line-start-3": "28px",
};
const brand = {
  ...moving,
  "signature-gather-duration": "1820ms",
  "signature-light-delay": "260ms",
  "signature-light-duration": "1560ms",
  "signature-settle-delay": "1820ms",
  "signature-settle-duration": "780ms",
};
const want = {
  brand,
  evidence: still,
  product: moving,
};
let faults = 0,
  values = 0,
  cases = 0;
for (const motion of [
  "full",
  "reduced",
]) {
  const page = await open({
    motion,
    page: "evidence",
  });
  for (const outer of [
    "evidence",
    "product",
    "brand",
  ])
    for (const inner of [
      null,
      "evidence",
      "product",
      "brand",
    ]) {
      const table = motion === "reduced" ? still : want[inner ?? outer];
      const got = await page.evaluate(
        ([o, i, names]) => {
          document.documentElement.dataset.context = o;
          const part = document.createElement("section");
          if (i) part.dataset.context = i;
          document.body.append(part);
          const s = getComputedStyle(part);
          const out = Object.fromEntries(
            names.map((n) => [
              n,
              s.getPropertyValue(`--motion-${n}`).trim(),
            ]),
          );
          part.remove();
          return out;
        },
        [
          outer,
          inner,
          Object.keys(table),
        ],
      );
      cases++;
      for (const [n, v] of Object.entries(table)) {
        values++;
        if (got[n] !== v) {
          faults++;
          if (faults < 5)
            console.log(motion, outer, inner, n, got[n], "wanted", v);
        }
      }
    }
}
console.log(
  JSON.stringify({
    cases,
    faults,
    values,
  }),
);
await end();
