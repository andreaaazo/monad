// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
globalThis.armorerMeasure = (() => {
  const CONTROL = [
    "button",
    "input:not([type=hidden])",
    "select",
    "textarea",
    "a[href]",
    "summary",
    "[role=button]",
    "[role=menuitem]",
    "[role=menuitemradio]",
    "[role=menuitemcheckbox]",
    "[role=tab]",
    "[role=option]",
    "[role=radio]",
    "[role=checkbox]",
    "[role=switch]",
    "[role=slider]",
    "[role=combobox]",
    "[role=textbox]",
    "[role=row][aria-selected]",
  ].join(",");
  const GAP = 60;
  const REACH = 400;
  const PLAIN = {
    a: "link",
    select: "select",
    summary: "summary",
    textarea: "field",
  };
  const unseen = (e) => {
    const { height, width } = e.getBoundingClientRect();
    return getComputedStyle(e).opacity === "0" || width < 4 || height < 4;
  };
  const rootOf = (e) =>
    e.closest("[data-control]") ??
    e.closest("label") ??
    (unseen(e) ? e.parentElement : e);
  const edgeOf = (e) => (unseen(e) ? rootOf(e) : e);
  const kindOf = (e) => {
    const role = e.getAttribute("role");
    if (role) return role === "textbox" ? "field" : role;
    const tag = e.localName;
    if (tag === "input")
      return (
        {
          button: "button",
          checkbox: "checkbox",
          radio: "radio",
          range: "slider",
          submit: "button",
        }[e.type] ?? "field"
      );
    return PLAIN[tag] ?? tag;
  };
  const stays = (e) => {
    const root = rootOf(e);
    const says = (name, value = "true") =>
      [
        e,
        root,
      ].some((x) => x.getAttribute(name) === value);
    const out = [];
    if (
      e.matches(":checked:not(option)") ||
      says("aria-checked") ||
      says("aria-selected") ||
      says("aria-pressed") ||
      (e.hasAttribute("aria-current") && !says("aria-current", "false"))
    )
      out.push("selected");
    if (says("aria-expanded")) out.push("expanded");
    if (says("aria-invalid")) out.push("error");
    if (e.readOnly === true && e.hasAttribute("readonly")) out.push("readonly");
    if (says("aria-readonly") && !out.includes("readonly"))
      out.push("readonly");
    if (e.matches(":disabled") || says("aria-disabled")) out.push("disabled");
    if (says("aria-busy")) out.push("busy");
    return out;
  };
  const box = (e) => {
    const { height, width, x, y } = e.getBoundingClientRect();
    return {
      h: height,
      w: width,
      x,
      y,
    };
  };
  const kept = (e) =>
    !e.closest("[data-force]") && !rootOf(e).querySelector("[data-force]");
  const live = () =>
    [
      ...document.querySelectorAll(CONTROL),
    ].filter(
      (e) =>
        rootOf(e).checkVisibility({
          visibilityProperty: true,
        }) &&
        box(rootOf(e)).w > 0 &&
        !e.closest("[inert]"),
    );
  const classOf = (e) =>
    [
      ...new Set([
        ...rootOf(e).classList,
        ...e.classList,
      ]),
    ]
      .sort()
      .join(".");
  const nameOf = (e) =>
    (
      e.getAttribute("aria-label") ||
      rootOf(e).textContent ||
      e.labels?.[0]?.textContent ||
      e.value ||
      ""
    )
      .trim()
      .replace(/\s+/g, " ")
      .slice(0, 48);
  let found = [];
  const discover = (scope) => {
    found = live().filter((e) => kept(e) && (!scope || e.closest(scope)));
    return found.map((e, index) => ({
      class: classOf(e),
      index,
      is: stays(e),
      kind: kindOf(e),
      name: nameOf(e),
    }));
  };
  const texts = (root) => {
    const out = [];
    const walk = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
    while (walk.nextNode()) {
      if (!walk.currentNode.data.trim()) continue;
      const range = document.createRange();
      range.selectNodeContents(walk.currentNode);
      const { x, y } = range.getBoundingClientRect();
      out.push([
        x,
        y,
      ]);
    }
    for (const e of [
      root,
      ...root.querySelectorAll("input, textarea, select"),
    ]) {
      if (
        !e.matches(
          "input:not([type=checkbox], [type=radio], [type=range]), textarea, select",
        ) ||
        unseen(e)
      )
        continue;
      const c = getComputedStyle(e);
      const { height, x, y } = e.getBoundingClientRect();
      const size = (name) => Number.parseFloat(c[name]);
      const top = y + size("borderTopWidth") + size("paddingTop");
      const bottom =
        y + height - size("borderBottomWidth") - size("paddingBottom");
      out.push([
        x + size("borderLeftWidth") + size("paddingLeft"),
        e.matches("textarea") ? top : (top + bottom) / 2,
      ]);
    }
    return out;
  };
  let still = new Map();
  let at = null;
  const bring = (index) => {
    at = found[index];
    rootOf(at).scrollIntoView({
      behavior: "instant",
      block: "center",
      inline: "center",
    });
    return true;
  };
  const keep = () => {
    still = new Map(
      [
        ...document.body.querySelectorAll("*"),
      ].map((e) => [
        e,
        e.getBoundingClientRect(),
      ]),
    );
  };
  const facts = () => {
    const root = rootOf(at);
    const edge = edgeOf(at);
    const c = getComputedStyle(edge);
    let moved = 0;
    let far = 0;
    for (const [e, was] of still) {
      if (root.contains(e) || e.contains(root) || !e.isConnected || !was.width)
        continue;
      const is = e.getBoundingClientRect();
      const by = Math.max(
        Math.abs(is.x - was.x),
        Math.abs(is.y - was.y),
        Math.abs(is.width - was.width),
        Math.abs(is.height - was.height),
      );
      if (by > 0.01) {
        moved += 1;
        far = Math.max(far, by);
      }
    }
    const spills = (x) =>
      !x.matches("input, textarea, select") &&
      getComputedStyle(x).overflowX !== "visible" &&
      (x.scrollWidth > x.clientWidth + 1 ||
        x.scrollHeight > x.clientHeight + 1);
    return {
      clipped: [
        root,
        ...root.querySelectorAll("*"),
      ]
        .filter((x) => box(x).w > 2 && spills(x))
        .map((x) => x.className || x.localName),
      edge: box(edge),
      matches: {
        active: at.matches(":active") || root.matches(":active"),
        focus: at.matches(":focus-visible"),
        focused: at.matches(":focus"),
        hover: root.matches(":hover"),
      },
      moved: {
        far,
        many: moved,
      },
      root: box(root),
      round: Number.parseFloat(c.borderTopLeftRadius) || 0,
      roundShare: c.borderTopLeftRadius.endsWith("%")
        ? Number.parseFloat(c.borderTopLeftRadius)
        : 0,
      scroll: {
        left: scrollX,
        top: scrollY,
      },
      style: {
        border: `${c.borderTopWidth} ${c.borderTopStyle}`,
        cursor: c.cursor,
        line: `${c.textDecorationLine} ${c.textDecorationThickness} ${c.textDecorationStyle}`,
        outline: `${c.outlineWidth} ${c.outlineStyle} ${c.outlineOffset}`,
      },
      texts: texts(root),
    };
  };
  const point = () => {
    const root = rootOf(at);
    const edge = edgeOf(at);
    const mine = (x, y) => {
      const e = document.elementFromPoint(x, y);
      return e && root.contains(e);
    };
    for (const e of [
      edge,
      root,
    ])
      for (const q of e.getClientRects()) {
        const x = q.x + q.width / 2;
        const y = q.y + q.height / 2;
        if (mine(x, y))
          return {
            x,
            y,
          };
      }
    return null;
  };
  const focus = () => {
    at.focus({
      preventScroll: true,
    });
    return document.activeElement === at;
  };
  const rest = () => {
    document.activeElement?.blur?.();
    return !found.some((e) => rootOf(e).matches(":hover"));
  };
  const running = () => {
    const all = document.getAnimations();
    const seen = all.map((a) => {
      const t = a.effect?.getComputedTiming() ?? {};
      return {
        delay: t.delay,
        endless: t.iterations === Number.POSITIVE_INFINITY,
        lasts: t.duration,
        what: a.transitionProperty ?? a.animationName ?? "script",
      };
    });
    for (const a of all)
      if (a.effect?.getComputedTiming().iterations !== Number.POSITIVE_INFINITY)
        a.finish();
    return seen;
  };
  const owner = (e) => {
    if (!e) return null;
    const own = e.closest(CONTROL);
    if (own) return own;
    return e.closest("label")?.control ?? null;
  };
  const inSentence = (e) => {
    if (
      kindOf(e) !== "link" ||
      !getComputedStyle(e).display.startsWith("inline")
    )
      return false;
    const words = [
      ...e.parentElement.childNodes,
    ]
      .filter((n) => n !== e)
      .map((n) => n.textContent)
      .join("");
    return /\p{L}/u.test(words);
  };
  const targets = () => {
    const out = [];
    for (const e of live()) {
      const edge = edgeOf(e);
      edge.scrollIntoView({
        behavior: "instant",
        block: "center",
        inline: "center",
      });
      const q = [
        ...edge.getClientRects(),
      ].find((r) => r.width && r.height);
      if (!q) continue;
      const cx = q.x + q.width / 2;
      const cy = q.y + q.height / 2;
      if (owner(document.elementFromPoint(cx, cy)) !== e) {
        out.push({
          class: classOf(e),
          covered: true,
          is: stays(e),
          kind: kindOf(e),
          name: nameOf(e),
        });
        continue;
      }
      const go = (dx, dy) => {
        let n = 0;
        while (
          n < REACH &&
          owner(
            document.elementFromPoint(cx + dx * (n + 0.5), cy + dy * (n + 0.5)),
          ) === e
        )
          n += 0.5;
        return n;
      };
      const [left, right, up, down] = [
        go(-1, 0),
        go(1, 0),
        go(0, -1),
        go(0, 1),
      ];
      const other = (dx, dy) => {
        const found = owner(document.elementFromPoint(cx + dx, cy + dy));
        return found && found !== e;
      };
      const gap = (dx, dy, from) => {
        for (let n = 0.5; n <= GAP; n += 0.5)
          if (other(dx * (from + n), dy * (from + n))) return n - 0.5;
        return null;
      };
      const gaps = [
        gap(-1, 0, left),
        gap(1, 0, right),
        gap(0, -1, up),
        gap(0, 1, down),
      ].filter((n) => n !== null);
      const middle = {
        x: cx + (right - left) / 2,
        y: cy + (down - up) / 2,
      };
      const crowded =
        Math.min(left + right, up + down) < 24 &&
        (Array.from(
          {
            length: 24,
          },
          (_, n) => (n * Math.PI) / 12,
        ).some((turn) =>
          other(
            middle.x - cx + 11.5 * Math.cos(turn),
            middle.y - cy + 11.5 * Math.sin(turn),
          ),
        ) ||
          live().some((o) => {
            if (o === e) return false;
            const { height, width, x, y } = edgeOf(o).getBoundingClientRect();
            const ox = x + width / 2;
            const oy = y + height / 2;
            return (
              Math.min(height, width) < 24 &&
              Math.hypot(ox - middle.x, oy - middle.y) < 24 &&
              owner(document.elementFromPoint(ox, oy)) === o
            );
          }));
      const cut = (side) =>
        side >= REACH ||
        cx - left <= 0.5 ||
        cx + right >= innerWidth - 0.5 ||
        cy - up <= 0.5 ||
        cy + down >= innerHeight - 0.5;
      out.push({
        class: classOf(e),
        crowded,
        cut: cut(Math.max(left, right, up, down)),
        drawn: {
          h: q.height,
          w: q.width,
        },
        hit: {
          h: up + down,
          w: left + right,
          x: cx - left + scrollX,
          y: cy - up + scrollY,
        },
        is: stays(e),
        kind: kindOf(e),
        name: nameOf(e),
        near: gaps.length ? Math.min(...gaps) : null,
        sentence: inSentence(e),
      });
    }
    return out;
  };
  const HIDE = `
    *, *::before, *::after { -webkit-text-fill-color: transparent !important; text-decoration-color: transparent !important; caret-color: transparent !important; text-shadow: none !important; }
    ::placeholder { color: transparent !important; }
    [data-armorer-sign] { visibility: hidden !important; }`;
  let bare = null;
  const words = (shown) => {
    if (!bare) {
      bare = document.createElement("style");
      bare.textContent = `*, *::before, *::after { -webkit-text-fill-color: transparent !important; text-shadow: none !important; } ::placeholder { color: transparent !important; } [data-armorer-sign] { visibility: hidden !important; }`;
      document.head.append(bare);
    }
    for (const e of [
      rootOf(at),
      ...rootOf(at).querySelectorAll("*"),
    ]) {
      if (shown) e.style.removeProperty("text-decoration-color");
      else
        e.style.setProperty(
          "text-decoration-color",
          getComputedStyle(e).textDecorationColor,
        );
    }
    bare.disabled = shown;
    for (const svg of rootOf(at).querySelectorAll("svg, img"))
      if (
        ![
          "checkbox",
          "radio",
          "switch",
        ].includes(kindOf(at))
      )
        svg.toggleAttribute("data-armorer-sign", !shown);
  };
  const hide = (selector) => {
    const style = document.createElement("style");
    style.id = "armorer-hide";
    style.textContent = selector
      ? `:is(${selector}), :is(${selector}) *, :is(${selector}) *::before, :is(${selector}) *::after { -webkit-text-fill-color: transparent !important; text-decoration-color: transparent !important; } :is(${selector}) [data-armorer-sign] { visibility: hidden !important; }`
      : HIDE;
    for (const svg of document.querySelectorAll("svg, img")) {
      const { height, width } = svg.getBoundingClientRect();
      if (Math.max(height, width) < 40) svg.dataset.armorerSign = "";
    }
    document.head.append(style);
  };
  const frames = () => {
    let sides = 0;
    let closed = 0;
    const clear = (color) => /^rgba\(.*, 0\)$/.test(color);
    for (const e of document.body.querySelectorAll("*")) {
      const q = e.getBoundingClientRect();
      if (
        !q.width ||
        !q.height ||
        q.bottom <= 0 ||
        q.top >= innerHeight ||
        q.right <= 0 ||
        q.left >= innerWidth ||
        !e.checkVisibility({
          opacityProperty: true,
          visibilityProperty: true,
        })
      )
        continue;
      const c = getComputedStyle(e);
      const drawn = [
        "Top",
        "Right",
        "Bottom",
        "Left",
      ].filter(
        (s) =>
          c[`border${s}Style`] !== "none" &&
          Number.parseFloat(c[`border${s}Width`]) > 0 &&
          !clear(c[`border${s}Color`]),
      ).length;
      sides += drawn;
      closed += drawn === 4 ? 1 : 0;
    }
    return {
      closed,
      controls: live().filter((e) => {
        const q = rootOf(e).getBoundingClientRect();
        return (
          q.bottom > 0 &&
          q.top < innerHeight &&
          q.right > 0 &&
          q.left < innerWidth
        );
      }).length,
      sides,
    };
  };
  const cover = (selector) => {
    const e = document.querySelector(selector);
    if (!e) return null;
    const c = getComputedStyle(e);
    const q = box(e);
    const seen = e.checkVisibility({
      opacityProperty: true,
      visibilityProperty: true,
    });
    return {
      ...q,
      border: `${c.borderTopWidth} ${c.borderTopStyle} ${c.borderTopColor}`,
      ground: c.backgroundColor,
      layer: e.dataset.layer ?? null,
      modal: e.matches(":modal"),
      radius: c.borderTopLeftRadius,
      seen: seen && q.w > 0,
      shadow: c.boxShadow,
      z: c.zIndex,
    };
  };
  const spot = (selector) => {
    const e = document.querySelector(selector);
    if (!e) return null;
    e.scrollIntoView({
      behavior: "instant",
      block: "nearest",
    });
    const q = box(e);
    return {
      x: q.x + q.w / 2,
      y: q.y + q.h / 2,
    };
  };
  const quiet = () => {
    const still = document.createElement("style");
    still.textContent = "* { caret-color: transparent !important; }";
    document.head.append(still);
    addEventListener(
      "click",
      (event) => {
        event.preventDefault();
        event.stopImmediatePropagation();
      },
      true,
    );
  };
  const inSight = (node, x, y) => {
    if (x < 0 || y < 0 || x > innerWidth || y > innerHeight) return false;
    for (let box = node.parentElement; box; box = box.parentElement) {
      if (box === document.documentElement || box === document.body) break;
      if (getComputedStyle(box).overflow !== "visible") {
        const { bottom, left, right, top } = box.getBoundingClientRect();
        if (x < left || x > right || y < top || y > bottom) return false;
      }
      if (box.matches(":modal, :popover-open")) break;
    }
    return true;
  };
  const reading = (selectors) => {
    const covers = selectors
      .map((selector) => document.querySelector(selector))
      .filter((cover) => cover?.getClientRects().length);
    const boxes = covers.map((cover) => cover.getBoundingClientRect());
    const walk = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
    let found = "";
    while (walk.nextNode()) {
      const node = walk.currentNode;
      const range = document.createRange();
      for (const { 0: word, index } of node.data.matchAll(/\S+/g)) {
        range.setStart(node, index);
        range.setEnd(node, index + word.length);
        const { bottom, height, left, right, top, width } =
          range.getBoundingClientRect();
        if (
          !width ||
          !height ||
          !inSight(node, left + width / 2, top + height / 2)
        ) {
          found += "o";
          continue;
        }
        const own = covers.findLastIndex((cover) => cover.contains(node));
        const over = boxes.slice(own + 1).map((box) => {
          const wide = Math.min(box.right, right) - Math.max(box.left, left);
          const high = Math.min(box.bottom, bottom) - Math.max(box.top, top);
          return (Math.max(0, wide) * Math.max(0, high)) / (width * height);
        });
        const most = Math.max(0, ...over);
        const shown = node.parentElement.checkVisibility({
          opacityProperty: true,
          visibilityProperty: true,
        });
        if (most > 0.9) found += "c";
        else if (!shown) found += "b";
        else found += most > 0.1 ? "k" : "s";
      }
    }
    return found;
  };
  return {
    bring,
    cover,
    discover,
    facts,
    focus,
    frames,
    hide,
    keep,
    point,
    quiet,
    reading,
    rest,
    running,
    spot,
    targets,
    words,
  };
})();
