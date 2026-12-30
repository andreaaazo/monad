// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

const page = document.documentElement;
const section = document.querySelector("section");
const question = document.querySelector("dialog");
const field = document.querySelector("input");
const swatch = document.querySelector("#swatch");
const title = document.querySelector(".type-title");
const product = document.querySelector("#product");
const rules = document.querySelector("#rules");
const asked = new URLSearchParams(location.search);
const names = asked.getAll("name");
const paper = matchMedia("print");

const everyContext = [
  "",
  "evidence",
  "product",
  "brand",
];

const combine = (contexts) =>
  [
    "",
    "light",
    "dark",
  ].flatMap((theme) =>
    contexts.map((context) => ({
      context,
      theme,
    })),
  );

const choose = (element, choice) => {
  for (const [name, value] of Object.entries(choice)) {
    element.setAttribute(`data-${name}`, value);
    if (value === "") {
      element.removeAttribute(`data-${name}`);
    }
  }
};

const draw = (element) => {
  const { backgroundColor, color } = getComputedStyle(element);
  return {
    ground: backgroundColor,
    ink: color,
  };
};

const lengthsOf = (element) =>
  Object.fromEntries(
    [
      ...element.computedStyleMap(),
    ]
      .filter(([name]) => name.startsWith("--") && !name.startsWith("--color-"))
      .map(([name, value]) => [
        name,
        String(value),
      ]),
  );

const look = (onPage, onSection) => {
  choose(page, onPage);
  choose(section, onSection);
  const colors = {};
  for (const name of names) {
    swatch.style.color = `var(${name}, red)`;
    colors[name] = draw(swatch).ink;
  }
  const nested = document.querySelector(
    "section:is([data-theme], [data-context])",
  );
  return {
    colors,
    drawn: draw(nested ?? page),
    field: draw(field),
    lengths: lengthsOf(section),
    page: onPage,
    paper: getComputedStyle(nested ?? page).printColorAdjust,
    product: product.textContent,
    section: onSection,
    title: `${getComputedStyle(title).fontSize} ${draw(title).ink}`,
  };
};

const lookInside = (onPage) => {
  let contexts = everyContext;
  if (onPage.context === "brand") {
    contexts = [
      "",
    ];
  }
  return combine(contexts).map((onSection) => look(onPage, onSection));
};

const lookEverywhere = () => combine(everyContext).flatMap(lookInside);

const looks = lookEverywhere();

product.textContent = ":root { color-scheme: light dark }";
const [none] = combine([
  "",
]);
looks.push(
  ...combine([
    "",
    "brand",
  ]).map((onPage) => look(onPage, none)),
);

const rule = "section { background-color: rgb(1, 2, 3); color: rgb(4, 5, 6) }";
const drawAfter = (text) => {
  product.textContent = text;
  return look(none, {
    context: "brand",
    theme: "dark",
  }).drawn;
};
const lookWith = (text) =>
  [
    text,
    `${asked.get("order")} @layer app { ${text} }`,
  ].flatMap((written) => {
    product.textContent = written;
    return combine(everyContext).map((onSection) => look(none, onSection));
  });
const products = {
  none: drawAfter(rule),
  ordered: drawAfter(`${asked.get("order")} @layer app { ${rule} }`),
  unordered: drawAfter(`@layer app { ${rule} }`),
};
product.textContent = "";

const read = (part) => {
  const [selector, property] = part.split(" ");
  const [host, pseudo] = selector.split("::");
  return getComputedStyle(
    section.querySelector(host),
    pseudo && `::${pseudo}`,
  ).getPropertyValue(property);
};
const dress = (parts, see) => {
  choose(page, none);
  return combine(everyContext).map((onSection) => {
    choose(section, onSection);
    return {
      parts: Object.fromEntries(
        parts.map((part) => [
          part,
          see(part),
        ]),
      ),
      section: onSection,
    };
  });
};
const dressBehindQuestion = () => {
  question.showModal();
  const seen = dress(asked.getAll("part"), read);
  question.close();
  return seen;
};
const focus = (part) => {
  section.querySelector(part.split(" ")[0]).focus();
  return read(part);
};
const drawnRules = asked
  .get("rules")
  .replaceAll(":active", ".pressed")
  .replaceAll(":hover", ".hovered");
rules.textContent = `${drawnRules} .wrong { border-color: rgb(1, 2, 3) }`;
const dressed = dressBehindQuestion();

const focused = {};
const focusOnce = () => {
  if (focused.rings || !document.hasFocus()) {
    return;
  }
  focused.rings = dress(asked.getAll("ring"), focus);
  rules.disabled = true;
  focused.nativeRings = dress(asked.getAll("ring"), focus);
  rules.disabled = false;
};
focusOnce();
addEventListener("focus", focusOnce);
addEventListener("load", focusOnce);

const system = {};
for (const name of asked.getAll("system")) {
  swatch.style.backgroundColor = name;
  system[name] = draw(swatch).ground;
}

const prefersDark = matchMedia("(prefers-color-scheme: dark)").matches;
paper.addEventListener("change", ({ matches }) => {
  if (matches) {
    const printed = lookEverywhere();
    const dressedOnPaper = dressBehindQuestion();
    const inks =
      ':root, [data-context="brand"] { --color-state-error: light-dark(rgb(1, 2, 3), rgb(7, 8, 9)); --color-text-primary: rgb(4, 5, 6) }';
    const inkedOnPaper = lookWith(inks);
    rules.textContent = `${drawnRules} ${asked.get("kept")}`;
    const keptOnPaper = lookWith(":root { --color-state-error: rgb(1, 2, 3) }");
    globalThis.report = {
      dressed,
      dressedOnPaper,
      inkedOnPaper,
      keptOnPaper,
      looks,
      prefersDark,
      printed,
      products,
      system,
      ...focused,
    };
  }
});
