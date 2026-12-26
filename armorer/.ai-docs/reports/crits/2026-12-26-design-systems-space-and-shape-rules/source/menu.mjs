// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

import { browser } from "../../../systems/2026-12-26-space-and-shape-rules/source/shoot.mjs";

const b = await browser({
  text: 16,
});
for (const width of [
  320,
  390,
  768,
  1440,
]) {
  const p = await b.page({
    height: 844,
    theme: "light",
    width,
  });
  await p.open(
    `file://${import.meta.dirname}/../../../systems/2026-12-26-space-and-shape-rules/source/screen.html?page=files&rules=after&open=menu`,
  );
  while (
    !(await p.evaluate("document.documentElement.dataset.ready === 'yes'"))
  )
    await new Promise((done) => setTimeout(done, 40));
  console.log(
    width,
    await p.evaluate(`JSON.stringify((() => {
      const from = document.querySelector("[aria-expanded=true]").closest("tr");
      const menu = document.querySelector(".menu").getBoundingClientRect();
      const row = from.getBoundingClientRect();
      const over = [...document.querySelectorAll("tbody tr")].filter((r) => { const x = r.getBoundingClientRect(); return x.bottom > menu.top + 1 && x.top < menu.bottom - 1; });
      return { of: from.querySelector("th").textContent, row: [row.top, row.bottom], menu: [menu.top, menu.bottom], over: over.map((r) => r.querySelector("th").textContent) };
    })())`),
  );
  await p.close();
}
await b.close();
