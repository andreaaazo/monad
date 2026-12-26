/*
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
*/

addEventListener(
  "click",
  (event) => {
    const entry = event.target.closest(".entry");
    if (entry?.innerText.trim() === "Open") event.stopPropagation();
  },
  true,
);
