// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
() => {
  const bar = document.querySelector(".bar");
  const row = bar.querySelector("header");
  const lone = bar.querySelector("[data-lone]");
  const word = lone.querySelector(".w");
  const middle = (el) => {
    const r = el.getBoundingClientRect();
    return (r.top + r.bottom) / 2;
  };
  const one = () => {
    const parts = [
      row.querySelector(".name"),
      ...row.querySelectorAll("button"),
    ].filter((el) => el.getClientRects().length);
    return (
      parts.every((el) => Math.abs(middle(el) - middle(parts[0])) < 4) &&
      row.scrollWidth <= row.clientWidth
    );
  };
  const spans = {};
  const note = (kind, w) => {
    spans[kind] ??= [];
    const last = spans[kind].at(-1);
    if (last && last[1] === w - 1) last[1] = w;
    else
      spans[kind].push([
        w,
        w,
      ]);
  };
  for (let w = 240; w <= 1440; w++) {
    document.body.style.width = `${w}px`;
    const away = !word.getClientRects().length;
    const alone = one();
    let whole = alone;
    if (away) {
      lone.style.cssText = "--icon-gap: 0.4444; padding: .4375rem .875rem";
      word.style.display = "inline";
      whole = one();
      lone.style.cssText = "";
      word.style.display = "";
    }
    note(away ? "word away" : "with its word", w);
    if (away && whole) note("FAULT away with room", w);
    if (away && !alone) note("FAULT away for nothing", w);
    if (!whole && !away) note("with its word, on more lines", w);
  }
  document.body.style.width = "";
  return spans;
};
