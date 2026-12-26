/*
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
*/

addEventListener(
  "keydown",
  (event) => {
    if (event.key === "Tab" && document.activeElement.matches(".entry"))
      event.stopImmediatePropagation();
  },
  true,
);
