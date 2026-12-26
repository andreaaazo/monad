/*
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
*/

addEventListener(
  "keydown",
  ({ key }) => {
    if (key !== "Escape") return;
    for (const field of document.querySelectorAll(".detail input"))
      field.value = field.defaultValue;
  },
  true,
);
