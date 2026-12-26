// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
(() => {
  const CELL = 8;
  const root = document.documentElement;
  const shown = (element) =>
    element.checkVisibility({
      opacityProperty: true,
      visibilityProperty: true,
    });
  const ours = (element) =>
    shown(element) &&
    !element.closest(".example, .unseen, script, style, template");
  const clips = new Map();
  const clipOf = (element) => {
    if (!element || element === document.body || element === root) return null;
    if (clips.has(element)) return clips.get(element);
    const outer = clipOf(element.parentElement);
    const style = getComputedStyle(element);
    let clip = outer;
    if (style.overflowX !== "visible" || style.overflowY !== "visible") {
      const box = element.getBoundingClientRect();
      clip = {
        bottom: Math.min(box.bottom, outer?.bottom ?? Infinity),
        left: Math.max(box.left, outer?.left ?? -Infinity),
        right: Math.min(box.right, outer?.right ?? Infinity),
        top: Math.max(box.top, outer?.top ?? -Infinity),
      };
    }
    clips.set(element, clip);
    return clip;
  };
  const wordsOf = (within) => {
    const words = [];
    const walker = document.createTreeWalker(within, NodeFilter.SHOW_TEXT);
    const range = document.createRange();
    while (walker.nextNode()) {
      const node = walker.currentNode;
      const element = node.parentElement;
      if (!node.data.trim() || !ours(element)) continue;
      const clip = clipOf(element);
      for (const { 0: text, index } of node.data.matchAll(/\S+/g)) {
        range.setStart(node, index);
        range.setEnd(node, index + text.length);
        for (const box of range.getClientRects()) {
          if (box.width === 0) continue;
          words.push({
            box,
            clip,
            element,
            length: text.length,
            text,
          });
          break;
        }
      }
    }
    return words;
  };
  const cutAcross = ({ box, clip }) =>
    box.left < (clip?.left ?? 0) - 1 ||
    box.right >
      Math.min(
        clip?.right ?? Infinity,
        Math.max(innerWidth, root.scrollWidth),
      ) +
        1;
  const inWindow = ({ box, clip }) => {
    const x = (box.left + box.right) / 2;
    const y = (box.top + box.bottom) / 2;
    return (
      x >= Math.max(0, clip?.left ?? 0) &&
      x <= Math.min(innerWidth, clip?.right ?? Infinity) &&
      y >= Math.max(0, clip?.top ?? 0) &&
      y <= Math.min(innerHeight, clip?.bottom ?? Infinity)
    );
  };
  const middle = (numbers) => {
    const sorted = [
      ...numbers,
    ].sort((one, other) => one - other);
    return sorted.length ? sorted[Math.floor((sorted.length - 1) / 2)] : 0;
  };
  const linesOf = (block) => {
    const lines = [];
    for (const { box, length } of wordsOf(block)) {
      const last = lines.at(-1);
      if (last && box.top < last.bottom - box.height / 2) {
        last.length += length + 1;
        last.bottom = Math.max(last.bottom, box.bottom);
      } else {
        lines.push({
          bottom: box.bottom,
          length,
        });
      }
    }
    return lines.map(({ length }) => length);
  };
  const proseLines = () => {
    const lines = [];
    for (const block of document.querySelectorAll("p, li, dd, blockquote")) {
      if (
        !ours(block) ||
        block.closest("table, .app, nav, .row, .acts") ||
        block.querySelector("p, ul, ol, input, button")
      )
        continue;
      lines.push(...linesOf(block).slice(0, -1));
    }
    return lines;
  };
  const strokes = () => {
    let sides = 0;
    let boxes = 0;
    for (const element of document.querySelectorAll("body *")) {
      if (!ours(element)) continue;
      const box = element.getBoundingClientRect();
      if (
        !inWindow({
          box,
          clip: clipOf(element.parentElement),
        }) &&
        !(
          box.top < innerHeight &&
          box.bottom > 0 &&
          box.height > innerHeight / 2
        )
      )
        continue;
      for (const pseudo of [
        null,
        "::before",
        "::after",
      ]) {
        const style = getComputedStyle(element, pseudo);
        if (
          pseudo &&
          [
            "none",
            "normal",
          ].includes(style.content)
        )
          continue;
        const drawn = [
          "Top",
          "Right",
          "Bottom",
          "Left",
        ].filter(
          (side) =>
            parseFloat(style[`border${side}Width`]) > 0 &&
            style[`border${side}Style`] !== "none" &&
            !/^rgba\(.*, 0\)$|transparent/.test(style[`border${side}Color`]),
        ).length;
        sides += drawn;
        if (drawn === 4) boxes += 1;
      }
    }
    return {
      boxes,
      sides,
    };
  };
  const used = (words, tall, from) => {
    const across = Math.ceil(innerWidth / CELL);
    const cells = new Set();
    const mark = ({ bottom, left, right, top }) => {
      const first = Math.max(0, Math.floor((top + scrollY - from) / CELL));
      const end = Math.min(tall, bottom + scrollY - from) / CELL;
      for (let y = first; y < end; y += 1) {
        for (
          let x = Math.max(0, Math.floor(left / CELL));
          x < Math.min(innerWidth, right) / CELL;
          x += 1
        ) {
          cells.add(y * across + x);
        }
      }
    };
    const clipped = ({ box, clip }) => ({
      bottom: Math.min(box.bottom, clip?.bottom ?? Infinity),
      left: Math.max(box.left, clip?.left ?? 0),
      right: Math.min(box.right, clip?.right ?? Infinity),
      top: Math.max(box.top, clip?.top ?? 0),
    });
    for (const word of words) mark(clipped(word));
    for (const element of document.querySelectorAll(
      "svg, input, select, textarea, button, .btn",
    )) {
      if (ours(element))
        mark(
          clipped({
            box: element.getBoundingClientRect(),
            clip: clipOf(element.parentElement),
          }),
        );
    }
    return cells.size / (across * Math.ceil(tall / CELL));
  };
  window.ARMORER_PROBE = () => {
    clips.clear();
    const example = document.querySelector(".example").getBoundingClientRect();
    const from = example.bottom + scrollY;
    const tall = Math.max(root.scrollHeight, innerHeight) - from;
    const words = wordsOf(document.body);
    const seen = words.filter(inWindow).length;
    const cut = words.filter(cutAcross);
    const inCode = ({ element }) => Boolean(element.closest("pre"));
    const fields = [
      ...document.querySelectorAll(
        "input:not([type=checkbox], [type=radio]), select",
      ),
    ].filter(
      (field) => ours(field) && field.scrollWidth > field.clientWidth + 1,
    );
    const lines = proseLines();
    const text = document.querySelector(
      ".opening > p:not(.acts), .panel .help",
    );
    const place = text?.getBoundingClientRect();
    return {
      cutCode: cut.filter(inCode).length,
      cutFields: fields.length,
      cutWords: cut.filter((word) => !inCode(word)).length,
      lineLongest: Math.max(0, ...lines),
      lineMiddle: middle(lines),
      overflow: Math.max(0, root.scrollWidth - innerWidth),
      seen,
      ...strokes(),
      tall: Math.round(tall),
      textAt: Math.round(place?.left ?? 0),
      textWide: Math.round(place?.width ?? 0),
      used: Math.round(used(words, tall, from) * 1000) / 10,
      words: words.length,
    };
  };
})();
