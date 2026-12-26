// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { readFile } from "node:fs/promises";
import { launch } from "./browser.mjs";
import { jumpsOf, sweep } from "./jumps.mjs";

const [program, base] = process.argv.slice(2);
const FAULTS = [
  {
    expect: ({ after, before }) => after.tall - before.tall === 500,
    fault: "500 px of nothing at the end of the page",
    make: `document.querySelector("main").insertAdjacentHTML("afterend", '<div style="height: 500px"></div>')`,
    measure: "tall",
  },
  {
    expect: ({ after, before }) => after.words - before.words === -9,
    fault: "a paragraph of nine words hidden",
    make: `document.querySelector("#proof-nine").hidden = true`,
    measure: "words",
    ready: `document.querySelector("main").insertAdjacentHTML("afterbegin", '<p id="proof-nine">one two three four five six seven eight nine</p>')`,
  },
  {
    expect: ({ after, before }) =>
      after.seen < before.seen && after.words === before.words,
    fault: "the content pushed 700 px down",
    make: `document.querySelector("main").style.paddingTop = "700px"`,
    measure: "seen",
  },
  {
    expect: ({ after }) => after.lineLongest === 120,
    fault: "a line of 120 characters",
    make: `document.querySelector("main").insertAdjacentHTML("afterbegin", '<p style="white-space: pre; max-width: none; font-size: 8px">' + "a".repeat(59) + " " + "b".repeat(60) + "\\nend</p>")`,
    measure: "lineLongest",
  },
  {
    expect: ({ after, before }) => after.lineMiddle < before.lineMiddle / 2,
    fault: "every text in a column of 9 rem",
    make: `document.head.insertAdjacentHTML("beforeend", "<style>:is(p, li, dd) { max-width: 9rem !important }</style>")`,
    measure: "lineMiddle",
  },
  {
    expect: ({ after, before }) => after.sides - before.sides === 12,
    fault: "three boxes of four sides in the first window",
    make: `document.querySelector("main").insertAdjacentHTML("afterbegin", '<div style="border: 1px solid; position: fixed; inset: 200px auto auto 100px; width: 9px; height: 9px"></div>'.repeat(3))`,
    measure: "sides",
  },
  {
    expect: ({ after, before }) => after.boxes - before.boxes === 2,
    fault: "two closed boxes and one with an open side",
    make: `document.querySelector("main").insertAdjacentHTML("afterbegin", ["1px", "1px", "1px 1px 1px 0"].map((sides) => '<div style="border: solid; border-width: ' + sides + '; position: fixed; inset: 200px auto auto 100px; width: 9px; height: 9px"></div>').join(""))`,
    measure: "boxes",
  },
  {
    expect: ({ after, before }) => after.cutWords - before.cutWords === 3,
    fault: "four words, three of them past the edge of their box",
    make: `document.querySelector("main").insertAdjacentHTML("afterbegin", '<div style="overflow: hidden; width: 60px; white-space: pre"><span style="display: inline-block; width: 60px">one</span>two three four</div>')`,
    measure: "cutWords",
  },
  {
    expect: ({ after, before }) =>
      after.cutCode - before.cutCode === 2 &&
      after.cutWords === before.cutWords,
    fault: "a line of code with two words past its edge",
    make: `document.querySelector("main").insertAdjacentHTML("afterbegin", '<pre style="overflow: auto; width: 60px"><span style="display: inline-block; width: 60px">one</span>two three</pre>')`,
    measure: "cutCode",
  },
  {
    expect: ({ after, before }) => after.cutFields - before.cutFields === 1,
    fault: "a field with a value longer than itself",
    make: `document.querySelector("main").insertAdjacentHTML("afterbegin", '<input class="in" style="width: 90px" value="a value longer than its own field">')`,
    measure: "cutFields",
  },
  {
    expect: ({ after }) => after.overflow === 560,
    fault: "a block of 2000 px at the edge of a window of 1440",
    make: `document.querySelector("main").insertAdjacentHTML("afterbegin", '<div style="position: absolute; left: 0; width: 2000px; height: 1px"></div>')`,
    measure: "overflow",
  },
  {
    expect: ({ after, before }) => after.used < before.used / 2,
    fault: "every part but the first hidden, in a page as tall as before",
    make: `(() => { const { style } = document.querySelector("main"); style.height = document.querySelector("main").offsetHeight + "px"; for (const part of document.querySelectorAll("main .part ~ .part")) part.style.visibility = "hidden"; })()`,
    measure: "used",
  },
  {
    expect: ({ after, before }) =>
      before.textWide - after.textWide >= 100 && after.textWide === 300,
    fault: "the column of the text set to 300 px",
    make: `document.head.insertAdjacentHTML("beforeend", "<style>.opening > p { width: 300px }</style>")`,
    measure: "textWide",
  },
  {
    expect: ({ after, before }) => after.textAt - before.textAt === 40,
    fault: "the text moved by 40 px",
    make: `document.head.insertAdjacentHTML("beforeend", "<style>.opening > p { position: relative; left: 40px }</style>")`,
    measure: "textAt",
  },
];
const probe = await readFile(new URL("probe.js", import.meta.url), "utf8");
const browser = await launch(program);
const page = await browser.open();
let missed = 0;
for (const letter of [
  "a",
  "b",
  "c",
]) {
  for (const { expect, fault, make, measure, ready } of FAULTS) {
    await page.size(1440, 900);
    await page.go(
      new URL(`benchmark.html?view=full&motion=reduced&all=${letter}`, base)
        .href,
    );
    await page.evaluate(probe);
    if (ready) await page.evaluate(`(() => { ${ready} })()`);
    const before = await page.evaluate("ARMORER_PROBE()");
    const still = await page.evaluate("ARMORER_PROBE()");
    await page.evaluate(`(() => { ${make} })()`);
    const after = await page.evaluate("ARMORER_PROBE()");
    const caught =
      expect({
        after,
        before,
      }) &&
      !expect({
        after: still,
        before,
      });
    if (!caught) missed += 1;
    console.log(
      `${caught ? "caught" : "MISSED"} ${letter} ${measure}: ${fault}: ${before[measure]} to ${after[measure]}`,
    );
  }
}
for (const letter of [
  "a",
  "b",
  "c",
]) {
  const widths = [];
  for (const fault of [
    "",
    "@media (width >= 1000px) { .opening > p { width: 200px } }",
  ]) {
    await page.size(320, 900);
    await page.go(
      new URL(`landing.html?view=full&motion=reduced&all=${letter}`, base).href,
    );
    await page.evaluate(probe);
    await page.evaluate(
      `void document.head.insertAdjacentHTML("beforeend", ${JSON.stringify(`<style>${fault}</style>`)})`,
    );
    widths.push(
      jumpsOf(await sweep(page))
        .filter(({ narrower }) => narrower > 300)
        .map(({ from, to }) => `${from}-${to}`)
        .join(),
    );
  }
  const caught = widths[0] === "" && widths[1] === "960-1000";
  if (!caught) missed += 1;
  console.log(
    `${caught ? "caught" : "MISSED"} ${letter} jumps: the text cut to 200 px from a window of 1000: "${widths[0]}" to "${widths[1]}"`,
  );
}
await browser.close();
console.log(`${missed} missed of ${(FAULTS.length + 1) * 3}`);
process.exitCode = missed ? 1 : 0;
