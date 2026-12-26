// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

(() => {
  const control =
    'button,a[href],input,select,textarea,[role=button],[role=tab],[role=menuitem],[role=option],[role=checkbox],[role=treeitem],[role=combobox],[tabindex="0"]';
  const found = {
    gaps: [],
    margins: [],
    paddingElsewhere: [],
    paddingInControls: [],
  };
  const add = (kind, value) => {
    const px = parseFloat(value);
    if (px > 0 && px < 200) found[kind].push(px);
  };
  for (const e of document.querySelectorAll("body *")) {
    const r = e.getBoundingClientRect();
    if (
      r.width < 2 ||
      r.height < 2 ||
      r.bottom < 0 ||
      r.top > innerHeight ||
      r.right < 0 ||
      r.left > innerWidth
    )
      continue;
    const c = getComputedStyle(e);
    if (
      c.visibility === "hidden" ||
      c.display === "none" ||
      e.closest("svg,canvas,pre,code")
    )
      continue;
    const kind =
      e.matches(control) || e.closest("button,a[href],[role=button]")
        ? "paddingInControls"
        : "paddingElsewhere";
    for (const side of [
      "Top",
      "Right",
      "Bottom",
      "Left",
    ]) {
      add(kind, c[`padding${side}`]);
      add("margins", c[`margin${side}`]);
    }
    if (/flex|grid/.test(c.display) && e.children.length > 1) {
      add("gaps", c.rowGap);
      add("gaps", c.columnGap);
    }
  }
  const share = (a) => ({
    count: a.length,
    under14: a.length
      ? Math.round((100 * a.filter((x) => x < 14).length) / a.length)
      : null,
  });
  return {
    all: share(Object.values(found).flat()),
    ...Object.fromEntries(
      Object.entries(found).map(([k, v]) => [
        k,
        share(v),
      ]),
    ),
  };
})();
