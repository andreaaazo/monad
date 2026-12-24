// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

export function readText() {
  const blockOf = (e) => {
    while (
      e &&
      getComputedStyle(e).display.startsWith("inline") &&
      e.parentElement
    )
      e = e.parentElement;
    return e;
  };
  const nums = (c) => c.match(/[\d.]+/g).map(Number);
  const ground = (e) => {
    for (let n = e; n; n = n.parentElement) {
      if (n.dataset?.ground) return n.dataset.ground;
      const c = nums(getComputedStyle(n).backgroundColor);
      if (c.length < 4 || c[3] === 1) return `rgb(${c[0]}, ${c[1]}, ${c[2]})`;
      if (c[3] > 0) return "translucent";
    }
    return "rgb(255, 255, 255)";
  };
  const out = [],
    blocks = new Map(),
    walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  while (walker.nextNode()) {
    const n = walker.currentNode,
      e = n.parentElement;
    if (!n.textContent.trim() || /^(SCRIPT|STYLE|TITLE)$/.test(e.tagName))
      continue;
    const c = getComputedStyle(e);
    if (c.visibility === "hidden") continue;
    const range = document.createRange();
    range.selectNodeContents(n);
    if (
      ![
        ...range.getClientRects(),
      ].some((r) => r.width > 1.5)
    )
      continue;
    out.push({
      bg: ground(e),
      code: !!e.closest("code,pre,kbd,samp"),
      deco: c.textDecorationLine,
      fam: c.fontFamily.split(",")[0].replace(/["']/g, ""),
      fg: c.color,
      link: !!e.closest("a"),
      ls: c.letterSpacing === "normal" ? 0 : Number.parseFloat(c.letterSpacing),
      px: Math.round(Number.parseFloat(c.fontSize) * 100) / 100,
      sec: !!e.closest("[data-secondary]"),
      t: n.textContent.replace(/\s+/g, " ").trim().slice(0, 50),
      ta: c.textAlign,
      tt: c.textTransform,
      ui: !!e.closest("[data-ui]"),
      voice: e.closest("[data-voice]")?.dataset.voice ?? null,
      wt: Number(c.fontWeight),
    });
    const b = blockOf(e);
    if (!blocks.has(b)) blocks.set(b, []);
    blocks.get(b).push(n);
  }
  const lines = [];
  for (const [b, nodes] of blocks) {
    if (b.closest("svg,pre")) continue;
    const map = new Map();
    for (const n of nodes)
      for (let i = 0; i < n.textContent.length; i++) {
        const r = document.createRange();
        r.setStart(n, i);
        r.setEnd(n, i + 1);
        const q = r.getClientRects()[0];
        if (!q || (q.width === 0 && /\s/.test(n.textContent[i]))) continue;
        const key =
          [
            ...map.keys(),
          ].find((k) => Math.abs(k - q.bottom) < 6) ?? q.bottom;
        map.set(key, (map.get(key) ?? 0) + 1);
      }
    const c = getComputedStyle(b);
    lines.push({
      lh: Number.parseFloat(c.lineHeight) / Number.parseFloat(c.fontSize) || 0,
      max: Math.max(0, ...map.values()),
      n: map.size,
      px: Number.parseFloat(c.fontSize),
      t: b.textContent.replace(/\s+/g, " ").trim().slice(0, 40),
    });
  }
  const paras = [];
  for (const p of document.querySelectorAll("p + p")) {
    const a = p.previousElementSibling.getBoundingClientRect(),
      q = p.getBoundingClientRect(),
      c = getComputedStyle(p),
      gap = q.top - a.bottom;
    if (
      gap < 0 ||
      q.left !== a.left ||
      !q.height ||
      c.textBoxTrim !== "none" ||
      !p.matches(":not([data-caption])")
    )
      continue;
    const lh = Number.parseFloat(c.lineHeight);
    if (q.height > lh * 1.5 && a.height > lh * 1.5)
      paras.push({
        fam: c.fontFamily.split(",")[0].replace(/["']/g, ""),
        gap,
        lh,
        pitch: gap + lh,
        px: Number.parseFloat(c.fontSize),
        t: p.textContent.trim().slice(0, 30),
      });
  }
  return {
    cw: document.documentElement.clientWidth,
    fonts: [
      ...document.fonts,
    ]
      .filter((f) => f.status === "error")
      .map((f) => f.family),
    lines,
    out,
    paras,
    sw: document.documentElement.scrollWidth,
  };
}

export function readGroups() {
  const r1 = (v) => Math.round(v * 2) / 2;
  const style = (e) => getComputedStyle(e);
  const alpha = (c) => {
    const m = c.match(/[\d.]+/g);
    return !m ? 1 : m.length < 4 ? 1 : Number(m[3]);
  };
  const shown = (e) => {
    const c = style(e),
      r = e.getBoundingClientRect();
    return (
      c.visibility !== "hidden" &&
      Number(c.opacity) > 0.05 &&
      r.width > 1.5 &&
      r.height > 1.5
    );
  };
  const box = (r) => ({
    b: r.bottom + scrollY,
    l: r.left + scrollX,
    r: r.right + scrollX,
    t: r.top + scrollY,
  });
  const DRAWN = "button,input,select,textarea,img,svg,canvas,table,[data-box]";
  const leaves = [],
    seen = new Set();
  const add = (e, b, name, text) =>
    leaves.push({
      ...b,
      e,
      layer: e.closest("[data-cover]"),
      name: name.replace(/\s+/g, " ").trim().slice(0, 34),
      nav: !!e.closest("nav"),
      owner: e.closest("[data-group]"),
      text,
    });
  for (const e of document.querySelectorAll(DRAWN)) {
    if (
      !shown(e) ||
      e.closest("[data-art]") ||
      e.parentElement.closest(DRAWN) ||
      e.closest(".node,[data-mark]")
    )
      continue;
    if (e.tagName === "TABLE" && e.closest("[data-measure-cells]")) continue;
    add(
      e,
      box(e.getBoundingClientRect()),
      e.textContent || e.getAttribute("aria-label") || e.tagName.toLowerCase(),
      false,
    );
  }
  const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  while (walker.nextNode()) {
    let e = walker.currentNode.parentElement;
    if (
      !walker.currentNode.textContent.trim() ||
      /^(SCRIPT|STYLE)$/.test(e.tagName) ||
      e.closest("[data-art]") ||
      !shown(e)
    )
      continue;
    if (
      e.closest(DRAWN) &&
      !(e.closest("table") && e.closest("[data-measure-cells]"))
    )
      continue;
    while (
      style(e).display.startsWith("inline") &&
      e.parentElement &&
      !e.hasAttribute("data-group")
    )
      e = e.parentElement;
    if (seen.has(e)) continue;
    seen.add(e);
    const own = [
      ...e.childNodes,
    ].filter(
      (n) =>
        n.nodeType === 3 ||
        (n.nodeType === 1 && style(n).display.startsWith("inline")),
    );
    const rects = own
      .filter((n) => n.textContent.trim())
      .flatMap((n) => {
        const g = document.createRange();
        g.selectNodeContents(n);
        return [
          ...g.getClientRects(),
        ];
      })
      .filter((q) => q.width > 1);
    if (!rects.length) continue;
    const c = style(e),
      q = e.getBoundingClientRect(),
      mixed = [
        ...e.children,
      ].some(
        (k) =>
          !style(k).display.startsWith("inline") &&
          style(k).position !== "absolute" &&
          shown(k),
      );
    const px = (k) => Number.parseFloat(c[k]) || 0;
    const line = Number.parseFloat(c.lineHeight) || 0;
    const mid = (q0) => (q0.top + q0.bottom) / 2;
    const flat = !mixed && !c.display.startsWith("inline");
    const top = flat
      ? q.top + px("paddingTop") + px("borderTopWidth")
      : Math.min(...rects.map((k) => mid(k) - line / 2));
    const bottom = flat
      ? q.bottom - px("paddingBottom") - px("borderBottomWidth")
      : Math.max(...rects.map((k) => mid(k) + line / 2));
    const solo =
      flat && (c.display.includes("flex") || c.display.includes("grid"));
    add(
      e,
      box({
        bottom: solo
          ? Math.max(...rects.map((k) => mid(k) + line / 2))
          : bottom,
        left: Math.min(...rects.map((k) => k.left)),
        right: Math.max(...rects.map((k) => k.right)),
        top: solo ? Math.min(...rects.map((k) => mid(k) - line / 2)) : top,
      }),
      e.textContent,
      true,
    );
  }
  const segs = [],
    lineList = [],
    frames = [],
    shadows = [];
  const CONTROL =
    "button,input,select,textarea,[data-cover],[data-control],[data-box]";
  for (const e of document.querySelectorAll("body, body *")) {
    if (
      e.closest("svg,[data-art]") ||
      e.closest(".node,[data-mark]") ||
      !e.getClientRects().length ||
      style(e).visibility === "hidden"
    )
      continue;
    const c = style(e),
      q = box(e.getBoundingClientRect()),
      sides = [
        "Top",
        "Right",
        "Bottom",
        "Left",
      ].map(
        (s) =>
          Number.parseFloat(c[`border${s}Width`]) >= 0.5 &&
          c[`border${s}Style`] !== "none" &&
          alpha(c[`border${s}Color`]) > 0.1,
      );
    if (
      c.boxShadow !== "none" ||
      (c.filter !== "none" && c.filter.includes("shadow")) ||
      c.textShadow !== "none"
    )
      shadows.push(e.tagName + "." + e.className);
    if (q.r - q.l < 1 || q.b - q.t < 0.5) {
      if (!sides.some(Boolean)) continue;
    }
    const layer = e.closest("[data-cover]");
    if (sides[0])
      segs.push({
        h: true,
        l: q.l,
        layer,
        r: q.r,
        y: q.t,
      });
    if (sides[2])
      segs.push({
        h: true,
        l: q.l,
        layer,
        r: q.r,
        y: q.b,
      });
    if (sides[3])
      segs.push({
        b: q.b,
        layer,
        t: q.t,
        x: q.l,
      });
    if (sides[1])
      segs.push({
        b: q.b,
        layer,
        t: q.t,
        x: q.r,
      });
    if (sides.some(Boolean) && !e.closest(CONTROL) && !e.closest("[data-why]"))
      lineList.push(`${e.tagName.toLowerCase()}.${e.className || ""}`);
    const own =
      alpha(c.backgroundColor) > 0 &&
      e !== document.body &&
      e.parentElement &&
      (() => {
        for (let p = e.parentElement; p; p = p.parentElement)
          if (alpha(style(p).backgroundColor) > 0)
            return style(p).backgroundColor !== c.backgroundColor;
        return true;
      })();
    if (
      (sides.every(Boolean) || own) &&
      !e.closest(CONTROL) &&
      !e.closest("[data-context]:not(html)") &&
      !e.closest("mark") &&
      !e.hasAttribute("data-shape-why")
    )
      frames.push(
        `${e.tagName.toLowerCase()}.${e.className || ""} "${e.textContent.replace(/\s+/g, " ").trim().slice(0, 24)}"`,
      );
  }
  const span = (a0, a1, b0, b1) =>
    b0 > a1
      ? [
          a1,
          b0,
        ]
      : a0 > b1
        ? [
            a0,
            b1,
          ]
        : (() => {
            const m = (Math.max(a0, b0) + Math.min(a1, b1)) / 2;
            return [
              m,
              m,
            ];
          })();
  const between = (a, b) => {
    const [x0, x1] = span(a.l, a.r, b.l, b.r),
      [y0, y1] = span(a.t, a.b, b.t, b.b),
      d = Math.hypot(x1 - x0, y1 - y0);
    if (d === 0)
      return {
        d,
        parted: false,
        vertical: false,
      };
    const inside = (v, p, q) =>
      v >= Math.min(p, q) - 0.6 && v <= Math.max(p, q) + 0.6;
    const parted = segs.some((s) => {
      if (s.layer !== a.layer && s.layer !== b.layer) return false;
      if (s.h) {
        if (y0 === y1 || !inside(s.y, y0, y1)) return false;
        const x = x0 + ((x1 - x0) * (s.y - y0)) / (y1 - y0);
        return x >= s.l - 1 && x <= s.r + 1;
      }
      if (x0 === x1 || !inside(s.x, x0, x1)) return false;
      const y = y0 + ((y1 - y0) * (s.x - x0)) / (x1 - x0);
      return y >= s.t - 1 && y <= s.b + 1;
    });
    return {
      d,
      parted,
      vertical: x0 === x1,
    };
  };
  const gapsSeen = new Map();
  const tree = (units) => {
    if (units.length < 2) return 0;
    const inTree = [
        units[0],
      ],
      rest = units.slice(1);
    let widest = 0;
    while (rest.length) {
      let best = null;
      for (const [i, u] of rest.entries())
        for (const t of inTree)
          for (const a of t)
            for (const b of u) {
              const g = between(a, b);
              if (!best || g.d < best.g.d)
                best = {
                  g,
                  i,
                };
            }
      if (!best.g.parted) widest = Math.max(widest, best.g.d);
      if (best.g.vertical && best.g.d > 0.5) {
        const k = r1(best.g.d);
        gapsSeen.set(k, (gapsSeen.get(k) ?? 0) + 1);
      }
      inTree.push(rest.splice(best.i, 1)[0]);
    }
    return widest;
  };
  const groups = [
    ...document.querySelectorAll("[data-group]"),
  ].filter((g) => g.getClientRects().length || style(g).display === "contents");
  const inside = (g) => leaves.filter((l) => g.contains(l.e));
  let depth = 0;
  const result = groups.map((g) => {
    const mine = inside(g),
      kids = groups.filter(
        (k) =>
          k !== g &&
          g.contains(k) &&
          k.parentElement.closest("[data-group]") === g,
      );
    let d = 1;
    for (
      let p = g.parentElement?.closest("[data-group]");
      p;
      p = p.parentElement?.closest("[data-group]")
    )
      d++;
    depth = Math.max(depth, d);
    const units = [
      ...kids.map(inside).filter((u) => u.length),
      ...mine
        .filter((l) => l.owner === g)
        .map((l) => [
          l,
        ]),
    ];
    const inner = tree(units);
    let outer = null,
      near = "";
    for (const o of leaves) {
      if (g.contains(o.e)) continue;
      for (const m of mine) {
        if (o.layer !== m.layer) continue;
        const q = between(m, o);
        if (!q.parted && (outer === null || q.d < outer)) {
          outer = q.d;
          near = o.name;
        }
      }
    }
    return {
      inner: r1(inner),
      name: g.dataset.group,
      near,
      outer: outer === null ? null : r1(outer),
    };
  });
  const tops = groups
    .filter((g) => !g.parentElement.closest("[data-group]"))
    .map(inside)
    .filter((u) => u.length);
  const loose = leaves.filter((l) => !l.owner);
  for (const layer of new Set(leaves.map((l) => l.layer)))
    tree([
      ...tops.filter((u) => u[0].layer === layer),
      ...loose
        .filter((l) => l.layer === layer)
        .map((l) => [
          l,
        ]),
    ]);
  const hang = leaves.filter((l) => !l.nav && !l.layer);
  const lines = (set) => {
    const left = [
        ...set,
      ],
      out = [];
    while (left.length) {
      let best = null;
      for (const l of left)
        for (const side of [
          "l",
          "r",
        ]) {
          const n = left.filter((k) => Math.abs(k[side] - l[side]) <= 1.5);
          if (!best || n.length > best.n.length)
            best = {
              n,
              side,
              x: l[side],
            };
        }
      out.push({
        n: best.n.length,
        side: best.side,
        x: Math.round(best.x),
      });
      for (const k of best.n) left.splice(left.indexOf(k), 1);
    }
    return out.sort((a, b) => a.x - b.x);
  };
  let linesView = 0;
  const H = innerHeight,
    full = document.documentElement.scrollHeight;
  for (let y = 0; y < Math.max(1, full - H / 2); y += H / 2)
    linesView = Math.max(
      linesView,
      lines(hang.filter((l) => l.t >= y - 1 && l.b <= y + H + 1)).length,
    );
  const targets = [],
    areas = [];
  for (const e of document.querySelectorAll(
    "a[href],button,input,select,textarea,label,[role=menuitem]",
  )) {
    if (!e.getClientRects().length || style(e).visibility === "hidden")
      continue;
    if (e.matches("input") && e.closest("label")) continue;
    if (e.matches("label") && !e.querySelector("input")) continue;
    if (
      e.matches("a") &&
      e.parentElement.closest("p,li,dd,td") &&
      [
        ...e.parentElement.closest("p,li,dd,td").childNodes,
      ].some((n) => n.nodeType === 3 && n.textContent.trim())
    )
      continue;
    const q = e.getBoundingClientRect();
    let w = q.width,
      h = q.height;
    for (const p of [
      "::before",
      "::after",
    ]) {
      const c = getComputedStyle(e, p);
      if (c.content !== "none" && c.position === "absolute") {
        w = Math.max(w, Number.parseFloat(c.width) || 0);
        h = Math.max(h, Number.parseFloat(c.height) || 0);
      }
    }
    const cx = (q.left + q.right) / 2,
      cy = (q.top + q.bottom) / 2,
      name = (e.getAttribute("aria-label") || e.textContent || e.tagName)
        .replace(/\s+/g, " ")
        .trim()
        .slice(0, 24);
    if (w < 43.5 || h < 43.5)
      targets.push(`"${name}" ${Math.round(w)}×${Math.round(h)} under 44`);
    areas.push({
      b: cy + h / 2,
      e,
      l: cx - w / 2,
      layer: e.closest("[data-cover]"),
      name,
      r: cx + w / 2,
      t: cy - h / 2,
    });
  }
  for (const [i, a] of areas.entries())
    for (const b of areas.slice(i + 1))
      if (
        a.layer === b.layer &&
        !a.e.contains(b.e) &&
        !b.e.contains(a.e) &&
        Math.min(a.r, b.r) - Math.max(a.l, b.l) > 0.6 &&
        Math.min(a.b, b.b) - Math.max(a.t, b.t) > 0.6
      )
        targets.push(`"${a.name}" overlaps "${b.name}"`);
  const set = (document.documentElement.dataset.set ?? "")
    .split(/\s+/)
    .filter(Boolean)
    .map(Number);
  const gaps = [
    ...gapsSeen,
  ].sort((a, b) => a[0] - b[0]);
  return {
    depth,
    frames: [
      ...new Set(frames),
    ],
    gaps,
    groups: result,
    linesPage: lines(hang),
    linesView,
    loose: loose.map((l) => l.name),
    noWhy: [
      ...new Set(lineList),
    ],
    set,
    shadows: [
      ...new Set(shadows),
    ],
    strayGaps: set.length
      ? gaps
          .filter(([v]) => !set.some((s) => Math.abs(s - v) <= 1))
          .map(([v, n]) => `${v}×${n}`)
      : [],
    targets,
  };
}

export function drawBars() {
  const bars = [],
    walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  while (walker.nextNode()) {
    const n = walker.currentNode,
      e = n.parentElement;
    if (!n.textContent.trim() || /^(SCRIPT|STYLE)$/.test(e.tagName)) continue;
    const c = getComputedStyle(e);
    if (c.visibility === "hidden" || Number(c.opacity) < 0.05) continue;
    const g = document.createRange();
    g.selectNodeContents(n);
    for (const r of g.getClientRects())
      if (r.width > 1.5)
        bars.push({
          h: Number.parseFloat(c.fontSize) * 0.7 * (e.currentCSSZoom ?? 1),
          host: e.closest("[data-cover]") ?? document.body,
          r,
        });
  }
  const s = document.createElement("style");
  s.textContent =
    "html{filter:grayscale(1)}*{color:transparent!important;text-decoration-color:transparent!important}[data-art]{visibility:hidden}";
  document.head.append(s);
  for (const { h, host, r } of bars) {
    const d = document.createElement("div"),
      o =
        host === document.body
          ? {
              left: -scrollX,
              top: -scrollY,
            }
          : host.getBoundingClientRect(),
      b =
        host === document.body
          ? {
              l: 0,
              t: 0,
            }
          : {
              l: host.clientLeft - host.scrollLeft,
              t: host.clientTop - host.scrollTop,
            };
    d.style.cssText = `position:absolute;margin:0;left:${r.left - o.left - b.l}px;top:${(r.top + r.bottom) / 2 - h / 2 - o.top - b.t}px;width:${r.width}px;height:${h}px;background:#8a8a8a;pointer-events:none`;
    host.append(d);
  }
  return bars.length;
}
