// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

const ownStyle = "button, code, h1, h2, h3, h4, h5, h6, pre, th";

const unchanged = {
  filter: "none",
  opacity: "1",
  rotate: "none",
  scale: "none",
  transform: "none",
  zoom: "1",
};

const changesOf = (part) => {
  if (part === null) {
    return [];
  }
  const style = getComputedStyle(part);
  return [
    ...Object.keys(unchanged)
      .filter((property) => style[property] !== unchanged[property])
      .map((property) => `${property} ${style[property]}`),
    ...changesOf(part.parentElement),
  ];
};

const blockOf = (part) => {
  if (getComputedStyle(part).display.startsWith("inline")) {
    return blockOf(part.parentElement);
  }
  return part;
};

const isUnderlined = (part) =>
  part !== null &&
  ((getComputedStyle(part).textDecorationLine.includes("underline") &&
    part.closest("a") === null) ||
    isUnderlined(part.parentElement));

const classesOf = (part) => {
  const named = part.closest("[class*=type-]");
  const styled = part.closest(ownStyle);
  if (named === null || (styled !== null && !styled.contains(named))) {
    return "";
  }
  return [
    ...named.classList,
  ]
    .filter((name) => name.startsWith("type-"))
    .join(" ");
};

const countInto = (line, node) => {
  const letter = new Range();
  for (let place = 0; place < node.length; place += 1) {
    letter.setStart(node, place);
    letter.setEnd(node, place + 1);
    const { left, width } = letter.getBoundingClientRect();
    if (width > 0) {
      if (left <= line.left) {
        line.count = 0;
      }
      line.left = left;
      line.count += 1;
      line.most = Math.max(line.most, line.count);
    }
  }
};

const linesOf = (node, block) => {
  const words = new Range();
  words.selectNodeContents(node);
  const { bottom, top } = block.getBoundingClientRect();
  return [
    ...words.getClientRects(),
  ].map((line) => ({
    bottom: Math.min(line.bottom, bottom),
    left: line.left,
    right: line.right,
    top: Math.max(line.top, top),
  }));
};

globalThis.readTexts = (properties) => {
  const counted = new Map();
  const texts = [];
  const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  while (walker.nextNode()) {
    const { currentNode: node } = walker;
    if (node.data.trim() !== "") {
      const { parentElement: part } = node;
      const block = blockOf(part);
      const line = counted.get(block) ?? {
        count: 0,
        most: 0,
      };
      counted.set(block, line);
      countInto(line, node);
      const style = getComputedStyle(part);
      texts.push({
        changes: changesOf(part).join(", "),
        classes: classesOf(part),
        code: part.closest("code") !== null,
        drawn: part.checkVisibility({
          visibilityProperty: true,
        }),
        line,
        lines: linesOf(node, block),
        said: node.data.trim(),
        style: Object.fromEntries(
          properties.map((property) => [
            property,
            style.getPropertyValue(property),
          ]),
        ),
        underlined: isUnderlined(part),
      });
    }
  }
  return texts.map(({ line, ...text }) => ({
    ...text,
    longest: line.most,
  }));
};

globalThis.readTextsOnPaper = (properties) => {
  matchMedia("print").addEventListener("change", ({ matches }) => {
    if (matches) {
      globalThis.textsOnPaper = globalThis.readTexts(properties);
    }
  });
};
