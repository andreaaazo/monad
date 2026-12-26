// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

import { force, settle } from "./force.mjs";
import { browser, sleep } from "./shoot.mjs";

const [, , ...asked] = process.argv;
const b = await browser();
for (const one of asked) {
  const [rules, theme, dpr = "1"] = one.split(",");
  const p = await b.page({
    dpr: +dpr,
    forced: theme === "forced",
    theme: theme === "forced" ? "dark" : theme,
    width: 1440,
  });
  await p.open(`file://${import.meta.dirname}/matrix.html?rules=${rules}`);
  while (
    !(await p.evaluate("document.documentElement.dataset.ready === 'yes'"))
  )
    await sleep(40);
  await p.evaluate("document.fonts.ready.then(() => true)");
  await force(p);
  await settle(p);
  await p.shot(`${process.env.OUT}/states-${rules}-${theme}.png`, {
    whole: true,
  });
}
await b.close();
