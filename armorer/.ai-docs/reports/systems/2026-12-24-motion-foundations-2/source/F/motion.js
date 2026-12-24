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
const length = (name, from) => number(`line-${name}`, "px", from);
const three = (name, from) =>
  [
    1,
    2,
    3,
  ].map((n) => length(`${name}-${n}`, from));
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
const make = (name, tag = "i") => {
  const made = Object.assign(document.createElement(tag), {
    className: name,
  });
  made.setAttribute("aria-hidden", "true");
  return made;
};
const whole = (value) =>
  Math.round(value * devicePixelRatio) / devicePixelRatio;

const OURS = ".line, .stay, .round";
const pen = document.createElement("canvas").getContext("2d");
const seen = (element) =>
  element.checkVisibility({
    opacityProperty: true,
    visibilityProperty: true,
  });
const words = (text) => {
  const range = document.createRange();
  range.selectNodeContents(text);
  const { fontFamily, fontSize, fontStyle, fontWeight } = getComputedStyle(
    text.parentElement,
  );
  pen.font = `${fontStyle} ${fontWeight} ${fontSize} ${fontFamily}`;
  if (!pen.font.includes(fontSize))
    throw new Error(`no measure for the face "${fontFamily}"`);
  const { actualBoundingBoxAscent: tall, fontBoundingBoxAscent: up } =
    pen.measureText(text.textContent.trim());
  return [
    ...range.getClientRects(),
  ].map(({ left, right, top, bottom }) => ({
    bottom,
    left,
    right,
    top: top + up - tall,
  }));
};
const ringed = (element) => {
  const { outlineStyle, outlineWidth } = getComputedStyle(element);
  return outlineStyle !== "none" && parseFloat(outlineWidth) > 0;
};
const edged = (element, side) =>
  parseFloat(getComputedStyle(element)[`border${side}Width`]) > 0;
const ink = (within) => {
  const all = [];
  const walk = document.createTreeWalker(within, NodeFilter.SHOW_ALL);
  for (let node = walk.currentNode; node; node = walk.nextNode()) {
    if (node.nodeType === Node.TEXT_NODE) {
      if (node.textContent.trim() && seen(node.parentElement))
        all.push(...words(node));
    } else if (
      node.nodeType === Node.ELEMENT_NODE &&
      !node.closest(OURS) &&
      seen(node) &&
      (node.matches("svg, img, .node, .plus") ||
        ringed(node) ||
        (node !== within && edged(node, "Left")))
    )
      all.push(place(node));
  }
  return all;
};
const beside = ({ top, bottom }, thing) =>
  thing.top < bottom && thing.bottom > top;
const under = ({ left, right }, thing) =>
  thing.left < right && thing.right > left;
const holds = (element) => {
  const { backgroundColor } = getComputedStyle(element);
  return (
    edged(element, "Left") ||
    (element !== document.body &&
      element !== root &&
      !/^(rgba\(0, 0, 0, 0\)|transparent)$/.test(backgroundColor))
  );
};
const edge = (element, box) =>
  Math.min(
    box.left,
    ...ink(element)
      .filter((thing) => beside(box, thing))
      .map(({ left }) => left - length("clearance", element)),
  );
const left = (element, box, from) => {
  const clear = length("clearance", element);
  const things = ink(document.body)
    .filter((thing) => beside(box, thing) && thing.right <= box.left)
    .map(({ right }) => right + clear);
  for (let e = element.parentElement; e; e = e.parentElement)
    if (holds(e) && place(e).left < box.left)
      things.push(place(e).left + e.clientLeft + clear);
  return from - Math.max(length("width", element), ...things);
};
const below = (element, box) => {
  const clear = length("clearance", element);
  const things = ink(document.body)
    .filter((thing) => under(box, thing) && thing.top > box.top + 1)
    .map(({ top }) => top - clear);
  return Math.min(innerHeight - length("width", element), ...things) - box.top;
};
const starts = (element, room) => {
  const all = three("start", element);
  const share = Math.min(1, room / all.at(-1));
  return all.map((far) => whole(far * share));
};
const fits = (element, room) => room >= length("rest-3", element);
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

