// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

globalThis.reserve = () => {
  for (const one of document.querySelectorAll(".option, .tab, .go, .entry"))
    one.innerHTML = `<span class="word" data-word="${one.textContent}">${one.textContent}</span>`;
};
