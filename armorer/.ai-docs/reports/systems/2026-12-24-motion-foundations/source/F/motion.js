// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { place, settle } from "../kit/motion.js";

const root = document.documentElement;
const speed = Number(new URLSearchParams(location.search).get("speed") ?? 1);
const read = (name, from = root) =>
  getComputedStyle(from).getPropertyValue(`--motion-${name}`).trim();
const number = (name, unit, from) => {
  const value = read(name, from);
  if (!new RegExp(`^[\\d.]+${unit}$`).test(value))
    throw new Error(`--motion-${name} is not in ${unit}: "${value}"`);
  return parseFloat(value);
};
const three = (name, from) =>
  [
    1,
    2,
    3,
  ].map((n) => number(`line-${name}-${n}`, "px", from));
const time = (name, from) => ({
  delay: number(`${name}-delay`, "ms", from) / speed,
  duration: number(`${name}-duration`, "ms", from) / speed,
  easing: read(`${name}-curve`, from),
});
const run = (element, frames, name, pseudoElement = null) =>
  element.animate(frames, {
    ...time(name, element),
    fill: "backwards",
    pseudoElement,
  });
const make = (name, more = "i") => {
  const made = Object.assign(document.createElement(more), {
    className: name,
  });
  made.setAttribute("aria-hidden", "true");
  return made;
};
const whole = (value) =>
  Math.round(value * devicePixelRatio) / devicePixelRatio;
const starts = (element, room) => {
  const all = three("start", element);
  const share = fits ? Math.min(1, Math.max(0, room) / all.at(-1)) : 1;
  return all.map((far) => whole(far * share));
};
const EDGE = 1;
const fits = new URLSearchParams(location.search).get("room") !== "whole";
const room = (box) => box.left - EDGE;
const travels = (element) => {
  const [from, to] = [
    three("start", element),
    three("rest", element),
  ];
  return from.some((far, i) => far !== to[i]);
};
for (const box of document.querySelectorAll(".answer")) {
  const made = make("stay", "span");
  made.append(
    ...[
      1,
      2,
      3,
    ].map(() => make("", "b")),
  );
  box.append(made);
}
const asks = document.querySelector("dialog");
if (asks) {
  const inside = Object.assign(document.createElement("div"), {
    className: "inside",
  });
  inside.append(...asks.childNodes);
  asks.append(
    inside,
    ...[
      1,
      2,
      3,
    ].map((n) => make(`round r${n}`)),
  );
}

const pass = (kind, style, from, name) => {
  const line = make(`line ${kind}`);
  Object.assign(line.style, style);
  document.body.append(line);
  run(
    line,
    [
      {
        transform: from,
      },
      {
        transform: "none",
      },
    ],
    name,
  ).finished.then(
    () => line.remove(),
    () => line.remove(),
  );
};
const came = (element, box) => {
  if (!travels(element)) return;
  for (const far of starts(element, room(box)))
    pass(
      "up",
      {
        height: `${box.height}px`,
        left: `${box.left + scrollX - 1}px`,
        top: `${box.top + scrollY}px`,
      },
      `translateX(${-far}px)`,
      "arrive",
    );
};
const went = (element, { left, top, bottom }) => {
  if (!travels(element)) return;
  const wide = Math.min(three("start", element).at(-1), left - EDGE);
  for (const far of three("start", element))
    pass(
      "level",
      {
        left: `${left + scrollX - wide}px`,
        top: `${top + scrollY}px`,
        width: `${wide}px`,
      },
      `translateY(${Math.min(far, bottom - top)}px)`,
      "leave",
    );
};
const stays = (panel) => {
  const lines = [
    ...panel.querySelector(":scope > .stay").children,
  ];
  const rest = three("rest", panel);
  if (!travels(panel)) {
    for (const line of lines)
      run(
        line,
        [
          {
            opacity: 0,
          },
          {
            opacity: 1,
          },
        ],
        "fade",
      );
    return;
  }
  const from = starts(
    panel,
    room(place(panel.querySelector(":scope > .stay"))),
  );
  lines.forEach((line, i) =>
    run(
      line,
      [
        {
          transform: `translateX(${Math.min(0, rest[i] - from[i])}px)`,
        },
        {
          transform: "none",
        },
      ],
      "arrive",
    ),
  );
};
const round = (dialog) => {
  run(
    dialog,
    [
      {
        opacity: 0,
      },
      {
        opacity: 1,
      },
    ],
    "fade",
    "::backdrop",
  );
  const lines = [
    ...dialog.querySelectorAll(".round"),
  ].slice(1);
  const rest = three("rest", dialog).slice(1);
  if (!travels(dialog)) {
    for (const line of lines)
      run(
        line,
        [
          {
            opacity: 0,
          },
          {
            opacity: 1,
          },
        ],
        "fade",
      );
    return;
  }
  const from = starts(dialog, room(place(dialog))).slice(1);
  lines.forEach((line, i) =>
    run(
      line,
      [
        {
          inset: `${-Math.max(rest[i], from[i])}px`,
        },
        {
          inset: `${-rest[i]}px`,
        },
      ],
      "arrive",
    ),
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
const clear = () => settle(root);

export { came, clear, round, ruled, stays, went };

const eased = (name) => {
  const running = new Animation(
    new KeyframeEffect(null, [], {
      duration: 1,
      easing: read(`${name}-curve`),
      fill: "both",
    }),
  );
  running.pause();
  return (share) => {
    running.currentTime = Math.min(1, Math.max(0, share));
    return running.effect.getComputedTiming().progress;
  };
};
const parts = [
  "gather",
  "light",
  "settle",
].map((name) => ({
  ...time(`signature-${name}`),
  way: eased(`signature-${name}`),
}));
const total =
  Math.max(...parts.map(({ delay, duration }) => delay + duration)) * speed;
const at = ({ delay, duration, way }, share) =>
  way(((share * total) / speed - delay) / duration);
export const motion = {
  choose: {
    after: ({ to, byKey }) => {
      if (!byKey) came(to, ruled(to));
    },
    before: clear,
  },
  dialog: {
    after: ({ dialog, opening }) => {
      if (opening) round(dialog);
    },
    before: clear,
  },
  note: {
    after: ({ panel, opening }, was) =>
      opening
        ? stays(panel)
        : went(panel, {
            ...was,
            left: was.left + 10,
          }),
    before: ({ panel, opening }) => {
      clear();
      if (opening) return null;
      const { left, top, bottom } = place(panel);
      return {
        bottom,
        left,
        top,
      };
    },
  },
  remove: {
    after: ({ rows, status }, was) => went(status ?? rows[0], was),
    before: ({ row }) => {
      clear();
      const { left, top, bottom } = place(row);
      return {
        bottom,
        left,
        top: top - 1,
      };
    },
  },
  restore: {
    after: ({ row }) => came(row, ruled(row)),
    before: clear,
  },
  signature: {
    at: (share) => ({
      line: () => ({
        lift: at(parts[0], share),
        light: at(parts[1], share),
      }),
      picture: at(parts[2], share),
    }),
    duration: total,
  },
  status: {
    after: ({ kind, box }) => {
      if (kind !== "waiting") came(box, place(box));
    },
    before: clear,
  },
};
