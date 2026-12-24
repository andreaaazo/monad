// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";
import http from "node:http";
import path from "node:path";
import { fileURLToPath } from "node:url";

const kit = path.dirname(fileURLToPath(import.meta.url));
const root = path.dirname(kit);
const [command, ...rest] = process.argv.slice(2);
const options = {
  h: 900,
  route: "route",
  scale: 1,
  w: 1440,
};
const words = [];
for (let i = 0; i < rest.length; i++) {
  if (!rest[i].startsWith("--")) {
    words.push(rest[i]);
    continue;
  }
  const value = rest[i + 1];
  options[rest[i].slice(2)] =
    value === undefined || value.startsWith("--") ? true : rest[++i];
}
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
const browser = await chromium.launch({
  args: [
    "--use-angle=swiftshader",
    "--enable-unsafe-swiftshader",
    "--font-render-hinting=none",
    "--hide-scrollbars",
  ],
  executablePath: process.env.CHROMIUM ?? "/snap/bin/chromium",
});
const SHARES = [
  0,
  0.1,
  0.25,
  0.5,
  0.75,
  1,
];
const choose = (run) => async (page) =>
  page.evaluate(
    (name) => document.querySelector(`[data-run="${name}"] input`).click(),
    run,
  );
const click = (query) => async (page) =>
  page.evaluate((name) => document.querySelector(name).click(), query);
const still = async (page) =>
  page.evaluate(() => document.getAnimations().forEach((a) => a.finish()));
