// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

const { told } = globalThis;
globalThis.told = (...news) => {
  told(...news);
  setTimeout(() => document.querySelector(".title").append(" "));
};
