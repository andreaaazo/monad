// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { field } from "./signature.js";

const ACTS = [
  "pointerdown",
  "keydown",
  "wheel",
  "touchstart",
  "scroll",
];
const LIMIT = 5000;
const SPEED = Number(new URLSearchParams(location.search).get("speed") ?? 1);
export const sign = async (art, signature, follow) => {
  const asked = new URLSearchParams(location.search);
  const [first, last, canvas] = [
    ".first",
    ".last",
    "canvas",
  ].map((name) => art.querySelector(name));
  const end = () => {
    last.hidden = false;
    canvas.hidden = true;
    first.hidden = true;
  };
  const held = asked.has("held");
  if (
    signature.duration === 0 ||
    (!held && !asked.has("replay") && sessionStorage.getItem("signed"))
  ) {
    end();
    return null;
  }
  if (signature.first !== "picture") {
    first.hidden = false;
    last.hidden = true;
  }
  const lines = await field(canvas, "../artwork");
  if (!lines) {
    end();
    return null;
  }
  sessionStorage.setItem("signed", "1");
  const seek = (time) => {
    const share = Math.min(1, time / signature.duration);
    if (share === 1) {
      end();
      return;
    }
    lines.draw(signature.at(share));
    canvas.hidden = false;
    first.hidden = true;
    last.hidden = true;
  };
  if (held)
    return {
      duration: signature.duration,
      seek,
    };
  const duration = signature.duration / SPEED;
  if (SPEED === 1 && performance.now() + duration > LIMIT) {
    end();
    return null;
  }
  let running = true;
  const stop = () => {
    running = false;
    end();
    for (const name of ACTS) removeEventListener(name, stop, true);
  };
  for (const name of ACTS)
    addEventListener(name, stop, {
      capture: true,
      passive: true,
    });
  follow(stop);
  const start = performance.now();
  const step = (now) => {
    if (!running) return;
    if (now - start >= duration) {
      stop();
      return;
    }
    seek(Math.max(0, now - start) * SPEED);
    requestAnimationFrame(step);
  };
  requestAnimationFrame(step);
  return {
    duration: signature.duration,
    stop,
  };
};
