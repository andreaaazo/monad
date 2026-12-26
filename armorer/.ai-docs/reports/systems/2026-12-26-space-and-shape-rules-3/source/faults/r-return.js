// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

addEventListener(
  "keydown",
  (event) =>
    event.key === "Escape" &&
    setTimeout(() => document.querySelector(".home").focus()),
  true,
);
