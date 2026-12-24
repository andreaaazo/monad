// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
(async () => {
  const b = document.querySelector("[data-opens=menu]");
  const out = [];
  for (const block of [
    "start",
    "center",
    "end",
  ]) {
    b.scrollIntoView({
      block,
    });
    await new Promise((r) => setTimeout(r, 120));
    b.click();
    await new Promise((r) => setTimeout(r, 200));
    const m = document.getElementById("menu").getBoundingClientRect();
    out.push([
      block,
      innerWidth,
      Math.round(m.left),
      Math.round(m.top),
      Math.round(m.right),
      Math.round(m.bottom),
      m.top >= 0 &&
        m.bottom <= innerHeight &&
        m.left >= 0 &&
        m.right <= innerWidth,
      [
        ...document.querySelectorAll("[data-blank]"),
      ].map((e) => (e.dataset.group || e.innerText).slice(0, 16)),
    ]);
    b.click();
    await new Promise((r) => setTimeout(r, 120));
    out.push([
      "closed",
      document.querySelectorAll("[data-blank]").length,
    ]);
  }
  return JSON.stringify(out);
})();
