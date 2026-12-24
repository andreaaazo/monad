// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// The contrast of each mark of a piece on its ground, in each appearance: node pairs.mjs
import { pathToFileURL } from "node:url";
import { open } from "./browser.mjs";
import { APCAcontrast, sRGBtoY } from "./lib/apca/package/src/apca-w3.js";

const marks = [
  "color-mark-node",
  "color-border-structure",
  "color-text-primary",
  "color-data-series",
  "color-data-series-1",
  "color-data-step",
  "color-data-series-3",
];
const browser = await open();
let low = 0;
for (const [name, page, theme] of [
  [
    "light",
    "slide-water",
    "light",
  ],
  [
    "dark",
    "slide-water",
    "dark",
  ],
  [
    "brand",
    "cover-result",
  ],
]) {
  await browser.load(pathToFileURL(`${page}.html`).href, 1920, 1080, theme);
  const seen = await browser.run(`(() => {
    const paint = Object.assign(document.createElement("canvas"), { height: 1, width: 1 }).getContext("2d");
    const probe = document.body.appendChild(document.createElement("i"));
    return ["color-surface-page", ...${JSON.stringify(marks)}].map((role) => {
      probe.style.color = "var(--" + role + ")";
      paint.fillStyle = getComputedStyle(probe).color;
      paint.fillRect(0, 0, 1, 1);
      return [role, [...paint.getImageData(0, 0, 1, 1).data].slice(0, 3)];
    });
  })()`);
  const [[, ground], ...rest] = seen;
  for (const [role, colour] of rest) {
    const lc = Number(APCAcontrast(sRGBtoY(colour), sRGBtoY(ground)));
    if (Math.abs(lc) < 45) low += 1;
    process.stdout.write(
      `${name.padEnd(6)}${role.padEnd(24)}${lc.toFixed(1)}\n`,
    );
  }
}
await browser.close();
process.stdout.write(`${low} under 45\n`);
