// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { at, click, end, hold, open } from "./lab.mjs";

for (const theme of [
  "light",
  "dark",
]) {
  const page = await open({
    page: "product",
    scale: 2,
    theme,
  });
  await hold(page);
  await click(page, "[data-ask]");
  await at(page, 400);
  await page.screenshot({
    clip: {
      height: 150,
      width: 330,
      x: 430,
      y: 310,
    },
    path: `${process.argv[2]}-${theme}.png`,
  });
  await page.close();
}
await end();
