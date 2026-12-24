// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Says at which value of its own scale each word of a shape stands: node levels.mjs
import { pathToFileURL } from "node:url";
import { open } from "./browser.mjs";

const read = () =>
  [
    ...document.querySelectorAll("svg"),
  ].flatMap((shape) => {
    const floor = shape.getBoundingClientRect().bottom;
    const { scale } = shape.querySelector("[data-scale]").dataset;
    return [
      ...shape.querySelectorAll("text"),
    ].map((node) => {
      const { bottom, top } = node.getBoundingClientRect();
      return `${node.textContent} @ ${((floor - (top + bottom) / 2) / Number(scale)).toFixed(1)}`;
    });
  });
const views = {
  cover: [
    1200,
    630,
  ],
  sheet: [
    794,
    1123,
  ],
  slide: [
    1920,
    1080,
  ],
};
const browser = await open();
try {
  for (const name of [
    "slide-water",
    "slide-dry",
    "slide-unclear",
    "slide-share",
    "slide-trend",
    "slide-long",
    "cover-result",
    "cover-worse",
    "sheet-garden",
  ]) {
    await browser.load(
      pathToFileURL(`${name}.html`).href,
      ...views[name.split("-")[0]],
    );
    process.stdout.write(
      `${name}: ${(await browser.run(`(${read})()`)).join(" | ")}\n`,
    );
  }
} finally {
  await browser.close();
}
