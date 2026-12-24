// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
const CAP = 0.7275;
const STEPS = [
  4,
  3,
  2,
];
const size = (n, style) =>
  ((n - 1) * parseFloat(style.lineHeight) + parseFloat(style.fontSize) * CAP) /
  0.7;
const width = (rise) => {
  const range = document.createRange();
  range.selectNodeContents(rise);
  return (
    range.getBoundingClientRect().width /
    parseFloat(getComputedStyle(rise).fontSize)
  );
};
const lines = (proof) =>
  Math.round(
    proof.offsetHeight / parseFloat(getComputedStyle(proof).lineHeight),
  );
const fit = (group) => {
  const rises = [
    ...group.querySelectorAll(".rise"),
  ];
  const proofs = [
    ...group.querySelectorAll(".proof"),
  ];
  const widest = Math.max(...rises.map(width));
  const text = getComputedStyle(proofs[0]);
  const beside =
    getComputedStyle(proofs[0].parentElement).gridTemplateColumns.split(" ")
      .length > 1;
  const room = beside
    ? parseFloat(getComputedStyle(proofs[0].parentElement).gridTemplateColumns)
    : group.clientWidth;
  const most = beside
    ? Math.min(...proofs.map(lines))
    : Number(group.dataset.fit);
  const step = STEPS.find((n) => n <= most && size(n, text) * widest <= room);
  group.style.setProperty("--n", step ?? STEPS.at(-1));
  group.toggleAttribute("data-small", !step);
};
await document.fonts.ready;
for (const group of document.querySelectorAll("[data-fit]")) {
  fit(group);
  const watch = new ResizeObserver(() => fit(group));
  for (const part of group.querySelectorAll(".proof")) watch.observe(part);
}
