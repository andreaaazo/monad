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
    [
      "proposed.css",
      "layout.css",
      "after.css",
    ].map(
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
  const all = (query, from = document) => [
    ...from.querySelectorAll(query),
  ];
  const one = (query, from = document) => from.querySelector(query);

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
      const bottom = Math.min(box.bottom, text.bottom);
      if (right <= left || bottom <= top) return false;
      return right - left < text.width - 1 || bottom - top < text.height - 4;
    }).length;
  const place = (menu, from) => {
    const list = one("ul", menu);
    menu.classList.remove("fills");
    menu.style.cssText = "";
    list.style.cssText = "";
    const owner = from.closest("header, tr");
    const row = owner.getBoundingClientRect();
    const room = (
      from.closest("table") ?? owner.parentElement
    ).getBoundingClientRect();
    const head =
      menu.getBoundingClientRect().height - list.getBoundingClientRect().height;
    const entry = Math.max(
      ...all(".entry", menu).map((e) => e.getBoundingClientRect().height),
    );
    const [above, below] = [
      row.top - 21,
      root.clientHeight - row.bottom - 21,
    ];
    const whole = menu.getBoundingClientRect().height;
    const over = whole > below && above > below;
    const free = over ? above : below;
    if (whole > free && free < head + 2.5 * entry) {
      menu.classList.add("fills");
      const seen = root.clientHeight - 24 - head;
      const cut = (Math.floor(seen / entry - 0.5) + 0.5) * entry;
      if (list.scrollHeight > seen)
        list.style.maxBlockSize = `${cut < entry ? seen : cut}px`;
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
      return;
    }
    const scrolls = whole > free;
    if (scrolls)
      list.style.maxBlockSize = `${(Math.floor((free - head) / entry - 0.5) + 0.5) * entry}px`;
    const at = from.getBoundingClientRect();
    const texts = words(menu);
    const { width, height } = menu.getBoundingClientRect();
    const short = list.getBoundingClientRect().height;
    const topOf = (tall) => (over ? row.top - 9 - tall : row.bottom + 9);
    const step = parseFloat(getComputedStyle(root).fontSize) / 8;
    const tall = Array.from(
      {
        length: scrolls ? 11 : 15,
      },
      (_, at) => (scrolls ? (at % 2 ? 1 : -1) * Math.ceil(at / 2) : at) * step,
    );
    const tries = [];
    const attempt = (left, wide) => {
      if (left < 2 || left + wide > root.clientWidth - 2) return;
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
    for (let grown = 0; grown <= 112; grown += 4) {
      for (const end of [
        at.right,
        room.right,
      ])
        attempt(end - 2 - width - grown, width + grown);
      attempt(at.left + 2, width + grown);
    }
    attempt(room.left + 2, room.width - 4);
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
    menu.style.insetInlineStart = `${best.left + scrollX}px`;
    menu.style.insetBlockStart = `${topOf(height + best.more) + scrollY}px`;
  };

  const menu = one(".menu");
  let menuFrom = null;
  const closeMenu = (back = true) => {
    if (!menuFrom) return;
    menu.hidden = true;
    menuFrom.setAttribute("aria-expanded", "false");
    if (back)
      menuFrom.focus({
        preventScroll: true,
      });
    menuFrom = null;
  };
  const openMenu = (from) => {
    closeMenu(false);
    menuFrom = from;
    menu.hidden = false;
    from.setAttribute("aria-expanded", "true");
    const row = from.closest("tr");
    if (row) one(".of", menu).textContent = one(".go", row).innerText.trim();
    if (asked.get("long") && !menu.dataset.long) {
      menu.dataset.long = "yes";
      one("ul", menu).innerHTML = Array.from(
        {
          length: 24,
        },
        (_, at) =>
          `<li role="none"><button class="entry" role="menuitem" tabindex="-1">Copy to drawer ${at + 1}</button></li>`,
      ).join("");
    }
    place(menu, from);
    one(".entry", menu).focus({
      preventScroll: true,
    });
  };

  const split = one(".split");
  let paneFrom = null;
  let where = 0;
  const beside = () => split && getComputedStyle(split).display === "flex";
  const mark = () => {
    if (!split) return;
    const about =
      split.dataset.asked === "add"
        ? null
        : (paneFrom?.closest("tr") ?? (beside() ? all(".row")[3] : null));
    for (const row of all(".row")) {
      if (row === about) row.setAttribute("aria-current", "true");
      else row.removeAttribute("aria-current");
    }
  };
  const adds = one(".add");
  let form = null;
  const show = (kind) => {
    const pane = one(".detail");
    if (pane.dataset.kind === "add")
      form = [
        ...pane.childNodes,
      ];
    pane.dataset.kind = kind;
    if (kind === "add" && form) pane.replaceChildren(...form);
    else pane.innerHTML = kind === "add" ? parts.pane : parts.detail;
    adds.setAttribute("aria-expanded", String(kind === "add"));
  };
  const openPane = (kind, from) => {
    where = scrollY;
    paneFrom = from;
    show(kind);
    split.dataset.asked = kind;
    mark();
    const title = one(".detail h2");
    if (!beside()) scrollTo(0, 0);
    title.focus({
      preventScroll: true,
    });
    title.scrollIntoView({
      block: "nearest",
    });
  };
  const closePane = (drop) => {
    const back = paneFrom ?? one(".add");
    if (!beside() || drop) {
      delete split.dataset.asked;
      paneFrom = null;
      if (drop) {
        form = null;
        show("detail");
      }
      if (adds) adds.setAttribute("aria-expanded", "false");
      mark();
      if (!beside()) scrollTo(0, where);
    }
    back.focus({
      preventScroll: true,
    });
    back.scrollIntoView({
      block: "nearest",
    });
  };

  const dialog = one(".dialog");
  let dialogFrom = null;
  const closeDialog = () => {
    if (!dialogFrom) return;
    one(".veil").hidden = true;
    dialog.hidden = true;
    for (const part of all("body > header, main")) part.inert = false;
    dialogFrom.focus();
    dialogFrom = null;
  };
  const openDialog = (from) => {
    dialogFrom = from;
    one(".veil").hidden = false;
    dialog.hidden = false;
    for (const part of all("body > header, main")) part.inert = true;
    const says = one(".says", dialog);
    says.scrollTop = 0;
    says.style.maxBlockSize = "";
    if (says.scrollHeight > says.clientHeight + 1) {
      const top = says.getBoundingClientRect().top;
      const middles = all("h2, p", says).flatMap((part) => {
        const range = document.createRange();
        range.selectNodeContents(part);
        return [
          ...range.getClientRects(),
        ].map((line) => (line.top + line.bottom) / 2 - top);
      });
      const cut = Math.max(
        ...middles.filter((middle) => middle <= says.clientHeight),
      );
      says.style.maxBlockSize = `${cut}px`;
    }
    const tell = () =>
      says.toggleAttribute(
        "data-cut",
        says.scrollHeight - says.clientHeight - says.scrollTop > 1,
      );
    says.onscroll = tell;
    tell();
    one("h2", dialog).focus({
      preventScroll: true,
    });
    one(".sheet", dialog).scrollTop = 0;
  };

  document.addEventListener("click", ({ target }) => {
    const button = target.closest("button");
    if (menuFrom && !menu.contains(target) && button !== menuFrom)
      closeMenu(false);
    if (!button) return;
    if (button.matches("[aria-haspopup]"))
      return button === menuFrom ? closeMenu() : openMenu(button);
    if (button.matches(".entry")) {
      const from = menuFrom;
      const does = button.innerText.trim();
      closeMenu();
      if (does === "Remove" && dialog) openDialog(from);
      if (does === "Open" && split) openPane("detail", from);
    } else if (button.matches(".go")) openPane("detail", button);
    else if (button.matches(".add")) openPane("add", button);
    else if (button.matches(".back")) closePane(false);
    else if (
      button.closest(".detail .form") &&
      button.innerText.trim() === "Cancel"
    )
      closePane(true);
    else if (button.matches(".detail .danger")) openDialog(button);
    else if (button.closest(".dialog")) closeDialog();
  });
  document.addEventListener("keydown", (event) => {
    const { key, shiftKey } = event;
    if (menuFrom) {
      const entries = all(".entry", menu);
      const at = entries.indexOf(document.activeElement);
      const to = {
        ArrowDown: (at + 1) % entries.length,
        ArrowUp: (at - 1 + entries.length) % entries.length,
        End: entries.length - 1,
        Home: 0,
      }[key];
      if (to !== undefined) {
        event.preventDefault();
        entries[to].focus();
      } else if (key === "Escape") closeMenu();
      else if (key === "Tab") closeMenu();
      return;
    }
    if (dialogFrom) {
      if (key === "Escape") closeDialog();
      if (key !== "Tab") return;
      const stops = all("h2, button", dialog).filter(
        (e) => !e.matches("h2") || e === document.activeElement,
      );
      const at = stops.indexOf(document.activeElement);
      event.preventDefault();
      const buttons = stops.filter((e) => e.matches("button"));
      const now = buttons.indexOf(document.activeElement);
      buttons[
        at < 0 || now < 0
          ? shiftKey
            ? buttons.length - 1
            : 0
          : (now + (shiftKey ? -1 : 1) + buttons.length) % buttons.length
      ].focus();
      return;
    }
    if (key === "Escape" && document.activeElement.closest(".detail"))
      closePane(false);
  });

  globalThis.fitTables();
  if (split) {
    const still = () => {
      const narrow =
        getComputedStyle(one(".act table")).display === "grid" &&
        one(".act thead").checkVisibility();
      const em = parseFloat(getComputedStyle(root).fontSize);
      root.toggleAttribute("data-head", narrow && root.clientHeight >= 30 * em);
      mark();
    };
    new ResizeObserver(still).observe(split);
    addEventListener("resize", still);
    still();
  }
  for (const box of all(".square"))
    box.indeterminate =
      Boolean(box.closest("thead, .all")) &&
      all(".row .square:checked").length > 0;

  const open = asked.get("open");
  if (open === "menu") {
    const row = all(".row")[3];
    row?.scrollIntoView({
      block: "nearest",
    });
    openMenu(one("[aria-haspopup]", row ?? one(".window.front")));
  }
  if (open === "add") openPane("add", one(".add"));
  if (open === "pane" || (open === "dialog" && !beside()))
    openPane("detail", one(".go", all(".row")[3]));
  if (open === "dialog") openDialog(one(".detail .danger"));
  root.dataset.ready = "yes";
})();
