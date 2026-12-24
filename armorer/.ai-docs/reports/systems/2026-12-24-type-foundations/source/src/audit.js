// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
(() => {
  const root = document.querySelector(".page, .sheet, .slide, .cover");
  const roles = [
    ...document.styleSheets,
  ]
    .flatMap((s) => [
      ...s.cssRules,
    ])
    .map((r) => /^\.([a-z]+(?:-\d)?)$/.exec(r.selectorText ?? "")?.[1])
    .filter(
      (r, i, all) =>
        r &&
        all.indexOf(r) === i &&
        getComputedStyle(root).getPropertyValue(`--${r}-size`),
    );
  const cap = (el) => {
    const letter = document.createElement("span");
    letter.style.cssText =
      "position:absolute;display:block;text-box:trim-both cap alphabetic";
    letter.textContent = "H";
    el.append(letter);
    const height = letter.getBoundingClientRect().height;
    letter.remove();
    return height;
  };
  const look = (c) => ({
    face: c.fontFamily.split(",")[0].replaceAll('"', ""),
    ink: c.color,
    line: Number.parseFloat(c.lineHeight) / Number.parseFloat(c.fontSize),
    size: Number.parseFloat(c.fontSize),
    track:
      (Number.parseFloat(c.letterSpacing) || 0) / Number.parseFloat(c.fontSize),
    weight: c.fontWeight,
  });
  const inks = {};
  const probe = document.createElement("div");
  root.append(probe);
  for (const ink of [
    "text-primary",
    "text-secondary",
    "text-display",
    "text-inverse",
    "state-error",
    "state-warning",
    "state-success",
  ]) {
    probe.style.color = `var(--color-${ink})`;
    (inks[getComputedStyle(probe).color] ??= []).push(ink);
  }
  const known = {};
  for (const role of roles) {
    probe.className = role;
    probe.style.cssText = `font-size:var(--${role}-size)`;
    known[role] = {
      ...look(getComputedStyle(probe)),
      inks: getComputedStyle(root)
        .getPropertyValue(`--${role}-inks`)
        .split(" ")
        .filter(Boolean),
    };
    probe.style.color = `var(--${role}-ink)`;
    known[role].drawn = getComputedStyle(probe).color;
  }
  probe.remove();
  const out = {
    claims: [],
    gaps: [],
    long: [],
    overflow: [],
    overlap: [],
    quotes: [],
    roles: [],
    small: [],
    used: {},
    widow: [],
    width: innerWidth,
  };
  const near = (a, b, by) => Math.abs(a - b) <= by;
  const judge = (style, text, code) => {
    const role = style.getPropertyValue("--role").trim();
    const words = text.trim().slice(0, 40);
    if (!role) {
      out.roles.push(`no role: ${words}`);
      return;
    }
    out.used[role] = (out.used[role] ?? 0) + text.trim().length;
    const got = look(style),
      want = known[role],
      wrong = [];
    if (got.face !== want.face && !(code && got.face === "JetBrains Mono"))
      wrong.push(`face ${got.face}`);
    if (
      role.startsWith("claim")
        ? got.size > want.size + 0.05
        : !near(got.size, want.size, 0.05)
    )
      wrong.push(`size ${got.size} for ${want.size}`);
    if (!near(got.line, want.line, 0.01))
      wrong.push(`line ${got.line.toFixed(3)} for ${want.line.toFixed(3)}`);
    if (!near(got.track, want.track, 0.0005))
      wrong.push(`tracking ${got.track} for ${want.track}`);
    if (got.weight !== want.weight)
      wrong.push(`weight ${got.weight} for ${want.weight}`);
    if (
      got.ink !== want.drawn &&
      !want.inks.some((ink) =>
        inks[got.ink]?.some((name) => name.endsWith(`-${ink}`)),
      )
    )
      wrong.push(`ink ${inks[got.ink] ?? got.ink} for ${inks[want.drawn]}`);
    if (wrong.length) out.roles.push(`${role}: ${wrong.join(", ")}: ${words}`);
  };
  const whole = root.getBoundingClientRect();
  const margin = getComputedStyle(root);
  const inside = {
    bottom: whole.bottom - Number.parseFloat(margin.paddingBottom) + 8,
    left: whole.left + Number.parseFloat(margin.paddingLeft) - 1,
    right: whole.right - Number.parseFloat(margin.paddingRight) + 1,
  };
  const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  const boxes = [];
  let node;
  while ((node = walker.nextNode())) {
    if (!node.nodeValue.trim()) continue;
    const parent = node.parentElement;
    if (parent.closest("style, script")) continue;
    const head = parent.closest("thead");
    if (head && head.getBoundingClientRect().height <= 1) continue;
    const style = getComputedStyle(parent);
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
    if (!rects.length) {
      if (style.display !== "none")
        out.overflow.push(`no box: ${node.nodeValue.trim().slice(0, 40)}`);
      continue;
    }
    judge(style, node.nodeValue, parent.closest("code"));
    if (!parent.closest("code, pre") && /["']/.test(node.nodeValue))
      out.quotes.push(node.nodeValue.trim().slice(0, 40));
    if (Number.parseFloat(style.fontSize) < 12)
      out.small.push(node.nodeValue.trim().slice(0, 40));
    const edge = root.classList.contains("page")
      ? {
          bottom: Number.POSITIVE_INFINITY,
          left: 0,
          right: innerWidth,
        }
      : inside;
    for (const r of rects) {
      if (
        !parent.closest(".figures-box") &&
        (r.right > edge.right + 0.5 ||
          r.left < edge.left - 0.5 - Number.parseFloat(style.fontSize) / 20 ||
          (r.bottom > edge.bottom + 0.5 && !parent.closest(".mark, .foot")))
      )
        out.overflow.push(
          `${node.nodeValue.trim().slice(0, 40)} ${Math.round(r.left)}-${Math.round(r.right)}, down to ${Math.round(r.bottom)} of ${Math.round(edge.bottom)}`,
        );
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
  for (const cell of document.querySelectorAll("td")) {
    const style = getComputedStyle(cell, "::before");
    if (style.content !== "none" && style.display !== "none")
      judge(style, cell.dataset.of, false);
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
    const c = getComputedStyle(claim);
    const text = document.createRange();
    text.selectNodeContents(claim.firstChild);
    const rows = new Set(
      [
        ...text.getClientRects(),
      ].map((r) => Math.round(r.top)),
    ).size;
    const node = claim.querySelector(".node");
    node?.remove();
    const claimBase = base(claim, true),
      claimTop =
        claimBase - cap(claim) - (rows - 1) * Number.parseFloat(c.lineHeight);
    if (node) claim.append(node);
    const proofTop = base(proof) - cap(proof),
      proofBase = base(proof, true);
    const box = claim.getBoundingClientRect(),
      beside = proof.getBoundingClientRect().left > box.right - 1;
    const dot = node?.getBoundingClientRect();
    out.claims.push({
      base: +(claimBase - proofBase).toFixed(2),
      beside,
      claim: +(claimBase - claimTop).toFixed(2),
      fits: box.left >= 0 && box.right <= innerWidth + 0.5,
      from: Math.round(claimTop),
      gap: +(
        beside
          ? proof.getBoundingClientRect().left - box.right
          : proofTop - claimBase
      ).toFixed(1),
      least: known[`claim-${Math.min(4, Math.max(2, lines(proof)))}`]?.size,
      lines: lines(proof),
      node: dot && [
        +(dot.left - box.right).toFixed(1),
        beside && +(proof.getBoundingClientRect().left - dot.right).toFixed(1),
      ],
      pair: [
        ...document.querySelectorAll(".duo"),
      ].indexOf(unit.closest(".duo")),
      proof: +(proofBase - proofTop).toFixed(2),
      rows,
      size: +Number.parseFloat(c.fontSize).toFixed(2),
      step: Number(/claim-(\d)/.exec(claim.className)?.[1]),
      to: Math.round(proofBase),
      token: known[/claim-\d/.exec(claim.className)?.[0]]?.size,
      value: claim.textContent,
      words: proof.textContent.replace(/\s+/g, " ").trim(),
    });
  }
  for (const p of document.querySelectorAll(".text > p + p")) {
    const before = p.previousElementSibling;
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
      key = `${c.fontWeight} ${c.fontSize} ${c.fontFamily.split(",")[0]} ${c.fontVariantNumeric}`;
    if (digits[key]) continue;
    const span = document.createElement("span");
    cell.append(span);
    span.style.cssText = "position:absolute;white-space:nowrap";
    digits[key] = [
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
  out.known = known;
  out.page = {
    client: document.documentElement.clientWidth,
    height: document.documentElement.scrollHeight,
    scroll: document.documentElement.scrollWidth,
  };
  return JSON.stringify(out);
})();
