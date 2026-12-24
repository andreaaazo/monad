// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { ACTS, boxes, expect, tell } from "./acts.mjs";
import { end, open } from "./lab.mjs";

const less = {
  "the page": (page) =>
    page.evaluate(() => {
      document.documentElement.dataset.motion = "reduced";
    }),
  "the system": (page) =>
    page.emulateMedia({
      reducedMotion: "reduce",
    }),
};
const running = (page) =>
  page.evaluate(
    () =>
      document.getAnimations({
        subtree: true,
      }).length,
  );
const frame = (page) =>
  page.evaluate(
    () =>
      new Promise((ready) =>
        requestAnimationFrame(() => requestAnimationFrame(ready)),
      ),
  );
for (const [who, change] of Object.entries(less)) {
  for (const act of [
    "choose",
    "dialog",
    "note-brand",
  ]) {
    const { go, page: where } = ACTS[act];
    const page = await open({
      more: {
        speed: 0.02,
      },
      page: where,
    });
    await go(page);
    await frame(page);
    expect(
      `${act}: something runs before ${who} asks`,
      (await running(page)) > 0,
      true,
    );
    await change(page);
    await frame(page);
    expect(`${act}: ${who} asks, animations left`, await running(page), 0);
    expect(
      `${act}: ${who} asks, lines still passing`,
      (await boxes(page, ".line")).length,
      0,
    );
    await page.close();
  }
  const page = await open({
    more: {
      replay: 1,
    },
    page: "brand",
  });
  const address = new URL(page.url());
  address.searchParams.delete("held");
  await page.goto(address.href);
  await page.waitForFunction(() => !document.querySelector("canvas").hidden);
  await change(page);
  await frame(page);
  expect(
    `the signature: ${who} asks`,
    await page.evaluate(() => ({
      drawn: !document.querySelector("canvas").hidden,
      picture: !document.querySelector(".last").hidden,
    })),
    {
      drawn: false,
      picture: true,
    },
  );
  await page.close();
}
const quiet = await open({
  motion: "reduced",
  page: "brand",
});
expect(
  "the signature with less motion, from its own tokens",
  await quiet.evaluate(async () => {
    const { motion } = await import("../../F/motion.js");
    let share;
    try {
      share = motion.signature.at(1);
    } catch (error) {
      return error.message;
    }
    return {
      duration: motion.signature.duration,
      line: share.line(),
      picture: share.picture,
      shown: !document.querySelector(".last").hidden,
    };
  }),
  {
    duration: 0,
    line: {
      lift: 1,
      light: 1,
    },
    picture: 1,
    shown: true,
  },
);
await quiet.close();
tell(
  "the setting takes what runs to its last frame, and a total of 0 is the last frame",
);
await end();
