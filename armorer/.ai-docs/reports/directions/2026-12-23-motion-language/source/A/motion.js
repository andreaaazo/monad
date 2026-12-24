// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { place, play, settle, token } from "../kit/motion.js";

const REST = [
  1,
  5,
  10,
];
const REACH = [
  8,
  17,
  28,
];
const EDGE = 2;
const bar = () => {
  const made = document.createElement("i");
  made.className = "bar";
  made.setAttribute("aria-hidden", "true");
  made.append(...REST.map(() => document.createElement("b")));
  return made;
};
for (const box of document.querySelectorAll(".answer")) box.append(bar());
for (const name of [
  "one",
  "two",
]) {
  const dialog = document.querySelector("dialog");
  if (dialog)
    dialog.append(
      Object.assign(document.createElement("i"), {
        className: `contour ${name}`,
      }),
    );
}
document.querySelector("dialog")?.append(
  Object.assign(document.createElement("i"), {
    className: "sheet",
  }),
);
const share = (left) => Math.min(1, Math.max(0, (left - EDGE) / REACH.at(-1)));
const mark = (lines) => {
  for (const line of lines)
    play(
      line,
      [
        {
          opacity: 0,
        },
        {
          opacity: 1,
        },
      ],
      {
        duration: "duration-mark",
        easing: "curve-arrive",
      },
    );
};
const close = (box, { still }) => {
  const made = box.querySelector(":scope > .bar");
  const lines = [
    ...made.children,
  ];
  if (still) {
    mark(lines);
    return;
  }
  const room = share(place(made).left);
  lines.forEach((line, i) => {
    const from = Math.max(REST[i], REACH[i] * room);
    play(
      line,
      [
        {
          transform: `translateX(${REST[i] - from}px)`,
        },
        {
          transform: "none",
        },
      ],
      {
        duration: "duration-close",
        easing: "curve-arrive",
      },
    );
  });
};
const pass = ({ left, top, width, height }, from, duration) => {
  const line = Object.assign(document.createElement("i"), {
    className: "passing",
  });
  line.setAttribute("aria-hidden", "true");
  Object.assign(line.style, {
    height: `${height}px`,
    left: `${left + scrollX}px`,
    top: `${top + scrollY}px`,
    width: `${width}px`,
  });
  document.body.append(line);
  play(
    line,
    [
      {
        transform: from,
      },
      {
        transform: "none",
      },
    ],
    {
      duration,
      easing: "curve-arrive",
    },
  ).finished.then(
    () => line.remove(),
    () => line.remove(),
  );
};
const meet = ({ left, top, height }) => {
  const room = share(left);
  for (const far of REACH)
    pass(
      {
        height,
        left: left - 1,
        top,
        width: 1,
      },
      `translateX(${-far * room}px)`,
      "duration-close",
    );
};
const seam = (left, top, bottom) => {
  const wide = Math.min(REACH.at(-1), left - EDGE);
  for (const far of REACH)
    pass(
      {
        height: 1,
        left: left - wide,
        top,
        width: wide,
      },
      `translateY(${Math.min(far, bottom - top)}px)`,
      "duration-leave",
    );
};
const ruled = (row) => {
  const { left, top, height } = place(row);
  return {
    height: height + 1,
    left,
    top: top - 1,
  };
};
const quiet = (about) => about.reduced || about.context === "evidence";
const clear = () => {
  settle(document.documentElement);
};
const eased = (name) => {
  const running = new Animation(
    new KeyframeEffect(null, [], {
      duration: 1,
      easing: token(name),
      fill: "both",
    }),
  );
  running.pause();
  return (time) => {
    running.currentTime = Math.min(1, Math.max(0, time));
    return running.effect.getComputedTiming().progress;
  };
};
const gather = eased("curve-gather");
export const motion = {
  choose: {
    after: ({ to, byKey, reduced }) => {
      if (!byKey && !reduced) meet(ruled(to));
    },
    before: clear,
  },
  dialog: {
    after: ({ dialog, opening, reduced }) => {
      if (!opening) return;
      play(
        dialog,
        [
          {
            opacity: 0,
          },
          {
            opacity: 1,
          },
        ],
        {
          duration: "duration-mark",
          easing: "curve-arrive",
          pseudo: "::backdrop",
        },
      );
      const contours = [
        ...dialog.querySelectorAll(".contour"),
      ];
      if (reduced) {
        mark(contours);
        return;
      }
      contours.forEach((contour, i) =>
        play(
          contour,
          [
            {
              inset: `${-REACH[i + 1]}px`,
            },
            {
              inset: `${-REST[i + 1]}px`,
            },
          ],
          {
            duration: "duration-close",
            easing: "curve-arrive",
          },
        ),
      );
    },
    before: clear,
  },
  note: {
    after: (about, was) => {
      if (about.opening)
        close(about.panel, {
          still: quiet(about),
        });
      else if (!quiet(about)) seam(was.left + 10, was.top, was.bottom);
    },
    before: ({ panel, opening }) => {
      clear();
      return opening ? null : place(panel);
    },
  },
  remove: {
    after: ({ reduced }, was) => {
      if (!reduced) seam(was.left, was.top - 1, was.bottom);
    },
    before: ({ row }) => {
      clear();
      return place(row);
    },
  },
  restore: {
    after: ({ row, reduced }) => {
      if (!reduced) meet(ruled(row));
    },
    before: clear,
  },
  signature: {
    at: (time) => ({
      line: () => ({
        lift: gather(time / 0.7),
        light: gather((time - 0.1) / 0.6),
      }),
      picture: gather((time - 0.7) / 0.3),
    }),
    duration: parseFloat(token("duration-signature")),
  },
  status: {
    after: ({ kind, box, reduced }) => {
      if (kind !== "waiting" && !reduced) meet(place(box));
    },
    before: clear,
  },
};
