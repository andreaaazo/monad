// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { readdirSync, readFileSync, writeFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const here = dirname(fileURLToPath(import.meta.url));
const root = resolve(here, "..");
const { icons } = JSON.parse(readFileSync(`${here}/icons.json`, "utf8"));
const versions = JSON.parse(readFileSync(`${root}/out/versions.json`, "utf8"));
export const chosen = "5";
export const signs = (key) =>
  versions[Object.keys(versions).find((k) => k.startsWith(key))];
const inner = (name) =>
  icons[name].source === "armorer"
    ? signs(chosen)[name]
    : readFileSync(`${root}/set/${icons[name].file}.svg`, "utf8").replace(
        /^[\s\S]*?<svg[^>]*>|<\/svg>\s*$/g,
        "",
      );
export const svg = (name) =>
  `<svg class="icon" viewBox="0 0 16 16" fill="none" aria-hidden="true" data-icon="${name}">${inner(name)}</svg>`;
export const icon = (name, words) => {
  if (!words) return svg(name);
  if (icons[name].place !== "after") {
    const [, first, rest] = words.match(/^(\S+)([\s\S]*)$/);
    return `<span class="icon-tie">${svg(name)}<span class="w">${first}</span></span>${rest ? `<span class="w">${rest}</span>` : ""}`;
  }
  const [, head, last] = words.match(/^([\s\S]*?)(\S+)$/);
  return `<span class="w">${head}</span><span class="icon-tie"><span class="w">${last}</span>${svg(name)}</span>`;
};
export const grow = (html) =>
  html.replace(
    /\{\{(state|icon):([a-z]+)(?::([a-z]+))?(?:\|([\s\S]*?))?\}\}/g,
    (_, what, name, where, words) =>
      what === "state"
        ? `<span class="state icon-hang" data-kind="${name}">${icon(name, words)}</span>`
        : icon(name, words),
  );
if (process.argv[1] === fileURLToPath(import.meta.url))
  for (const n of readdirSync(`${here}/pages`))
    writeFileSync(
      `${root}/out/${n}`,
      grow(readFileSync(`${here}/pages/${n}`, "utf8")),
    );
