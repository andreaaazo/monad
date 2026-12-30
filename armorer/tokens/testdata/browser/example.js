// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

const long = "nixosConfigurations.workstation.config.system.build.toplevel";

const wear = (name, style, text) => {
  const element = document.createElement(name);
  element.className = style;
  element.textContent = text;
  return element;
};

const measure = () => {
  const [{ firstElementChild: claim }, proof] =
    document.querySelector(".result").children;
  const { font, lineHeight } = getComputedStyle(proof);
  const line = Number.parseFloat(lineHeight);
  const pen = document.createElement("canvas").getContext("2d");
  pen.font = font;
  const capital = pen.measureText("H");
  const base =
    (line + capital.fontBoundingBoxAscent - capital.fontBoundingBoxDescent) / 2;
  const value = claim.getBoundingClientRect();
  const lines = proof.getBoundingClientRect();
  const letters = new Range();
  letters.selectNodeContents(claim);
  const { left, right } = letters.getBoundingClientRect();
  const [, first, second] = document.querySelectorAll("tr");
  const cell = getComputedStyle(first.querySelector("td"));
  return {
    above: value.top - (lines.top + base - capital.actualBoundingBoxAscent),
    apart: Math.max(lines.left - right, lines.top - value.bottom),
    below: value.bottom - (lines.bottom - line + base),
    indent: left - lines.left,
    row:
      second.getBoundingClientRect().top -
      first.getBoundingClientRect().top -
      Number.parseFloat(cell.lineHeight),
  };
};

globalThis.readExample = (parts) => {
  document.body.append(wear("button", "type-label", "Run it again"));
  const read = parts.map((part) => {
    const [selector, property] = part.split(" ");
    return [
      part,
      getComputedStyle(document.querySelector(selector)).getPropertyValue(
        property,
      ),
    ];
  });
  const measured = measure();
  document.querySelector("td").append(wear("code", "type-code", long));
  document.querySelector("pre>code").textContent = `task bench:boot -- ${long}`;
  return {
    ...measured,
    parts: Object.fromEntries(read),
    width: document.documentElement.scrollWidth,
  };
};

globalThis.readOnPaper = (parts) => {
  matchMedia("print").addEventListener("change", ({ matches }) => {
    if (matches) {
      globalThis.onPaper = globalThis.readExample(parts);
    }
  });
};
