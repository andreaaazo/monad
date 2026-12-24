// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { chart, el, print, run, sorted, tail, top } from "./figure.js";
import { table } from "./table.js";
import { trend } from "./trend.js";

const { cases, trend: network } = window.DATA;
const root = document.documentElement;
const other = document.querySelector(".other");
const turn = () =>
  other.setAttribute(
    "data-theme",
    root.dataset.theme === "light" ? "dark" : "light",
  );
turn();
new MutationObserver(turn).observe(root, {
  attributeFilter: [
    "data-theme",
  ],
});
const stack = (count, name, runs, unit, max) =>
  el(
    "div",
    {
      class: "stack",
      style: tail(print(max)),
    },
    el("h2", {}, count),
    el(
      "div",
      {
        class: "zero",
      },
      `0 ${unit}`,
    ),
    el(
      "div",
      {
        class: "who",
      },
      name,
    ),
    ...runs.map((each) => run(each, name, each / max)),
  );
const long = Math.max(
  ...network.results.slice(0, 10).map((result) => result["NixOS default"]),
);
const early = network.results
  .slice(0, 10)
  .map((result) => result["NixOS default"]);
const piece = trend(network, 10);
for (const line of piece) line.removeAttribute("data-chart");
document.querySelector(".numbers").append(
  stack(
    "1 run",
    "NixOS default",
    cases["6"].groups[0].runs,
    "µs",
    top(cases["6"]),
  ),
  stack(
    "3 runs",
    "disko default",
    sorted(cases["4"].groups[0].runs),
    "µs",
    top(cases["4"]),
  ),
  stack("10 results", "NixOS default", sorted(early), "ms", long),
  stack("26 results", "fast", sorted(cases["5"].groups[0].runs), "ms", long),
  el(
    "div",
    {
      class: "piece",
    },
    ...piece,
  ),
);
for (const [id, words] of [
  [
    "1",
    "+227%. It holds",
  ],
  [
    "2",
    "−34%. It holds",
  ],
  [
    "3",
    "Not clear: the runs mix",
  ],
  [
    "4",
    "Not clear: less than 10%",
  ],
])
  document.querySelector(".four").append(
    el(
      "div",
      {},
      el("h2", {}, words),
      chart(cases[id], {
        id,
        label: `${words}. ${cases[id].measure}, in ${cases[id].unit}, 3 runs each, in order of value`,
      }),
    ),
  );
other.append(
  el(
    "div",
    {},
    el("h2", {}, "monados writes the programs slower"),
    el(
      "div",
      {
        class: "unit",
      },
      el(
        "p",
        {
          class: "claim",
        },
        el(
          "span",
          {
            class: "rise fig",
          },
          cases["2"].change,
        ),
      ),
      el(
        "p",
        {
          class: "proof",
        },
        "in the speed to write the programs: 357\u00a0MiB/s with monados, 540 with the disko default, medians of 3 runs each. It holds: more than 10%, and no run mixes.",
      ),
    ),
    chart(cases["2"], {
      id: "2",
      label:
        "−34%. Programs, written, in MiB/s, 3 runs each, in order of value",
      mark: "monados",
    }),
    table(
      [
        "row8",
        "row10",
        "row7",
      ],
      false,
    ),
  ),
);
