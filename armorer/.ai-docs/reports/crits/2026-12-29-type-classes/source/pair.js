// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

(() => {
  const said = [];
  for (const row of document.querySelectorAll(".result")) {
    const [claim, proof] = row.children;
    const one = claim.getBoundingClientRect();
    const two = proof.getBoundingClientRect();
    const line = Number.parseFloat(getComputedStyle(proof).lineHeight);
    const size = Number.parseFloat(getComputedStyle(proof).fontSize);
    const lines = Math.round(two.height / line);
    const canvas = document.createElement("canvas").getContext("2d");
    canvas.font = getComputedStyle(proof).font;
    const measured = canvas.measureText("H");
    const base =
      (line +
        measured.fontBoundingBoxAscent -
        measured.fontBoundingBoxDescent) /
      2;
    const top = two.top + base - measured.actualBoundingBoxAscent;
    const bottom = two.top + (lines - 1) * line + base;
    said.push(
      `${row.className}: ${lines} lines of ${size} px; the claim starts ${(one.top - top).toFixed(1)} px under the capitals of the first line, and ends ${(one.bottom - bottom).toFixed(1)} px under the base of the last`,
    );
  }
  return said.join("\n");
})();
