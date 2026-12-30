// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later
// Usage: node around.mjs <a folder with page.html, fonts/ and tokens/>. For each thing around the pair,
// at 1440 px, prints the height of the first claim, how far it starts under the top of its proof and
// ends over its foot, and the width and the height of that proof.
import {
  launch,
  PIN,
} from "../../../crits/2026-12-30-type-claims/source/cdp.mjs";

const stretch = {
  fixed: ".result { height: 20rem }",
  "flex column":
    "body { display: flex; flex-direction: column; min-height: 1600px } .result { flex: 1 }",
  grid: "body { display: grid; grid-auto-rows: 20rem }",
  "grid, 1600 px": "body { display: grid; min-height: 1600px }",
  none: "",
};
const start = ".result { align-content: start; align-self: start }";
const content = ".result { align-content: start; align-self: auto }";
const self = ".result { align-content: normal; align-self: start }";
const neither = ".result { align-content: normal; align-self: auto }";
const cases = Object.entries(stretch).flatMap(([name, around]) =>
  Object.entries({
    content,
    neither,
    self,
    start,
  }).map(([kind, rule]) => [
    `${name}, ${kind}`,
    around + rule,
    "",
  ]),
);
const two = (tag) =>
  `<${tag}>with monados, from the power on to the passphrase of the disk.</${tag}><${tag}>Median of 3 boots.</${tag}>`;
const reader = "p { margin-block-end: 2em !important }";
const stacked = `body { --page-names: 0px } body > * { max-width: 40rem }
  .result { grid-template-columns: minmax(0, var(--page-measure)) }
  .result > :not(.value) { max-width: 28rem }
  .value { container-type: inline-size; text-align: start }`;
cases.push(
  [
    "two <p>",
    "",
    two("p"),
  ],
  [
    "two <p>, a reader",
    reader,
    two("p"),
  ],
  [
    "two <div>, a reader",
    reader,
    two("div"),
  ],
  [
    "a part of 66 rem",
    "body > * { max-width: 66rem }",
    "",
  ],
  [
    "53 rem, names of 20",
    "body { --page-names: 20rem } body > * { max-width: 53rem }",
    "",
  ],
  [
    "52 rem, names of 20",
    "body { --page-names: 20rem } body > * { max-width: 52rem }",
    "",
  ],
  [
    "40 rem, one over the other",
    stacked,
    "",
  ],
);

const read = (css, proof) => `{
  const style = document.createElement("style");
  style.textContent = ${JSON.stringify(css)};
  document.head.append(style);
  const [box, own] = document.querySelector(".result").children;
  if (${JSON.stringify(proof)}) own.innerHTML = ${JSON.stringify(proof)};
  const claim = box.firstElementChild.getBoundingClientRect();
  const lines = own.getBoundingClientRect();
  [claim.height, claim.top - lines.top, lines.bottom - claim.bottom, lines.width, lines.height]
    .map((length) => length.toFixed(1)).join(" ");
}`;

const browser = await launch(PIN);
try {
  for (const [name, css, proof] of cases) {
    const page = await browser.page(`file://${process.argv[2]}/page.html`, {});
    await page.settle();
    console.log(name.padEnd(28), await page.eval(read(css, proof)));
    await page.close();
  }
} finally {
  browser.close();
}
