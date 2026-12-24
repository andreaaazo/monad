// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { at, choose, click, end, hold, open } from "./lab.mjs";

const edges = (page, wanted) =>
  page.evaluate(
    (all) =>
      [
        ...document.querySelectorAll(all),
      ].map((e) => {
        const { left, right } = e.getBoundingClientRect();
        return [
          left,
          right,
        ].map((n) => Math.round(n * 100) / 100);
      }),
    wanted,
  );
const tell = (what, found) => console.log(what, JSON.stringify(found));

const brand = await open({
  motion: "reduced",
  page: "brand",
});
tell(
  "the signature with less motion",
  await brand.evaluate(async () => {
    const { motion } = await import("../../F/motion.js");
    try {
      return motion.signature.at(1).picture;
    } catch (error) {
      return error.message;
    }
  }),
);
for (const [w, scale] of [
  [
    1440,
    1,
  ],
  [
    390,
    2,
  ],
  [
    390,
    3,
  ],
]) {
  const page = await open({
    page: "product",
    scale,
    w,
  });
  await hold(page);
  await choose(page, "network");
  await at(page, 0);
  tell(
    `${w} px at scale ${scale}, the lines start at`,
    await edges(page, ".line"),
  );
  tell("the row is at", await edges(page, '[data-run="network"]'));
}
const product = await open({
  page: "product",
});
await hold(product);
await click(product, "[data-ask]");
await at(product, 400);
tell("the dialog is at", await edges(product, "dialog"));
tell("its lines rest at", await edges(product, ".round"));
const evidence = await open({
  page: "evidence",
});
await hold(evidence);
await click(evidence, "[data-note]");
await at(evidence, 400);
tell(
  "the edge of the answer is at",
  await edges(evidence, ".answer:not([hidden]) .stay"),
);
tell(
  "its lines rest at",
  await edges(evidence, ".answer:not([hidden]) .stay b"),
);
await end();
