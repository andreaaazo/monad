// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
(() => {
  const { allowed, faces, list, paints, pairs, relations, styles } =
    globalThis.GIVEN;
  const DRAWN = [
    "button,input,select,textarea,img,canvas,table,pre,.opt > .ring,.opt > .tick",
    ...allowed.controls.map(({ at }) => at),
  ].join();
  const NAMES =
    ".title,.heading,.name,.sub,.claim,.label,label,legend,button,th,.opt";
  const CODE = "pre";
  const style = (e, part) => getComputedStyle(e, part);
  const half = (v) => Math.round(v * 2) / 2;
  const number = (v) => Number.parseFloat(v) || 0;
  const clean = (text) =>
    text
      .replace(/[\s\u00a0]+/g, " ")
      .trim()
      .replace(/^, /, "");
  const describe = (e) =>
    `${e.tagName.toLowerCase()}${e.className ? `.${String(e.className).trim().replace(/\s+/g, ".")}` : ""} "${clean(e.textContent).slice(0, 22)}"`;
  const visible = (e) =>
    e.checkVisibility({
      opacityProperty: true,
      visibilityProperty: true,
    });
  const probe = (css, parent = document.body) => {
    const e = document.createElement("span");
    e.style.cssText = `position:absolute;visibility:hidden;${css}`;
    e.textContent = "x";
    parent.append(e);
    const { width, height } = e.getBoundingClientRect();
    e.remove();
    return {
      height,
      width,
    };
  };

  const blanks = [
    ...document.querySelectorAll("[data-blank]"),
  ];
  for (const e of blanks) e.style.opacity = 1;

  const PICTURE = allowed.pictures.map(({ at }) => at).join();
  const inline = (e) => style(e).display.startsWith("inline");
  const labelOf = (e) => {
    if (e.matches("table"))
      return `table ${clean(e.rows[0].cells[0].textContent)}`;
    if (e.matches("pre")) return `command ${clean(e.textContent)}`;
    if (e.matches(".ring, .tick")) return clean(e.closest("label").textContent);
    if (e.matches("input")) return `field ${clean(e.labels[0].textContent)}`;
    return clean(e.textContent);
  };
  const place = (top, right, bottom, left) => ({
    b: bottom + scrollY,
    l: left + scrollX,
    r: right + scrollX,
    t: top + scrollY,
  });
  const leaves = [];
  const pictures = [
    ...document.querySelectorAll(PICTURE),
  ]
    .filter(visible)
    .map((e) => {
      const q = e.getBoundingClientRect();
      return place(q.top, q.right, q.bottom, q.left);
    });
  const take = (e, text, rect) =>
    leaves.push({
      ink: rect,
      ...rect,
      blank: Boolean(e.closest("[data-blank]")),
      e,
      layer: e.closest("[data-cover]"),
      name: labelOf(e),
      text,
    });
  for (const e of document.querySelectorAll(DRAWN)) {
    if (!visible(e) || e.parentElement.closest(DRAWN)) continue;
    if (e.closest(PICTURE)) continue;
    const q = e.getBoundingClientRect();
    take(e, false, place(q.top, q.right, q.bottom, q.left));
  }
  const cells = [];
  const seen = new Set();
  const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  while (walker.nextNode()) {
    let e = walker.currentNode.parentElement;
    if (!clean(walker.currentNode.data) || e.matches("script, style")) continue;
    if (!visible(e) || e.closest(PICTURE)) continue;
    const table = e.closest("table");
    if (e.closest(DRAWN) && !table) continue;
    while (inline(e)) e = e.parentElement;
    if (seen.has(e)) continue;
    seen.add(e);
    const range = document.createRange();
    const rects = [
      ...e.childNodes,
    ]
      .filter((n) => n.nodeType === 3 || (n.nodeType === 1 && inline(n)))
      .flatMap((n) => {
        range.selectNodeContents(n);
        return [
          ...range.getClientRects(),
        ];
      })
      .filter((q) => q.width > 1);
    if (!rects.length) continue;
    const c = style(e);
    const q = e.getBoundingClientRect();
    const letters = c.textBoxTrim !== "none";
    const whole =
      [
        ...e.children,
      ].every(
        (k) =>
          inline(k) ||
          style(k).position === "absolute" ||
          k.matches(".opt > *"),
      ) &&
      (style(e, "::before").content === "none" ||
        style(e, "::before").position === "absolute");
    const lh = number(c.lineHeight);
    const middle = rects.map((k) => (k.top + k.bottom) / 2);
    const rect = {
      ...place(
        whole
          ? q.top + number(c.paddingTop) + number(c.borderTopWidth)
          : Math.min(...middle) - lh / 2,
        Math.max(...rects.map((k) => k.right)),
        whole
          ? q.bottom - number(c.paddingBottom) - number(c.borderBottomWidth)
          : Math.max(...middle) + lh / 2,
        Math.min(...rects.map((k) => k.left)),
      ),
      ink: letters
        ? undefined
        : place(
            Math.min(...rects.map((k) => k.top)),
            Math.max(...rects.map((k) => k.right)),
            Math.max(...rects.map((k) => k.bottom)),
            Math.min(...rects.map((k) => k.left)),
          ),
      letters,
      rows: new Set(middle.map((v) => Math.round((v - middle[0]) / lh))).size,
    };
    if (table)
      cells.push({
        ...rect,
        e,
        layer: e.closest("[data-cover]"),
        name: clean(e.textContent),
      });
    else take(e, true, rect);
  }
  leaves.sort((a, b) =>
    a.e.compareDocumentPosition(b.e) & Node.DOCUMENT_POSITION_FOLLOWING
      ? -1
      : 1,
  );

  const edges = [];
  const rules = [];
  const frames = [];
  const shadows = [];
  const every = [
    ...document.querySelectorAll("body *"),
  ].filter((e) => visible(e) && !e.closest("svg") && !e.closest(PICTURE));
  const inside = (kind, e) => allowed[kind].some(({ at }) => e.matches(at));
  const CONTROL = [
    "button,input,select,textarea,.ring,.tick,[data-cover],.node",
    ...allowed.controls.map(({ at }) => at),
  ].join();
  for (const e of every) {
    const c = style(e);
    const q = e.getBoundingClientRect();
    const sides = [
      "Top",
      "Right",
      "Bottom",
      "Left",
    ].map(
      (s) =>
        number(c[`border${s}Width`]) > 0 &&
        c[`border${s}Style`] !== "none" &&
        !/^rgba.*, 0\)$/.test(c[`border${s}Color`]),
    );
    const box = place(q.top, q.right, q.bottom, q.left);
    const layer = e.closest("[data-cover]");
    const control = e.matches(CONTROL);
    if (sides[0])
      edges.push({
        control,
        from: box.l,
        high: box.t,
        layer,
        low: box.t + number(c.borderTopWidth),
        to: box.r,
      });
    if (sides[2])
      edges.push({
        control,
        from: box.l,
        high: box.b - number(c.borderBottomWidth),
        layer,
        low: box.b,
        to: box.r,
      });
    if (
      c.boxShadow !== "none" ||
      c.filter !== "none" ||
      c.textShadow !== "none"
    )
      shadows.push(describe(e));
    if (e.matches(CONTROL)) continue;
    if (sides.some(Boolean) && !inside("lines", e)) rules.push(describe(e));
    const ground = (at) => {
      for (let p = at; p; p = p.parentElement)
        if (!/^rgba.*, 0\)$/.test(style(p).backgroundColor))
          return style(p).backgroundColor;
      return null;
    };
    if (
      sides.every(Boolean) ||
      (ground(e) !== ground(e.parentElement) &&
        !e.matches(".run:has(> input:is(:checked, :hover)), .run:hover"))
    )
      frames.push(describe(e));
  }

  const between = (a, b) => {
    const span = (a0, a1, b0, b1) => {
      if (b0 > a1)
        return [
          a1,
          b0,
        ];
      if (a0 > b1)
        return [
          b1,
          a0,
        ];
      const m = (Math.max(a0, b0) + Math.min(a1, b1)) / 2;
      return [
        m,
        m,
      ];
    };
    const [x0, x1] = span(a.l, a.r, b.l, b.r);
    const [y0, y1] = span(a.t, a.b, b.t, b.b);
    const parted = edges.find(
      (s) =>
        s.layer === a.layer &&
        !s.control &&
        y1 > y0 &&
        s.high >= y0 - 0.6 &&
        s.low <= y1 + 0.6 &&
        x0 >= s.from - 1 &&
        x1 <= s.to + 1,
    );
    return {
      d: Math.max(x1 - x0, y1 - y0),
      down:
        !a.letters &&
        !b.letters &&
        (y1 > y0 || Math.min(Math.abs(b.t - a.b), Math.abs(a.t - b.b)) < 1) &&
        (Math.abs(a.l - b.l) < 2 ||
          Math.abs(a.r - b.r) < 2 ||
          Math.min(a.r, b.r) - Math.max(a.l, b.l) > 8)
          ? parted
            ? [
                parted.high - y0,
                y1 - parted.low,
              ]
            : [
                y1 - y0,
              ]
          : [],
      parted: Boolean(parted),
    };
  };

  const missing = [];
  const unlisted = [];
  const cut = [];
  const open = new Set(leaves.map((l) => l.layer?.dataset.cover ?? "page"));
  let at = 0;
  const onPage = {};
  for (const layer of open)
    onPage[layer] = leaves.filter(
      (l) => (l.layer?.dataset.cover ?? "page") === layer,
    );
  const read = (entry, layer, depth) => {
    if (typeof entry === "string") {
      const all = onPage[layer];
      let i = at;
      while (i < all.length && !all[i].name.startsWith(entry)) i++;
      if (i === all.length) {
        missing.push(entry);
        return {
          found: [],
          gone: true,
        };
      }
      for (const l of all.slice(at, i)) unlisted.push(l.name.slice(0, 40));
      const found = [
        all[i],
      ];
      at = i + 1;
      while (
        all[at]?.name === all[i].name &&
        all[at].e.closest("li, label") === all[i].e.closest("li, label") &&
        (all[at].e.matches(".ring, .tick") || all[i].e.matches(".ring, .tick"))
      )
        found.push(all[at++]);
      return {
        depth,
        found,
        kids: [],
        name: entry,
      };
    }
    const kids = entry.holds.map((held) => read(held, layer, depth + 1));
    const own = kids.filter((kid, i) => typeof entry.holds[i] === "string");
    const lost = own.filter((kid) => kid.found[0]?.blank).length;
    if (lost && lost < own.length) cut.push(entry.name);
    const first = kids[0].found?.[0];
    if (typeof entry.holds[0] === "string" && first?.e.matches(NAMES))
      for (const [i, kid] of kids.entries())
        if (i) kid.title = first;
        else kid.isTitle = true;
    return {
      by: entry.by,
      depth,
      found: kids.flatMap((kid) => kid.found),
      kids: kids.filter((kid) => kid.found.length),
      name: entry.name,
      stays: entry.stays,
    };
  };
  const tops = [];
  for (const layer of open) {
    at = 0;
    for (const entry of list.filter((g) => (g.layer ?? "page") === layer))
      tops.push(read(entry, layer, 1));
    for (const l of onPage[layer].slice(at)) unlisted.push(l.name.slice(0, 40));
  }

  const trace = (node, path) => {
    const mine = [
      ...path,
      node,
    ];
    for (const l of node.found) l.path = mine;
    for (const kid of node.kids ?? []) trace(kid, mine);
  };
  for (const node of tops) trace(node, []);
  const erased = tops
    .flatMap(function deep(node) {
      return [
        node,
        ...(node.kids ?? []).flatMap(deep),
      ];
    })
    .filter(
      ({ found, stays }) =>
        stays && open.has(stays) && found.some(({ blank }) => blank),
    )
    .map(({ name }) => name);

  const unblank = (node) => {
    node.found = node.found.filter((l) => !l.blank);
    node.kids = (node.kids ?? []).filter((kid) => unblank(kid).found.length);
    return node;
  };
  for (const node of tops) unblank(node);
  const drawn = leaves.filter((l) => !l.blank);

  const root = document.querySelector(".page, .sheet, .slide, .cover");
  const length = (name) => {
    const value = style(root).getPropertyValue(`--${name}`).trim();
    return value ? probe(`width:${value}`, root).width : Number.NaN;
  };
  const known = {
    active: length("edge-active"),
    gap: length("edge-gap"),
    group: length("space-group"),
    icon: number(style(root).getPropertyValue("--icon-gap")),
    margin: length("page-margin"),
    measure: length("page-measure"),
    names: length("page-names"),
    next: length("space-next"),
    part: length("space-part"),
    rest: length("edge-rest"),
    target: length("target-least"),
    within: length("space-within"),
  };
  const near = {
    ...known,
    none: 0,
  };
  const kindOf = (l) => relations.kinds.find(({ at }) => l.e.matches(at)).kind;
  const steps = [];
  const placed = !document.querySelector(".slide, .cover");
  const ask = (upper, lower, gap, above, below) => {
    if (!placed) return false;
    const one = upper.path ?? [];
    const two = lower.path ?? [];
    const at = two.findIndex((node, i) => node !== one[i]);
    const inItem =
      upper.e.closest("li, .flow li") &&
      upper.e.closest("li") === lower.e.closest("li");
    const levels = [
      "any",
      at === 0 ? "page" : "inside",
      inItem ? "item" : "",
      two[at]?.name.startsWith("case") || lower.e.closest(".cases, .edges")
        ? "cases"
        : "",
    ];
    const rule = relations.steps.find(
      (r) =>
        levels.includes(r.level) &&
        (r.above.includes("*") || r.above.includes(above)) &&
        (r.below.includes("*") || r.below.includes(below)),
    );
    const step = (above !== "edge" && two[at]?.by) || rule?.step;
    const where = `${above} ${upper.name.slice(0, 18)} / ${below} ${lower.name.slice(0, 18)}`;
    if (!step) steps.push(`no distance is written for ${where}`);
    else if (Math.abs(near[step] - gap) > 0.5)
      steps.push(
        `${half(gap)} where space.${step} gives ${half(near[step])}: ${where}`,
      );
    return step === "none" && gap < 0.5;
  };
  const gaps = new Map();
  const widest = (units) => {
    const tree = [
      units[0],
    ];
    const rest = units.slice(1);
    let most = 0;
    while (rest.length) {
      let best = null;
      for (const [i, unit] of rest.entries())
        for (const other of tree)
          for (const a of other)
            for (const b of unit) {
              const g = between(a, b);
              if (!best || g.d < best.g.d)
                best = {
                  a,
                  b,
                  g,
                  i,
                };
            }
      if (!best.g.parted) most = Math.max(most, best.g.d);
      const { a, b } = best;
      const hidden = [
        ...leaves.filter((l) => l.blank && l.layer === a.layer),
        ...pictures,
      ].some((l) => l.t >= a.t && l.b <= b.b);
      const [upper, lower] =
        a.t <= b.t
          ? [
              a,
              b,
            ]
          : [
              b,
              a,
            ];
      const touch =
        !hidden &&
        best.g.down.length === 1 &&
        ask(upper, lower, best.g.down[0], kindOf(upper), kindOf(lower));
      if (!hidden && best.g.down.length === 2) {
        ask(upper, lower, best.g.down[0], kindOf(upper), "edge");
        ask(upper, lower, best.g.down[1], "edge", kindOf(lower));
      }
      for (const gap of hidden || touch ? [] : best.g.down) {
        const k = half(gap);
        if (!gaps.has(k)) gaps.set(k, []);
        gaps
          .get(k)
          .push(`${best.a.name.slice(0, 18)} / ${best.b.name.slice(0, 18)}`);
      }
      tree.push(rest.splice(best.i, 1)[0]);
    }
    return most;
  };
  const groups = [];
  let depth = 0;
  const backwards = [];
  const boxOf = (found) => ({
    b: Math.max(...found.map((l) => l.b)),
    l: Math.min(...found.map((l) => l.l)),
    r: Math.max(...found.map((l) => l.r)),
    t: Math.min(...found.map((l) => l.t)),
  });
  const follow = (units) => {
    for (const [i, unit] of units.slice(1).entries()) {
      if (units[i][0].e.contains(unit[0].e)) continue;
      const a = boxOf(units[i]);
      const b = boxOf(unit);
      const above =
        b.b <= a.t + 1 && Math.min(a.r, b.r) - Math.max(a.l, b.l) > 8;
      const before =
        b.r <= a.l + 1 && Math.min(a.b, b.b) - Math.max(a.t, b.t) > 8;
      if (above || before)
        backwards.push(
          `${unit[0].name.slice(0, 22)} is seen before ${units[i][0].name.slice(0, 22)}`,
        );
    }
  };
  const walk = (node) => {
    if (!node.found.length) return;
    const isGroup =
      node.kids.length || (node.found.length > 1 && !node.isTitle);
    if (isGroup) {
      if (node.kids.length) depth = Math.max(depth, node.depth);
      const units = node.kids.length
        ? node.kids.map((kid) => kid.found)
        : node.found.map((l) => [
            l,
          ]);
      follow(units);
      let near = null;
      for (const other of drawn) {
        if (node.found.includes(other) || other === node.title) continue;
        for (const mine of node.found) {
          if (other.layer !== mine.layer) continue;
          const g = between(mine, other);
          if (!g.parted && (!near || g.d < near.d))
            near = {
              d: g.d,
              name: other.name.slice(0, 24),
            };
        }
      }
      groups.push({
        inner: half(widest(units)),
        name: node.name,
        near: near?.name,
        outer: near && half(near.d),
      });
    }
    for (const kid of node.kids) walk(kid);
  };
  for (const node of tops) walk(node);
  for (const layer of open) {
    const units = tops
      .map((node) => node.found)
      .filter(
        (f) => f.length && (f[0].layer?.dataset.cover ?? "page") === layer,
      );
    if (units.length > 1) {
      widest(units);
      follow(units);
    }
  }

  const singleOf = (e) => {
    const c = style(e);
    return (
      number(c.fontSize) * faces[c.fontFamily.split(",")[0].replace(/"/g, "")]
    );
  };
  const apart = [];
  const follows = (texts) => {
    for (const a of texts) {
      let next = null;
      for (const b of texts) {
        if (a === b || a.layer !== b.layer) continue;
        if (Math.min(a.r, b.r) - Math.max(a.l, b.l) < 8 || b.t < a.b - 1)
          continue;
        if (!next || b.t < next.t) next = b;
      }
      if (!next || a.e.matches(NAMES) || next.e.matches(NAMES)) continue;
      const lh = number(style(a.e).lineHeight);
      if (Math.max(a.rows, next.rows) < 2) continue;
      const step = next.t - (a.b - lh);
      const least = 2.5 * singleOf(a.e);
      if (step < least - 0.5)
        apart.push(
          `${half(step)} of ${half(least)}: ${a.name.slice(0, 22)} / ${next.name.slice(0, 22)}`,
        );
    }
  };
  follows(drawn.filter((l) => l.text));
  follows(cells);

  const over = [];
  for (const [i, a] of drawn.entries())
    for (const b of drawn.slice(i + 1)) {
      if (a.layer !== b.layer || a.e.contains(b.e) || b.e.contains(a.e))
        continue;
      const p = a.ink ?? a;
      const q = b.ink ?? b;
      if (
        Math.min(p.r, q.r) - Math.max(p.l, q.l) > 1 &&
        Math.min(p.b, q.b) - Math.max(p.t, q.t) > 1
      )
        over.push(`${a.name.slice(0, 22)} / ${b.name.slice(0, 22)}`);
    }

  const lost = [];
  const long = [];
  const faults = [];
  const pale = [];
  const scale = number(style(document.documentElement).fontSize) / 16;
  const hex = (value) => {
    pen.fillStyle = "#000";
    pen.fillStyle = value;
    return pen.fillStyle;
  };
  const pen = document.createElement("canvas").getContext("2d");
  const { context, theme } = document.documentElement.dataset;
  const forced = matchMedia("(forced-colors: active)").matches;
  const inkOf = paints[context === "brand" ? "brand" : (theme ?? "light")];
  const behind = document.querySelector(":modal");
  const rolesOf = (value) =>
    Object.keys(inkOf).filter((role) => inkOf[role] === hex(value));
  const groundOf = (e) => {
    for (let p = e; p; p = p.parentElement)
      if (!/^rgba.*, 0\)$/.test(style(p).backgroundColor))
        return style(p).backgroundColor;
    return "rgb(255, 255, 255)";
  };
  const sets = styles[root.className.split(" ")[0]];
  const speaking = [
    ...document.querySelectorAll("body *"),
  ].filter(
    (e) =>
      visible(e) &&
      !e.closest(`${PICTURE}, svg, script, style, [data-blank]`) &&
      (e.matches(".in") ||
        [
          ...e.childNodes,
        ].some((n) => n.nodeType === 3 && clean(n.data))),
  );
  for (const e of speaking) {
    const c = style(e);
    let block = e;
    while (inline(block) && !block.matches(".btn, .in"))
      block = block.parentElement;
    const said = clean(e.value ?? e.textContent).slice(0, 26);
    const family = c.fontFamily.split(",")[0].replace(/"/g, "");
    const size = number(c.fontSize) / (sets.unit === "rem" ? scale : 1);
    const weight = Number(c.fontWeight);
    const same = sets.faces.filter(
      (f) => f.family === family && f.weight === weight,
    );
    const claims = Number(e.className.match?.(/claim-(\d)/)?.[1] ?? Number.NaN);
    const body = style(e.parentElement);
    const fits = [
      ...[
        1,
        claims - 1,
      ].map(
        (lines) =>
          (lines * number(body.lineHeight) + 0.7275 * number(body.fontSize)) /
          0.7,
      ),
      (root.clientWidth - 2 * known.margin) / 4.9,
    ].map((fit) => fit / (sets.unit === "rem" ? scale : 1));
    const mine = same.filter((f) => Math.abs(f.size - size) < 0.05);
    if (
      !mine.length &&
      !(
        e.matches(".claim") &&
        fits.some((fit) => Math.abs(fit - size) < 0.1) &&
        same.some((f) => f.size > size)
      )
    )
      faults.push(`${family} ${weight} at ${half(size)}: ${said}`);
    else if (block === e && mine.length) {
      const line = number(c.lineHeight) / (sets.unit === "rem" ? scale : 1);
      if (!mine.some((f) => Math.abs(f.line - line) < 0.05))
        faults.push(`a line of ${half(line)} at ${half(size)}: ${said}`);
    }
    if (!forced) {
      const inks = rolesOf(c.color);
      const grounds = rolesOf(groundOf(e));
      const off =
        e.closest(":disabled, .off, .far") !== null ||
        (behind !== null && !behind.contains(e));
      const rule = pairs.find(
        (p) =>
          p.text &&
          inks.includes(p.ink) &&
          grounds.includes(p.ground) &&
          weight >= p.weight &&
          size >= Math.min(p.size, sets.least) &&
          (p.ink !== "text-disabled" || off),
      );
      if (!rule)
        pale.push(
          `${inks.join(" or ") || c.color} on ${grounds.join(" or ")}, ${weight} at ${half(size)}: ${said}`,
        );
    }
    const range = document.createRange();
    range.selectNodeContents(e);
    const lines = [
      ...range.getClientRects(),
    ].filter((q) => q.width > 1);
    if (!lines.length) continue;
    const top = Math.min(...lines.map((q) => q.top));
    const low = Math.max(...lines.map((q) => q.bottom));
    for (let p = e; p && p !== document.body; p = p.parentElement) {
      if (
        ![
          "hidden",
          "clip",
        ].includes(style(p).overflowY)
      )
        continue;
      const q = p.getBoundingClientRect();
      if (low > q.bottom + 1 || top < q.top - 1) lost.push(said);
    }
  }
  if (known.measure)
    for (const l of drawn)
      if (
        l.text &&
        [
          "text",
          "item",
          "voice",
          "proof",
          "error",
          "why",
        ].includes(kindOf(l)) &&
        l.r - l.l > known.measure + 1
      )
        long.push(
          `${half(l.r - l.l)} of ${half(known.measure)}: ${l.name.slice(0, 26)}`,
        );

  const margins = [];
  if (root.matches(".page")) {
    const q = root.getBoundingClientRect();
    for (const l of drawn)
      if (
        !l.layer &&
        (l.l < q.left + known.margin - 1 || l.r > q.right - known.margin + 1)
      )
        margins.push(
          `${l.name.slice(0, 24)}: ${half(Math.min(l.l - q.left, q.right - l.r))} from the edge of the window`,
        );
  }

  const covered = [];
  const reach = {
    dialog: known.next - 1,
    menu: known.within - 1,
  };
  for (const cover of document.querySelectorAll("[data-cover]")) {
    if (!cover.matches(":popover-open, :modal")) continue;
    const kind = cover.dataset.cover;
    const q = cover.getBoundingClientRect();
    const row = document
      .querySelector(`[data-opens="${kind}"]`)
      .getBoundingClientRect();
    const away = kind === "menu" && (row.top < 0 || row.bottom > innerHeight);
    if (kind === "menu" && away !== Boolean(globalThis.GIVEN.away))
      covered.push(
        `the row of the menu is ${away ? "out of" : "in"} the window`,
      );
    if (
      !away &&
      (q.top < -0.5 ||
        q.left < -0.5 ||
        q.bottom > innerHeight + 0.5 ||
        q.right > innerWidth + 0.5)
    )
      covered.push(
        `the ${kind} leaves the window: ${[
          q.left,
          q.top,
          q.right,
          q.bottom,
        ].map(Math.round)}`,
      );
    const box = place(q.top, q.right, q.bottom, q.left);
    for (const l of drawn)
      if (
        !l.layer &&
        Math.max(l.l - box.r, box.l - l.r, l.t - box.b, box.t - l.b) <
          reach[kind]
      )
        covered.push(`the ${kind} stands on ${l.name.slice(0, 24)}`);
    const at = document.activeElement;
    const f = at.getBoundingClientRect();
    if (
      !away &&
      cover.contains(at) &&
      at !== cover &&
      (f.top < Math.max(q.top, 0) - 0.5 ||
        f.bottom > Math.min(q.bottom, innerHeight) + 0.5)
    )
      covered.push(`the focus is out of sight: ${clean(at.textContent)}`);
  }
  for (const name of erased) covered.push(`what stays is blank: ${name}`);

  const answers = [];
  for (const e of document.querySelectorAll(".btn, .in, .ring, .tick")) {
    if (!visible(e) || e.closest(`${PICTURE}, [data-blank], .far`)) continue;
    const off =
      e.matches(":disabled, .none") ||
      (behind !== null && !behind.contains(e) && !e.matches(".ring:checked"));
    const chosen =
      e.matches(":checked") || e.matches(".run:has(> input:checked) > .ring");
    const dashed = style(e).borderTopStyle === "dashed";
    if (dashed !== off && !(chosen && !dashed))
      answers.push(
        `${off ? "does not answer and looks live" : "answers and looks off"}: ${clean(e.textContent || e.closest("label, li")?.textContent || labelOf(e)).slice(0, 24)}`,
      );
  }

  const targets = [];
  const areas = [];
  for (const e of document.querySelectorAll(
    "a[href],button,input,select,textarea,label",
  )) {
    if (!e.checkVisibility() || e.closest("[data-blank]")) continue;
    if (e.matches("input") && e.closest("label")) continue;
    if (e.matches("label") && !e.querySelector("input")) continue;
    if (
      e.matches("a") &&
      [
        ...(e.closest("p, td, li > span")?.childNodes ?? []),
      ].some((n) => n.nodeType === 3 && clean(n.data))
    )
      continue;
    const q = e.getBoundingClientRect();
    const more = style(e, "::before");
    const wider = more.content !== "none" && more.position === "absolute";
    const w = Math.max(q.width, wider ? number(more.width) : 0);
    const h = Math.max(q.height, wider ? number(more.height) : 0);
    const name = clean(e.textContent || e.ariaLabel || labelOf(e)).slice(0, 24);
    const x = (q.left + q.right) / 2;
    const y = (q.top + q.bottom) / 2;
    if (w < 43.5 || h < 43.5)
      targets.push(`"${name}" ${Math.round(w)} by ${Math.round(h)}`);
    areas.push({
      b: y + h / 2,
      e,
      l: x - w / 2,
      layer: e.closest("[data-cover]"),
      name,
      r: x + w / 2,
      t: y - h / 2,
    });
  }
  for (const [i, a] of areas.entries())
    for (const b of areas.slice(i + 1))
      if (
        a.layer === b.layer &&
        !a.e.contains(b.e) &&
        !b.e.contains(a.e) &&
        !(a.e.matches(".run > input") && a.e.parentElement.contains(b.e)) &&
        Math.min(a.r, b.r) - Math.max(a.l, b.l) > 0.6 &&
        Math.min(a.b, b.b) - Math.max(a.t, b.t) > 0.6
      )
        targets.push(`"${a.name}" over "${b.name}"`);

  const formulas = allowed.values.map(({ at: where, value }) => ({
    value:
      value === "any" || value === "auto"
        ? value
        : new Function(
            ...Object.keys(known),
            "lh",
            "em",
            "ch",
            "lineOf",
            "capOf",
            `return ${value}`,
          ),
    where,
  }));
  const declared = [];
  const moved = [];
  const inks = [];
  const palette = new Set(Object.values(inkOf));
  for (const e of every) {
    const c = style(e);
    const em = number(c.fontSize);
    const lh = number(c.lineHeight);
    const mine = formulas.filter(({ where }) => e.matches(where));
    const free = mine.some(({ value }) => value === "any");
    const beside = e.matches(".claim") ? style(e.parentElement) : c;
    const values = mine
      .filter(({ value }) => typeof value === "function")
      .map(({ value }) =>
        value(
          ...Object.values(known),
          lh,
          em,
          em * 0.6,
          number(beside.lineHeight),
          number(beside.fontSize) * 0.7275,
        ),
      );
    for (const key of [
      "marginTop",
      "marginBottom",
      "marginLeft",
      "marginRight",
      "paddingTop",
      "paddingBottom",
      "paddingLeft",
      "paddingRight",
      "rowGap",
      "columnGap",
    ]) {
      const v = number(c[key]);
      if (
        !free &&
        !values.some((known) => Math.abs(known - v) < 0.6) &&
        !(
          key.startsWith("margin") && mine.some(({ value }) => value === "auto")
        )
      )
        declared.push(`${describe(e)} ${key} ${half(v)}`);
    }
    for (const side of [
      "Top",
      "Right",
      "Bottom",
      "Left",
    ]) {
      const w = number(c[`border${side}Width`]);
      if (
        !e.matches(".ring, .node, .tick") &&
        w > 0 &&
        ![
          known.rest,
          known.active,
          ...(c[`border${side}Style`] === "double"
            ? [
                2 * known.active + known.gap,
              ]
            : []),
        ].includes(w)
      )
        declared.push(`${describe(e)} edge ${w}`);
    }
    if (
      (c.transform !== "none" ||
        c.translate !== "none" ||
        (c.position !== "static" &&
          [
            c.top,
            c.left,
            c.right,
            c.bottom,
          ].some((v) => v !== "auto" && number(v) !== 0))) &&
      !e.matches("[data-cover]") &&
      !inside("moved", e)
    )
      moved.push(describe(e));
    if (forced) continue;
    for (const [key, on] of [
      [
        "color",
        clean(e.textContent),
      ],
      [
        "backgroundColor",
        true,
      ],
      [
        "borderTopColor",
        number(c.borderTopWidth),
      ],
      [
        "borderLeftColor",
        number(c.borderLeftWidth),
      ],
      [
        "borderBottomColor",
        number(c.borderBottomWidth),
      ],
      [
        "outlineColor",
        c.outlineStyle !== "none",
      ],
    ])
      if (on && !/^rgba.*, 0\)$/.test(c[key]) && !palette.has(hex(c[key])))
        inks.push(`${describe(e)} ${key} ${c[key]}`);
  }

  const bare = every
    .filter(
      (e) =>
        e.matches(".btn, .in, .ring, .tick, [data-cover]") &&
        (!number(style(e).borderTopWidth) ||
          style(e).borderTopStyle === "none" ||
          /^rgba.*, 0\)$/.test(style(e).borderTopColor)),
    )
    .map(describe);
  const round = every
    .filter(
      (e) =>
        style(e).borderTopLeftRadius !== "0px" && !e.matches(".node, .ring"),
    )
    .map(describe);
  const overflow = every
    .filter(
      (e) =>
        e.scrollWidth > e.clientWidth + 1 &&
        e.clientWidth > 1 &&
        !inline(e) &&
        !inside("overflow", e),
    )
    .map((e) => `${describe(e)} ${e.scrollWidth} in ${e.clientWidth}`);
  const last = root.matches(".sheet")
    ? half(
        root.getBoundingClientRect().bottom +
          scrollY -
          known.margin -
          Math.max(...leaves.map((l) => l.b)),
      )
    : null;
  const small = document.body.classList.contains("frame")
    ? document.body.clientWidth <
      probe(`width:${style(root).getPropertyValue("--window-seam")}`, root)
        .width
    : false;
  const seam =
    root.matches(".page") && !small
      ? [
          ...new Set(
            [
              ...document.querySelectorAll(
                ".claim, .part > h2, .work > h2, .run > h2, .run > .head, .words tr > :first-child",
              ),
            ]
              .filter((e) => visible(e) && !inside("names", e))
              .filter((e) => !e.closest(PICTURE))
              .map((e) => Math.round(e.getBoundingClientRect().right)),
          ),
        ]
      : [];
  const bar = [
    ...document.querySelectorAll(".top a"),
  ].map((e) =>
    half(
      e.getBoundingClientRect().left -
        root.getBoundingClientRect().left -
        known.margin,
    ),
  );
  for (const e of blanks) e.style.opacity = "";
  const unique = (values) => [
    ...new Set(values),
  ];
  return JSON.stringify({
    answers: unique(answers),
    apart: unique(apart),
    backwards: unique(backwards),
    bar,
    bare: unique(bare),
    covered: unique(covered),
    cut: unique(cut),
    declared: unique(declared),
    depth,
    faults: unique(faults),
    frames: unique(frames),
    gaps: [
      ...gaps,
    ]
      .sort((a, b) => a[0] - b[0])
      .map(([gap, where]) => ({
        gap,
        where: unique(where),
      })),
    groups,
    inks: unique(inks),
    leftOnSheet: last,
    long: unique(long),
    lost: unique(lost),
    margins: unique(margins),
    missing: unique(missing),
    moved: unique(moved),
    over: unique(over),
    overflow: unique(overflow),
    pale: unique(pale),
    round: unique(round),
    rules: unique(rules),
    seam,
    set: [
      known.within,
      known.next,
      known.group,
      known.part,
    ],
    shadows: unique(shadows),
    steps: unique(steps),
    targets: unique(targets),
    unlisted: unique(unlisted),
    wide:
      document.documentElement.scrollWidth -
      document.documentElement.clientWidth,
  });
})();
