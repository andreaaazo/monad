// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

import fs from "node:fs";
import path from "node:path";
import { browser } from "./shoot.mjs";

const [, , folder = ".", only = "", fault = ""] = process.argv;
const page = path.resolve(import.meta.dirname, folder, "still.html");
const said = fault ? fs.readFileSync(fault, "utf8") : "";
const plant = fault.endsWith(".css")
  ? `document.head.append(Object.assign(document.createElement("style"), { textContent: ${JSON.stringify(said)} }))`
  : said;
const WINDOWS = [
  [
    320,
    568,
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
    1440,
    900,
  ],
];
const faults = [];
const facts = [];
const views = [];
for (const text of [
  16,
  32,
]) {
  const engine = await browser({
    bars: true,
    text,
  });
  await Promise.all(
    WINDOWS.map(async (size) => {
      const tab = await engine.page({
        height: 1100,
        width: 1500,
      });
      await tab.open(`file://${page}`);
      const said = JSON.parse(
        await tab.evaluate(
          `still(${JSON.stringify(size)}, ${text}, ${JSON.stringify(only)}, ${JSON.stringify(plant)})`,
        ),
      );
      faults.push(...said.faults);
      facts.push(...said.facts);
      views.push(...said.views);
      await tab.close();
    }),
  );
  await engine.close();
}
if (!views.length) throw new Error(`nothing is named by "${only}"`);
const count = {};
for (const one of faults) {
  const [kind] = one.split(" ");
  count[kind] = (count[kind] ?? 0) + 1;
}
console.log(facts.sort().join("\n"));
console.log(`${views.length} views, ${faults.length} faults`);
console.log(
  Object.entries(count)
    .map(([kind, times]) => `${kind}: ${times}`)
    .join(", "),
);
console.log(faults.sort().join("\n"));
console.log(
  "not looked at: a real finger and a real screen reader; a pointer over a row; the buttons of an open pane, which are not the same when its file is wrong; a list the reader is scrolling at that moment",
);
process.exit(faults.length ? 1 : 0);
