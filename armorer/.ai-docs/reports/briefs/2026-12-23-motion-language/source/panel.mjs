// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";
import path from "node:path";

const [library, executablePath, page_, out] = process.argv.slice(2);
const { chromium } = await import(path.resolve(library, "index.mjs"));
const VARIANTS = {
  "panel-fades": {
    panel: [
      {
        opacity: 0,
      },
      {
        opacity: 1,
      },
    ],
  },
  "panel-whole": {
    panel: [
      {
        transform: "translateY(12px)",
      },
      {
        transform: "none",
      },
    ],
  },
  "panel-whole-reduced": {
    panel: [
      {
        transform: "none",
      },
      {
        transform: "none",
      },
    ],
  },
};
const browser = await chromium.launch({
  executablePath,
});
const page = await browser.newPage({
  viewport: {
    height: 420,
    width: 720,
  },
});
await page.setContent(fs.readFileSync(page_, "utf8"));
for (const [name, { panel }] of Object.entries(VARIANTS)) {
  for (const part of [
    0,
    0.1,
    0.25,
    0.5,
    0.75,
    1,
  ]) {
    await page.evaluate(
      ([frames, part]) => {
        for (const a of document.getAnimations()) a.cancel();
        const run = (selector, keyframes) => {
          const a = document.querySelector(selector).animate(keyframes, {
            duration: 200,
            fill: "both",
          });
          a.pause();
          a.currentTime = 200 * part;
        };
        run(".panel", frames);
        run(".veil", [
          {
            opacity: 0,
          },
          {
            opacity: 1,
          },
        ]);
      },
      [
        panel,
        part,
      ],
    );
    await page.screenshot({
      path: `${out}/${name}-${String(100 * part).padStart(3, "0")}.png`,
    });
  }
}
await browser.close();
