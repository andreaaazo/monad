// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { readFile, writeFile } from "node:fs/promises";
import { launch } from "./browser.mjs";
import { jumpsOf, sweep } from "./jumps.mjs";

const [program, base, out] = process.argv.slice(2);
const LETTERS = [
  "a",
  "b",
  "c",
];
const CASES = {
  article: "view=full",
  benchmark: "view=full",
  controls: "",
  dashboard: "view=full",
  desktop: "view=full",
  form: "view=errors",
  landing: "view=full",
  settings: "view=full",
};
const WINDOWS = [
  [
    320,
    640,
  ],
  [
    390,
    844,
  ],
  [
    768,
    1024,
  ],
  [
    960,
    600,
  ],
  [
    1024,
    768,
  ],
  [
    1280,
    800,
  ],
  [
    1440,
    900,
  ],
  [
    1920,
    1080,
  ],
  [
    2560,
    1440,
  ],
];
const PAGES = [
  "article",
  "benchmark",
  "dashboard",
  "form",
  "landing",
  "settings",
];
const NAMES = [
  [
    "seen",
    "Words in the first window",
  ],
  [
    "tall",
    "Length of the page, px",
  ],
  [
    "used",
    "Area that holds content, %",
  ],
  [
    "lineMiddle",
    "Characters in a line of text, median",
  ],
  [
    "lineLongest",
    "Characters in the longest line of text",
  ],
  [
    "sides",
    "Sides of edges drawn in the first window",
  ],
  [
    "boxes",
    "Closed boxes in the first window",
  ],
  [
    "cutWords",
    "Words cut or reached by scrolling sideways",
  ],
  [
    "cutCode",
    "Words of code cut or reached by scrolling sideways",
  ],
  [
    "cutFields",
    "Fields with a value longer than themselves",
  ],
  [
    "overflow",
    "The page itself scrolls sideways, px",
  ],
];
const probe = await readFile(new URL("probe.js", import.meta.url), "utf8");
const browser = await launch(program);
const page = await browser.open();
const open = async (name, letter, [width, height], more = "") => {
  await page.size(width, height);
  await page.go(
    new URL(
      `${name}.html?${CASES[name]}&all=${letter}&motion=reduced${more}`,
      base,
    ).href,
  );
  await page.evaluate(probe);
};
const take = () => page.evaluate("ARMORER_PROBE()");
const measures = {};
const larger = {};
const jumps = {};
for (const name of Object.keys(CASES)) {
  measures[name] = {};
  larger[name] = {};
  for (const window of WINDOWS) measures[name][window[0]] = {};
  for (const letter of LETTERS) {
    for (const window of WINDOWS) {
      await open(name, letter, window);
      measures[name][window[0]][letter] = await take();
    }
    await page.say("Page.setFontSizes", {
      fontSizes: {
        fixed: 26,
        standard: 32,
      },
    });
    larger[name][letter] = {};
    for (const window of [
      WINDOWS[0],
      WINDOWS[5],
    ]) {
      await open(name, letter, window);
      larger[name][letter][window[0]] = await take();
    }
    await page.say("Page.setFontSizes", {
      fontSizes: {
        fixed: 13,
        standard: 16,
      },
    });
  }
}
for (const name of PAGES) {
  jumps[name] = {};
  for (const letter of LETTERS) {
    await open(
      name,
      letter,
      [
        320,
        900,
      ],
    );
    jumps[name][letter] = jumpsOf(await sweep(page));
  }
}
await browser.close();
await writeFile(
  out,
  `// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
window.ARMORER_MEASURE_NAMES = ${JSON.stringify(NAMES, null, 2)};
window.ARMORER_MEASURES = ${JSON.stringify(measures)};
window.ARMORER_MEASURES_AT_200 = ${JSON.stringify(larger)};
window.ARMORER_JUMPS = ${JSON.stringify(jumps)};
`,
);
