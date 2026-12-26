// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

import { browser, sleep } from "./shoot.mjs";

const [, , out, ...asked] = process.argv;
const b = await browser();
await Promise.all(
  asked.map(async (one) => {
    const [name, theme, width, query = ""] = one.split(",");
    const p = await b.page({
      height: 1000,
      theme,
      width: +width,
    });
    await p.open(`file://${import.meta.dirname}/../index.html?${query}`);
    while (
      !(await p.evaluate("document.documentElement.dataset.ready === 'yes'"))
    )
      await sleep(30);
    await p.evaluate(
      "(async () => { for (const one of document.querySelectorAll('iframe')) one.loading = 'eager'; await new Promise((done) => setTimeout(done, 4000)); return true; })()",
    );
    await p.shot(`${out}/index-${name}.png`, {
      whole: true,
    });
    console.log(
      name,
      JSON.stringify(
        await p.evaluate(
          "[innerWidth, document.documentElement.scrollWidth, document.documentElement.scrollHeight, [...document.querySelectorAll('.hold')].map((h) => h.dataset.height).join()]",
        ),
      ),
    );
  }),
);
await b.close();
