// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

(async () => {
  const { linesOf, measure, parts, placeMenu, screens } = globalThis;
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
  document.body.innerHTML =
    name === "files"
      ? screens.files(asked.get("drawer") ?? "whole")
      : screens[name];
  globalThis.reserve();
  document.body.dataset.page = name;
  document.body.getBoundingClientRect();
  await document.fonts.ready;
  const all = (query, from = document) => [
    ...from.querySelectorAll(query),
  ];
  const one = (query, from = document) => from.querySelector(query);

  const menu = one(".menu");
  const actions = menu?.innerHTML;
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
    if (from.closest(".field")) {
      const taken = one("#taken").textContent;
      menu.innerHTML = `<p class="of" id="of">${one("#take").textContent}</p><ul role="menu" aria-labelledby="of">${parts.heirs
        .map((file) => {
          const word = parts.nameOf(file);
          return `<li role="none"><button class="entry" role="menuitemradio" aria-checked="${word === taken}" tabindex="-1">${word}</button></li>`;
        })
        .join("")}</ul>`;
      globalThis.reserve(menu);
    } else if (row) {
      menu.innerHTML = actions;
      one(".of", menu).textContent = one(".go", row).textContent.trim();
    }
    if (asked.get("long") && row) {
      one("ul", menu).innerHTML = Array.from(
        {
          length: 24,
        },
        (_, at) =>
          `<li role="none"><button class="entry" role="menuitem" tabindex="-1">Copy to drawer ${at + 1}</button></li>`,
      ).join("");
    }
    from.focus();
    placeMenu(menu, from);
    const now = one('.entry[aria-checked="true"]', menu) ?? one(".entry", menu);
    now.focus({
      preventScroll: true,
    });
    showWhole(one("ul", menu), now);
  };

  const split = one(".split");
  const drawer = split
    ? {
        unlike: [],
        ...parts.drawers[split.dataset.drawer],
      }
    : null;
  if (drawer) {
    drawer.all = [
      ...(drawer.all ?? parts.listed),
    ];
    drawer.read ??= drawer.all.length;
  }
  const rowFor = (file) =>
    all(".row").find((row) => row.dataset.file === file) ?? null;
  const fileFor = (row) =>
    drawer.all.find(({ file }) => file === row.dataset.file);
  let current = drawer ? (drawer.all[3] ?? drawer.all[0] ?? null) : null;
  let paneFrom = null;
  let where = 0;
  const beside = () => split && getComputedStyle(split).display === "flex";
  const mark = () => {
    if (!split) return;
    const about =
      split.dataset.asked === "add" ||
      !current ||
      !(beside() || split.dataset.asked)
        ? null
        : rowFor(current.file);
    for (const row of all(".row")) {
      if (row === about) row.setAttribute("aria-current", "true");
      else row.removeAttribute("aria-current");
    }
  };
  const tick = () => {
    const shown = all(".row:not([hidden]) .square");
    const ticked = shown.filter((box) => box.checked).length;
    for (const box of all(".act thead .square, .all .square")) {
      box.checked = ticked > 0 && ticked === shown.length;
      box.indeterminate = ticked > 0 && ticked < shown.length;
    }
  };
  const count = () => {
    const query = one(".find input").value.trim();
    const wanted = query.toLowerCase();
    const shown = drawer.all.filter((file) =>
      parts.nameOf(file).toLowerCase().includes(wanted),
    );
    const files = drawer.all.length;
    for (const row of all(".row"))
      row.hidden = !shown.some(({ file }) => file === row.dataset.file);
    const { html, kind } = measure.says({
      files: drawer.all,
      query,
      read: drawer.read,
      shown,
      wrong: drawer.all
        .filter(({ file }) => drawer.unlike.includes(file))
        .map(parts.nameOf),
    });
    const claims = one(".claims");
    const said = one(".claims > .proven, .claims > .note");
    const title = measure.title({
      all: files,
      found: shown.length,
      read: drawer.read,
      wrong: kind === "wrong" ? html : "",
    });
    if (claims.dataset.title !== title) one(".title").innerHTML = title;
    claims.dataset.title = title;
    claims.dataset.says = kind;
    said.className = kind === "wrong" ? "note error" : "proven";
    said.innerHTML =
      kind === "wrong" ? `${parts.signs.error}<span>${html}</span>` : html;
    one(".held")?.remove();
    if (files > 0 && (kind !== "proof" || shown.length < files)) {
      const held = document.createElement("p");
      held.className = "held";
      held.ariaHidden = "true";
      const whole = {
        files: drawer.all,
        query: "",
        read: files,
        shown: drawer.all,
        wrong: [],
      };
      held.innerHTML = `<span class="title">${measure.title({
        all: files,
        found: files,
        read: files,
      })}</span><span>${measure.says(whole).html}</span>`;
      claims.append(held);
    }
    split.dataset.drawer = files === 0 ? "empty" : "whole";
    const live = drawer.read === files && shown.length > 0;
    for (const control of all(".export, .all .square"))
      control.disabled = !live;
    one(".every-file").textContent = `Show all ${files} files`;
    one(".none").hidden = kind !== "none";
    one(".nothing").textContent = kind === "none" ? said.textContent : "";
    one(".act").hidden = shown.length === 0;
    tick();
    mark();
  };
  const inView = (element) => {
    if (!element) return null;
    const { bottom, top } = element.getBoundingClientRect();
    return bottom > 0 && top < innerHeight ? element : null;
  };
  const underFinger = () =>
    menuFrom ??
    inView(one(".row :is(button, label):hover")) ??
    inView(one(".row :focus")) ??
    all(".row:not([hidden])").find(
      (row) => row.checkVisibility() && row.getBoundingClientRect().top >= 0,
    ) ??
    null;
  const still = (change) => {
    const held = underFinger();
    const before = held?.getBoundingClientRect().top;
    const from = scrollY;
    const works = one("main");
    const claims = one(".claims");
    works.style.minBlockSize = "";
    claims.style.paddingBlockEnd = "";
    change();
    if (!held?.checkVisibility()) return;
    const moved = () => held.getBoundingClientRect().top - before;
    if (Math.abs(moved()) < 0.5) return;
    const least = scrollY + moved() + root.clientHeight;
    if (root.scrollHeight < least)
      works.style.minBlockSize = `${Math.ceil(least - works.getBoundingClientRect().top - scrollY)}px`;
    scrollBy({
      behavior: "instant",
      top: moved(),
    });
    if (moved() < -0.5) claims.style.paddingBlockEnd = `${-moved()}px`;
    if (menuFrom && getComputedStyle(menu).position === "absolute")
      menu.style.insetBlockStart = `${parseFloat(menu.style.insetBlockStart) + scrollY - from}px`;
  };
  globalThis.told = ({ read = drawer.read, unlike = drawer.unlike }) => {
    const lost = unlike.filter((name) => !rowFor(name));
    if (lost.length) throw new Error(`not in the drawer: ${lost.join(", ")}`);
    still(() => {
      const pane = one(".detail");
      const held = pane.contains(document.activeElement)
        ? document.activeElement.textContent
        : null;
      drawer.read = read;
      drawer.unlike = unlike;
      for (const [at, file] of drawer.all.entries()) {
        const row = rowFor(file.file);
        const wrong = unlike.includes(file.file);
        for (const control of all("button, input", row))
          control.disabled = at >= read;
        for (const [name, text] of Object.entries(
          parts.cellsOf(file, at < read),
        ))
          one(`[data-name="${name}"]`, row).textContent = text;
        const sign = one(".unlike", row);
        if (sign && !wrong) sign.remove();
        if (!sign && wrong)
          one(".go", row).insertAdjacentHTML("beforeend", parts.off);
      }
      for (const control of all(".tools :is(select, input)"))
        control.disabled = read < drawer.all.length;
      count();
      if (pane.dataset.kind !== "add") show("detail");
      if (held !== null)
        (
          all("button", pane).find(({ textContent }) => textContent === held) ??
          one("h2", pane)
        ).focus({
          preventScroll: true,
        });
    });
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
    else if (kind === "add") pane.innerHTML = parts.addingTo(drawer.all.length);
    else
      pane.innerHTML = current
        ? parts.detailOf(current, {
            all: drawer.all,
            unlike: drawer.unlike.includes(current.file),
          })
        : "";
    adds.setAttribute("aria-expanded", String(kind === "add"));
  };
  const openPane = (kind, from) => {
    where = scrollY;
    paneFrom = from;
    const row = from.closest("tr");
    if (row) current = fileFor(row);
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
  let asking = null;
  const closeDialog = (back = true) => {
    if (!dialogFrom) return;
    one(".veil").hidden = true;
    dialog.hidden = true;
    for (const part of all("body > header, main")) part.inert = false;
    if (back) dialogFrom.focus();
    dialogFrom = null;
  };
  const remove = () => {
    const row = rowFor(asking.file);
    const shown = all(".row:not([hidden])");
    const at = shown.indexOf(row);
    const next = shown[at + 1] ?? shown[at - 1] ?? null;
    const place = drawer.all.indexOf(asking);
    closeDialog(false);
    drawer.all = drawer.all.filter((file) => file !== asking);
    drawer.read = drawer.all.length;
    row.remove();
    if (current === asking)
      current = next
        ? fileFor(next)
        : (drawer.all[place] ?? drawer.all[place - 1] ?? null);
    const covered = !beside() && Boolean(split.dataset.asked);
    delete split.dataset.asked;
    paneFrom = null;
    show("detail");
    count();
    if (covered) scrollTo(0, where);
    const to = next ? one(".go", next) : one(".title");
    to.focus({
      preventScroll: true,
    });
    to.scrollIntoView({
      block: "nearest",
    });
  };
  const openDialog = (from) => {
    dialogFrom = from;
    const row = from.closest("tr");
    asking = row ? fileFor(row) : current;
    dialog.innerHTML = parts.askOf(asking, drawer.all);
    one(".veil").hidden = false;
    dialog.hidden = false;
    for (const part of all("body > header, main")) part.inert = true;
    const sheet = one(".sheet", dialog);
    let says = one(".says", dialog);
    const tell = () =>
      says.toggleAttribute(
        "data-cut",
        says.scrollHeight - says.clientHeight - says.scrollTop > 1,
      );
    const cut = (area) => {
      if (area.scrollHeight <= area.clientHeight + 1) return;
      const top = area.getBoundingClientRect().top;
      const middles = linesOf(null, area)
        .map((line) => (line.top + line.bottom) / 2 - top)
        .filter((middle) => middle <= area.clientHeight);
      const tall = `${Math.max(...middles)}px`;
      area.style.maxBlockSize = tall;
      if (area === says) area.style.minBlockSize = tall;
      tell();
    };
    delete dialog.dataset.scrolls;
    cut(says);
    const answers = one(".actions", dialog).getBoundingClientRect().bottom;
    if (answers > sheet.getBoundingClientRect().bottom - 2) {
      says.style.cssText = "";
      says.removeAttribute("data-cut");
      dialog.dataset.scrolls = "whole";
      cut(sheet);
      says = sheet;
    }
    says.onscroll = tell;
    tell();
    if (says.hasAttribute("data-cut")) says.tabIndex = 0;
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
      if (from.closest(".field")) one("#taken").textContent = does;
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
    else if (button.matches(".every-file")) {
      one(".find input").value = "";
      count();
      one(".find input").focus();
    } else if (button.matches(".dialog .sure")) remove();
    else if (button.matches(".dialog .keep")) closeDialog();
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
        entries[to].focus({
          preventScroll: true,
        });
        showWhole(one("ul", menu), entries[to]);
      } else if (key === "Escape") closeMenu();
      else if (key === "Tab") closeMenu();
      return;
    }
    if (dialogFrom) {
      if (key === "Escape") closeDialog();
      if (key !== "Tab") return;
      const stops = all("h2, [tabindex='0'], button", dialog).filter(
        (e) => !e.matches("h2") || e === document.activeElement,
      );
      const at = stops.indexOf(document.activeElement);
      event.preventDefault();
      const buttons = stops.filter((e) => !e.matches("h2"));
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
  if (drawer) {
    one(".find input").value = asked.get("find") ?? "";
    one(".find input").addEventListener("input", count);
    document.addEventListener("change", ({ target }) => {
      if (target.closest(".row")) tick();
    });
    count();
  }

  const open = asked.get("open");
  const swaps = open === "swap" || open === "choice";
  const inFront = swaps
    ? rowFor("Barlow-Medium.woff2")
    : (all(".row")[3] ?? all(".row")[0]);
  if (open === "menu") {
    inFront?.scrollIntoView({
      block: "nearest",
    });
    openMenu(one("[aria-haspopup]", inFront ?? one(".window.front")));
  }
  if (open === "add") openPane("add", one(".add"));
  if (open === "pane" || swaps || (open === "dialog" && !beside()))
    openPane("detail", one(".go", inFront));
  if (open === "dialog" || swaps) openDialog(one(".detail .danger"));
  if (open === "choice") openMenu(one(".dialog [aria-haspopup]"));
  if (open === "removed") {
    openPane("detail", one(".go", inFront));
    openDialog(one(".detail .danger"));
    remove();
  }
  root.dataset.ready = "yes";
})();
