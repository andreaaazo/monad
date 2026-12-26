// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

import fs from "node:fs";
import { force, settle } from "./force.mjs";
import { browser, sleep } from "./shoot.mjs";

const [, , out, theme, fault = ""] = process.argv;
const here = import.meta.dirname;
const plant = fault ? fs.readFileSync(fault, "utf8") : "";
fs.mkdirSync(out, {
  recursive: true,
});
const wait = async (page) => {
  for (
    let turn = 0;
    turn < 100 &&
    !(await page.evaluate("document.documentElement.dataset.ready === 'yes'"));
    turn += 1
  )
    await sleep(40);
  if (plant)
    await page.evaluate(
      `document.head.append(Object.assign(document.createElement("style"), { textContent: ${JSON.stringify(plant)} }))`,
    );
  await page.evaluate("document.fonts.ready.then(() => true)");
  await settle(page);
};
const b = await browser();
const boxes = {};
const offs = {};
await Promise.all(
  [
    1,
    1.5,
    2,
  ].map(async (dpr) => {
    const page = await b.page({
      dpr,
      forced: theme === "forced",
      theme: theme === "forced" ? "dark" : theme,
      width: 1440,
    });
    await page.open(`file://${here}/matrix.html?rules=after`);
    await wait(page);
    await force(page);
    await settle(page);
    const name = `matrix-${theme}-${dpr}`;
    boxes[name] =
      await page.evaluate(`Object.fromEntries([...document.querySelectorAll(".cell[id^=c]")].map((cell) => {
      const at = (e) => { const r = e.getBoundingClientRect(); return [r.left, r.top, r.width, r.height]; };
      return [cell.id, { cell: at(cell), it: at(cell.querySelector("[data-it]")), ring: cell.querySelector(".round") ? at(cell.querySelector(".round")) : null, after: at(cell.querySelector("[data-it]").parentElement.lastElementChild) }];
    }))`);
    offs[name] = await page.evaluate(
      `matrix.still.map((one, at) => { const cell = document.querySelector("#s" + at); const at4 = (e) => { const r = e.getBoundingClientRect(); return [r.left, r.top, r.width, r.height]; }; return [one.name, at4(cell.querySelector("[data-it]")), at4(cell.querySelector(".round, .square") ?? cell.querySelector("[data-it]"))]; })`,
    );
    await page.shot(`${out}/${name}.png`, {
      whole: true,
    });
    await page.close();
  }),
);
fs.writeFileSync(`${out}/boxes-${theme}.json`, JSON.stringify(boxes));
fs.writeFileSync(`${out}/offs-${theme}.json`, JSON.stringify(offs));
await b.close();
