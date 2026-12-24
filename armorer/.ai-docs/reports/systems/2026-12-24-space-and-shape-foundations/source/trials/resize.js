// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
(async () => {
  const f = document.createElement("iframe");
  f.src = location.href;
  f.style.cssText =
    "position:fixed;inset:0;width:1440px;height:1100px;border:0";
  document.body.append(f);
  await new Promise((r) => (f.onload = r));
  await new Promise((r) => setTimeout(r, 300));
  const d = f.contentDocument;
  d.querySelector("[data-opens=menu]").click();
  const out = [];
  for (const [w, h] of [
    [
      1440,
      1100,
    ],
    [
      1024,
      1100,
    ],
    [
      390,
      1400,
    ],
    [
      1300,
      900,
    ],
    [
      1440,
      1100,
    ],
  ]) {
    f.style.width = w + "px";
    f.style.height = h + "px";
    await new Promise((r) => setTimeout(r, 300));
    const near = (a, b, q) =>
      a.left < b.right + q &&
      a.right > b.left - q &&
      a.top < b.bottom + q &&
      a.bottom > b.top - q;
    const m = d.getElementById("menu").getBoundingClientRect();
    const things = [
      ...d.querySelectorAll("[data-whole]"),
    ].filter((e) => !e.querySelector("[data-whole]"));
    out.push([
      w,
      h,
      d.querySelectorAll("[data-blank]").length,
      things.filter(
        (e) =>
          near(e.getBoundingClientRect(), m, 13) !==
          e.hasAttribute("data-blank"),
      ).length,
    ]);
  }
  return JSON.stringify(out);
})();
