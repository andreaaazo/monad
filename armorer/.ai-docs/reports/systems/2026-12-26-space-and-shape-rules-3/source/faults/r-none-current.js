// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

document.addEventListener("click", ({ target }) => {
  if (target.closest(".every-file"))
    setTimeout(() => {
      document.querySelector("[aria-current=true]").ariaCurrent = null;
    });
});
