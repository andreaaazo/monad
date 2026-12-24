// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { signs } from "./signs.mjs";

export { signs };

const SPACE = '<span class="sp">&nbsp;</span>';
const AFTER = new Set([
  "external",
  "next",
  "descending",
  "ascending",
  "open",
]);
export const state = (kind, words, where, svg) =>
  `<span class="state" data-kind="${kind}" data-where="${where}">${svg}${SPACE}<span class="w">${words}</span></span>`;
export const icon = (name, word, where, svg) => {
  const said = `<span class="w">${word}</span>`;
  return `<span class="icon" data-where="${where}">${AFTER.has(name) ? said + SPACE + svg : svg + SPACE + said}</span>`;
};
export const css = `/* SPDX-FileCopyrightText: 2026 Andrea Zorzi */
/* SPDX-License-Identifier: AGPL-3.0-or-later */
.state, .icon { display: inline; }
.state .i, .icon .i { display: inline-block; width: 1em; height: 1em; margin-block: 0; translate: none; vertical-align: -.140625em; }
.i:has(+ .sp) { margin-inline-end: .073em; }
.sp + .i { margin-inline-start: .073em; }
:has(> .state) { text-wrap: pretty; }
.state { display: inline-block; padding-left: 1.333em; text-indent: -1.333em; vertical-align: top; }
@container page (max-width: 78rem) { .short .sp { display: none; } }
`;
