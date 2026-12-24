// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
const DISTANCE = {
  dialog: "--space-next",
  menu: "--space-within",
};
const HALF_PIXEL = 0.5;
const things = [
  ...document.querySelectorAll("[data-whole]"),
];
const reach = new Set(
  things.filter((thing) => !thing.querySelector("[data-whole]")),
);
const covers = [
  ...document.querySelectorAll("[data-cover]"),
];
const menu = document.querySelector("[data-cover='menu']");
const opener = document.querySelector("[data-opens='menu']");
const isOpen = (cover) => cover.matches(":popover-open, :modal");
const length = (name) => {
  const probe = document.createElement("i");
  probe.style.cssText = `position:absolute;visibility:hidden;width:var(${name})`;
  document.querySelector(".page").append(probe);
  const { width } = probe.getBoundingClientRect();
  probe.remove();
  return width;
};
const near = (a, b, d) =>
  a.left < b.right + d &&
  a.right > b.left - d &&
  a.top < b.bottom + d &&
  a.bottom > b.top - d;
const leave = () => {
  const open = covers.filter(isOpen).map((cover) => ({
    box: cover.getBoundingClientRect(),
    distance: length(DISTANCE[cover.dataset.cover]) - HALF_PIXEL,
  }));
  const blank = things.map((thing) =>
    open.some(
      ({ box, distance }) =>
        reach.has(thing) && near(thing.getBoundingClientRect(), box, distance),
    ),
  );
  for (const [index, thing] of things.entries())
    thing.toggleAttribute("data-blank", blank[index]);
};
const bring = () =>
  opener.parentElement.scrollIntoView({
    block: menu.scrollHeight > menu.clientHeight ? "end" : "nearest",
  });
let waiting = 0;
let stood = "";
const follow = () => {
  cancelAnimationFrame(waiting);
  const open = covers.filter(isOpen);
  const stands = JSON.stringify([
    scrollX,
    scrollY,
    innerWidth,
    innerHeight,
    ...open.map((cover) => cover.getBoundingClientRect()),
  ]);
  if (stands !== stood || !open.length) leave();
  stood = stands;
  if (open.length) waiting = requestAnimationFrame(follow);
};
const step = {
  ArrowDown: (at, all) => (at + 1) % all,
  ArrowUp: (at, all) => (at - 1 + all) % all,
  End: (_, all) => all - 1,
  Home: () => 0,
};
for (const cover of covers) {
  cover.addEventListener("beforetoggle", () => requestAnimationFrame(follow));
}
menu?.addEventListener("toggle", ({ newState }) => {
  if (newState !== "open") return;
  menu.querySelector("[role='menuitem']").focus();
  bring();
});
menu?.addEventListener("keydown", (event) => {
  const entries = [
    ...menu.querySelectorAll("[role='menuitem']"),
  ];
  const to = step[event.key]?.(
    entries.indexOf(document.activeElement),
    entries.length,
  );
  if (to === undefined) return;
  event.preventDefault();
  entries[to].focus();
});
addEventListener("focusin", ({ target }) => {
  if (!menu || !isOpen(menu) || menu.contains(target) || target === opener)
    return;
  menu.hidePopover();
  follow();
});
addEventListener("resize", () => {
  if (menu && isOpen(menu)) bring();
});
