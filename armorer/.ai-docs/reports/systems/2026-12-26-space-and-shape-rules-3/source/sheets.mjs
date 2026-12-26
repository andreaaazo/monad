// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

import { settle } from "./force.mjs";
import { browser, sleep } from "./shoot.mjs";

const [, , out, ...asked] = process.argv;
const b = await browser();
await Promise.all(
  asked.map(async (one) => {
    const [sheet, theme, dpr = "1"] = one.split(",");
    const p = await b.page({
      dpr: +dpr,
      forced: theme === "forced",
      height: 900,
      theme: theme === "forced" ? "dark" : theme,
      width: 1440,
    });
    await p.open(`file://${import.meta.dirname}/choices.html?sheet=${sheet}`);
    while (
      !(await p.evaluate("document.documentElement.dataset.ready === 'yes'"))
    )
      await sleep(30);
    await p.evaluate("document.fonts.ready.then(() => true)");
    await settle(p);
    await p.shot(
      `${out}/choice-${sheet}-${theme}${dpr === "1" ? "" : `-${dpr}`}.png`,
      {
        whole: true,
      },
    );
  }),
);
await b.close();
