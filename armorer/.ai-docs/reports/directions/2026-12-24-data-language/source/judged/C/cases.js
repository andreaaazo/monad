// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { chart, el } from "./figure.js";

for (const section of document.querySelectorAll("[data-of]")) {
  const id = section.dataset.of;
  const measure = window.DATA.cases[id];
  const claim = section.querySelector(".rise").textContent;
  const runs = measure.groups[0].runs.length;
  const count =
    runs === 1
      ? "1 run of each"
      : measure.groups.length > 1
        ? `${runs} runs each`
        : `${runs} results`;
  section.append(
    el(
      "figure",
      {},
      chart(measure, {
        how: section.dataset.how,
        id,
        label: `${claim}. ${measure.measure}, in ${measure.unit}, ${count}, in order of value`,
        mark: measure.holds ? "monados" : null,
      }),
    ),
  );
}
