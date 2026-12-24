// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";
import http from "node:http";
import path from "node:path";
import { fileURLToPath } from "node:url";

const root = path.dirname(fileURLToPath(import.meta.url));
const TYPES = {
  ".css": "text/css",
  ".html": "text/html; charset=utf-8",
  ".js": "text/javascript",
  ".json": "application/json",
  ".png": "image/png",
  ".ttf": "font/ttf",
  ".woff2": "font/woff2",
};
const server = http.createServer((request, response) => {
  const file = path.join(
    root,
    path.normalize(
      decodeURIComponent(new URL(request.url, "http://local").pathname),
    ),
  );
  fs.readFile(file, (error, bytes) => {
    response.writeHead(error ? 404 : 200, {
      "content-type": TYPES[path.extname(file)] ?? "application/octet-stream",
    });
    response.end(error ? "" : bytes);
  });
});
await new Promise((ready) => server.listen(0, "127.0.0.1", ready));
const { chromium } = await import(
  path.resolve(process.env.PLAYWRIGHT, "index.mjs")
);
const browser = await chromium.launch({
  args: [
    "--use-angle=swiftshader",
    "--enable-unsafe-swiftshader",
    "--font-render-hinting=none",
    "--hide-scrollbars",
  ],
  executablePath: process.env.CHROMIUM ?? "/snap/bin/chromium",
});
const HOLD = `(() => { window.held = []; const play = Element.prototype.animate; Element.prototype.animate = function (...given) { const made = play.apply(this, given); made.pause(); made.currentTime = 0; window.held.push(made); return made; }; })()`;
export const open = async ({
  page: name,
  theme,
  motion,
  forced,
  route = "F",
  w = 1440,
  h = 900,
  scale = 1,
  css,
  pace = 600000,
  more = {},
  system = "light",
}) => {
  const page = await browser.newPage({
    colorScheme: system,
    deviceScaleFactor: scale,
    forcedColors: forced ? "active" : "none",
    reducedMotion: motion === "reduced" ? "reduce" : "no-preference",
    viewport: {
      height: h,
      width: w,
    },
  });
  page.on("pageerror", (error) => {
    console.error(`${name}: ${error.message}`);
    process.exitCode = 1;
  });
  const query = new URLSearchParams({
    held: 1,
    pace,
    route,
    ...(theme
      ? {
          theme,
        }
      : {}),
    ...more,
  });
  const file = name.endsWith(".html") ? name : `kit/pages/${name}.html`;
  await page.goto(`http://127.0.0.1:${server.address().port}/${file}?${query}`);
  if (
    await page.evaluate(() => !!document.querySelector('script[src*="app.js"]'))
  )
    await page.waitForSelector("html[data-ready]", {
      state: "attached",
      timeout: 15000,
    });
  if (css)
    await page.addStyleTag({
      content: css,
    });
  await page.evaluate(() => document.fonts.ready);
  return page;
};
export const hold = (page) => page.evaluate(HOLD);
export const at = (page, ms) =>
  page.evaluate((time) => {
    for (const a of window.held ?? []) {
      const { endTime } = a.effect.getComputedTiming();
      if (time >= endTime) a.finish();
      else a.currentTime = time;
    }
    return new Promise((ready) =>
      requestAnimationFrame(() => requestAnimationFrame(ready)),
    );
  }, ms);
export const click = (page, query) =>
  page.evaluate((name) => document.querySelector(name).click(), query);
export const choose = (page, run) =>
  page.evaluate(
    (name) => document.querySelector(`[data-run="${name}"] input`).click(),
    run,
  );
export const see = (page, query, share = 0.36) =>
  page
    .locator(query)
    .first()
    .evaluate(
      (e, part) =>
        scrollTo(
          0,
          e.getBoundingClientRect().top + scrollY - innerHeight * part,
        ),
      share,
    );
export const box = (page, query) => page.locator(query).first().boundingBox();
export const each = async (cases, work, together = 4) => {
  const left = [
    ...cases.entries(),
  ];
  const done = [];
  await Promise.all(
    Array.from(
      {
        length: together,
      },
      async () => {
        while (left.length) {
          const [i, one] = left.shift();
          done[i] = await work(one, i);
        }
      },
    ),
  );
  return done;
};
export const end = async () => {
  await browser.close();
  server.close();
};
