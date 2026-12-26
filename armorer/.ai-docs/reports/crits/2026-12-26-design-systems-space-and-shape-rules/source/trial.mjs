// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

import process from "node:process";
import { browser } from "../../../systems/2026-12-26-space-and-shape-rules/source/shoot.mjs";

const [, , ...asked] = process.argv;
const b = {};
for (const one of asked) {
  const [
    page,
    cure,
    theme,
    width,
    height = "900",
    open = "",
    text = "16",
    many = "",
    rows = "blue",
  ] = one.split(",");
  b[text] ??= await browser({
    text: +text,
  });
  const p = await b[text].page({
    forced: theme === "forced",
    height: +height || 900,
    theme: theme === "forced" ? "dark" : theme,
    width: +width,
  });
  await p.open(
    `file://${import.meta.dirname}/trial.html?page=${page}&cure=${cure}&open=${open}&many=${many}&rows=${rows}`,
  );
  while (
    !(await p.evaluate("document.documentElement.dataset.ready === 'yes'"))
  )
    await new Promise((done) => setTimeout(done, 40));
  await p.evaluate(
    "document.fonts.ready.then(() => new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(() => r(true)))))",
  );
  const name = [
    page,
    `cure${cure}`,
    theme,
    width,
    open,
    text === "16" ? "" : `t${text}`,
    many,
    rows === "blue" ? "" : rows,
  ]
    .filter(Boolean)
    .join("-");
  await p.shot(`${process.env.OUT}/${name}.png`, {
    whole: height === "whole",
  });
  console.log(
    name,
    await p.evaluate(`JSON.stringify({
      wide: [document.documentElement.scrollWidth, innerWidth],
      tall: document.documentElement.scrollHeight,
      whole: [...document.querySelectorAll("tbody tr")].filter((r) => r.getBoundingClientRect().height > 0 && r.getBoundingClientRect().bottom <= innerHeight).length,
      values: document.querySelector(".values dd")?.getBoundingClientRect().left,
      title: getComputedStyle(document.querySelector("main .title") ?? document.body).fontSize,
    })`),
  );
  await p.close();
}
for (const each of Object.values(b)) await each.close();
