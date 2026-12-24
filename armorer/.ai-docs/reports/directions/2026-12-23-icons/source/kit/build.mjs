// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { readdirSync, readFileSync, writeFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";

const kit = dirname(fileURLToPath(import.meta.url));
const route = resolve(process.argv[2]);
const own = await import(pathToFileURL(`${route}/route.mjs`));
const FILES = {
  ascending: "arrow-up",
  check: "check-mark",
  close: "cross",
  copy: "copy",
  delete: "delete",
  descending: "arrow-down",
  download: "download",
  external: "link-external",
  menu: "menu",
  next: "arrow-right",
  open: "chevron-down",
  previous: "arrow-left",
  retry: "retry",
  search: "search",
};
const wrap = (name, body) =>
  `<svg class="i" data-i="${name}" viewBox="0 0 16 16" fill="none" aria-hidden="true">${body}</svg>`;
const drawn = (name) =>
  own.signs[name]
    ? wrap(name, own.signs[name])
    : wrap(
        name,
        readFileSync(`${kit}/icons/${FILES[name]}.svg`, "utf8")
          .replace(/^[\s\S]*?<svg[^>]*>|<\/svg>\s*$/g, "")
          .replace(/currentcolor/g, "currentColor"),
      );
const AFTER = new Set([
  "external",
  "next",
  "descending",
  "ascending",
  "open",
]);
const state =
  own.state ??
  ((kind, words, where, svg) =>
    `<span class="state" data-kind="${kind}" data-where="${where}">${svg}<span class="w">${words}</span></span>`);
const icon =
  own.icon ??
  ((name, word, where, svg) =>
    `<span class="icon" data-where="${where}">${AFTER.has(name) ? "" : svg}<span class="w">${word}</span>${AFTER.has(name) ? svg : ""}</span>`);
writeFileSync(`${route}/route.css`, own.css ?? "");
writeFileSync(`${route}/signs.json`, JSON.stringify(own.signs));
const grow = (html) =>
  html.replace(
    /\{\{(state|icon|mark):([a-z]+)(?::([a-z]+))?(?:\|([\s\S]*?))?\}\}/g,
    (_, what, name, where, words) =>
      what === "mark"
        ? drawn(name)
        : what === "state"
          ? state(name, words, where, drawn(name))
          : icon(name, words, where, drawn(name)),
  );
for (const [from, to] of [
  [
    `${kit}/pages`,
    route,
  ],
  [
    `${route}/pages`,
    route,
  ],
]) {
  let names = [];
  try {
    names = readdirSync(from);
  } catch {
    if (from.startsWith(kit)) throw new Error("no pages");
  }
  for (const n of names.filter((x) => x.endsWith(".html")))
    writeFileSync(`${to}/${n}`, grow(readFileSync(`${from}/${n}`, "utf8")));
}
const each = (list, px) =>
  list
    .map((n) =>
      drawn(n).replace("<svg ", `<svg style="width:${px}px;height:${px}px" `),
    )
    .join("");
const four = [
    "error",
    "warning",
    "success",
    "information",
  ],
  rest = Object.keys(FILES);
const words = {
  error: "Not loaded",
  information: "Only seconds",
  success: "Copied",
  warning: "Only 3 boots",
};
const block = (
  theme,
) => `<section data-theme="${theme}"><div class="big">${each(four, 128)}</div>
<div class="rows"><p>${four.map((k) => `${state(k, words[k], "list", drawn(k))}`).join(" ")}</p><p class="set">${each(four, 18)}${each(rest, 18)}</p><p class="set">${each(four, 16)}<b></b>${each(four, 18)}<b></b>${each(four, 20)}<b></b><span class="soft">${each(four, 18)}</span><b></b><span class="grey">${each(four, 18)}</span></p></div></section>`;
writeFileSync(
  `${route}/signs.html`,
  `<!doctype html>
<!-- SPDX-FileCopyrightText: 2026 Andrea Zorzi -->
<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->
<html lang="en" data-theme="light"><head><meta charset="utf-8"><title>The four signs</title><link rel="stylesheet" href="../kit/type.css"><link rel="stylesheet" href="../kit/icons.css"><link rel="stylesheet" href="route.css"><style>
body{container-type:normal;width:1440px}section{display:grid;grid-template-columns:600px 1fr;padding:44px 48px;align-items:center;column-gap:24px}.big{display:flex;gap:20px}.rows{display:grid;row-gap:28px}.rows p{display:flex;gap:22px;align-items:center}.set{gap:12px!important}.set b{width:10px}.soft{display:flex;gap:12px;filter:blur(1px)}.grey{display:flex;gap:12px;color:#777}</style></head><body>${block("light")}${block("dark")}</body></html>`,
);
console.log("built", route);
