// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

(() => {
  const { documentElement: root } = document;
  const all = (query, from) => [
    ...from.querySelectorAll(query),
  ];
  const one = (query, from) => from.querySelector(query);
  const words = (skip, within = document.body) => {
    const found = [];
    const walk = document.createTreeWalker(within, NodeFilter.SHOW_TEXT);
    while (walk.nextNode()) {
      const text = walk.currentNode;
      if (!text.data.trim() || skip?.contains(text)) continue;
      const holder = text.parentElement;
      if (
        !holder.checkVisibility({
          visibilityProperty: true,
        })
      )
        continue;
      if (holder.closest(".unseen")) continue;
      const range = document.createRange();
      range.selectNodeContents(text);
      found.push(...range.getClientRects());
    }
    return found.filter((box) => box.width > 0);
  };
  const cuts = (box, texts) =>
    texts.filter((text) => {
      const left = Math.max(box.left, text.left);
      const right = Math.min(box.right, text.right);
      const top = Math.max(box.top, text.top + 3);
      const bottom = Math.min(box.bottom, text.bottom);
      if (right <= left || bottom <= top) return false;
      return right - left < text.width - 1 || bottom - top < text.height - 4;
    }).length;
  const throughLetters = (list, limit, least) => {
    list.scrollTop = 0;
    const top = list.getBoundingClientRect().top;
    return words(null, list)
      .map((line) => (line.top + line.bottom) / 2 - top)
      .filter((middle) => middle <= limit - 3 && middle >= least + 3)
      .sort((a, b) => b - a);
  };
  const fill = (menu, list, head, entry) => {
    menu.classList.add("fills");
    const seen = root.clientHeight - 24 - head;
    const [tallest] = throughLetters(list, seen, entry);
    if (list.scrollHeight > seen) {
      list.style.maxBlockSize = `${tallest ?? seen}px`;
      if (!tallest) {
        menu.dataset.tight = "yes";
        list.style.maxBlockSize = "";
        const above =
          menu.getBoundingClientRect().height -
          list.getBoundingClientRect().height;
        const room = root.clientHeight - 24 - above;
        const least = one(".entry", menu).getBoundingClientRect().height;
        const [taller] = throughLetters(list, room, least);
        list.style.maxBlockSize = `${taller ?? room}px`;
        if (!taller) {
          const count = document.createElement("span");
          count.className = "count";
          count.textContent = `${all(".entry", menu).length} entries`;
          one(".of", menu).append(count);
        }
      }
    }
    menu.style.setProperty("inset-block-end", "auto", "important");
    const { height, left, right } = menu.getBoundingClientRect();
    const texts = words(menu);
    const tops = [];
    for (let top = 12; top <= root.clientHeight - height - 12; top += 4)
      tops.push({
        count: cuts(
          {
            bottom: top + height + 2,
            left: left - 2,
            right: right + 2,
            top: top - 2,
          },
          texts,
        ),
        top,
      });
    const [least] = tops.sort((a, b) => a.count - b.count || a.top - b.top);
    if (least)
      menu.style.setProperty(
        "inset-block-start",
        `${least.top}px`,
        "important",
      );
  };
  globalThis.placeMenu = (menu, from, scene = null) => {
    const list = one("ul", menu);
    menu.classList.remove("fills");
    menu.style.cssText = "";
    list.style.cssText = "";
    delete menu.dataset.tight;
    one(".count", menu)?.remove();
    const field = from.closest(".field");
    const owner = field ?? from.closest("header, tr");
    const row = owner.getBoundingClientRect();
    const room = (
      from.closest("table") ?? owner.parentElement
    ).getBoundingClientRect();
    const bounds = scene?.getBoundingClientRect() ?? {
      bottom: root.clientHeight,
      left: 0,
      right: root.clientWidth,
      top: 0,
    };
    if (field) {
      menu.style.minInlineSize = "0";
      menu.style.inlineSize = `${row.width - 4}px`;
    }
    const whole = menu.getBoundingClientRect().height;
    const head = whole - list.getBoundingClientRect().height;
    const entry = Math.max(
      ...all(".entry", menu).map((e) => e.getBoundingClientRect().height),
    );
    const above = row.top - bounds.top - 21;
    const below = bounds.bottom - row.bottom - 21;
    const over = whole > below && above > below;
    const free = over ? above : below;
    if (whole > free && free < head + 2.5 * entry)
      return fill(menu, list, head, entry);
    const scrolls = whole > free;
    if (scrolls)
      list.style.maxBlockSize = `${throughLetters(list, free - head, entry)[0]}px`;
    const at = from.getBoundingClientRect();
    const texts = words(menu);
    const { width, height } = menu.getBoundingClientRect();
    const short = list.getBoundingClientRect().height;
    const topOf = (tall) => (over ? row.top - 9 - tall : row.bottom + 9);
    const step = parseFloat(getComputedStyle(root).fontSize) / 8;
    const tall = scrolls
      ? throughLetters(list, free - head, entry)
          .filter((middle, at) => at === 0 || middle > 2.4 * entry)
          .slice(0, 3)
          .flatMap((middle) =>
            [
              0,
              -3,
              3,
              -2,
              2,
            ].map((by) => middle + by - short),
          )
      : Array.from(
          {
            length: 15,
          },
          (_, to) => to * step,
        );
    const tries = [];
    const attempt = (left, wide) => {
      if (left < bounds.left + 2 || left + wide > bounds.right - 2) return;
      for (const more of tall)
        tries.push({
          count: cuts(
            {
              bottom: topOf(height + more) + height + more + 2,
              left: left - 2,
              right: left + wide + 2,
              top: topOf(height + more) - 2,
            },
            texts,
          ),
          left,
          more,
          wide,
        });
    };
    if (field) attempt(row.left + 2, row.width - 4);
    else {
      for (let grown = 0; grown <= 112; grown += 4) {
        for (const end of [
          at.right,
          room.right,
        ])
          attempt(end - 2 - width - grown, width + grown);
        attempt(at.left + 2, width + grown);
      }
      attempt(room.left + 2, room.width - 4);
    }
    const [best] = tries.sort(
      (a, b) =>
        a.count - b.count ||
        a.wide - b.wide ||
        Math.abs(a.more) - Math.abs(b.more),
    );
    menu.style.inlineSize = `${best.wide}px`;
    menu.style.maxInlineSize = "none";
    if (scrolls) list.style.maxBlockSize = `${short + best.more}px`;
    else list.style.paddingBlock = `${best.more / 2}px`;
    const [x, y] = scene
      ? [
          bounds.left,
          bounds.top,
        ]
      : [
          -scrollX,
          -scrollY,
        ];
    menu.style.insetInlineStart = `${best.left - x}px`;
    menu.style.insetBlockStart = `${topOf(height + best.more) - y}px`;
  };
  globalThis.showWhole = (list, entry) => {
    if (list.scrollHeight <= list.clientHeight + 1) return;
    const from = list.getBoundingClientRect().top - list.scrollTop;
    const { bottom, top } = entry.getBoundingClientRect();
    const end = list.scrollHeight - list.clientHeight;
    const stops = words(null, list)
      .map((line) => (line.top + line.bottom) / 2 - from - list.clientHeight)
      .filter((stop) => stop >= 0 && stop < end);
    const [near] = [
      0,
      ...stops,
      end,
    ]
      .filter(
        (stop) =>
          stop <= top - from + 1 &&
          stop + list.clientHeight >= bottom - from - 1,
      )
      .sort(
        (a, b) => Math.abs(a - list.scrollTop) - Math.abs(b - list.scrollTop),
      );
    if (near === undefined)
      entry.scrollIntoView({
        block: "nearest",
      });
    else list.scrollTop = near;
  };
  globalThis.linesOf = words;
})();
