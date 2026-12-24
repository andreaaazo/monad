// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
const CAP = 0.7275;
const STEPS = [
  4,
  3,
  2,
];
const width = (rise) => {
  const range = document.createRange();
  range.selectNodeContents(rise);
  return (
    range.getBoundingClientRect().width /
    parseFloat(getComputedStyle(rise).fontSize)
  );
};
const lines = (proof) => {
  const style = getComputedStyle(proof);
  return (
    Math.round(
      (proof.offsetHeight - parseFloat(style.fontSize) * CAP) /
        parseFloat(style.lineHeight),
    ) + 1
  );
};
const size = (n, style) =>
  ((n - 1) * parseFloat(style.lineHeight) + parseFloat(style.fontSize) * CAP) /
  0.7;
const fit = (group) => {
  const rises = [
    ...group.querySelectorAll(".rise"),
  ];
  const proofs = [
    ...group.querySelectorAll(".proof"),
  ];
  const widest = Math.max(...rises.map(width)) + 0.01;
  const beside =
    proofs[0].getBoundingClientRect().left >
    rises.at(-1).getBoundingClientRect().left;
  const text = getComputedStyle(proofs[0]);
  const room =
    (group.closest(".page, .slide") ?? group).clientWidth -
    2 *
      parseFloat(
        getComputedStyle(group.closest(".page, .slide") ?? group).paddingLeft,
      ) -
    1.625 * parseFloat(getComputedStyle(document.documentElement).fontSize);
  if (!Number.isFinite(widest) || widest <= 0.01) return;
  const step = beside
    ? Math.min(...proofs.map(lines), STEPS[0])
    : (STEPS.find(
        (n) => n <= group.dataset.fit && size(n, text) * widest <= room,
      ) ?? STEPS.at(-1));
  group.style.setProperty("--w", widest.toFixed(3));
  group.style.setProperty("--n", step);
};
const pen = document.createElement("canvas").getContext("2d");
const hang = (rise) => {
  pen.font = "500 2000px Barlow";
  rise.style.marginLeft = `${pen.measureText(rise.textContent).actualBoundingBoxLeft / 2000}em`;
};
await document.fonts.load("500 16px Barlow");
await document.fonts.ready;
for (const rise of document.querySelectorAll(".rise")) hang(rise);
for (const group of document.querySelectorAll("[data-fit]")) {
  fit(group);
  const watch = new ResizeObserver(() => fit(group));
  for (const part of group.querySelectorAll(".rise, .proof"))
    watch.observe(part);
}
