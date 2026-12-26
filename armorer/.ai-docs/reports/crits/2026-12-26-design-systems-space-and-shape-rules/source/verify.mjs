// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

import { settle } from "../../../systems/2026-12-26-space-and-shape-rules/source/force.mjs";
import { browser } from "../../../systems/2026-12-26-space-and-shape-rules/source/shoot.mjs";

const design = `${import.meta.dirname}/../../../systems/2026-12-26-space-and-shape-rules/source/screen.html`;
const big = await browser({
  text: 32,
});
const plain = await browser({
  text: 16,
});
const open = async (engine, page, layer, width, height) => {
  const p = await engine.page({
    height,
    theme: "light",
    width,
  });
  await p.open(`file://${design}?page=${page}&rules=after&open=${layer}`);
  while (
    !(await p.evaluate("document.documentElement.dataset.ready === 'yes'"))
  )
    await new Promise((done) => setTimeout(done, 40));
  await settle(p);
  return p;
};
for (const [width, height] of [
  [
    320,
    568,
  ],
  [
    320,
    900,
  ],
  [
    390,
    844,
  ],
  [
    390,
    900,
  ],
  [
    640,
    900,
  ],
  [
    768,
    900,
  ],
])
  for (const layer of [
    "",
    "menu",
    "dialog",
    "add",
  ]) {
    const p = await open(big, "files", layer, width, height);
    console.log(
      "t200",
      width,
      height,
      layer || "none",
      await p.evaluate(`JSON.stringify({
      over: document.documentElement.scrollWidth - innerWidth,
      widest: [...document.querySelectorAll(".menu, .dialog, .entry, .detail, .button")].filter((e) => e.checkVisibility() && e.getBoundingClientRect().right > innerWidth + 0.5).slice(0, 3).map((e) => [e.className, Math.round(e.getBoundingClientRect().left), Math.round(e.getBoundingClientRect().right)]),
    })`),
    );
    await p.close();
  }
for (const page of [
  "files",
  "settings",
  "measures",
])
  for (const width of [
    1199,
    1440,
    1920,
  ]) {
    const p = await open(plain, page, "", width, 900);
    console.log(
      "t100",
      page,
      width,
      await p.evaluate(`JSON.stringify({
      context: document.documentElement.dataset.context ?? "none",
      title: getComputedStyle(document.querySelector("h1")).fontSize,
      ends: Math.round(Math.max(...[...document.querySelectorAll("main *")].filter((e) => e.checkVisibility()).map((e) => e.getBoundingClientRect().right))),
      row: [...document.querySelectorAll("tbody tr:not(.over)")].slice(0, 1).map((r) => r.getBoundingClientRect().height),
      names: [...document.querySelectorAll(".asks > .part > .name")].map((n) => { const r = document.createRange(); r.selectNodeContents(n); return Math.round(n.nextElementSibling.getBoundingClientRect().left - r.getBoundingClientRect().right); }),
    })`),
    );
    await p.close();
  }
await big.close();
await plain.close();
