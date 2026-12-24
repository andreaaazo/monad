// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { signs } from "./draw/signs.mjs";

export { signs };

const AFTER = new Set([
  "external",
  "next",
  "descending",
  "ascending",
  "open",
]);
const set = (name, words, svg) => {
  if (!AFTER.has(name)) return `${svg}<span class="w">${words}</span>`;
  const cut = words.lastIndexOf(" ") + 1,
    lead = cut ? `<span class="lead">${words.slice(0, cut)}</span>` : "";
  return `${lead}<span class="end"><span class="w">${words.slice(cut)}</span>${svg}</span>`;
};
const side = (name) => (AFTER.has(name) ? " after" : "");
export const state = (kind, words, where, svg) =>
  `<span class="state${side(kind)}" data-kind="${kind}" data-where="${where}">${set(kind, words, svg)}</span>`;
export const icon = (name, word, where, svg) =>
  `<span class="icon${side(name)}" data-where="${where}">${set(name, word, svg)}</span>`;
export const css = `/* SPDX-FileCopyrightText: 2026 Andrea Zorzi */
/* SPDX-License-Identifier: AGPL-3.0-or-later */
.state[data-where], .icon[data-where], .end { column-gap: calc(var(--i) / 2); }
.state.after, .icon.after { display: inline-block; text-wrap: pretty; }
.end { display: inline-flex; align-items: flex-start; white-space: nowrap; }
.end .w { align-self: baseline; }
.end .i { margin-top: calc((var(--lh) - var(--i)) / 2); }
a .icon .lead { text-decoration: underline; text-decoration-thickness: 1px; text-underline-offset: .2em; }
`;
