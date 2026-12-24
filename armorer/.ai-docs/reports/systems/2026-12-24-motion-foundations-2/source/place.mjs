// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";
import { begin, boxes, expect, near, tell } from "./acts.mjs";
import { at, choose, each, end } from "./lab.mjs";

const out = process.argv[2];
fs.mkdirSync(out, {
  recursive: true,
});
const double = ":root { font-size: 200% }";
const WORDS = {
  add: "Boot, between Audio and Disks, is in the list.",
  remove: "Boot, between Audio and Disks, is no longer in this list.",
  restore: "Boot, between Audio and Disks, is back in this list.",
};
const SIZES = [
  [
    "390",
    {
      h: 844,
      scale: 2,
      w: 390,
    },
  ],
  [
    "320",
    {
      h: 640,
      scale: 2,
      w: 320,
    },
  ],
  [
    "390-double",
    {
      css: double,
      h: 844,
      scale: 2,
      w: 390,
    },
  ],
];
const cases = SIZES.flatMap(([size, options]) =>
  [
    "remove",
    "add",
    "restore",
  ].map((act) => ({
    act,
    options,
    size,
  })),
);
await each(cases, async ({ act, options, size }) => {
  const page = await begin(act, {
    ...options,
    motion: act === "restore" ? "reduced" : "full",
    reach: near(act === "add" ? "[data-add]" : "[data-ask]"),
  });
  const what = `${act} at ${size}`;
  await at(page, 0);
  const lines = await boxes(page, ".line");
  expect(
    `${what}: lines out of the window`,
    lines.filter(({ top, bottom }) => bottom <= 0 || top >= options.h).length,
    0,
  );
  const said = await page.evaluate(() => {
    const status = document.querySelector("[data-status]");
    const words = [
      ...status.querySelectorAll("[data-name], [data-place], [data-after]"),
    ];
    const { top, bottom } = status.getBoundingClientRect();
    return {
      seen: top < innerHeight && bottom > 0,
      text: words[0].parentElement.textContent.trim(),
      wide: document.documentElement.scrollWidth - innerWidth,
    };
  });
  expect(`${what}: the words`, said.text, WORDS[act]);
  expect(`${what}: no scroll to the side`, said.wide, 0);
  if (act !== "restore") {
    expect(`${what}: the words are in the window`, said.seen, true);
    await page.screenshot({
      path: `${out}/${act}-${size}-words.png`,
    });
  }
  await page.focus("[data-place]");
  await page.keyboard.press("Enter");
  const there = await page.evaluate(() => {
    const here = document.activeElement.closest("li");
    const { top, bottom } = here?.getBoundingClientRect() ?? {};
    return {
      inside: top >= 0 && bottom <= innerHeight,
      name: here?.querySelector("h2, h3").textContent,
    };
  });
  expect(`${what}: the way to the place`, there, {
    inside: true,
    name: "Disks",
  });
  await page.screenshot({
    path: `${out}/${act}-${size}-place.png`,
  });
  await page.close();
});
for (const [run, words] of [
  [
    "audio",
    "Audio, before Boot, is no longer in this list.",
  ],
  [
    "network",
    "Network, after Memory, is no longer in this list.",
  ],
]) {
  const page = await begin("remove", {
    reach: (p) => choose(p, run),
  });
  const said = await page.evaluate(
    () =>
      document.querySelector("[data-name]:not(dialog *)").parentElement
        .textContent,
  );
  expect(`${run}, the words of an end of the list`, said.trim(), words);
  await page.close();
}
tell("out of the window no line, and the words lead to the place");
await end();
