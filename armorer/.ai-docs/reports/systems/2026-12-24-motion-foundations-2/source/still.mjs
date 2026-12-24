// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { ACTS, begin, boxes, expect, tell } from "./acts.mjs";
import { at, each, end } from "./lab.mjs";

const TIMES = [
  0,
  17,
  33,
  50,
  83,
  100,
  160,
  240,
];
const places = (list) =>
  list.map(({ left, right, top, bottom }) => [
    left,
    right,
    top,
    bottom,
  ]);
const moves = async (act, motion) => {
  const page = await begin(act, {
    motion,
  });
  let first;
  let changed = 0;
  let passing = 0;
  for (const time of TIMES) {
    await at(page, time);
    const now = JSON.stringify(places(await boxes(page)));
    first ??= now;
    if (now !== first) changed++;
    passing += (await boxes(page, ".line")).length;
  }
  await page.close();
  return {
    changed,
    passing,
  };
};
const flashes = async (act) => {
  const page = await begin(
    act,
    {
      motion: "reduced",
    },
    false,
  );
  await page.evaluate(() => {
    window.most = 0;
    const count = () => {
      const now = document.querySelectorAll(".line").length;
      window.most = Math.max(window.most, now);
      requestAnimationFrame(count);
    };
    new MutationObserver(count).observe(document.body, {
      childList: true,
    });
  });
  await ACTS[act].go(page);
  await page.waitForTimeout(120);
  const most = await page.evaluate(() => window.most);
  await page.close();
  return most;
};
await each(Object.keys(ACTS), async (act) => {
  expect(`${act}, less motion`, await moves(act, "reduced"), {
    changed: 0,
    passing: 0,
  });
  expect(`${act}, less motion, lines ever drawn`, await flashes(act), 0);
  const full = await moves(act, "full");
  const Evidence = act.startsWith("note-evidence");
  expect(`${act}, full motion, moves`, full.changed > 0, !Evidence);
});
const clear = async (act, options) => {
  const page = await begin(act, options);
  const seen = [];
  for (const time of [
    0,
    50,
    100,
  ]) {
    await at(page, time);
    const all = await boxes(page, ".stay b, .round");
    seen.push(all.filter(({ opacity }) => opacity < 1).length);
  }
  await page.close();
  return seen;
};
await each(
  [
    [
      "note-evidence",
      {},
      3,
    ],
    [
      "note-evidence",
      {
        motion: "reduced",
      },
      3,
    ],
    [
      "note-brand",
      {
        motion: "reduced",
      },
      3,
    ],
    [
      "dialog",
      {
        motion: "reduced",
      },
      2,
    ],
  ],
  async ([act, options, lines]) =>
    expect(
      `${act} ${JSON.stringify(options)}, lines that stay not yet whole at 0, 50 and 100 ms`,
      await clear(act, options),
      [
        lines,
        lines,
        0,
      ],
    ),
);
tell(
  "in the still dose no line moves, none passes, and those that stay fade in",
);
await end();
