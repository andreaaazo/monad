// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
(() => {
  const root = document.documentElement;
  const query = new URLSearchParams(location.search);
  const openers = new Map();
  const pointers = new Map();

  if (query.has("theme")) {
    root.dataset.theme = query.get("theme");
  }

  const drawIcons = () => {
    if (!("icons" in root.dataset)) {
      document
        .querySelector(".example")
        .append(
          " The icons of the controls are missing: do not compare this page with one that has them.",
        );
    }
    for (const place of document.querySelectorAll("[data-icon]")) {
      place.innerHTML = window.ARMORER_ICONS?.[place.dataset.icon] ?? "";
    }
  };

  const showView = (name) => {
    for (const element of document.querySelectorAll("[data-when]")) {
      element.hidden = !element.dataset.when.split(" ").includes(name);
    }
    for (const element of document.querySelectorAll(`[data-in-${name}]`)) {
      for (const [key, value] of Object.entries(
        JSON.parse(element.getAttribute(`data-in-${name}`)),
      )) {
        if (key === "value" || key === "checked") {
          element[key] = value;
        } else if (value === null) {
          element.removeAttribute(key);
        } else {
          element.setAttribute(key, value);
        }
      }
    }
    document.body.dataset.view = name;
  };

  const writeRect = (layer, prefix, rect) => {
    for (const [side, value] of Object.entries({
      h: rect.height,
      w: rect.width,
      x: rect.x,
      y: rect.y,
    })) {
      layer.style.setProperty(`--${prefix}-${side}`, `${value}px`);
    }
  };

  const place = (layer) => {
    const opener = openers.get(layer.id);
    const pointer = pointers.get(layer.id);
    if (pointer) {
      layer.dataset.from = "pointer";
      writeRect(layer, "at", pointer);
    } else if (opener) {
      layer.dataset.from = "control";
      writeRect(layer, "at", opener.getBoundingClientRect());
    }
    const subject =
      layer.dataset.subject && document.getElementById(layer.dataset.subject);
    if (subject) {
      writeRect(layer, "subject", subject.getBoundingClientRect());
    }
  };

  const settled = () =>
    new Promise((done) =>
      requestAnimationFrame(() => requestAnimationFrame(done)),
    );

  const placeOpen = () =>
    document.querySelectorAll(":popover-open, dialog[open]").forEach(place);

  const itemsOf = (menu) =>
    [
      ...menu.querySelectorAll('.item:not(:disabled, [aria-disabled="true"])'),
    ].filter(
      (item) => item.closest(".menu") === menu && item.checkVisibility(),
    );

  const subjectOf = (opener) =>
    (openers.get(opener.closest(".menu")?.id) ?? opener).closest(
      "[data-subject]:not([data-layer])",
    )?.dataset.subject;

  const openAtPointer = (menu, target, x, y) => {
    pointers.set(menu.id, new DOMRect(x, y, 0, 0));
    openers.set(menu.id, target);
    target.dataset.menuOpen = "";
    place(menu);
    menu.showPopover();
  };

  const openById = (id) => {
    const layer = document.getElementById(id);
    if (!layer) {
      throw new Error(`no layer is named ${id}`);
    }
    const seen = (selector) =>
      [
        ...document.querySelectorAll(selector),
      ].filter((element) => element.checkVisibility());
    const openable = seen(
      `[popovertarget="${id}"], [commandfor="${id}"], [data-opens="${id}"]`,
    );
    const opener =
      openable.find(
        (control) =>
          control.matches("[data-example]") ||
          control.closest(`[data-menu="${id}"][data-example]`),
      ) ?? openable[0];
    const areas = seen(`[data-menu="${id}"]`);
    const area =
      areas.find((place) => place.matches("[data-example]")) ?? areas[0];
    if (area && (query.get("at") === "pointer" || !opener)) {
      area.scrollIntoView({
        behavior: "instant",
        block: "center",
      });
      const rect = area.getBoundingClientRect();
      openAtPointer(
        layer,
        area,
        rect.x + rect.width * 0.4,
        rect.y + rect.height / 2,
      );
    } else if (opener) {
      opener.scrollIntoView({
        behavior: "instant",
        block: "center",
      });
      opener.click();
    } else if (layer.matches(".tip")) {
      document.querySelector(`[data-tip="${id}"]`).scrollIntoView({
        behavior: "instant",
        block: "center",
      });
      showTip(layer);
    } else {
      throw new Error(`nothing that is seen opens ${id}`);
    }
  };

  const hold = (asked) => {
    const [states, name] = asked.split(":");
    const selector = JSON.parse(document.body.dataset.hold)[name];
    const target = [
      ...document.querySelectorAll(selector ?? "[data-unnamed]"),
    ].find((element) => element.checkVisibility());
    if (!target) {
      throw new Error(
        `${name} is not seen in this view, or has no name in data-hold`,
      );
    }
    target.dataset.force = states.replaceAll("+", " ");
    if (!target.closest("[data-layer]")) {
      target.scrollIntoView({
        behavior: "instant",
        block: "center",
      });
    }
  };

  const windowsOf = () => [
    ...document.querySelectorAll(".window"),
  ];

  const raise = (top) => {
    const stack = windowsOf()
      .filter((other) => other !== top)
      .sort(
        (first, second) =>
          first.style.getPropertyValue("--window-order") -
          second.style.getPropertyValue("--window-order"),
      );
    [
      ...stack,
      top,
    ].forEach((other, order) => {
      other.style.setProperty("--window-order", order + 1);
      other.toggleAttribute("data-active", other === top);
    });
  };

  const placeWindows = () => {
    for (const layer of windowsOf()) {
      const [x, y, w, h] = layer.dataset.window.split(" ");
      for (const [side, value] of Object.entries({
        h,
        w,
        x,
        y,
      })) {
        layer.style.setProperty(`--window-${side}`, value);
      }
    }
  };

  const showWindow = (layer) => {
    layer.hidden = false;
    raise(layer);
    layer.focus();
  };

  const hideWindow = (layer) => {
    layer.hidden = true;
    const below = windowsOf().filter((other) => !other.hidden);
    if (below.length) {
      raise(below.at(-1));
    }
    openers.get(layer.id)?.focus();
  };

  const showTip = (tip) => {
    openers.set(tip.id, document.querySelector(`[data-tip="${tip.id}"]`));
    place(tip);
    tip.showPopover();
  };

  addEventListener("click", (event) => {
    const opener = event.target.closest(
      "[popovertarget], [commandfor], [data-opens]",
    );
    if (opener) {
      const id =
        opener.getAttribute("popovertarget") ??
        opener.getAttribute("commandfor") ??
        opener.dataset.opens;
      openers.set(id, opener);
      pointers.delete(id);
      const layer = document.getElementById(id);
      const subject = subjectOf(opener);
      if (subject && layer.dataset.subject) {
        layer.dataset.subject = subject;
        layer
          .querySelectorAll("[data-named]")
          .forEach(
            (name) =>
              (name.textContent = document.getElementById(subject).textContent),
          );
      }
      place(layer);
      if (opener.dataset.opens) {
        showWindow(layer);
      }
    }
    const closer = event.target.closest("[data-closes]");
    if (closer) {
      hideWindow(document.getElementById(closer.dataset.closes));
    }
    const tab = event.target.closest('[role="tab"]');
    if (tab) {
      for (const other of tab
        .closest('[role="tablist"]')
        .querySelectorAll('[role="tab"]')) {
        const chosen = other === tab;
        other.setAttribute("aria-selected", chosen);
        other.tabIndex = chosen ? 0 : -1;
        document
          .getElementById(other.getAttribute("aria-controls"))
          ?.toggleAttribute("hidden", !chosen);
      }
    }
    const branch = event.target.closest(".tree .row[aria-expanded]");
    if (branch) {
      const open = branch.getAttribute("aria-expanded") !== "true";
      branch.setAttribute("aria-expanded", open);
      branch.parentElement.querySelector(":scope > [role=group]").hidden =
        !open;
    }
    const option = event.target.closest('.item[role="option"]');
    if (option && option.getAttribute("aria-disabled") !== "true") {
      const list = option.closest('[role="listbox"]');
      list
        .querySelectorAll('[role="option"]')
        .forEach((other) =>
          other.setAttribute("aria-selected", other === option),
        );
      openers.get(list.id).querySelector(".word").textContent =
        option.querySelector(".word").textContent;
      list.hidePopover();
    }
    const item = event.target.closest(
      '.item[role="menuitem"]:not([aria-haspopup])',
    );
    if (item && item.getAttribute("aria-disabled") !== "true") {
      const above = openers.get(item.closest("[popover]").id)?.closest(".menu");
      item.closest("[popover]").hidePopover();
      above?.hidePopover();
    }
    const row = event.target.closest(
      '[role="listbox"]:not(.menu) .row[aria-selected]',
    );
    if (row) {
      row
        .closest('[role="listbox"]')
        .querySelectorAll(".row")
        .forEach((other) => other.setAttribute("aria-selected", other === row));
    }
  });

  const countChosen = (table) => {
    const checks = [
      ...table.querySelectorAll("tr[aria-selected] .tick"),
    ];
    const chosen = checks.filter((check) => check.checked).length;
    checks.forEach((check) =>
      check.closest("tr").setAttribute("aria-selected", check.checked),
    );
    const every = table.querySelector("thead .tick");
    every.checked = chosen === checks.length;
    every.indeterminate = chosen > 0 && chosen < checks.length;
    for (const tools of document.querySelectorAll(
      `[data-chosen-of="${table.id}"]`,
    )) {
      tools.hidden = chosen === 0;
      tools.querySelector("[data-count]").textContent = chosen;
    }
  };

  addEventListener("change", (event) => {
    const word =
      event.target.matches(".switch") &&
      event.target.parentElement.querySelector(".word");
    if (
      word &&
      [
        "On",
        "Off",
      ].includes(word.textContent)
    ) {
      word.textContent = event.target.checked ? "On" : "Off";
    }
    const table = event.target.closest("table:has(tr[aria-selected] .tick)");
    if (table) {
      if (event.target.closest("thead")) {
        table
          .querySelectorAll("tbody .tick")
          .forEach((check) => (check.checked = event.target.checked));
      }
      countChosen(table);
    }
  });

  addEventListener("contextmenu", (event) => {
    const area = event.target.closest("[data-menu]");
    if (area) {
      event.preventDefault();
      openAtPointer(
        document.getElementById(area.dataset.menu),
        area,
        event.clientX,
        event.clientY,
      );
    }
  });

  addEventListener(
    "toggle",
    (event) => {
      const layer = event.target;
      if (!layer.matches?.("[data-layer]")) {
        return;
      }
      const open = event.newState === "open";
      document
        .querySelectorAll(`.veil[data-for="${layer.id}"]`)
        .forEach((veil) => (veil.hidden = !open));
      if (open && layer.matches(".menu")) {
        const items = itemsOf(layer);
        (
          items.find((item) =>
            item.matches('[aria-selected="true"], [aria-checked="true"]'),
          ) ?? items[0]
        )?.focus();
      }
      if (!open) {
        delete openers.get(layer.id)?.dataset.menuOpen;
      }
    },
    true,
  );

  addEventListener("focusin", (event) => {
    const layer = event.target.closest?.(".window");
    if (layer && !layer.hasAttribute("data-active")) {
      raise(layer);
    }
  });

  addEventListener("keydown", (event) => {
    const layer = event.target.closest?.(".window");
    if (
      event.key === "Escape" &&
      layer &&
      !document.querySelector(":popover-open")
    ) {
      hideWindow(layer);
    }
    const menu = event.target.closest?.(".menu");
    const list = event.target.closest?.(
      '[role="listbox"]:not(.menu), [role="tablist"], [role="tree"]',
    );
    const steps = {
      ArrowDown: 1,
      ArrowLeft: -1,
      ArrowRight: 1,
      ArrowUp: -1,
    };
    if (!(menu || list) || !(event.key in steps)) {
      return;
    }
    const items = menu
      ? itemsOf(menu)
      : [
          ...list.querySelectorAll(".row, .tab"),
        ].filter((item) => item.checkVisibility());
    const next =
      items[
        (items.indexOf(event.target.closest(".item, .row, .tab")) +
          steps[event.key] +
          items.length) %
          items.length
      ];
    next.focus();
    event.preventDefault();
  });

  for (const [show, hide] of [
    [
      "mouseover",
      "mouseout",
    ],
    [
      "focusin",
      "focusout",
    ],
  ]) {
    addEventListener(show, (event) => {
      const target = event.target.closest?.("[data-tip]");
      if (target) {
        showTip(document.getElementById(target.dataset.tip));
      }
    });
    addEventListener(hide, (event) => {
      const target = event.target.closest?.("[data-tip]");
      if (target) {
        document.getElementById(target.dataset.tip).hidePopover();
      }
    });
  }

  addEventListener("scroll", placeOpen, {
    capture: true,
    passive: true,
  });
  addEventListener("resize", placeOpen);

  addEventListener("DOMContentLoaded", () => {
    drawIcons();
    placeWindows();
    const views = document.body.dataset.views.split(" ");
    const view = query.get("view") ?? views[0];
    if (!views.includes(view)) {
      throw new Error(`${view} is no view of this case: ${views.join(", ")}`);
    }
    showView(view);
    document
      .querySelectorAll("table:has(tr[aria-selected] .tick)")
      .forEach(countChosen);
  });

  addEventListener("load", async () => {
    await document.fonts.ready;
    for (const id of query.get("open")?.split(",") ?? []) {
      openById(id);
      await settled();
      placeOpen();
      await settled();
    }
    query.get("force")?.split(",").forEach(hold);
    placeOpen();
    root.dataset.ready = "";
  });
})();