const pass = (kind, style, from, name, element) => {
  const line = make(`line ${kind}`);
  Object.assign(line.style, style);
  element.append(line);
  const over = () => line.remove();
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
  ).finished.then(over, over);
};
const came = (element, box) => {
  if (!travels(element) || box.bottom <= 0 || box.top >= innerHeight) return;
  const at = edge(element, box);
  const room = left(element, box, at);
  if (!fits(element, room)) return;
  const near = length("width", element);
  for (const far of starts(element, room))
    pass(
      "up",
      {
        height: `${box.height}px`,
        left: `${at + scrollX - near}px`,
        top: `${box.top + scrollY}px`,
      },
      `translateX(${near - far}px)`,
      "arrive",
      document.body,
    );
};
const keep = ({ left, top, width }) => ({
  left: left + scrollX,
  top: top + scrollY,
  width,
});
const went = (element, kept) => {
  const box = {
    ...kept,
    left: kept.left - scrollX,
    right: kept.left - scrollX + kept.width,
    top: kept.top - scrollY,
  };
  if (!travels(element) || box.top < 0 || box.top >= innerHeight) return;
  const room = below(element, box);
  if (!fits(element, room)) return;
  const near = length("width", element);
  for (const far of starts(element, room))
    pass(
      "level",
      {
        left: `${kept.left}px`,
        top: `${kept.top}px`,
        width: `${kept.width}px`,
      },
      `translateY(${far - near}px)`,
      "leave",
      document.body,
    );
};
const FADES = [
  {
    opacity: 0,
  },
  {
    opacity: 1,
  },
];
const stays = (panel) => {
  const all = panel.querySelector(":scope > .stay");
  const lines = [
    ...all.children,
  ];
  if (!travels(panel)) {
    for (const line of lines) run(line, FADES, "fade");
    return;
  }
  const rest = three("rest", panel);
  const { left: at } = place(all);
  const { top, bottom } = place(panel);
  const from = starts(
    panel,
    left(
      panel,
      {
        bottom,
        left: at,
        top,
      },
      at,
    ),
  );
  lines.forEach((line, i) => {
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
    );
  });
};
const round = (dialog) => {
  run(dialog, FADES, "fade", "::backdrop");
  const lines = [
    ...dialog.querySelectorAll(".round"),
  ].slice(1);
  if (!travels(dialog)) {
    for (const line of lines) run(line, FADES, "fade");
    return;
  }
  const rest = three("rest", dialog).slice(1);
  const box = place(dialog);
  const near = length("width", dialog);
  const room =
    dialog.clientLeft -
    near +
    Math.min(
      box.left,
      box.top,
      innerWidth - box.right,
      innerHeight - box.bottom,
    );
  const from = starts(dialog, room).slice(1);
  lines.forEach((line, i) => {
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
    );
  });
};
const ruled = (row) => {
  const { left: from, top, bottom, width } = place(row);
  const rule = length("width", row);
  return {
    bottom,
    height: bottom - top + rule,
    left: from,
    right: from + width,
    top: top - rule,
    width,
  };
};
const clear = () => settle(root);
const follow = (then) => {
  matchMedia("(prefers-reduced-motion: reduce)").addEventListener(
    "change",
    then,
  );
  new MutationObserver(then).observe(root, {
    attributeFilter: [
      "data-motion",
    ],
  });
};
follow(clear);

export { came, clear, follow, keep, round, ruled, stays, went };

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
const at = ({ delay, duration, way }, share) => {
  const since = (share * total) / speed - delay;
  return duration === 0 ? Number(since >= 0) : way(since / duration);
};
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
      opening ? stays(panel) : went(panel, was),
    before: ({ panel, opening }) => {
      clear();
      return opening ? null : keep(place(panel));
    },
  },
  remove: {
    after: ({ rows, status }, was) => went(status ?? rows[0], was),
    before: ({ row }) => {
      clear();
      return keep(ruled(row));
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
