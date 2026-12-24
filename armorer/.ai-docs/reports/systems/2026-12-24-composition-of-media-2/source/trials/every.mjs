// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Renders the sheets of trials/every.py: node trials/every.mjs
import { writeFileSync } from "node:fs";
import { pathToFileURL } from "node:url";
import { open } from "../browser.mjs";

const browser = await open();
for (const [carrier, scale] of [
  [
    "cover",
    0.5,
  ],
  [
    "sheet",
    0.6,
  ],
  [
    "slide",
    0.22,
  ],
]) {
  await browser.load(
    pathToFileURL(`trial-every-${carrier}.html`).href,
    1920,
    1080,
  );
  const { height, width } = await browser.run(
    "(() => { const { scrollHeight, scrollWidth } = document.documentElement; return { height: scrollHeight, width: scrollWidth }; })()",
  );
  await browser.load(
    pathToFileURL(`trial-every-${carrier}.html`).href,
    width,
    height,
  );
  const { data } = await browser.send("Page.captureScreenshot", {
    clip: {
      height,
      scale,
      width,
      x: 0,
      y: 0,
    },
    format: "png",
  });
  writeFileSync(`out/every-${carrier}.png`, Buffer.from(data, "base64"));
}
await browser.close();
