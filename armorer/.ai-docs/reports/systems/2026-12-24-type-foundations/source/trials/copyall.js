// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

(() => {
  const s = getSelection();
  return JSON.stringify(
    [
      ...document.querySelectorAll("pre"),
    ].map((p) => {
      const r = document.createRange();
      r.selectNodeContents(p);
      s.removeAllRanges();
      s.addRange(r);
      return s.toString();
    }),
  );
})();
