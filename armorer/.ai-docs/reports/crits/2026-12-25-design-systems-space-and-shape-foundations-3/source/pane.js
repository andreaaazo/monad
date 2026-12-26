// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

(() => {
  const p = document.querySelector(".pane").getBoundingClientRect(),
    t = document.querySelector("#t").getBoundingClientRect(),
    s = getComputedStyle(document.querySelector(".pane"));
  return JSON.stringify({
    cols: s.gridTemplateColumns,
    pad: s.paddingLeft,
    pane: p.width,
    textStartsInPane: t.left - p.left,
    textWidth: t.width,
    window: innerWidth,
  });
})();
