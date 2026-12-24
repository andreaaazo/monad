// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { writeFileSync } from "node:fs";
import { grow } from "./build.mjs";

const sample = grow(
  '<p>{{state:error|Not loaded: the file of this run was not found.}}</p><p>{{state:warning|Another processor than Boot.}}</p><p class="acts"><button class="btn">{{icon:retry|Try again}}</button><button class="btn">{{icon:delete|Delete}}</button></p><p><a href="#">{{icon:external|The script, on GitHub}}</a></p><p><a href="#">{{icon:next|Disks}}</a></p>',
);
const column = (title, css) =>
  `<section style="${css}"><h2>${title}</h2>${sample}</section>`;
const page = (name, columns, extra = "") =>
  writeFileSync(
    `out/${name}.html`,
    `<!doctype html><!-- SPDX-FileCopyrightText: 2026 Andrea Zorzi --><!-- SPDX-License-Identifier: AGPL-3.0-or-later --><html lang="en" data-theme="light"><meta charset="utf-8"><title>${name}</title><link rel="stylesheet" href="../src/page.css"><style>main{display:grid;grid-template-columns:repeat(3,22rem);column-gap:4rem;padding:2rem 4rem}h2{margin-bottom:1rem}p{margin-top:.75rem}.icon{inline-size:var(--size,1em);block-size:var(--size,1em);vertical-align:round((1cap - var(--size,1em))/2,1px)}.icon-hang{padding-inline-start:calc(var(--size,1em) + var(--icon-gap)*1em);text-indent:calc(-1*(var(--size,1em) + var(--icon-gap)*1em))}${extra}</style><body><main>${columns.join("")}</main></body></html>`,
  );
page("size", [
  column("The body, 1 em", "--size:1em"),
  column("1.125 em", "--size:1.125em"),
  column("1.25 em", "--size:1.25em"),
]);
page("gap", [
  column("A quarter, 0.25 em", "--icon-gap:.25"),
  column("Eight pixels at 18, 0.4444 em", "--icon-gap:.4444"),
  column("Two thirds, 0.6667 em", "--icon-gap:.6667"),
]);
