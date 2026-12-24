// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";
import { at, choose, click, each, end, hold, open, see } from "./lab.mjs";

const out = process.argv[2];
fs.mkdirSync(out, {
  recursive: true,
});
const three = (page) =>
  page.evaluate(() => {
    const note = document.querySelector(".note");
    for (const button of document.querySelectorAll("[data-note]"))
      button.click();
    for (const [ask, words] of [
      [
        "What was measured",
        "The time goes from the power on to the passphrase of the disk on the screen. The first disk image to start, the initrd, holds no driver for the graphics card, and therefore cannot use the card.",
      ],
      [
        "What this does not say",
        "Read it as a comparison between two systems on one machine, not as the speed of yours.",
      ],
    ]) {
      const next = note.cloneNode(true);
      next.querySelector(".ask span").textContent = ask;
      next.querySelector(".answer p").textContent = words;
      note.after(next);
    }
  });
const cases = [
  [
    "three-1440-light",
    {
      h: 900,
      page: "evidence",
      theme: "light",
      w: 1440,
    },
    three,
    ".note",
  ],
  [
    "three-1440-dark",
    {
      h: 900,
      page: "evidence",
      theme: "dark",
      w: 1440,
    },
    three,
    ".note",
  ],
  [
    "three-320-light",
    {
      h: 700,
      page: "evidence",
      scale: 2,
      theme: "light",
      w: 320,
    },
    three,
    ".note",
  ],
  [
    "dialog-320-light",
    {
      h: 640,
      page: "product",
      scale: 2,
      theme: "light",
      w: 320,
    },
    (p) => click(p, "[data-ask]"),
  ],
  [
    "dialog-390-double",
    {
      css: ":root{font-size:200%}",
      h: 844,
      page: "product",
      scale: 2,
      theme: "light",
      w: 390,
    },
    (p) => click(p, "[data-ask]"),
  ],
  [
    "dialog-1440-forced-light",
    {
      forced: true,
      page: "product",
      system: "light",
    },
    (p) => click(p, "[data-ask]"),
  ],
  [
    "dialog-1440-forced-dark",
    {
      forced: true,
      page: "product",
      system: "dark",
    },
    (p) => click(p, "[data-ask]"),
  ],
  [
    "choose-1440-forced-dark",
    {
      forced: true,
      page: "product",
      system: "dark",
    },
    (p) => choose(p, "network"),
    null,
    33,
  ],
  [
    "choose-1440-forced-light",
    {
      forced: true,
      page: "product",
      system: "light",
    },
    (p) => choose(p, "network"),
    null,
    33,
  ],
  [
    "note-1440-forced-dark",
    {
      forced: true,
      page: "evidence",
      system: "dark",
    },
    (p) => click(p, "[data-note]"),
    "[data-note]",
  ],
  [
    "dialog-1440-light",
    {
      page: "product",
      theme: "light",
    },
    (p) => click(p, "[data-ask]"),
  ],
  [
    "dialog-1440-dark",
    {
      page: "product",
      theme: "dark",
    },
    (p) => click(p, "[data-ask]"),
  ],
];
await each(cases, async ([name, options, act, where, ms = 400]) => {
  const page = await open(options);
  if (where) await see(page, where, 0.25);
  await hold(page);
  await act(page);
  await at(page, ms);
  await page.screenshot({
    path: `${out}/${name}.png`,
  });
  await page.close();
});
await end();
