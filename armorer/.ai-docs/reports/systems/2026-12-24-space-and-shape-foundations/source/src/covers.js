// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
const LINES = {
  dialog: 1,
  menu: 0.5,
};
const things = [
  ...document.querySelectorAll("[data-whole]"),
];
const reach = {
  dialog: new Set(
    things.filter((thing) => !thing.parentElement.closest("[data-whole]")),
  ),
  menu: new Set(things.filter((thing) => !thing.querySelector("[data-whole]"))),
};
const covers = [
  ...document.querySelectorAll("[data-cover]"),
];
const near = (a, b, d) =>
  a.left < b.right + d &&
  a.right > b.left - d &&
  a.top < b.bottom + d &&
  a.bottom > b.top - d;
const leave = () => {
  const line = parseFloat(
    getComputedStyle(document.querySelector(".page")).lineHeight,
  );
  const open = covers
    .filter((cover) => cover.matches(":popover-open, :modal"))
    .map((cover) => ({
      box: cover.getBoundingClientRect(),
      kind: cover.dataset.cover,
    }));
  const blank = (thing) =>
    open.some(
      ({ box, kind }) =>
        reach[kind].has(thing) &&
        near(thing.getBoundingClientRect(), box, LINES[kind] * line - 1),
    );
  for (const [thing, left] of things.map((each) => [
    each,
    blank(each),
  ]))
    thing.toggleAttribute("data-blank", left);
};
for (const cover of covers) {
  cover.addEventListener("beforetoggle", () => requestAnimationFrame(leave));
  cover.addEventListener("toggle", leave);
}
addEventListener("resize", () => {
  leave();
  requestAnimationFrame(() => requestAnimationFrame(leave));
});
addEventListener("scroll", leave, {
  passive: true,
});
