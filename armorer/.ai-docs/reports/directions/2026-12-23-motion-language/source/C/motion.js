// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { place, play, settle, token } from "../kit/motion.js";
import { signature } from "./signature.js";

const OPEN = {
  brand: "duration-trace",
  evidence: "duration-answer",
  product: "duration-trace",
};
const CLOSE = {
  brand: "duration-leave",
  evidence: "duration-answer",
  product: "duration-leave",
};
const LESS = {
  brand: "duration-leave",
  evidence: "duration-answer",
  product: "duration-leave",
};
const opens = ({ context, reduced }) => (reduced ? LESS : OPEN)[context];
const closes = ({ context }) => CLOSE[context];
const clear = () => {
  for (const old of document.querySelectorAll(".trace")) old.remove();
};
const box = (element) => {
  const { left, top, right, height } = place(element);
  return {
    bottom: top + height + scrollY,
    left: left + scrollX,
    right: right + scrollX,
    top: top + scrollY,
  };
};
const margin = (element) =>
  box(element).left -
  parseFloat(token("trace-off")) *
    parseFloat(getComputedStyle(document.documentElement).fontSize);
const stroke = (button) => {
  const { left, right } = box(button.querySelector(".plus"));
  return (left + right) / 2 - 1;
};
const leave = (
  kind,
  at,
  duration,
  { home = document.body, easing = "curve-leaves" } = {},
) => {
  const mark = document.createElement("i");
  mark.className = `trace ${kind}`;
  mark.ariaHidden = "true";
  for (const [side, value] of Object.entries(at))
    mark.style[side] = `${value}px`;
  home.append(mark);
  const gone = () => mark.remove();
  play(
    mark,
    [
      {
        opacity: 1,
      },
      {
        opacity: 0,
      },
    ],
    {
      duration,
      easing,
    },
  ).finished.then(gone, gone);
};
const came = (left, { top, bottom }, duration, kind = "came") =>
  leave(
    kind,
    {
      height: bottom - top,
      left,
      top,
    },
    duration,
  );
const went = (left, right, top, duration) =>
  leave(
    "went",
    {
      left,
      top,
      width: right - left,
    },
    duration,
  );
const ruled = (row) => {
  const { top, bottom } = box(row);
  return {
    bottom,
    top: top - 1,
  };
};
export const motion = {
  choose: {
    after(about) {
      const { to, byKey } = about;
      if (!byKey) came(margin(to), ruled(to), opens(about));
    },
    before: clear,
  },
  dialog: {
    after(about) {
      const { dialog, opening } = about;
      if (!opening) {
        leave("veil", {}, closes(about), {
          easing: "curve-arrives",
        });
        return;
      }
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
          duration: opens(about),
          easing: "curve-arrives",
          pseudo: "::backdrop",
        },
      );
      const asked = place(document.querySelector("[data-ask]"));
      const { left, width } = place(dialog);
      leave(
        asked.left + asked.width / 2 < left + width / 2 ? "came" : "came after",
        {},
        opens(about),
        {
          home: dialog,
        },
      );
    },
    before({ dialog }) {
      clear();
      settle(dialog);
    },
  },
  note: {
    after(about) {
      const { button, panel, opening } = about;
      const { left, right, bottom } = box(button);
      const fine = about.context === "evidence" ? " fine" : "";
      if (opening)
        came(
          stroke(button),
          box(panel.firstElementChild),
          opens(about),
          `came${fine}`,
        );
      else
        leave(
          `went${fine}`,
          {
            left,
            top: bottom,
            width: right - left,
          },
          closes(about),
        );
    },
    before: clear,
  },
  remove: {
    after(about, { left, right, top }) {
      went(left, right, top, opens(about));
      came(left, ruled(about.status), opens(about));
    },
    before({ row }) {
      clear();
      return {
        left: margin(row),
        right: box(row).right,
        top: box(row).top - 1,
      };
    },
  },
  restore: {
    after(about) {
      came(margin(about.row), ruled(about.row), opens(about));
    },
    before: clear,
  },
  signature,
  status: {
    after(about) {
      came(margin(about.row), box(about.box), opens(about));
    },
    before: clear,
  },
};
