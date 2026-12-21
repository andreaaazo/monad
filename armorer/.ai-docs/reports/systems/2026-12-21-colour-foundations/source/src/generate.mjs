// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { mkdirSync, writeFileSync } from "node:fs";
import { hexOf, inGamut } from "./oklch.mjs";
import { loadResolver, resolveTokens } from "./resolve.mjs";

const root = new URL("..", import.meta.url).pathname;
const resolver = loadResolver(root + "tokens/armorer.resolver.json");
const themes = [
    "light",
    "dark",
  ],
  contexts = [
    "evidence",
    "product",
    "brand",
  ];
const roleView = (map) =>
  Object.fromEntries(
    [
      ...map,
    ]
      .filter(([k]) => k.startsWith("color."))
      .map(([k, t]) => {
        if (t.$type !== "color" || t.$value.colorSpace !== "oklch")
          throw new Error(`${k} is not an OKLCH colour`);
        const [L, C, H] = t.$value.components;
        if (!inGamut(L, C, H))
          throw new Error(`${k} is outside sRGB: ${L} ${C} ${H}`);
        return [
          k.replace(".$root", ""),
          {
            hex: hexOf(L, C, H),
            oklch: [
              L,
              C,
              H,
            ],
            ref: t.source,
          },
        ];
      }),
  );
const permutations = {};
for (const theme of themes)
  for (const context of contexts)
    permutations[`${theme}/${context}`] = roleView(
      resolveTokens(resolver, {
        context,
        theme,
      }),
    );
const same = (a, b) =>
  JSON.stringify(permutations[a]) === JSON.stringify(permutations[b]);
const views = {
  brand: permutations["dark/brand"],
  dark: permutations["dark/evidence"],
  light: permutations["light/evidence"],
};
const classes = {
  brand: [
    "light/brand",
    "dark/brand",
  ],
  dark: [
    "dark/evidence",
    "dark/product",
  ],
  light: [
    "light/evidence",
    "light/product",
  ],
};
for (const [view, keys] of Object.entries(classes))
  for (const k of keys)
    if (!same(k, keys[0])) throw new Error(`${k} differs from ${keys[0]}`);
mkdirSync(root + "out", {
  recursive: true,
});
writeFileSync(
  root + "out/permutations.json",
  JSON.stringify(permutations, null, 2) + "\n",
);
writeFileSync(root + "out/views.json", JSON.stringify(views, null, 2) + "\n");
const name = (k) => "--" + k.replaceAll(".", "-");
const block = (sel, view, indent) =>
  `${indent}${sel} {\n${Object.entries(view)
    .map(([k, e]) => `${indent}  ${name(k)}: ${e.hex};`)
    .join("\n")}\n${indent}}\n`;
const css =
  "/* SPDX-FileCopyrightText: 2026 Andrea Zorzi */\n/* SPDX-License-Identifier: AGPL-3.0-or-later */\n@layer armorer.theme, armorer.context;\n" +
  "@layer armorer.theme {\n" +
  block(':root, [data-theme="light"]', views.light, "  ") +
  block('[data-theme="dark"]', views.dark, "  ") +
  "  @media (prefers-color-scheme: dark) {\n" +
  block(':root:not([data-theme="light"])', views.dark, "    ") +
  "  }\n}\n" +
  "@layer armorer.context {\n" +
  block('[data-context="brand"]', views.brand, "  ") +
  "  [data-theme], [data-context] {\n    color: var(--color-text-primary);\n    background-color: var(--color-surface-page);\n  }\n}\n";
writeFileSync(root + "out/armorer.css", css);
console.log(
  `resolved 6 permutations from the files; roles ${Object.keys(views.light).length}; views equal by class`,
);
