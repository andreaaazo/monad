// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Renders a piece at the scale at which a person meets it: node sizes.mjs <piece> <scale> <out>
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
const browser = await open();
const args = process.argv.slice(2);
for (let at = 0; at < args.length; at += 3) {
  const [name, scale, out] = args.slice(at, at + 3);
  const [width, height] = sizes[pieces[name].medium];
  await browser.load(pathToFileURL(`${name}.html`).href, width, height);
  const clip = {
    height,
    scale: Number(scale),
    width,
    x: 0,
    y: 0,
  };
  const { data } = await browser.send("Page.captureScreenshot", {
    clip,
    format: "png",
  });
  writeFileSync(`out/${out}.png`, Buffer.from(data, "base64"));
}
await browser.close();
