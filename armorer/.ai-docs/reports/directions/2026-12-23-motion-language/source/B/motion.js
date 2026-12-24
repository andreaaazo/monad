// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { linger, place, play, settle } from "../kit/motion.js";

const LINE = 28;
const PARTS = 7;
const WAY = [
  4 / PARTS,
  6 / PARTS,
];
const cut = ({ context, reduced }) => reduced || context === "evidence";
const whole = (far) =>
  PARTS * Math.floor(Math.min(LINE, Math.max(0, far)) / PARTS);
const along = (element, from) =>
  play(
    element,
    [
      {
        transform: `translateX(${from}px)`,
      },
      {
        transform: "none",
      },
    ],
    {
      duration: "duration-line",
      easing: "curve-arrives",
    },
  );
const across = (element, far) =>
  play(
    element,
    [
      0,
      ...WAY,
      1,
    ].map((offset) => ({
      offset,
      transform: `translateY(${Math.round(far * (1 - offset))}px)`,
    })),
    {
      duration: "duration-line",
      easing: "curve-arrives",
    },
  );
const inside = (element, from) => {
  const { left, right } = place(element);
  return (
    Math.sign(from) *
    whole(Math.min(LINE, from < 0 ? left : innerWidth - right))
  );
};
const seen = (element) => element.isConnected && element.checkVisibility();
const top = (element) => place(element).top + scrollY;
const below = (element) => {
  const all = [];
  for (let at = element; at && at !== document.body; at = at.parentElement)
    for (let next = at.nextElementSibling; next; next = next.nextElementSibling)
      all.push(next);
  return all;
};
const measure = (blocks) =>
  new Map(
    blocks.filter(seen).map((block) => [
      block,
      top(block),
    ]),
  );
const close = (blocks, before) => {
  const boxes = [];
  for (const block of blocks.filter(seen))
    boxes.push({
      block,
      box: place(block),
      from: before.has(block)
        ? Math.max(0, Math.round(before.get(block) - top(block)))
        : (boxes.at(-1)?.from ?? LINE),
    });
  for (const [i, over] of [
    ...boxes.entries(),
  ].reverse())
    for (const under of boxes.slice(i + 1)) {
      if (
        under.box.left >= over.box.right ||
        under.box.right <= over.box.left ||
        under.box.top < over.box.bottom - 1
      )
        continue;
      over.from = Math.min(
        over.from,
        Math.max(
          0,
          Math.round(under.from + under.box.top - over.box.bottom + 1),
        ),
      );
    }
  for (const { block, from } of boxes) if (from) across(block, from);
};
const start = () => settle(document.documentElement);
const list = (rows) => [
  ...rows,
  ...below(rows[0].parentElement),
];
const middle = (element) => {
  const { left, width } = place(element);
  return left + width / 2;
};

export const motion = {
  choose: {
    after: (about, before) => {
      if (cut(about) || about.byKey) return;
      close(list(about.rows), before);
    },
    before: ({ rows }) => {
      start();
      return measure(list(rows));
    },
  },
  dialog: {
    after: (about, box) => {
      if (cut(about)) return;
      const { dialog, opening } = about;
      const side = (at) =>
        LINE * (middle(document.querySelector("[data-ask]")) < at ? -1 : 1);
      if (opening) {
        along(dialog, inside(dialog, side(middle(dialog))));
        return;
      }
      const { copy, until } = linger(dialog, box);
      copy.setAttribute("open", "");
      until(
        play(
          copy,
          [
            {
              transform: "none",
            },
            {
              transform: `translateX(${inside(copy, side(box.left + box.width / 2))}px)`,
            },
          ],
          {
            duration: "duration-still",
            easing: "curve-leaves",
            fill: "both",
          },
        ),
      );
    },
    before: ({ dialog, opening }) => {
      start();
      return opening ? null : place(dialog);
    },
  },
  note: {
    after: (about, before) => {
      if (cut(about)) return;
      if (about.opening) along(about.panel, -LINE);
      else close(below(about.panel), before);
    },
    before: ({ panel }) => {
      start();
      return measure(below(panel));
    },
  },
  remove: {
    after: (about, before) => {
      if (!cut(about)) close(list(about.rows.filter(seen)), before);
    },
    before: ({ rows }) => {
      start();
      return measure(list(rows));
    },
  },
  restore: {
    after: (about) => {
      if (!cut(about)) along(about.row, inside(about.row, -LINE));
    },
    before: start,
  },
  signature: {
    at: (share) => ({
      line: () => {
        const lift = share < WAY[0] ? 0 : share < WAY[1] ? WAY[0] : WAY[1];
        return {
          ink: lift ? 1.2 : 1,
          lift,
          light: lift,
        };
      },
      over: "field",
      picture: 0,
    }),
    duration: 2100,
    first: "field",
  },
  status: {
    after: (about, before) => {
      if (cut(about)) return;
      if (about.kind !== "waiting") along(about.box, -LINE);
      close(list(about.rows), before);
    },
    before: ({ rows }) => {
      start();
      return measure(list(rows));
    },
  },
};
