// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
(() => {
  const COVERS = ".menu, .popover, .tip, .dialog";
  const ROWS = "tr, .row:not(tr), .field, .entry-head, .tile-head, .window-bar";
  const LINES = ".acts, .tools, .tool-group";
  const GROUPS = [
    ".example",
    ".top > *",
    ".opening > *",
    ".part-head > *",
    ".group-head > *",
    ".tile-head > *",
    ".dialog-head > *",
    ".dialog-body > :not(fieldset, .fields, .table-wrap)",
    ".dialog-foot",
    ".text > *",
    ".unit",
    ".field",
    ".opt",
    "legend",
    ".row",
    "tr",
    ".notice",
    ".facts > div",
    ".acts",
    ".tabs",
    ".tools > *",
    ".tile-body > :not(.table-wrap)",
    ".part-body > :is(p, pre, .btn)",
    ".code",
    ".plot",
    ".pager",
    ".foot > *",
    ".app-bar > *",
    ".app-status > *",
    ".window-bar",
    ".entry-head",
    ".tile > *",
    ".filters > *",
    ".fields > *",
    ".group-body > p",
    ".setting-words",
    ".setting-control > :not(.list, .table-wrap, .opts)",
    ".item",
  ].join(",");
  const root = document.documentElement;
  const said = (element, name) =>
    getComputedStyle(element).getPropertyValue(name).trim();
  const length = (element, name) => parseFloat(said(element, name)) || 0;
  const between = (low, value, high) =>
    Math.max(low, Math.min(value, Math.max(low, high)));
  const open = () => [
    ...document.querySelectorAll(
      ":is(.menu, .popover, .tip):popover-open, .dialog[open]",
    ),
  ];
  const put = (layer, x, y) => {
    layer.style.left = `${Math.round(x)}px`;
    layer.style.top = `${Math.round(y)}px`;
  };
  const openerOf = (layer) => {
    const x = length(layer, "--at-x");
    const y = length(layer, "--at-y");
    return [
      ...document.querySelectorAll(
        `[popovertarget="${layer.id}"], [commandfor="${layer.id}"], [data-opens="${layer.id}"]`,
      ),
    ].find((control) => {
      const box = control.getBoundingClientRect();
      return (
        box.width > 0 && Math.abs(box.x - x) < 1 && Math.abs(box.y - y) < 1
      );
    });
  };
  const rowOf = (layer) => {
    const opener = openerOf(layer);
    return opener?.closest(ROWS) ?? opener?.closest(LINES) ?? opener;
  };
  const place = (layer) => {
    const gap = length(layer, "--cover-gap");
    const edge = length(layer, "--cover-edge");
    const box = {
      height: layer.scrollHeight + layer.offsetHeight - layer.clientHeight,
      width: layer.offsetWidth,
    };
    const right = root.clientWidth - edge - box.width;
    if (layer.matches(".dialog")) {
      const end = length(layer, "--dialog-edge") || edge;
      const high = innerHeight - 2 * end;
      layer.style.maxHeight = `${high}px`;
      const height = Math.min(box.height, high);
      const near = said(layer, "--dialog-at") === "subject";
      const seam = document.querySelector(".opening > *");
      const pad =
        parseFloat(getComputedStyle(layer).paddingLeft) + layer.clientLeft;
      const x = near
        ? (seam?.getBoundingClientRect().left ?? length(layer, "--subject-x")) -
          pad
        : (root.clientWidth - box.width) / 2;
      const at = Math.max(end, length(layer, "--subject-y"));
      const y =
        near && at + height <= innerHeight - end
          ? at
          : (innerHeight - height) / 2;
      put(layer, between(edge, x, right), y);
      return;
    }
    const at = {
      h: length(layer, "--at-h"),
      w: length(layer, "--at-w"),
      x: length(layer, "--at-x"),
      y: length(layer, "--at-y"),
    };
    const clears = said(layer, "--cover-blanks") === "1";
    const row = clears && layer.dataset.from !== "pointer" && rowOf(layer);
    if (row) {
      const box = row.getBoundingClientRect();
      at.h = box.height;
      at.y = box.y;
    }
    const beside = document
      .querySelector(`[popovertarget="${layer.id}"]`)
      ?.closest(".menu")
      ?.getBoundingClientRect();
    const after =
      beside && beside.right + gap + box.width + edge <= root.clientWidth;
    if (after || (beside && beside.left - gap - box.width >= edge)) {
      put(
        layer,
        after ? beside.right + gap : beside.left - gap - box.width,
        between(edge, at.y, innerHeight - edge - box.height),
      );
      return;
    }
    const away = layer.dataset.from === "pointer" ? 0 : gap;
    const under = innerHeight - edge - (at.y + at.h + away);
    const over = at.y - away - edge;
    const below = (!clears && box.height <= under) || under >= over;
    const room = below ? under : over;
    layer.style.maxHeight = `${Math.max(room, 0)}px`;
    const height = Math.min(box.height, room);
    put(
      layer,
      between(edge, at.x, right),
      below ? at.y + at.h + away : at.y - away - height,
    );
  };
  const blank = (layers) => {
    const boxes = layers
      .filter((layer) => said(layer, "--cover-blanks") === "1")
      .map((layer) => ({
        box: layer.getBoundingClientRect(),
        gap: length(layer, "--cover-gap") - 0.5,
        layer,
        row: layer.matches(".dialog") ? undefined : rowOf(layer),
      }));
    for (const group of document.querySelectorAll(GROUPS)) {
      const own = group.getBoundingClientRect();
      const host = group.closest(COVERS);
      const touched =
        own.width > 0 &&
        !group.parentElement.closest(GROUPS) &&
        boxes.some(
          ({ box, gap, layer, row }) =>
            layer !== host &&
            !(row && (group.contains(row) || row.contains(group))) &&
            !(host && layer.contains(host)) &&
            !(
              host && (host.dataset.layer ?? 0) >= (layer.dataset.layer ?? 0)
            ) &&
            own.left < box.right + gap &&
            own.right > box.left - gap &&
            own.top < box.bottom + gap &&
            own.bottom > box.top - gap,
        );
      group.toggleAttribute("data-blank", touched);
    }
  };
  let last = "";
  let opened;
  const reach = () => {
    const opener = opened && openerOf(opened);
    if (!opener) return;
    opened = undefined;
    const host = opener.closest(".dialog");
    if (!host) return;
    const box = opener.getBoundingClientRect();
    const shown = host.getBoundingClientRect();
    if (box.top < shown.top || box.bottom > shown.bottom) {
      opener.scrollIntoView({
        behavior: "instant",
        block: "center",
      });
    }
  };
  const follow = () => {
    const layers = open();
    for (const layer of layers) place(layer);
    reach();
    const now = JSON.stringify([
      scrollX,
      scrollY,
      innerWidth,
      innerHeight,
      root.dataset.elevation,
      ...layers.map((layer) => layer.getBoundingClientRect()),
      ...layers.map((layer) => layer.scrollTop),
    ]);
    if (now !== last) blank(layers);
    last = now;
    if (layers.length) requestAnimationFrame(follow);
  };
  addEventListener(
    "toggle",
    ({ newState, target }) => {
      if (newState === "open" && target.matches(".menu")) opened = target;
      requestAnimationFrame(follow);
    },
    true,
  );
  addEventListener("resize", () => requestAnimationFrame(follow));
})();
