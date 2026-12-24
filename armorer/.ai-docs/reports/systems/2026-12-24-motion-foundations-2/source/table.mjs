// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { expect, tell } from "./acts.mjs";
import { end, open } from "./lab.mjs";

const A = "cubic-bezier(0.2, 0.7, 0.2, 1)";
const G = "cubic-bezier(0.25, 0, 0.2, 1)";
const transition = (name, duration, delay, curve) => ({
  [`${name}-curve`]: curve,
  [`${name}-delay`]: `${delay}ms`,
  [`${name}-duration`]: `${duration}ms`,
});
const always = {
  ...transition("fade", 100, 0, A),
  "line-clearance": "4px",
  "line-rest-1": "1px",
  "line-rest-2": "4px",
  "line-rest-3": "10px",
  "line-width": "1px",
};
const still = {
  ...always,
  ...transition("arrive", 0, 0, A),
  ...transition("leave", 0, 0, A),
  ...transition("signature-gather", 0, 0, G),
  ...transition("signature-light", 0, 0, G),
  ...transition("signature-settle", 0, 0, G),
  "line-start-1": "1px",
  "line-start-2": "4px",
  "line-start-3": "10px",
};
const product = {
  ...still,
  ...transition("arrive", 240, 0, A),
  ...transition("leave", 160, 0, A),
  "line-start-1": "8px",
  "line-start-2": "17px",
  "line-start-3": "28px",
};
const brand = {
  ...product,
  ...transition("signature-gather", 1820, 0, G),
  ...transition("signature-light", 1560, 260, G),
  ...transition("signature-settle", 780, 1820, G),
};
const DOSE = {
  brand,
  evidence: still,
  product,
};
const INK = "oklch(0.2 0.0121 278.34)";
const MIST = "oklch(0.95 0.0055 312.81)";
const FLUX = "oklch(0.619587963 0.072021312 273.81)";
const PALE = "oklch(0.72 0.05 273.81)";
const COLOUR = {
  brand: {
    "border-structure": PALE,
    "mark-change": MIST,
    "surface-page": "oklch(0.1015 0.0087 273.81)",
  },
  dark: {
    "border-structure": PALE,
    "mark-change": MIST,
    "surface-page": "oklch(0.19 0.0118 277.88)",
  },
  light: {
    "border-structure": FLUX,
    "mark-change": INK,
    "surface-page": "oklch(0.96 0.0053 313.27)",
  },
};
const CONTEXTS = [
  undefined,
  "evidence",
  "product",
  "brand",
];
const THEMES = [
  undefined,
  "light",
  "dark",
];
for (const motion of [
  "full",
  "reduced",
  "chosen",
])
  for (const system of [
    "light",
    "dark",
  ]) {
    const page = await open({
      motion: motion === "reduced" ? "reduced" : "full",
      page: "bare.html",
      system,
    });
    for (const context of CONTEXTS)
      for (const theme of THEMES)
        for (const inner of CONTEXTS)
          for (const shade of THEMES) {
            if (context === "brand" && (inner || shade)) continue;
            const dose =
              motion === "full" ? DOSE[inner ?? context ?? "evidence"] : still;
            const look =
              (inner ?? context) === "brand"
                ? "brand"
                : (shade ?? theme ?? system);
            const got = await page.evaluate(
              ([page, part, names, colours]) => {
                const root = document.documentElement;
                const set = (element, { context, theme, motion }) => {
                  for (const [name, value] of Object.entries({
                    context,
                    motion,
                    theme,
                  }))
                    if (value) element.dataset[name] = value;
                    else delete element.dataset[name];
                };
                set(root, page);
                const section = document.createElement("section");
                set(section, part);
                document.body.append(section);
                const style = getComputedStyle(section);
                const values = Object.fromEntries(
                  names.map((name) => [
                    name,
                    style.getPropertyValue(`--motion-${name}`).trim(),
                  ]),
                );
                const seen = Object.fromEntries(
                  colours.map((name) => [
                    name,
                    style.getPropertyValue(`--color-${name}`).trim(),
                  ]),
                );
                section.remove();
                return {
                  seen,
                  values,
                };
              },
              [
                {
                  context,
                  motion: motion === "chosen" ? "reduced" : undefined,
                  theme,
                },
                {
                  context: inner,
                  theme: shade,
                },
                Object.keys(dose),
                Object.keys(COLOUR.light),
              ],
            );
            const where = `${motion}, ${system}, ${context} ${theme}, inside ${inner} ${shade}`;
            for (const [name, value] of Object.entries(dose))
              expect(`${where}: ${name}`, got.values[name], value);
            for (const n of motion === "full"
              ? []
              : [
                  1,
                  2,
                  3,
                ])
              expect(
                `${where}: line ${n} starts where it rests`,
                got.values[`line-start-${n}`],
                got.values[`line-rest-${n}`],
              );
            for (const [name, value] of Object.entries(COLOUR[look]))
              expect(`${where}: ${name}`, got.seen[name], value);
          }
    await page.close();
  }
tell("the signed table, in every page and section");
await end();
