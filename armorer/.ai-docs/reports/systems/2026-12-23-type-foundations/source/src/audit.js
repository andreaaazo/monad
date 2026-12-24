// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
(() => {
  const root = document.querySelector(".page, .sheet, .slide, .cover");
  const roles = [
    ...new Set(
      [
        ...document.styleSheets,
      ]
        .flatMap((s) => [
          ...s.cssRules,
        ])
        .map((r) => /^\.([a-z]+(?:-\d)?)$/.exec(r.selectorText ?? "")?.[1])
        .filter((r) => r && getComputedStyle(root).getPropertyValue(`--${r}`)),
    ),
  ];
  const key = (c) =>
    [
      c.fontFamily.split(",")[0].replaceAll('"', ""),
      c.fontSize,
      c.lineHeight,
      c.fontWeight,
      c.letterSpacing === "normal" ? "0px" : c.letterSpacing,
    ].join(" ");
  const known = {};
  for (const role of roles) {
    const around = document.createElement("div");
    around.className = "proof";
    const probe = document.createElement("div");
    probe.className = role;
    around.append(probe);
    root.append(around);
    known[key(getComputedStyle(probe))] ??= [];
    known[key(getComputedStyle(probe))].push(role);
    around.remove();
  }
  const out = {
    claims: [],
    gaps: [],
    long: [],
    outside: {},
    overflow: [],
    overlap: [],
    small: [],
    used: {},
    widow: [],
    width: innerWidth,
  };
  const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  const boxes = [];
  let node;
  while ((node = walker.nextNode())) {
    if (!node.nodeValue.trim()) continue;
    const parent = node.parentElement;
    if (parent.closest("style, script")) continue;
    let style = getComputedStyle(parent);
    const range = document.createRange();
    const rects = [
      ...node.nodeValue.matchAll(/\S+/g),
    ]
      .flatMap((word) => {
        range.setStart(node, word.index);
        range.setEnd(node, word.index + word[0].length);
        return [
          ...range.getClientRects(),
        ];
      })
      .filter((r) => r.width > 0.5);
    if (
      !rects.length &&
      parent.closest("th[scope=col]") &&
      [
        ...parent.closest("table").querySelectorAll("td"),
      ].some((cell) => cell.dataset.of === parent.closest("th").textContent)
    )
      continue;
    if (!rects.length) {
      if (style.display !== "none")
        out.overflow.push(`no box: ${node.nodeValue.trim().slice(0, 40)}`);
      continue;
    }
    let k = key(style);
    if (!known[k] && style.fontFamily.includes("JetBrains")) {
      let host = parent;
      while (host.closest("code") && host.tagName !== "CODE")
        host = host.parentElement;
      const around = getComputedStyle(host.parentElement);
      k = key({
        ...Object.fromEntries(
          [
            "fontFamily",
            "fontSize",
            "lineHeight",
            "fontWeight",
            "letterSpacing",
          ].map((p) => [
            p,
            around[p],
          ]),
        ),
      });
      if (known[k] && around.fontSize === style.fontSize)
        known[k] = [
          ...new Set([
            ...known[k],
          ]),
        ];
    }
    if (known[k])
      for (const r of known[k])
        out.used[r] = (out.used[r] ?? 0) + node.nodeValue.trim().length;
    else out.outside[k] = node.nodeValue.trim().slice(0, 40);
    if (Number.parseFloat(style.fontSize) < 12)
      out.small.push(node.nodeValue.trim().slice(0, 40));
    for (const r of rects) {
      if (
        !parent.closest(".figures-box, pre") &&
        (r.right > innerWidth + 0.5 || r.left < -0.5)
      )
        out.overflow.push(
          `${node.nodeValue.trim().slice(0, 40)} ${Math.round(r.left)}-${Math.round(r.right)}`,
        );
      let up = parent;
      while (up && up !== document.body) {
        const s = getComputedStyle(up);
        if (s.overflowX !== "visible" && s.overflowX !== "clip") {
          const b = up.getBoundingClientRect();
          if (r.right > b.right + 0.5 && s.overflowX !== "auto")
            out.overflow.push(
              `in its box: ${node.nodeValue.trim().slice(0, 40)}`,
            );
          break;
        }
        up = up.parentElement;
      }
      const size = Number.parseFloat(style.fontSize);
      boxes.push({
        bottom: r.bottom - (r.height - size) / 2 - size * 0.12,
        left: r.left,
        node,
        right: r.right,
        top: r.top + (r.height - size) / 2 + size * 0.12,
      });
    }
  }
  for (let i = 0; i < boxes.length; i++)
    for (let j = i + 1; j < Math.min(boxes.length, i + 400); j++) {
      const a = boxes[i],
        b = boxes[j];
      if (a.node === b.node) continue;
      if (
        Math.min(a.right, b.right) - Math.max(a.left, b.left) > 1 &&
        Math.min(a.bottom, b.bottom) - Math.max(a.top, b.top) > 1
      )
        out.overlap.push(
          `${a.node.nodeValue.trim().slice(0, 24)} / ${b.node.nodeValue.trim().slice(0, 24)}`,
        );
    }
  const lines = (el) => {
    const range = document.createRange();
    range.selectNodeContents(el);
    const tops = [];
    for (const r of range.getClientRects())
      if (
        r.width > 0.5 &&
        !tops.some((t) => Math.abs(t - (r.top + r.bottom) / 2) < r.height / 2)
      )
        tops.push((r.top + r.bottom) / 2);
    return tops.length;
  };
  const base = (el, end) => {
    const mark = document.createElement("span");
    mark.style.cssText = "display:inline-block;width:0;height:0";
    end ? el.append(mark) : el.prepend(mark);
    const y = mark.getBoundingClientRect().bottom + scrollY;
    mark.remove();
    return y;
  };
  for (const unit of document.querySelectorAll(".unit")) {
    const claim = unit.querySelector(".claim"),
      proof = unit.querySelector(".proof");
    const c = getComputedStyle(claim),
      p = getComputedStyle(proof);
    const rows = lines(claim);
    const claimBase = base(claim, true),
      claimTop =
        claimBase -
        0.7 * Number.parseFloat(c.fontSize) -
        (rows - 1) * Number.parseFloat(c.lineHeight);
    const proofTop =
        base(proof) - (1490 / 2048) * Number.parseFloat(p.fontSize),
      proofBase = base(proof, true);
    const beside =
      proof.getBoundingClientRect().left >
      claim.getBoundingClientRect().right - 1;
    out.claims.push({
      base: +(claimBase - proofBase).toFixed(2),
      beside,
      claim: +(claimBase - claimTop).toFixed(2),
      fits:
        claim.scrollWidth <= claim.clientWidth + 1 &&
        claim.getBoundingClientRect().left >= 0,
      from: Math.round(claimTop),
      gap: +(
        beside
          ? proof.getBoundingClientRect().left -
            claim.getBoundingClientRect().right
          : proofTop - claimBase
      ).toFixed(1),
      lines: lines(proof),
      proof: +(proofBase - proofTop).toFixed(2),
      rows,
      size: Number.parseFloat(c.fontSize),
      to: Math.round(proofBase),
      top: +(claimTop - proofTop).toFixed(2),
      value: claim.textContent,
    });
  }
  for (const p of document.querySelectorAll(".text > p + p")) {
    const before = p.previousElementSibling,
      s = getComputedStyle(p);
    if (before.className !== p.className) continue;
    out.gaps.push(
      +(
        p.getBoundingClientRect().top - before.getBoundingClientRect().bottom
      ).toFixed(2),
    );
  }
  out.gaps = [
    ...new Set(out.gaps),
  ];
  for (const el of document.querySelectorAll("p, li, dd, td, .proof")) {
    if (el.querySelector("p, li, .proof") || !el.textContent.trim()) continue;
    const n = lines(el);
    const s = getComputedStyle(el);
    if (
      n >= 3 &&
      Number.parseFloat(s.lineHeight) / Number.parseFloat(s.fontSize) < 1.5
    )
      out.small.push(`line height ${el.textContent.slice(0, 30)}`);
    const range = document.createRange();
    const text = [];
    const w = document.createTreeWalker(el, NodeFilter.SHOW_TEXT);
    let t;
    while ((t = w.nextNode()))
      for (let i = 0; i < t.length; i++) {
        range.setStart(t, i);
        range.setEnd(t, i + 1);
        const r = range.getClientRects()[0];
        if (r)
          text.push([
            Math.round((r.top + r.bottom) / 2 / 8),
            t.data[i],
          ]);
      }
    const rows = [];
    for (const [y, ch] of text) {
      const row = rows.at(-1);
      if (row && Math.abs(row.y - y) < 2) row.s += ch;
      else
        rows.push({
          s: ch,
          y,
        });
    }
    for (const row of rows)
      if (row.s.trim().length > 80)
        out.long.push(`${row.s.trim().length} ${row.s.trim().slice(0, 40)}`);
    if (rows.length > 1 && !/\s/.test(rows.at(-1).s.trim()))
      out.widow.push(rows.at(-1).s.trim());
  }
  const digits = {};
  for (const cell of document.querySelectorAll(".figures td")) {
    if (!/\d/.test(cell.textContent)) continue;
    const c = getComputedStyle(cell),
      look = `${c.fontWeight} ${c.fontSize} ${c.fontFamily.split(",")[0]} ${c.fontVariantNumeric}`;
    if (digits[look]) continue;
    const span = document.createElement("span");
    cell.append(span);
    span.style.cssText = "position:absolute;white-space:nowrap";
    digits[look] = [
      ...new Set(
        [
          ..."0123456789",
        ].map((d) => {
          span.textContent = d.repeat(20);
          return span.getBoundingClientRect().width.toFixed(1);
        }),
      ),
    ];
    span.remove();
  }
  out.digits = digits;
  out.page = {
    client: document.documentElement.clientWidth,
    height: document.documentElement.scrollHeight,
    scroll: document.documentElement.scrollWidth,
  };
  out.text = root.innerText;
  return JSON.stringify(out);
})();
