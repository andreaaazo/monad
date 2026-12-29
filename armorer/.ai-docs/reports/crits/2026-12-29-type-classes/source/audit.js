// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

(() => {
  const read = [];
  for (const element of document.querySelectorAll("body, body *")) {
    const own = [
      ...element.childNodes,
    ].some((node) => node.nodeType === 3 && node.data.trim());
    const box = element.getBoundingClientRect();
    if (!own || box.width === 0) {
      continue;
    }
    const style = getComputedStyle(element);
    read.push({
      family: style.fontFamily.split(",")[0].replaceAll('"', ""),
      figures: style.fontVariantNumeric,
      ink: style.color,
      ligatures: style.fontVariantLigatures,
      line: Math.round(Number.parseFloat(style.lineHeight) * 10) / 10,
      size: style.fontSize,
      spacing: style.letterSpacing,
      tag: element.tagName,
      text: element.textContent.trim().replace(/\s+/g, " ").slice(0, 40),
      trim: style.textBoxTrim,
      weight: style.fontWeight,
      wrap: style.textWrapStyle,
    });
  }
  return JSON.stringify(read);
})();
