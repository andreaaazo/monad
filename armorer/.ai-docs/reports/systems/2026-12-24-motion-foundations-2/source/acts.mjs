// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { at, choose, click, hold, open } from "./lab.mjs";

const press = (query) => (page) => click(page, query);
export const near = (query) => (page) =>
  page.evaluate(
    (name) =>
      document.querySelector(name).scrollIntoView({
        block: "center",
      }),
    query,
  );
const asked = async (page) => {
  await click(page, "[data-ask]");
  await at(page, 400);
};
const removed = async (page) => {
  await asked(page);
  await click(page, "[data-remove]");
  await at(page, 400);
};
export const ACTS = {
  add: {
    go: press("[data-add]"),
    page: "add",
    prepare: (page) => page.fill("#commit", "dca72a4411ff"),
  },
  choose: {
    go: (page) => choose(page, "disks"),
    page: "product",
  },
  dialog: {
    go: press("[data-ask]"),
    page: "product",
  },
  fail: {
    go: async (page) => {
      await choose(page, "memory");
      await page.waitForSelector('[data-part="failed"]:not([hidden])');
    },
    more: {
      pace: 60,
    },
    page: "product",
  },
  "note-brand": {
    go: press("[data-note]"),
    page: "brand",
  },
  "note-brand-close": {
    go: press("[data-note]"),
    page: "brand",
    prepare: async (page) => {
      await click(page, "[data-note]");
      await at(page, 400);
    },
  },
  "note-evidence": {
    go: press("[data-note]"),
    page: "evidence",
  },
  "note-evidence-close": {
    go: press("[data-note]"),
    page: "evidence",
    prepare: async (page) => {
      await click(page, "[data-note]");
      await at(page, 400);
    },
  },
  remove: {
    go: press("[data-remove]"),
    page: "product",
    prepare: asked,
  },
  restore: {
    go: press("[data-status] button"),
    page: "product",
    prepare: removed,
  },
  wrong: {
    go: press("[data-add]"),
    page: "add",
  },
};
export const LINES = ".line, .stay b, .round";
export const begin = async (name, options = {}, still = true) => {
  const { go, more, page: where, prepare } = ACTS[name];
  const page = await open({
    more,
    page: where,
    ...options,
  });
  if (options.reach) await options.reach(page);
  else if (where === "brand") await near("[data-note]")(page);
  await hold(page);
  if (prepare) await prepare(page);
  await page.evaluate(() => {
    window.held.length = 0;
  });
  if (still) await go(page);
  return page;
};
export const boxes = (page, query = LINES) =>
  page.evaluate(
    (all) =>
      [
        ...document.querySelectorAll(all),
      ]
        .filter((e) => e.checkVisibility())
        .map((e) => {
          const { left, right, top, bottom } = e.getBoundingClientRect();
          const round = (n) => Math.round(n * 100) / 100;
          return {
            bottom: round(bottom),
            left: round(left),
            opacity: Number(getComputedStyle(e).opacity),
            right: round(right),
            top: round(top),
          };
        }),
    query,
  );
let faults = 0;
let looked = 0;
export const expect = (what, got, want) => {
  looked++;
  if (JSON.stringify(got) === JSON.stringify(want)) return;
  faults++;
  if (faults <= 6)
    console.log(
      `FAULT ${what}: ${JSON.stringify(got)}, wanted ${JSON.stringify(want)}`,
    );
};
export const tell = (name) => {
  console.log(
    JSON.stringify({
      check: name,
      faults,
      looked,
    }),
  );
  if (faults) process.exitCode = 1;
};
