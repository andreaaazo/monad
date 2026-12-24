// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";
import http from "node:http";
import path from "node:path";
import { fileURLToPath } from "node:url";
export const root = path.resolve(
  path.dirname(fileURLToPath(import.meta.url)),
  "..",
);
const TYPES = {
  ".css": "text/css",
  ".html": "text/html; charset=utf-8",
  ".js": "text/javascript",
  ".json": "application/json",
  ".png": "image/png",
  ".svg": "image/svg+xml",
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
export const browser = await chromium.launch({
  args: [
    "--use-angle=swiftshader",
    "--enable-unsafe-swiftshader",
    "--font-render-hinting=none",
    "--hide-scrollbars",
  ],
  executablePath: process.env.CHROMIUM ?? "/snap/bin/chromium",
});
export const base = `http://127.0.0.1:${server.address().port}`;
export const open = async (where, { w = 1440, h = 900, scale = 1 } = {}) => {
  const page = await browser.newPage({
    deviceScaleFactor: scale,
    viewport: {
      height: h,
      width: w,
    },
  });
  page.on("pageerror", (error) => {
    console.error("page error:", error.message);
    process.exitCode = 1;
  });
  await page.goto(`${base}/${where}`);
  if (
    where.startsWith("kit/pages") &&
    (await page.evaluate(
      () => !!document.querySelector('script[src*="app.js"]'),
    ))
  )
    await page.waitForSelector("html[data-ready]", {
      state: "attached",
      timeout: 15000,
    });
  await page.evaluate(() => document.fonts.ready);
  return page;
};
export const hold = (page) =>
  page.evaluate(() => {
    window.held = [];
    const animate = Element.prototype.animate;
    Element.prototype.animate = function (...given) {
      const made = animate.apply(this, given);
      made.pause();
      made.currentTime = 0;
      window.held.push(made);
      return made;
    };
  });
export const seek = (page, ms) =>
  page.evaluate(
    (time) =>
      window.held.forEach((a) => {
        if (a.playState === "finished") return;
        if (time >= a.effect.getComputedTiming().endTime) a.finish();
        else a.currentTime = time;
      }),
    ms,
  );
export const done = async () => {
  await browser.close();
  server.close();
};
