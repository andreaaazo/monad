// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

globalThis.reserve = (within = document) => {
  for (const one of within.querySelectorAll(
    ".option, .tab, .go, .entry, .mark",
  )) {
    const text = [
      ...one.childNodes,
    ].find((node) => node.nodeType === Node.TEXT_NODE && node.data.trim());
    if (!text) continue;
    const span = document.createElement("span");
    span.className = "word";
    span.dataset.word = text.data.trim();
    span.textContent = span.dataset.word;
    text.replaceWith(span);
  }
  for (const select of within.querySelectorAll(".field > select")) {
    if (select.parentElement.querySelector(".widest")) continue;
    const widest = document.createElement("span");
    widest.className = "widest";
    widest.ariaHidden = "true";
    for (const { text } of select.options) {
      const word = document.createElement("span");
      word.textContent = text;
      widest.append(word);
    }
    select.before(widest);
  }
};
