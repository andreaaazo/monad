// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

import { browser } from "../../../systems/2026-12-26-space-and-shape-rules/source/shoot.mjs";

const b = await browser({
  text: 16,
});
for (const [page, width] of [
  [
    "panel",
    1440,
  ],
  [
    "panel",
    390,
  ],
  [
    "files",
    1440,
  ],
]) {
  const p = await b.page({
    height: 900,
    theme: "light",
    width,
  });
  await p.open(`file://${import.meta.dirname}/trial.html?page=${page}&cure=0`);
  while (
    !(await p.evaluate("document.documentElement.dataset.ready === 'yes'"))
  )
    await new Promise((done) => setTimeout(done, 40));
  const read = `(() => { const rows = [...document.querySelectorAll("tbody tr")]; return JSON.stringify({ first: rows[0].getBoundingClientRect().top, row: rows[0].getBoundingClientRect().height, whole: rows.filter((r) => r.getBoundingClientRect().bottom <= innerHeight).length, over: document.documentElement.scrollWidth - innerWidth }); })()`;
  console.log(page, width, "compact", await p.evaluate(read));
  await p.evaluate(
    `document.querySelectorAll("[data-density]").forEach((e) => e.removeAttribute("data-density"))`,
  );
  console.log(page, width, "comfortable", await p.evaluate(read));
  await p.close();
}
await b.close();
