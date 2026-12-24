// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
() => {
  const faults = [];
  const say = (what, el) =>
    faults.push(
      `${what}: ${(el.closest("[data-fault]")?.dataset.fault ?? el.textContent.trim().slice(0, 40)) || el.dataset?.icon || el.tagName}`,
    );
  const near = (a, b) => Math.abs(a - b) <= 0.05;
  const shown = (el) =>
    el.getClientRects().length > 0 &&
    getComputedStyle(el).visibility !== "hidden";
  const middle = (r) => (r.top + r.bottom) / 2;
  const letter = (icon) => {
    const after = icon.classList.contains("icon-after");
    const host = icon.closest("p, li, td, th, a, button, .state, .icon-hang");
    const walk = document.createTreeWalker(
      host ?? icon.parentElement,
      NodeFilter.SHOW_TEXT,
    );
    const found = [];
    while (walk.nextNode()) {
      const text = walk.currentNode;
      const side = icon.compareDocumentPosition(text);
      if (
        text.data.trim() &&
        shown(text.parentElement) &&
        side & (after ? 2 : 4)
      )
        found.push(text);
    }
    const text = after ? found.pop() : found[0];
    if (!text) return null;
    const range = document.createRange();
    const at = after ? text.data.trimEnd().length - 1 : text.data.search(/\S/);
    range.setStart(text, at);
    range.setEnd(text, at + 1);
    return {
      box: range.getBoundingClientRect(),
      ink: getComputedStyle(text.parentElement),
    };
  };
  const icons = [
    ...document.querySelectorAll("svg"),
  ].filter(shown);
  for (const svg of icons) {
    const icon = svg.closest(".icon") ?? svg;
    const style = getComputedStyle(svg);
    const size = Number.parseFloat(style.fontSize);
    const box = svg.getBoundingClientRect();
    if (!near(box.width, size) || !near(box.height, size))
      say("not the size of its word", icon);
    if (!icon.closest('[aria-hidden="true"]')) say("read aloud", icon);
    for (const part of svg.querySelectorAll("*")) {
      const { fill, stroke } = getComputedStyle(part);
      if (
        [
          fill,
          stroke,
        ].some((ink) => ink !== "none" && ink !== style.color)
      )
        say("an ink of its own", icon);
    }
    const word = letter(icon);
    if (!word) continue;
    if (word.ink.color !== style.color) say("not the ink of its word", icon);
    if (Math.abs(middle(word.box) - middle(box)) > size / 2)
      say("torn from its word", icon);
    const gap = icon.classList.contains("icon-after")
      ? box.left - word.box.right
      : word.box.left - box.right;
    if (Math.abs(gap - size * 0.4444) > 2.5) say("not at its distance", icon);
    if (!/^"?(Inter|JetBrains Mono)/.test(word.ink.fontFamily))
      say("beside another face", icon);
    if (Number(word.ink.fontWeight) > 500) say("beside a heavier weight", icon);
  }
  for (const state of document.querySelectorAll("[data-kind]"))
    if (shown(state) && !/\w/.test(state.innerText))
      say("a state with no words", state);
  for (const control of document.querySelectorAll("button, a")) {
    if (!shown(control) || !control.querySelector("svg")) continue;
    const { width, height } = control.getBoundingClientRect();
    if (/\w/.test(control.innerText)) {
      if (control.tagName === "BUTTON" && height < 44)
        say("a control under 44 px", control);
      continue;
    }
    if (!control.getAttribute("aria-label"))
      say("an icon alone with no name", control);
    if (width < 44 || height < 44) say("a control under 44 px", control);
  }
  for (const word of document.querySelectorAll("[data-lone] .w")) {
    const control = word.closest("[data-lone]");
    const row = control.closest("header, [data-row]");
    const hidden = !shown(word);
    const { style } = control;
    const before = [
      style.cssText,
      word.style.cssText,
    ];
    if (hidden) {
      style.setProperty("--icon-gap", "0.4444");
      style.setProperty("padding", ".4375rem .875rem");
      word.style.setProperty("display", "inline");
    }
    const parts = [
      row.querySelector(".name") ?? row.firstElementChild,
      ...row.querySelectorAll("button"),
    ].filter(shown);
    const line = () => {
      const boxes = parts.map((el) => el.getBoundingClientRect());
      return (
        boxes.every((b) => Math.abs(middle(b) - middle(boxes[0])) < 4) &&
        row.scrollWidth <= row.clientWidth
      );
    };
    const one = line();
    [style.cssText, word.style.cssText] = before;
    if (hidden && one) say("a word away with room for it", control);
    if (hidden && !line()) say("a word away for nothing", control);
    if (!hidden && !one && document.documentElement.scrollWidth > innerWidth)
      say("a word that does not fit", control);
  }
  const sideways =
    document.documentElement.scrollWidth - document.documentElement.clientWidth;
  if (sideways > 0) faults.push(`sideways: ${sideways} px`);
  return {
    alone: [
      ...document.querySelectorAll("button"),
    ]
      .filter(
        (b) => shown(b) && b.querySelector("svg") && !/\w/.test(b.innerText),
      )
      .map((b) => b.getAttribute("aria-label")),
    faults,
    forced: matchMedia("(forced-colors: active)").matches,
    icons: icons.length,
    inks: [
      ...new Set(
        [
          ...document.querySelectorAll("[data-kind]"),
        ].map((s) => `${s.dataset.kind} ${getComputedStyle(s).color}`),
      ),
    ],
    text: getComputedStyle(document.body).color,
  };
};
