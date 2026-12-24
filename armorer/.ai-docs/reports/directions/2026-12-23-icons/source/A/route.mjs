// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
const line = 'stroke="currentColor" stroke-width="1.5"';
const plate =
  "M4.954 1.146A0.5 0.5 0 0 1 5.308 1L10.692 1A0.5 0.5 0 0 1 11.046 1.146L14.854 4.954A0.5 0.5 0 0 1 15 5.308L15 10.692A0.5 0.5 0 0 1 14.854 11.046L11.046 14.854A0.5 0.5 0 0 1 10.692 15L5.308 15A0.5 0.5 0 0 1 4.954 14.854L1.146 11.046A0.5 0.5 0 0 1 1 10.692L1 5.308A0.5 0.5 0 0 1 1.146 4.954Z";
const cross =
  "M8 6.939L10.139 4.8L11.2 5.861L9.061 8L11.2 10.139L10.139 11.2L8 9.061L5.861 11.2L4.8 10.139L6.939 8L4.8 5.861L5.861 4.8Z";
export const signs = {
  error: `<path fill="currentColor" fill-rule="evenodd" d="${plate}${cross}"/>`,
  information: `<rect ${line} x="1.75" y="3.25" width="12.5" height="9.5" rx="1.25"/><path fill="currentColor" d="M7.25 4.875h1.5v1.5h-1.5zM7.25 7.375h1.5v3.75h-1.5z"/>`,
  success: `<circle ${line} cx="8" cy="8" r="6.25"/><path ${line} d="M5.1 8.2l2 2 3.8-4.2"/>`,
  warning: `<path ${line} stroke-linejoin="round" d="M8 1.9l6.35 11.85H1.65z"/><path fill="currentColor" d="M7.25 6.25h1.5v3.25h-1.5zM7.25 10.5h1.5V12h-1.5z"/>`,
};
const AFTER = new Set([
  "external",
  "next",
  "descending",
  "ascending",
  "open",
]);
export const icon = (name, word, where, svg) => {
  if (!AFTER.has(name))
    return `<span class="icon" data-where="${where}">${svg}<span class="w">${word}</span></span>`;
  const cut = word.lastIndexOf(" ") + 1;
  const lead = cut ? `<span class="lead">${word.slice(0, cut)}</span>` : "";
  return `<span class="icon after" data-where="${where}">${lead}<span class="end"><span class="w">${word.slice(cut)}</span>${svg}</span></span>`;
};
export const css = `/* SPDX-FileCopyrightText: 2026 Andrea Zorzi */
/* SPDX-License-Identifier: AGPL-3.0-or-later */
.icon.after { display: inline-block; }
.icon .end { display: inline-flex; align-items: center; column-gap: .5rem; white-space: nowrap; }
.icon .end .w { align-self: baseline; }
a .icon .lead { text-decoration: underline; text-decoration-thickness: 1px; text-underline-offset: .2em; }
`;
