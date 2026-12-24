// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { at, click, each, end, hold, open } from "./lab.mjs";

const cases = [
  [
    "dialog-390-double",
    {
      css: ":root{font-size:200%}",
      h: 844,
      scale: 2,
      theme: "light",
      w: 390,
    },
  ],
  [
    "dialog-320-light",
    {
      h: 640,
      scale: 2,
      theme: "light",
      w: 320,
    },
  ],
  [
    "dialog-1440-light",
    {
      theme: "light",
    },
  ],
];
const seen = await each(cases, async ([name, options]) => {
  const page = await open({
    page: "product",
    ...options,
  });
  await hold(page);
  await click(page, "[data-ask]");
  await at(page, 400);
  const fits = await page.evaluate(() => {
    const [d, i] = [
      document.querySelector("dialog"),
      document.querySelector(".inside"),
    ];
    const r = document.querySelector(".round.r3").getBoundingClientRect();
    return {
      focus: document.activeElement.textContent,
      inside: [
        i.clientHeight,
        i.scrollHeight,
      ],
      outer: [
        r.left,
        r.top,
        innerWidth - r.right,
        innerHeight - r.bottom,
      ].map((n) => Math.round(n)),
      overflows: d.scrollWidth > d.clientWidth + 22,
      wide: document.documentElement.scrollWidth - innerWidth,
    };
  });
  await page.screenshot({
    path: `out/rest/${name}.png`,
  });
  await page.close();
  return {
    name,
    ...fits,
  };
});
for (const one of seen) console.log(JSON.stringify(one));
await end();
