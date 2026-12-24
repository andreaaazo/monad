// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { at, choose, end, hold, open } from "./lab.mjs";

const page = await open({
  motion: "reduced",
  page: "product",
});
await hold(page);
await choose(page, "network");
for (const time of [
  0,
  50,
]) {
  await at(page, time);
  console.log(
    `with less motion, at ${time} ms, the lines are at`,
    JSON.stringify(
      await page.evaluate(() =>
        [
          ...document.querySelectorAll(".line"),
        ].map(
          (line) => Math.round(line.getBoundingClientRect().left * 10) / 10,
        ),
      ),
    ),
  );
}
await end();