const ACTS = {
  choose: {
    go: choose("network"),
    page: "product",
  },
  "choose-near": {
    go: choose("disks"),
    page: "product",
  },
  dialog: {
    go: click("[data-ask]"),
    page: "product",
  },
  "dialog-close": {
    before: click("[data-ask]"),
    go: click("[data-keep]"),
    page: "product",
  },
  fail: {
    go: choose("memory"),
    pace: 60,
    page: "product",
    wait: '[data-run="memory"] [data-part="failed"]:not([hidden])',
  },
  "note-brand": {
    at: "[data-note]",
    go: click("[data-note]"),
    page: "brand",
  },
  "note-brand-close": {
    at: "[data-note]",
    before: click("[data-note]"),
    go: click("[data-note]"),
    page: "brand",
  },
  "note-evidence": {
    at: "[data-note]",
    go: click("[data-note]"),
    page: "evidence",
  },
  "note-evidence-close": {
    at: "[data-note]",
    before: click("[data-note]"),
    go: click("[data-note]"),
    page: "evidence",
  },
  read: {
    go: choose("network"),
    pace: 60,
    page: "product",
    wait: '[data-run="network"][data-read]',
  },
  remove: {
    before: click("[data-ask]"),
    go: click("[data-remove]"),
    page: "product",
  },
  restore: {
    before: async (page) => {
      await click("[data-ask]")(page);
      await still(page);
      await click("[data-remove]")(page);
    },
    go: click("[data-status] button"),
    page: "product",
  },
};
const address = (name, more = {}) => {
  const query = new URLSearchParams({
    route: options.route,
    ...(options.theme
      ? {
          theme: options.theme,
        }
      : {}),
    ...(options.reduced
      ? {
          motion: "reduced",
        }
      : {}),
    ...more,
  });
  const file = name.includes("/") ? name : `kit/pages/${name}.html`;
  return `http://127.0.0.1:${server.address().port}/${file}?${query}`;
};
const open = async (name, more, size = {}) => {
  const page = await browser.newPage({
    deviceScaleFactor: Number(options.scale),
    reducedMotion: options.reduced ? "reduce" : "no-preference",
    viewport: {
      height: Number(size.h ?? options.h),
      width: Number(size.w ?? options.w),
    },
  });
  page.on("pageerror", (error) => {
    console.error(`page error in ${name}: ${error.message}`);
    process.exitCode = 1;
  });
  page.on("console", (line) => {
    if (line.type() === "error" && !line.text().includes("404"))
      console.error(`${name}: ${line.text()}`);
  });
  await page.goto(address(name, more));
  if (
    await page.evaluate(() => !!document.querySelector('script[src*="app.js"]'))
  )
    await page.waitForSelector("html[data-ready]", {
      state: "attached",
      timeout: 15000,
    });
  await page.evaluate(() => document.fonts.ready);
  return page;
};
const hold = `(() => { window.held = []; const play = Element.prototype.animate; Element.prototype.animate = function (...given) { const made = play.apply(this, given); made.pause(); made.currentTime = 0; window.held.push(made); return made; }; })()`;
const start = async (name) => {
  const plan = ACTS[name];
  if (!plan)
    throw new Error(
      `no act "${name}": ${Object.keys(ACTS).join(", ")}, signature`,
    );
  const page = await open(plan.page, {
    held: 1,
    pace: plan.pace ?? 600000,
  });
  if (plan.at)
    await page
      .locator(plan.at)
      .first()
      .evaluate((e) =>
        scrollTo(
          0,
          e.getBoundingClientRect().top + scrollY - innerHeight * 0.36,
        ),
      );
  if (plan.before) {
    await plan.before(page);
    await still(page);
  }
  await page.waitForTimeout(60);
  const rest = await page.screenshot();
  await page.evaluate(hold);
  await plan.go(page);
  if (plan.wait) {
    await page.waitForSelector(plan.wait, {
      state: "attached",
      timeout: 4000,
    });
  }
  await page.waitForTimeout(40);
  const list = await page.evaluate(() => {
    const css = document
      .getAnimations()
      .filter((a) => !window.held.includes(a));
    css.forEach((a) => {
      a.pause();
      a.currentTime = 0;
      window.held.push(a);
    });
    return window.held
      .filter((a) => a.playState !== "finished" && a.effect.target?.isConnected)
      .map((a) => {
        const t = a.effect.getComputedTiming();
        return {
          delay: t.delay,
          easing: t.easing,
          end: t.endTime,
          frames: a.effect
            .getKeyframes()
            .map(({ offset, easing, composite, computedOffset, ...f }) => f),
          on:
            (a.effect.target.className?.baseVal ?? a.effect.target.className) ||
            a.effect.target.tagName.toLowerCase(),
          pseudo: a.effect.pseudoElement,
        };
      });
  });
  const total = Math.max(0, ...list.map((a) => a.end));
  const seek = (share) =>
    page.evaluate(
      ([time, last]) =>
        window.held.forEach((a) => {
          if (last) a.finish();
          else
            a.currentTime = Math.min(
              time,
              a.effect.getComputedTiming().endTime - 0.01,
            );
        }),
      [
        share * total,
        share === 1,
      ],
    );
  return {
    list,
    page,
    rest,
    seek,
    total,
  };
};
const folder = () => {
  const out = words.at(-1);
  fs.mkdirSync(out, {
    recursive: true,
  });
  return out;
};
const run = {
  async check() {
    const names = words.length ? words : Object.keys(ACTS);
    const seen = {
      curves: new Set(),
      durations: new Set(),
    };
    let faults = 0;
    const fault = (name, what) => {
      faults++;
      console.log(`  FAULT ${name}: ${what}`);
    };
    for (const name of names) {
      const { page, list, total, seek } = await start(name);
      for (const a of list) {
        seen.durations.add(a.end - a.delay);
        seen.curves.add(a.easing);
      }
      const limit = options.reduced ? 200 : 300;
      if (total > limit) fault(name, `lasts ${total} ms, over ${limit}`);
      const states = [];
      for (const share of [
        0,
        0.1,
        0.25,
        0.5,
        0.75,
        1,
      ]) {
        await seek(share);
        states.push(
          await page.evaluate(() => {
            const all = [];
            const walk = document.createTreeWalker(
              document.body,
              NodeFilter.SHOW_TEXT,
            );
            while (walk.nextNode()) {
              const text = walk.currentNode;
              const parent = text.parentElement;
              if (
                !text.textContent.trim() ||
                parent.closest("script, style, [hidden]") ||
                !parent.checkVisibility()
              )
                continue;
              const range = document.createRange();
              range.selectNodeContents(text);
              const box = range.getBoundingClientRect();
              let see = 1;
              let cut = 0;
              for (let e = parent; e; e = e.parentElement) {
                const style = getComputedStyle(e);
                see *= Number(style.opacity);
                const b = e.getBoundingClientRect();
                if (
                  style.clipPath !== "none" &&
                  !/inset\((-|0(px|%)?\)?)/.test(style.clipPath)
                )
                  cut = 1;
                if (
                  style.overflowY !== "visible" &&
                  e !== document.body &&
                  e !== document.documentElement &&
                  box.bottom > b.bottom + 1
                )
                  cut = 1;
              }
              if (parent.closest("thead")) cut = 0;
              const said = `${parent.closest("[data-lingers]") ? "leaving: " : ""}${text.textContent.trim().slice(0, 40)}`;
              const turn = all.filter((s) => s.said === said).length;
              all.push({
                cut,
                said,
                see,
                t: turn ? `${said} (${turn + 1})` : said,
                w: box.width,
                x: box.x,
                y: box.y,
              });
            }
            return all;
          }),
        );
      }
      const end = new Map(
        states.at(-1).map((s) => [
          s.t,
          s,
        ]),
      );
      const context = name.includes("evidence") ? "evidence" : "other";
      const told = new Set();
      states.slice(0, -1).forEach((state, i) => {
        const share = [
          0,
          10,
          25,
          50,
          75,
        ][i];
        for (const s of state) {
          if (s.see < 0.995 && !told.has(`o${s.t}`)) {
            told.add(`o${s.t}`);
            fault(name, `at ${share}% "${s.t}" is seen at ${s.see.toFixed(2)}`);
          }
          if (s.cut && !told.has(`c${s.t}`)) {
            told.add(`c${s.t}`);
            fault(name, `at ${share}% "${s.t}" is cut`);
          }
          const last = end.get(s.t);
          if (!last) continue;
          const far = Math.hypot(s.x - last.x, s.y - last.y);
          const scaled = Math.abs(s.w - last.w) > 0.5;
          if (
            (context === "evidence" || options.reduced) &&
            (far > 0.5 || scaled) &&
            !told.has(`m${s.t}`)
          ) {
            told.add(`m${s.t}`);
            fault(
              name,
              `at ${share}% "${s.t}" is ${far.toFixed(1)} px from its place`,
            );
          }
          if (far > 28.5 && !told.has(`f${s.t}`)) {
            told.add(`f${s.t}`);
            console.log(
              `  note ${name}: at ${share}% "${s.t}" is ${far.toFixed(0)} px from its place, allowed only if it was there before`,
            );
          }
        }
      });
      console.log(
        JSON.stringify({
          act: name,
          animations: list.length,
          ms: total,
        }),
      );
      await page.close();
    }
    if (seen.durations.size > 4)
      fault("set", `${seen.durations.size} durations`);
    if (seen.curves.size > 3) fault("set", `${seen.curves.size} curves`);
    console.log(
      JSON.stringify({
        curves: [
          ...seen.curves,
        ],
        durations: [
          ...seen.durations,
        ].sort((a, b) => a - b),
        faults,
      }),
    );
    const page = await open("product", {
      pace: 600000,
    });
    const answered = await page.evaluate(async () => {
      const frame = () => new Promise((next) => requestAnimationFrame(next));
      const press = (query) => document.querySelector(query).click();
      const result = {};
      press('[data-run="disks"] input');
      await frame();
      await frame();
      press('[data-run="network"] input');
      await frame();
      result.secondChoice =
        document.querySelector(".run.on").dataset.run === "network";
      press("[data-ask]");
      await frame();
      await frame();
      press("[data-keep]");
      await frame();
      result.closesWhileOpening = !document.querySelector("dialog").open;
      press("[data-ask]");
      await frame();
      result.opensWhileClosing = document.querySelector("dialog").open;
      await new Promise((r) => setTimeout(r, 700));
      result.left = document.querySelectorAll("[data-lingers]").length;
      result.running = document.getAnimations().length;
      return result;
    });
    console.log(
      JSON.stringify({
        answered,
      }),
    );
  },
  async key() {
    const page = await open("product", {
      pace: 600000,
    });
    await page.locator('[data-run="boot"] input').focus();
    await page.evaluate(hold);
    await page.keyboard.press("ArrowDown");
    await page.waitForTimeout(40);
    console.log(
      JSON.stringify(
        await page.evaluate(() => ({
          animations: document.getAnimations().length,
          chosen: document.querySelector(".run.on").dataset.run,
        })),
      ),
    );
  },
  async shot() {
    const [name, out] = words;
    const page = await open(
      name,
      name === "brand" && !options.live
        ? {
            replay: 1,
          }
        : {},
    );
    if (name === "brand" && !options.live) {
      await page.keyboard.press("Shift");
      await page.waitForTimeout(80);
    }
    if (options.y)
      await page.evaluate((y) => scrollTo(0, y), Number(options.y));
    await page.waitForTimeout(80);
    await page.screenshot({
      fullPage: !!options.full,
      path: out,
    });
  },
  async signature() {
    const out = folder();
    const page = await open("brand", {
      held: 1,
    });
    const has = await page.evaluate(() => window.opening?.duration ?? 0);
    const shares = options.at
      ? String(options.at).split(",").map(Number)
      : SHARES;
    for (const share of has
      ? shares
      : [
          1,
        ]) {
      if (has)
        await page.evaluate(
          ([time]) => window.opening.seek(time),
          [
            share * has,
          ],
        );
      await page.waitForTimeout(60);
      await page.screenshot({
        path: path.join(
          out,
          `signature-${String(Math.round(share * 100)).padStart(3, "0")}.png`,
        ),
      });
    }
    console.log(
      JSON.stringify({
        act: "signature",
        ms: has,
      }),
    );
  },
  async strip() {
    const out = folder();
    for (const name of words.slice(0, -1)) {
      const { page, list, total, seek, rest } = await start(name);
      fs.writeFileSync(path.join(out, `${name}-rest.png`), rest);
      const shares = options.at
        ? String(options.at).split(",").map(Number)
        : SHARES;
      for (const share of shares) {
        await seek(share);
        await page.waitForTimeout(30);
        await page.screenshot({
          path: path.join(
            out,
            `${name}-${String(Math.round(share * 100)).padStart(3, "0")}.png`,
          ),
        });
      }
      console.log(
        JSON.stringify({
          act: name,
          moves: list.map(
            (a) => `${a.on}${a.pseudo ?? ""} ${a.end}ms ${a.easing}`,
          ),
          ms: total,
        }),
      );
      await page.close();
    }
  },
};
try {
  if (!run[command])
    throw new Error(`commands: ${Object.keys(run).join(", ")}`);
  await run[command]();
} finally {
  await browser.close();
  server.close();
}
