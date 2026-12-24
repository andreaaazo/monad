// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { done, hold, open, seek } from "./lib.mjs";

const seedOf = (n) => () => (n = (n * 16807) % 2147483647) / 2147483647;
let checked = 0,
  faults = 0;
for (const [w, h] of [
  [
    1440,
    900,
  ],
  [
    390,
    844,
  ],
])
  for (const seed of [
    3,
    11,
    42,
  ]) {
    const page = await open(
      `kit/pages/product.html?route=${process.argv[2]}&pace=40`,
      {
        h,
        w,
      },
    );
    await hold(page);
    const random = seedOf(seed);
    const said = [];
    for (let step = 0; step < 22; step++) {
      const act = await page.evaluate((r) => {
        const dialog = document.querySelector("dialog");
        const can = [];
        if (dialog.open) can.push("[data-keep]", "[data-remove]");
        else {
          document
            .querySelectorAll(".run:not(.on) input")
            .forEach((e) =>
              can.push(`[data-run="${e.closest(".run").dataset.run}"] input`),
            );
          if (document.querySelector(".run.on"))
            can.push("[data-ask]", "[data-ask]");
          if (!document.querySelector("[data-status]").hidden)
            can.push("[data-status] button");
          if (document.querySelector('[data-part="failed"]:not([hidden])'))
            can.push("[data-again]", "[data-again]");
        }
        const query = can[Math.floor(r * can.length)];
        window.held = [];
        document.querySelector(query).click();
        return query;
      }, random());
      said.push(act);
      for (const time of [
        0,
        80,
        160,
      ]) {
        await seek(page, time);
        const bad = await page.evaluate(() => {
          const open =
            document.querySelector("dialog").open ||
            document.querySelector("[data-lingers]");
          const all = [];
          const walk = document.createTreeWalker(
            document.body,
            NodeFilter.SHOW_TEXT,
          );
          while (walk.nextNode()) {
            const text = walk.currentNode,
              parent = text.parentElement;
            if (
              !text.textContent.trim() ||
              !parent.checkVisibility() ||
              parent.closest("script, style, dialog, [data-lingers]")
            )
              continue;
            const range = document.createRange();
            range.selectNodeContents(text);
            for (const box of range.getClientRects())
              all.push({
                box,
                parent,
                said: text.textContent.trim().slice(0, 30),
              });
          }
          const out = [];
          for (let i = 0; i < all.length; i++)
            for (let j = i + 1; j < all.length; j++) {
              const [a, b] = [
                all[i],
                all[j],
              ];
              const x =
                  Math.min(a.box.right, b.box.right) -
                  Math.max(a.box.left, b.box.left),
                y =
                  Math.min(a.box.bottom, b.box.bottom) -
                  Math.max(a.box.top, b.box.top);
              if (x > 1 && y > 8)
                out.push(`${a.said} / ${b.said} by ${y.toFixed(1)}`);
            }
          const wide = all
            .filter(({ box }) => box.left < 0 || box.right > innerWidth)
            .map(({ said }) => `out of the screen: ${said}`);
          const whole = window.held
            .filter(
              (a) => a.playState !== "finished" && a.effect.target.isConnected,
            )
            .map(
              (a) => new DOMMatrix(getComputedStyle(a.effect.target).transform),
            )
            .filter(
              (m) =>
                Math.abs(m.e - Math.round(m.e)) > 0.001 ||
                Math.abs(m.f - Math.round(m.f)) > 0.001,
            )
            .map((m) => `not a whole pixel: ${m.e} ${m.f}`);
          return [
            ...out,
            ...wide,
            ...whole,
          ];
        });
        checked++;
        if (bad.length) {
          faults++;
          console.log(
            w,
            seed,
            said.slice(-2).join(" > "),
            time,
            bad.slice(0, 3),
          );
        }
      }
      if (random() > 0.5) await page.waitForTimeout(90);
    }
    await page.close();
  }
console.log(
  JSON.stringify({
    faults,
    stills: checked,
  }),
);
await done();
