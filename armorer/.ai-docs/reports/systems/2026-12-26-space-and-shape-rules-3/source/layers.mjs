// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

import fs from "node:fs";
import { settle } from "./force.mjs";
import { browser, sleep } from "./shoot.mjs";

const [, , out, fault = ""] = process.argv;
const plant = fault ? fs.readFileSync(fault, "utf8") : "";
fs.mkdirSync(out, {
  recursive: true,
});
const b = await browser();
const boxes = {};
const jobs = [
  "light",
  "dark",
  "forced",
].flatMap((theme) =>
  [
    [
      "files",
      "dialog",
      1440,
    ],
    [
      "files",
      "dialog",
      390,
    ],
    [
      "files",
      "menu",
      1440,
    ],
    [
      "files",
      "choice",
      1440,
    ],
    [
      "files",
      "choice",
      390,
    ],
    [
      "windows",
      "menu",
      1440,
    ],
    [
      "windows",
      "none",
      1440,
    ],
  ].map((one) => [
    ...one,
    theme,
  ]),
);
await Promise.all(
  jobs.map(async ([page, open, width, theme]) => {
    const tab = await b.page({
      forced: theme === "forced",
      height: 900,
      theme: theme === "forced" ? "dark" : theme,
      width,
    });
    await tab.open(
      `file://${import.meta.dirname}/screen.html?page=${page}&rules=after&open=${open}`,
    );
    while (
      !(await tab.evaluate("document.documentElement.dataset.ready === 'yes'"))
    )
      await sleep(30);
    if (plant)
      await tab.evaluate(
        `document.head.append(Object.assign(document.createElement("style"), { textContent: ${JSON.stringify(plant)} }))`,
      );
    await settle(tab);
    const name = `${page}-${open}-${width}-${theme}`;
    boxes[name] = await tab.evaluate(
      `Object.fromEntries([".menu", ".dialog", ".window.front", ".window.behind"].flatMap((q) => { const e = document.querySelector(q); if (!e || !e.checkVisibility()) return []; const r = e.getBoundingClientRect(); return [[q, [r.left, r.top, r.right, r.bottom]]]; }))`,
    );
    await tab.shot(`${out}/${name}.png`);
  }),
);
fs.writeFileSync(`${out}/boxes.json`, JSON.stringify(boxes));
await b.close();
