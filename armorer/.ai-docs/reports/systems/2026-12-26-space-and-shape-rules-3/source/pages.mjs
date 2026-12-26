// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

import { browser } from "./shoot.mjs";

const [, , ...asked] = process.argv;
const b = {};
for (const one of asked) {
  const [
    page,
    rules,
    theme,
    width,
    height = "900",
    open = "",
    text = "16",
    extra = "",
  ] = one.split(",");
  b[text] ??= await browser({
    text: +text || 16,
  });
  const p = await b[text].page({
    forced: theme === "forced",
    height: +height || 900,
    theme: theme === "forced" ? "dark" : theme,
    width: +width,
  });
  await p.open(
    `file://${import.meta.dirname}/screen.html?page=${page}&rules=${rules}&open=${open}&${extra}`,
  );
  for (
    let turn = 0;
    turn < 50 &&
    !(await p.evaluate("document.documentElement.dataset.ready === 'yes'"));
    turn += 1
  )
    await new Promise((r) => setTimeout(r, 40));
  await p.evaluate(
    "document.fonts.ready.then(() => new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(() => r(true)))))",
  );
  const name = [
    page,
    rules,
    theme,
    [
      "900",
      "whole",
    ].includes(height)
      ? width
      : `${width}x${height}`,
    open,
    (+text || 16) === 16 ? "" : `t${text}`,
    extra.replaceAll(/[=&]+/g, "-"),
  ]
    .filter(Boolean)
    .join("-");
  await p.shot(`${process.env.OUT}/${name}.png`, {
    whole: height === "whole",
  });
  console.log(
    name,
    await p.evaluate(
      "JSON.stringify([document.documentElement.scrollWidth, innerWidth, document.documentElement.scrollHeight])",
    ),
  );
  await p.close();
}
for (const x of Object.values(b)) await x.close();
