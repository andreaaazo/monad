// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

(() => {
  const root = document.documentElement;
  const before = root.scrollWidth;
  const said = document.querySelector(".RESULT")?.textContent ?? "";
  document.querySelector(".RESULT")?.remove();
  const alone = root.scrollWidth;
  const own = document.createElement("style");
  own.textContent =
    ".type-code, .type-data { overflow-wrap: anywhere } pre { white-space: pre-wrap }";
  document.head.append(own);
  return `${said}\nwith its answer ${before}, alone ${alone}, and with anywhere and pre-wrap ${root.scrollWidth}`;
})();
