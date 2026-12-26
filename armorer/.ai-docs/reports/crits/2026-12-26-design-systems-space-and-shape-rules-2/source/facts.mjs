// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

import path from "node:path";

const source = path.resolve(process.argv[2]);
const { browser } = await import(`${source}/shoot.mjs`);
const engine = await browser();
const open = async (query, width = 1440, height = 900) => {
  const tab = await engine.page({
    height,
    width,
  });
  await tab.open(`file://${source}/screen.html?rules=after&${query}`);
  while (
    !(await tab.evaluate("document.documentElement.dataset.ready === 'yes'"))
  )
    await new Promise((done) => setTimeout(done, 30));
  return tab;
};
const files = await open("page=files");
console.log(
  "filled at rest:",
  await files.evaluate(
    "[...document.querySelectorAll('.first, .sure')].filter((one) => one.checkVisibility()).map((one) => one.innerText).join(', ')",
  ),
);
for (const width of [
  1121,
  1122,
]) {
  await files.size(width, 900);
  console.log(
    `list of Files at ${width}:`,
    await files.evaluate(
      "document.querySelector('.list').getBoundingClientRect().width",
    ),
  );
}
const measures = await open("page=measures", 900);
let last;
for (let width = 900; width <= 1440; width += 1) {
  await measures.size(width, 900);
  const now = await measures.evaluate(
    "document.querySelector('.proof p').getBoundingClientRect().left",
  );
  if (last !== undefined && Math.abs(now - last) > 4)
    console.log(
      `text of a proof moves by ${(now - last).toFixed(1)} px at ${width}`,
    );
  last = now;
}
const dialog = await open("page=files&open=dialog");
console.log(
  "z-index of menu, veil, dialog:",
  await dialog.evaluate(
    "['.menu', '.veil', '.dialog'].map((one) => getComputedStyle(document.querySelector(one)).zIndex).join(', ')",
  ),
);
await dialog.evaluate("document.querySelector('.dialog .sure').click()");
console.log(
  "focus once a removal is confirmed:",
  await dialog.evaluate("document.activeElement.innerText"),
);
const phone = await open("page=files&open=dialog", 390, 844);
console.log(
  "dialog from the window at 390:",
  await phone.evaluate(
    "document.querySelector('.dialog').getBoundingClientRect().left",
  ),
  "margin of the page:",
  await phone.evaluate(
    "getComputedStyle(document.querySelector('main')).paddingLeft",
  ),
);
const windows = await open("page=windows");
console.log(
  "content of a window, before and after its menu opens:",
  await windows.evaluate(
    "(() => { const front = document.querySelector('.window.front'); const inside = front.querySelector('header').nextElementSibling; const before = inside.getBoundingClientRect().top; front.querySelector('[aria-haspopup]').click(); return before + ', ' + inside.getBoundingClientRect().top; })()",
  ),
);
await engine.close();
