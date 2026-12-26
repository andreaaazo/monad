// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

document.addEventListener(
  "click",
  ({ target }) =>
    target.closest(".sure") &&
    setTimeout(() => document.querySelector(".home").focus()),
);
