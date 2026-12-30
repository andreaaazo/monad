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

const boxOf = (part) => part.getBoundingClientRect();

const lettersOf = (part) => {
  const letters = new Range();
  letters.selectNodeContents(part);
  return letters.getBoundingClientRect();
};

const lineOf = (part) => Number.parseFloat(getComputedStyle(part).lineHeight);

const measureResult = ({ children }) => {
  const [{ firstElementChild: claim }, proof] = children;
  const pen = document.createElement("canvas").getContext("2d");
  pen.font = getComputedStyle(proof).font;
  const capital = pen.measureText("H");
  const line = lineOf(proof);
  const base =
    (line + capital.fontBoundingBoxAscent - capital.fontBoundingBoxDescent) / 2;
  const value = boxOf(claim);
  const lines = boxOf(proof);
  const { left, right } = lettersOf(claim);
  return {
    above: value.top - (lines.top + base - capital.actualBoundingBoxAscent),
    apart: Math.max(lines.left - right, lines.top - value.bottom),
    below: value.bottom - (lines.bottom - line + base),
    height: value.height,
    indent: left - lines.left,
  };
};

const widthOfTable = () => {
  const free = document.querySelector("table").cloneNode(true);
  free.style = "position: absolute; margin: 0; width: max-content";
  document.body.append(free);
  const { width } = boxOf(free);
  free.remove();
  return width;
};

const measureTable = () => {
  const [head, first, second] = document.querySelectorAll("tr");
  const [name, figure] = first.children;
  const rows = boxOf(figure).top >= boxOf(name).bottom;
  let lines = lineOf(figure);
  if (rows) {
    lines += lineOf(name);
  }
  return {
    figure: lettersOf(figure).right,
    head: lettersOf(head.lastElementChild).right,
    row: boxOf(second).top - boxOf(first).top - lines,
    rows,
    table: widthOfTable(),
  };
};

const measure = () => {
  const results = [
    ...document.querySelectorAll(".result"),
  ];
  const [first, second] = results;
  const page = boxOf(document.body);
  const table = measureTable();
  const parts = [
    "h1",
    "th",
    "pre>code",
  ];
  if (table.rows) {
    parts.push("td");
  }
  const starts = Object.fromEntries(
    parts.map((part) => [
      part,
      lettersOf(document.querySelector(part)).left,
    ]),
  );
  return {
    ...table,
    body: page.width,
    left: page.left,
    next: boxOf(second).top - boxOf(first).bottom,
    results: results.map(measureResult),
    room: document.documentElement.clientWidth,
    starts: {
      ...starts,
      proof: boxOf(first.lastElementChild).left,
      second: boxOf(second.lastElementChild).left,
    },
  };
};

const widthsOfProofs = () => {
  const [first, second] = document.querySelectorAll(".result");
  first.append(...second.cloneNode(true).children);
  return [
    ...document.querySelectorAll(".result > :not(.claim-box)"),
  ].map((proof) => boxOf(proof).width);
};

globalThis.readExample = (parts) => {
  document.body.append(
    wear("button", "type-label", "Run it again"),
    ...[
      "dd",
      "li",
      "p",
    ].map((name) => wear(name, "", long)),
    ...[
      "",
      "type-title",
    ].map((name) => {
      const field = wear("div", name, long);
      field.contentEditable = "true";
      field.append(wear("p", "type-body", long));
      return field;
    }),
    ...[
      "",
      "type-title",
    ].map((name) => {
      const sent = wear("textarea", name, long);
      sent.cols = 1;
      sent.disabled = true;
      return sent;
    }),
    wear("textarea", "", long),
  );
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
  document.querySelector(".result > :not(.claim-box)").append(` ${long}`);
  return {
    ...measured,
    over:
      document.documentElement.scrollWidth -
      document.documentElement.clientWidth,
    parts: Object.fromEntries(read),
    proofs: widthsOfProofs(),
  };
};

globalThis.readOnPaper = (parts) => {
  matchMedia("print").addEventListener("change", ({ matches }) => {
    if (matches) {
      globalThis.onPaper = globalThis.readExample(parts);
    }
  });
};
