// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

import { settle } from "../../../systems/2026-12-26-space-and-shape-rules/source/force.mjs";
import { browser } from "../../../systems/2026-12-26-space-and-shape-rules/source/shoot.mjs";

const design = `${import.meta.dirname}/../../../systems/2026-12-26-space-and-shape-rules/source/screen.html`;
const open = async (engine, layer, width, height) => {
  const page = await engine.page({
    height,
    theme: "light",
    width,
  });
  await page.open(`file://${design}?page=files&rules=after&open=${layer}`);
  while (
    !(await page.evaluate("document.documentElement.dataset.ready === 'yes'"))
  )
    await new Promise((done) => setTimeout(done, 40));
  await settle(page);
  return page;
};
const press = async (page, key, code, modifiers = 0) => {
  for (const type of [
    "keyDown",
    "keyUp",
  ])
    await page.send("Input.dispatchKeyEvent", {
      code: key,
      key,
      modifiers,
      type,
      windowsVirtualKeyCode: code,
    });
};

for (const text of [
  16,
  32,
]) {
  const engine = await browser({
    text,
  });
  for (const [width, height] of [
    [
      320,
      256,
    ],
    [
      390,
      844,
    ],
    [
      844,
      390,
    ],
    [
      1440,
      900,
    ],
  ]) {
    const page = await open(engine, "dialog", width, height);
    console.log(
      `text ${text}, ${width} x ${height}, dialog:`,
      await page.evaluate(`JSON.stringify([...document.querySelectorAll(".dialog button")].map((button) => {
        button.focus();
        const box = button.getBoundingClientRect();
        return [button.textContent, Math.round(box.top), Math.round(box.bottom), box.bottom <= innerHeight ? "in" : "out"];
      }))`),
    );
    await page.close();
  }
  await engine.close();
}

const engine = await browser({
  text: 16,
});
for (const layer of [
  "menu",
  "dialog",
  "add",
]) {
  const page = await open(engine, layer, 390, 844);
  const walk = [];
  for (let step = 0; step < 8; step += 1) {
    await press(page, "Tab", 9);
    walk.push(
      await page.evaluate(
        "Boolean(document.activeElement.closest('.menu, .dialog, .detail'))",
      ),
    );
  }
  console.log(
    `${layer}, eight Tabs, inside the layer or the pane:`,
    walk.filter(Boolean).length,
    await page.evaluate(
      "`pane ${Math.round(document.querySelector('.detail').getBoundingClientRect().top)}, button ${Math.round(document.querySelector('.add').getBoundingClientRect().top)}`",
    ),
  );
  await page.close();
}
const page = await open(engine, "", 390, 844);
await page.evaluate("document.querySelectorAll('.go')[20].focus()");
let hidden = 0;
for (let step = 0; step < 40; step += 1) {
  await press(page, "Tab", 9, 8);
  if (
    await page.evaluate(
      "document.activeElement.getBoundingClientRect().top < document.querySelector('.act thead').getBoundingClientRect().bottom",
    )
  )
    hidden += 1;
}
console.log("steps back with the focus under the head:", hidden);
await engine.close();
