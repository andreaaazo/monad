// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { mkdir, writeFile } from "node:fs/promises";
import { dirname, join } from "node:path";
import { launch } from "./browser.mjs";

const [program, base, out, ...shots] = process.argv.slice(2);
const browser = await launch(program);
const page = await browser.open();
let failed = 0;
for (const shot of shots) {
  const [name, address, width, height, ...more] = shot.split("|");
  const full = more.includes("full");
  const forced = more.includes("forced");
  await page.size(Number(width), Number(height));
  await page.prefer({
    "forced-colors": forced ? "active" : "none",
    "prefers-color-scheme": more.includes("dark") ? "dark" : "light",
  });
  const twice = more.includes("larger") ? 2 : 1;
  await page.say("Page.setFontSizes", {
    fontSizes: {
      fixed: 13 * twice,
      standard: 16 * twice,
    },
  });
  await page.go(new URL(address, base).href);
  if (page.errors.length) {
    failed += 1;
    console.error(name, page.errors.join("\n"));
  }
  if (full) {
    const tall = await page.evaluate("document.documentElement.scrollHeight");
    await page.size(Number(width), Math.min(tall, 16000));
    await page.evaluate("new Promise((done) => setTimeout(done, 100))");
  }
  const path = join(out, `${name}.png`);
  await mkdir(dirname(path), {
    recursive: true,
  });
  await writeFile(path, await page.shoot());
}
await browser.close();
process.exitCode = failed ? 1 : 0;
