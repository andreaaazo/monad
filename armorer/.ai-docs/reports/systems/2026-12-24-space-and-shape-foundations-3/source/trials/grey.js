// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
(() => {
  const probe = document.createElement("i");
  probe.style.color = "GrayText";
  document.body.append(probe);
  const grey = getComputedStyle(probe).color;
  probe.remove();
  const modal = document.querySelector(":modal");
  const speaks = [
    ...document.querySelectorAll("body *"),
  ].filter(
    (e) =>
      e.checkVisibility({
        opacityProperty: true,
        visibilityProperty: true,
      }) &&
      !e.closest("script, style, svg") &&
      !modal.contains(e) &&
      [
        ...e.childNodes,
      ].some((n) => n.nodeType === 3 && n.data.trim()),
  );
  return JSON.stringify({
    grey,
    other: speaks
      .filter((e) => getComputedStyle(e).color !== grey)
      .map((e) => [
        e.textContent.trim().slice(0, 30),
        getComputedStyle(e).color,
      ]),
    texts: speaks.length,
  });
})();
