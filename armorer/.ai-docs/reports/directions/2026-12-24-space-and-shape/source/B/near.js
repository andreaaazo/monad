// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
const CAP = 0.7275;
const STEPS = [
  4,
  3,
  2,
];
const px = (style, key) => Number.parseFloat(style[key]);
const width = (rise) => {
  const range = document.createRange();
  range.selectNodeContents(rise);
  return (
    range.getBoundingClientRect().width / px(getComputedStyle(rise), "fontSize")
  );
};
const lines = (proof) => {
  const style = getComputedStyle(proof);
  return (
    Math.round(
      (proof.offsetHeight - px(style, "fontSize") * CAP) /
        px(style, "lineHeight"),
    ) + 1
  );
};
const size = (n, style) =>
  ((n - 1) * px(style, "lineHeight") + px(style, "fontSize") * CAP) / 0.7;
const fit = (group) => {
  const rises = [
    ...group.querySelectorAll(".rise"),
  ];
  const proofs = [
    ...group.querySelectorAll(".proof"),
  ];
  const text = getComputedStyle(proofs[0]);
  const over =
    getComputedStyle(group).getPropertyValue("--over").trim() === "1";
  const widest = Math.max(...rises.map(width));
  if (!Number.isFinite(widest) || widest <= 0) return;
  const tail =
    1.625 * px(getComputedStyle(document.documentElement), "fontSize");
  const room =
    (over
      ? group.clientWidth
      : Math.min(...rises.map((rise) => rise.closest(".claim").clientWidth))) -
    tail;
  const most = over
    ? Number(group.dataset.fit)
    : Math.min(...proofs.map(lines), Number(group.dataset.fit));
  const step =
    STEPS.find((n) => n <= most && size(n, text) * widest <= room) ??
    STEPS.at(-1);
  group.style.setProperty("--n", step);
  group.style.setProperty("--w", widest.toFixed(3));
};
await document.fonts.ready;
for (const group of document.querySelectorAll("[data-fit]")) {
  fit(group);
  const watch = new ResizeObserver(() => fit(group));
  watch.observe(group);
  for (const part of group.querySelectorAll(".proof, .rise"))
    watch.observe(part);
}
