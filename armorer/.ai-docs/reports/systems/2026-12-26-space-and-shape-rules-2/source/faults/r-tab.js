// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

addEventListener(
  "keydown",
  (event) => event.key === "Tab" && event.stopImmediatePropagation(),
  true,
);
for (const part of document.querySelectorAll("body > header, main"))
  Object.defineProperty(part, "inert", {
    set() {},
  });
