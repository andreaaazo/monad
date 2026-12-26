// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

addEventListener(
  "keydown",
  ({ key }) => {
    if (
      key === "Escape" &&
      document.querySelector(".dialog [aria-expanded=true]")
    )
      document.querySelector(".dialog .keep").click();
  },
  true,
);
