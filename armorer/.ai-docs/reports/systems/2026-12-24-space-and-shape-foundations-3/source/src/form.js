// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
(() => {
  const SIDES = [
    "Top",
    "Right",
    "Bottom",
    "Left",
  ];
  const clear = (color) => /^rgba.*, 0\)$/.test(color);
  const under = (e) => {
    let at = e;
    while (at.parentElement && clear(getComputedStyle(at).backgroundColor))
      at = at.parentElement;
    return getComputedStyle(at).backgroundColor;
  };
  return JSON.stringify(
    Object.fromEntries(
      Object.entries(globalThis.READ).map(([name, selector]) => {
        const e = document.querySelector(selector);
        const c = getComputedStyle(e);
        const unseen = (color) =>
          clear(color) ||
          (color === under(e) && color === under(e.parentElement));
        const line = (kind, side = "") => {
          const color = c[`${kind}${side}Color`];
          const width = c[`${kind}${side}Width`];
          const drawn = c[`${kind}${side}Style`];
          return unseen(color) || drawn === "none" || width === "0px"
            ? "none"
            : `${width} ${drawn}`;
        };
        const outline = line("outline");
        const { height, width } = e.getBoundingClientRect();
        return [
          name,
          {
            form: [
              ...SIDES.map((side) => line("border", side)),
              outline === "none" ? outline : `${outline} at ${c.outlineOffset}`,
            ].join(", "),
            size: `${width} by ${height}`,
          },
        ];
      }),
    ),
  );
})();
