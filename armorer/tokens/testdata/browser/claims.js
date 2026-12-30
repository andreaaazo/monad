// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

const proofLines = [
  "Median of",
  "three boots",
  "of a virtual",
  "machine",
];

const pair = ({ context, count, model, name, value }) => {
  const own = model.cloneNode(true);
  const [{ firstElementChild: claim }, proof] = own.children;
  own.dataset.context = context;
  own.dataset.lines = count;
  claim.className = name;
  claim.textContent = value;
  proof.replaceChildren(
    ...proofLines.slice(0, count).flatMap((line) => [
      line,
      document.createElement("br"),
    ]),
  );
  return own;
};

const naturalWidths = (pairs) => {
  const free = pairs.map(([{ firstElementChild: claim }]) => {
    const own = claim.cloneNode(true);
    own.style = "position: absolute; text-fit: none; width: max-content";
    claim.after(own);
    return own;
  });
  const widths = free.map((own) => own.getBoundingClientRect().width);
  for (const own of free) {
    own.remove();
  }
  return widths;
};

const measureClaims = () => {
  const { clientWidth, scrollWidth } = document.documentElement;
  const ruler = document.createElement("i");
  ruler.className = "type-proof";
  ruler.style = "display: block; height: 1cap";
  document.body.append(ruler);
  const capital = ruler.getBoundingClientRect().height;
  ruler.remove();
  const pairs = [
    ...document.querySelectorAll("[data-lines]"),
  ];
  const naturals = naturalWidths(pairs.map(({ children }) => children));
  return pairs.map((own, index) => {
    const [box, proof] = own.children;
    const claim = box.firstElementChild;
    const letters = new Range();
    letters.selectNodeContents(claim);
    const { left, right } = letters.getBoundingClientRect();
    const { bottom, height, top } = claim.getBoundingClientRect();
    const column = box.getBoundingClientRect();
    const read = proof.getBoundingClientRect();
    const lines = Number(own.dataset.lines);
    const line = read.height / lines;
    return {
      apart: read.top - bottom,
      column: column.width,
      context: own.dataset.context,
      height,
      left,
      lines,
      name: claim.className,
      natural: naturals[index],
      offset: top - read.top - (line - capital) / 2,
      over: scrollWidth - clientWidth,
      proof: read.height - line + capital,
      read: read.width,
      right,
      room: clientWidth,
      seam: read.left,
      start: column.left,
      two: line + capital,
      value: claim.textContent,
    };
  });
};

globalThis.readClaims = ({ contexts, lines, names, reader, values }) => {
  const model = document.querySelector(".result");
  const spacing = document.createElement("style");
  spacing.textContent = reader;
  document.head.append(spacing);
  document.body.className = "type-heading";
  document.body.replaceChildren(
    ...contexts.flatMap((context) =>
      names.flatMap((name) =>
        lines.flatMap((count) =>
          values.map((value) =>
            pair({
              context,
              count,
              model,
              name,
              value,
            }),
          ),
        ),
      ),
    ),
  );
  matchMedia("print").addEventListener("change", ({ matches }) => {
    if (matches) {
      globalThis.claimsOnPaper = measureClaims();
    }
  });
  return measureClaims();
};
