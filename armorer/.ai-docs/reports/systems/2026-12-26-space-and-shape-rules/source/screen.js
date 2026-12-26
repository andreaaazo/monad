// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

(async () => {
  const { parts, screens } = globalThis;
  const asked = new URLSearchParams(location.search);
  const rules = asked.get("rules") ?? "after";
  const root = document.documentElement;
  if (asked.get("theme")) root.dataset.theme = asked.get("theme");
  root.dataset.rules = rules;
  const name = asked.get("page") ?? "files";
  root.dataset.context = name === "measures" ? "evidence" : "product";
  await Promise.all(
    (rules === "after"
      ? [
          "proposed.css",
          "layout.css",
          "after.css",
        ]
      : [
          "before.css",
        ]
    ).map(
      (file) =>
        new Promise((done, fail) => {
          const link = Object.assign(document.createElement("link"), {
            href: file,
            onerror: fail,
            onload: done,
            rel: "stylesheet",
          });
          document.head.append(link);
        }),
    ),
  );
  document.body.innerHTML = screens[name];
  globalThis.reserve();
  document.body.dataset.page = name;
  document.body.getBoundingClientRect();
  await document.fonts.ready;
  const open = asked.get("open");
  const all = (query) => [
    ...document.querySelectorAll(query),
  ];
  const one = (query) => document.querySelector(query);

  const words = (skip) => {
    const found = [];
    const walk = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
    while (walk.nextNode()) {
      const text = walk.currentNode;
      if (!text.data.trim() || skip.contains(text)) continue;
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
      const bottom = Math.min(box.bottom, text.bottom - 3);
      if (right <= left || bottom <= top) return false;
      return right - left < text.width - 1 || bottom - top < text.height - 7;
    }).length;
  const place = (menu, from, holder, over) => {
    const at = from.getBoundingClientRect();
    const row = from.closest("header, tr").getBoundingClientRect();
    const room = holder.getBoundingClientRect();
    const texts = words(menu);
    const { width, height } = menu.getBoundingClientRect();
    const topOf = (tall) => (over ? row.top - 9 - tall : row.bottom + 9);
    const scrolls = menu.scrollHeight > menu.clientHeight;
    const tall = scrolls
      ? [
          0,
          -4,
          4,
          -8,
          8,
        ]
      : [
          0,
          4,
          8,
          12,
          16,
          20,
          24,
          28,
        ];
    const tries = [];
    const attempt = (left, wide) => {
      if (left < 2 || left + wide > root.clientWidth - 2) return;
      for (const more of tall)
        tries.push({
          count: cuts(
            {
              bottom: topOf(height + more) + height + more,
              left,
              right: left + wide,
              top: topOf(height + more),
            },
            texts,
          ),
          left,
          more,
          wide,
        });
    };
    for (let grown = 0; grown <= 112; grown += 4) {
      for (const end of [
        at.right,
        room.right,
      ])
        attempt(end - width - grown, width + grown);
      attempt(at.left, width + grown);
    }
    attempt(room.left, room.width);
    const [best] = tries.sort(
      (a, b) =>
        a.count - b.count ||
        a.wide - b.wide ||
        Math.abs(a.more) - Math.abs(b.more),
    );
    menu.style.inlineSize = `${best.wide}px`;
    if (scrolls) menu.style.maxBlockSize = `${height + best.more}px`;
    else menu.style.paddingBlock = `${best.more / 2}px`;
    menu.style.insetInlineStart = `${best.left + scrollX}px`;
    menu.style.insetBlockStart = `${topOf(height + best.more) + scrollY}px`;
  };
  const blank = (layer, but) => {
    const box = layer.getBoundingClientRect();
    for (const line of all(
      ".act tr, .window .plain tr, .window .values > div",
    )) {
      const edge = line.getBoundingClientRect();
      if (
        line !== but &&
        edge.top < box.bottom &&
        edge.bottom > box.top &&
        edge.left < box.right &&
        edge.right > box.left
      )
        line.classList.add("blank");
    }
  };
  if (open === "menu") {
    const row = all(".row")[3];
    const holder = row?.closest("table") ?? one(".window.front");
    const from = (row ?? holder).querySelector("[aria-haspopup]");
    const menu = one(".menu");
    menu.hidden = false;
    from.setAttribute("aria-expanded", "true");
    if (asked.get("long"))
      menu.innerHTML = Array.from(
        {
          length: 24,
        },
        (_, at) =>
          `<li><button class="entry" role="menuitem">Copy to drawer ${at + 1}</button></li>`,
      ).join("");
    if (rules === "after") {
      const entry = menu.querySelector(".entry").getBoundingClientRect().height;
      const its = from.closest("header, tr").getBoundingClientRect();
      const [above, below] = [
        its.top - 21,
        root.clientHeight - its.bottom - 21,
      ];
      const over = menu.scrollHeight > below && above > below;
      const room = over ? above : below;
      if (menu.scrollHeight > room)
        menu.style.maxBlockSize = `${(Math.floor(room / entry - 0.5) + 0.5) * entry}px`;
      place(menu, from, holder, over);
    } else {
      const at = from.getBoundingClientRect();
      menu.style.insetBlockStart = `${at.bottom + scrollY + 2}px`;
      menu.style.insetInlineStart = `${Math.max(2, at.right - menu.getBoundingClientRect().width)}px`;
      if (asked.get("long"))
        menu.style.maxBlockSize = `${root.clientHeight - at.bottom - 14}px`;
      blank(menu, row);
    }
  }
  if (open === "add") {
    one(".detail").innerHTML = parts.pane;
    one(".add").disabled = true;
  }
  if (open === "dialog") {
    one(".veil").hidden = false;
    one(".dialog").hidden = false;
    for (const part of all("body > header, main")) part.inert = true;
    root.classList.add("has-dialog");
    if (rules === "before") {
      const box = one(".dialog");
      const its = one(".act").getBoundingClientRect();
      box.style.inset = `${its.top + scrollY}px auto auto ${its.left + scrollX}px`;
      box.style.inlineSize = `${its.width}px`;
      blank(box);
    }
  }
  for (const box of all(".compare")) {
    const note = box.nextElementSibling;
    const heads = [
      ...box.querySelectorAll("thead th"),
    ].slice(1);
    const tell = () => {
      const edge = box.getBoundingClientRect().right;
      const hidden = heads.filter(
        (head) => head.getBoundingClientRect().right > edge + 1,
      ).length;
      box.toggleAttribute("data-cut", hidden > 0);
      box.toggleAttribute("data-moved", box.scrollLeft > 0);
      note.hidden = hidden === 0;
      note.textContent = `${hidden} of ${heads.length} columns are further right.`;
    };
    box.addEventListener("scroll", tell);
    new ResizeObserver(tell).observe(box);
    tell();
  }
  root.dataset.ready = "yes";
})();
