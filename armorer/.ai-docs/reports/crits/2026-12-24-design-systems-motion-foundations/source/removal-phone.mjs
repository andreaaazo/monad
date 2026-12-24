// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { click, end, hold, open } from "./lab.mjs";

for (const [w, h] of [
  [
    390,
    844,
  ],
  [
    320,
    640,
  ],
]) {
  const page = await open({
    h,
    page: "product",
    scale: 2,
    w,
  });
  await page.evaluate(() =>
    document.querySelector("[data-ask]").scrollIntoView({
      block: "center",
    }),
  );
  await click(page, "[data-ask]");
  await hold(page);
  await click(page, "[data-remove]");
  console.log(
    `${w} x ${h}`,
    JSON.stringify(
      await page.evaluate(() => ({
        lines: [
          ...document.querySelectorAll(".line"),
        ].map((line) => Math.round(line.getBoundingClientRect().top)),
        words: Math.round(
          document.querySelector("[data-status]").getBoundingClientRect().top,
        ),
      })),
    ),
  );
  if (w === 390)
    await page.screenshot({
      path: process.argv[2],
    });
  await page.close();
}
await end();
