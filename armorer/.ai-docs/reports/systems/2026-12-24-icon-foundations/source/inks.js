// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
() => {
  const bad = [];
  const inks = {};
  for (const svg of document.querySelectorAll(".icon")) {
    const word =
      svg.parentElement.querySelector(".w") ?? svg.closest("label, button");
    const mine = getComputedStyle(svg).color;
    if (word && getComputedStyle(word).color !== mine)
      bad.push(svg.dataset.icon);
    const kind =
      svg.closest("[data-kind]")?.dataset.kind ??
      (svg.closest("button, a, th, .box") ? "word" : "other");
    (inks[kind] ??= new Set()).add(mine);
  }
  const lone = [
    ...document.querySelectorAll("button"),
  ]
    .filter(
      (b) =>
        b.querySelector(".icon") &&
        ![
          ...b.querySelectorAll(".w"),
        ].some((w) => w.getClientRects().length),
    )
    .map(
      (b) =>
        `${b.getAttribute("aria-label")} ${b.getBoundingClientRect().width}x${b.getBoundingClientRect().height}`,
    );
  const small = [
    ...document.querySelectorAll("button"),
  ].filter(
    (b) =>
      b.getClientRects().length &&
      (b.getBoundingClientRect().width < 44 ||
        b.getBoundingClientRect().height < 44),
  ).length;
  return {
    apart: bad,
    ground: getComputedStyle(document.documentElement).backgroundColor,
    hidden: [
      ...document.querySelectorAll("svg.icon"),
    ].every((s) => s.getAttribute("aria-hidden") === "true"),
    inks: Object.fromEntries(
      Object.entries(inks).map(([k, v]) => [
        k,
        [
          ...v,
        ],
      ]),
    ),
    lone,
    sideways:
      document.documentElement.scrollWidth -
      document.documentElement.clientWidth,
    small,
  };
};
