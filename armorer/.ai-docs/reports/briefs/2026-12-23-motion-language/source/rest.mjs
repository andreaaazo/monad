// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";
import path from "node:path";

const [library, executablePath, pagesFile, frames, output, ...only] =
  process.argv.slice(2);
const { chromium } = await import(path.resolve(library, "index.mjs"));
const pages = JSON.parse(fs.readFileSync(pagesFile, "utf8"));
const MODES = [
  "no-preference",
  "reduce",
];
const EVERY_MS = 500;
const UNTIL_MS = 13000;
const AT_ONCE = 5;

const wait = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

const record = async ([name, url], reducedMotion) => {
  const browser = await chromium.launch({
    executablePath,
  });
  const context = await browser.newContext({
    deviceScaleFactor: 1,
    reducedMotion,
    viewport: {
      height: 900,
      width: 1440,
    },
  });
  const page = await context.newPage();
  const folder = path.join(frames, name, reducedMotion);
  fs.mkdirSync(folder, {
    recursive: true,
  });
  try {
    await page.goto(url, {
      timeout: 30000,
      waitUntil: "load",
    });
    const start = performance.now();
    const times = [];
    for (let at = 0; at <= UNTIL_MS; at += EVERY_MS) {
      const left = start + at - performance.now();
      if (left > 0) await wait(left);
      const shot = Math.round(performance.now() - start);
      const file = `${String(shot).padStart(5, "0")}.png`;
      await page.screenshot({
        path: path.join(folder, file),
      });
      times.push(shot);
    }
    return {
      name,
      reducedMotion,
      times,
      title: await page.title(),
      url: page.url(),
    };
  } catch (error) {
    return {
      error: String(error.message).split("\n")[0],
      name,
      reducedMotion,
      url,
    };
  } finally {
    await browser.close();
  }
};

const jobs = Object.entries(pages)
  .filter(([name]) => only.length === 0 || only.includes(name))
  .flatMap((entry) => MODES.map((mode) => () => record(entry, mode)));
const results = [];
const worker = async () => {
  while (jobs.length > 0) results.push(await jobs.shift()());
};
await Promise.all(
  Array.from(
    {
      length: AT_ONCE,
    },
    worker,
  ),
);
fs.writeFileSync(output, `${JSON.stringify(results, null, 2)}\n`);
