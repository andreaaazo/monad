// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { readdirSync, readFileSync, writeFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const here = dirname(fileURLToPath(import.meta.url));
const root = resolve(here, "..");
const { icons } = JSON.parse(readFileSync(`${here}/icons.json`, "utf8"));
export const versions = JSON.parse(
  readFileSync(`${root}/out/versions.json`, "utf8"),
);
export const body = (name) =>
  icons[name].source === "armorer"
    ? versions.now[name]
    : readFileSync(`${root}/set/${icons[name].file}.svg`, "utf8").replace(
        /^[\s\S]*?<svg[^>]*>|<\/svg>\s*$/g,
        "",
      );
export const names = Object.keys(icons);
export const draw = (inside) =>
  `<svg viewBox="0 0 16 16" fill="none">${inside}</svg>`;
export const box = (name, side = "") =>
  `<span class="icon${side && ` icon-${side}`}" aria-hidden="true" data-icon="${name}">${draw(body(name))}</span>`;
export const icon = (name, words, where) => {
  if (!words) return box(name);
  const { among_numbers, place } = icons[name];
  if ((where === "number" ? among_numbers : place) === "after")
    return `${words}${box(name, "after")}`;
  const said = where === "lone" ? `<span class="w">${words}</span>` : words;
  const both = `${box(name, "before")}${said}`;
  return [
    "first",
    "number",
  ].includes(where)
    ? both
    : `<span class="icon-hang">${both}</span>`;
};
export const grow = (html) =>
  html.replace(
    /\{\{(state|icon):([a-z]+)(?::([a-z]+))?(?:\|([\s\S]*?))?\}\}/g,
    (_, what, name, where, words) =>
      what === "state"
        ? `<span class="state icon-hang" data-kind="${name}">${box(name, "before")}${words}</span>`
        : icon(name, words, where),
  );
export const page = (name, css, inside) =>
  writeFileSync(
    `${root}/out/${name}.html`,
    `<!doctype html><!-- SPDX-FileCopyrightText: 2026 Andrea Zorzi --><!-- SPDX-License-Identifier: AGPL-3.0-or-later --><html lang="en" data-theme="light"><meta charset="utf-8"><title>${name}</title><link rel="stylesheet" href="../src/page.css"><style>${css}</style><body>${inside}</body></html>`,
  );
if (process.argv[1] === fileURLToPath(import.meta.url))
  for (const n of readdirSync(`${here}/pages`))
    writeFileSync(
      `${root}/out/${n}`,
      grow(readFileSync(`${here}/pages/${n}`, "utf8")),
    );
