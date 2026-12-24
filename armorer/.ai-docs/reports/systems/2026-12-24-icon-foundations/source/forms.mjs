// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { svg } from "./build.mjs";

mkdirSync("out/forms", {
  recursive: true,
});
const names = [
  "error",
  "copy",
  "retry",
  "external",
];
const inner = Object.fromEntries(
  names.map((n) => [
    n,
    svg(n).replace(/^<svg[^>]*>|<\/svg>$/g, ""),
  ]),
);
const file = (n) =>
  `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none">${inner[n]}</svg>`;
for (const n of names) writeFileSync(`out/forms/${n}.svg`, file(n));
writeFileSync(
  "out/forms/sprite.svg",
  `<svg xmlns="http://www.w3.org/2000/svg">${names.map((n) => `<symbol id="${n}" viewBox="0 0 16 16" fill="none">${inner[n]}</symbol>`).join("")}</svg>`,
);
const forms = {
  "A mask in the style": (n) =>
    `<span class="icon mask" style="mask-image:url('data:image/svg+xml,${encodeURIComponent(file(n))}')"></span>`,
  "An image": (n) => `<img class="icon" alt="" src="forms/${n}.svg">`,
  "In the page": (n) => svg(n),
  "One file, used by name": (n) =>
    `<svg class="icon" aria-hidden="true"><use href="forms/sprite.svg#${n}"/></svg>`,
};
const words = {
  copy: "Copy",
  error: "Not loaded",
  external: "On GitHub",
  retry: "Try again",
};
const part = ([title, f]) => {
  const tie = (n) =>
    `<span class="icon-tie">${f(n)}<span>${words[n]}</span></span>`;
  return `<section><h2>${title}</h2><p class="state" data-kind="error">${tie("error")}</p><p><button class="btn">${tie("copy")}</button></p><p><button class="btn first">${tie("retry")}</button></p><p><a href="#">${tie("external")}</a></p></section>`;
};
writeFileSync(
  "out/forms.html",
  `<!doctype html><!-- SPDX-FileCopyrightText: 2026 Andrea Zorzi --><!-- SPDX-License-Identifier: AGPL-3.0-or-later --><html lang="en"><meta charset="utf-8"><title>Forms</title><link rel="stylesheet" href="../src/page.css"><style>@page{size:A4;margin:12mm}main{display:grid;grid-template-columns:repeat(4,1fr);column-gap:2rem;padding:1.5rem 2rem}h2{font-size:1.25rem;margin-bottom:.75rem}p{margin-top:.5rem}.mask{display:inline-block;background:currentColor;mask-size:100% 100%}</style><body><main>${Object.entries(forms).map(part).join("")}</main></body></html>`,
);
