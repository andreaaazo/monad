// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";
import { load } from "./resolve.mjs";

const licence = fs
  .readFileSync(new URL("../F/tokens.css", import.meta.url), "utf8")
  .trim();
const [folder, out] = process.argv.slice(2);
const { resolve } = load(folder);
const colour = ({ components: [l, c, h] }) => `oklch(${l} ${c} ${h})`;
const time = ({ value, unit }) => `${value}${unit}`;
export const lines = (view, keep) =>
  Object.entries(view)
    .filter(([name]) => !name.startsWith("primitive.") && keep(name))
    .flatMap(([name, { type, value }]) => {
      const property = `--${name.replaceAll(".", "-")}`;
      if (type === "color")
        return [
          `${property}: ${colour(value)};`,
        ];
      if (type === "dimension")
        return [
          `${property}: ${value.value}${value.unit};`,
        ];
      if (type === "transition")
        return [
          `${property}-duration: ${time(value.duration)};`,
          `${property}-delay: ${time(value.delay)};`,
          `${property}-curve: cubic-bezier(${value.timingFunction.join(", ")});`,
          `${property}: var(${property}-duration) var(${property}-curve) var(${property}-delay);`,
        ];
      throw new Error(`${name} is a ${type}`);
    })
    .map((line) => `  ${line}`)
    .join("\n");
const isColour = (name) => name.startsWith("color.");
const isMotion = (name) => name.startsWith("motion.");
const varies = (name) =>
  isMotion(name) && !/^motion\.(fade|line\.(clearance|rest|width))/.test(name);
const block = (selector, view, keep) =>
  `${selector} {\n${lines(view, keep)}\n}`;
const css = [
  licence,
  "@layer theme, context, preference;",
  "@layer theme {",
  block(
    ':root, [data-theme="light"]',
    resolve({
      theme: "light",
    }),
    isColour,
  ),
  `@media (prefers-color-scheme: dark) {\n${block(
    ":root:not([data-theme])",
    resolve({
      theme: "dark",
    }),
    isColour,
  )}\n}`,
  block(
    '[data-theme="dark"]',
    resolve({
      theme: "dark",
    }),
    isColour,
  ),
  "}",
  "@layer context {",
  block(":root", resolve({}), (name) => isMotion(name) && !varies(name)),
  block(':root, [data-context="evidence"]', resolve({}), varies),
  block(
    '[data-context="product"]',
    resolve({
      context: "product",
    }),
    varies,
  ),
  block(
    '[data-context="brand"]',
    resolve({
      context: "brand",
    }),
    (name) => isColour(name) || varies(name),
  ),
  "}",
  "@layer preference {",
  `@media (prefers-reduced-motion: reduce) {\n${block(
    ":root, [data-context]",
    resolve({
      motion: "reduced",
    }),
    varies,
  )}\n}`,
  block(
    ':root[data-motion="reduced"], [data-motion="reduced"] [data-context]',
    resolve({
      motion: "reduced",
    }),
    varies,
  ),
  "}",
  "",
].join("\n");
fs.writeFileSync(out, css);
