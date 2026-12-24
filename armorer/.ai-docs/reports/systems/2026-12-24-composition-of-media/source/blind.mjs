// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Renders a piece with a grey box over each line of its words: node blind.mjs <piece> <out>
import { readFileSync, writeFileSync } from "node:fs";
import { pathToFileURL } from "node:url";
import { open } from "./browser.mjs";

const pieces = JSON.parse(readFileSync("pieces.json", "utf8"));
const sizes = {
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
const cover = () => {
  const rows = [];
  const walk = document.createTreeWalker(
    document.querySelector("main"),
    NodeFilter.SHOW_TEXT,
  );
  while (walk.nextNode()) {
    const range = document.createRange();
    range.selectNodeContents(walk.currentNode);
    const size = parseFloat(
      getComputedStyle(walk.currentNode.parentElement).fontSize,
    );
    for (const { bottom, left, top, width } of range.getClientRects())
      if (width > 1)
        rows.push([
          left,
          (top + bottom) / 2 - 0.42 * size,
          width,
          1.02 * size,
        ]);
  }
  for (const [left, top, width, height] of rows)
    document.body.insertAdjacentHTML(
      "beforeend",
      `<i style="position:absolute;background:#8a8a8a;left:${left}px;top:${top}px;width:${width}px;height:${height}px"></i>`,
    );
};
const browser = await open();
for (const name of process.argv.slice(2)) {
  await browser.load(
    pathToFileURL(`${name}.html`).href,
    ...sizes[pieces[name].medium],
  );
  await browser.run(`(${cover})()`);
  const { data } = await browser.send("Page.captureScreenshot", {
    format: "png",
  });
  writeFileSync(`out/blind-${name}.png`, Buffer.from(data, "base64"));
}
await browser.close();
