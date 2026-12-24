// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Measures each piece in the browser against the rules of the composition, then proves
// each rule by a fault put in on purpose: node check.mjs
import { readFileSync } from "node:fs";
import { pathToFileURL } from "node:url";
import { open } from "./browser.mjs";

const pieces = JSON.parse(readFileSync("pieces.json", "utf8"));

const measure = () => {
  const bad = [];
  const root = getComputedStyle(document.documentElement);
  const token = (name) => parseFloat(root.getPropertyValue(`--${name}`));
  const near = (a, b, by = 1) => Math.abs(a - b) <= by;
  const say = (rule, text) => bad.push(`${rule}: ${text}`);
  const margin = token("layout-margin");
  const thing = token("layout-thing");
  const text = token("type-body-size");
  const cap = 0.7273 * text;
  const group = token("blank-next") + token("type-body-line") - cap;
  const gutter = token("layout-gutter");
  const axis = margin + thing + gutter;
  const width = token("layout-canvas-width");
  const height = token("layout-canvas-height");
  const box = (node) => node.getBoundingClientRect();
  const linesOf = (node) => {
    const range = document.createRange();
    range.selectNodeContents(node);
    const rows = [];
    for (const {
      bottom,
      height: tall,
      left,
      right,
      top,
      width: wide,
    } of range.getClientRects())
      if (wide > 0.5) {
        const row = rows.find(
          (known) => Math.abs(known.bottom - bottom) < tall / 3,
        );
        if (row)
          Object.assign(row, {
            left: Math.min(row.left, left),
            right: Math.max(row.right, right),
          });
        else
          rows.push({
            bottom,
            left,
            right,
            top,
          });
      }
    return rows;
  };
  if (
    [
      ...document.fonts,
    ].some(({ status }) => status === "error")
  )
    say("font", "one did not load");
  if (document.querySelectorAll(".node").length > 1)
    say("node", "more than one in a view");
  if (document.querySelector("[data-art]") && document.querySelector(".shape"))
    say("proof or artwork", "both on one piece");

  for (const finding of document.querySelectorAll(".finding")) {
    const { bottom: floor, top } = box(finding);
    const claim = finding.querySelector(".claim");
    const proof = finding.querySelector(".proof");
    const shape = finding.querySelector("svg");
    const parts = [
      ...finding.querySelectorAll(".label > *"),
    ];
    if (proof && !near(box(proof).left, axis))
      say("axis", `the proof starts at ${box(proof).left}`);
    if (proof && !near(box(proof).top, top))
      say("first line", `the proof is ${box(proof).top - top}px under it`);
    for (const part of parts)
      if (!near(box(part).left, axis))
        say(
          "axis",
          `"${part.textContent.slice(0, 20)}" starts at ${box(part).left}`,
        );
    parts.forEach((part, index) => {
      const before = index ? parts[index - 1] : proof;
      const gap = before ? box(part).top - box(before).bottom : group;
      if (gap < group - 1)
        say(
          "groups",
          `${gap.toFixed(0)}px before "${part.textContent.slice(0, 20)}", and it needs ${group}`,
        );
    });
    const whose = finding.querySelector(".whose");
    if (whose && !near(box(whose).bottom, floor))
      say(
        "floor",
        `the name ends ${(box(whose).bottom - floor).toFixed(0)}px off it`,
      );
    if (parts.length && box(parts.at(-1)).bottom > floor + 1)
      say("floor", "the label passes it");
    if (!claim) continue;
    const value = box(claim.querySelector("span"));
    if (value.right > margin + thing + 1)
      say(
        "claim",
        `${(value.right - margin - thing).toFixed(0)}px wider than its column`,
      );
    if (
      !near(box(claim).top, box(proof).top) ||
      !near(box(claim).bottom, box(proof).bottom, 1.5)
    )
      say(
        "claim",
        `${box(claim).height.toFixed(0)}px tall beside a proof of ${box(proof).height.toFixed(0)}`,
      );
    if (linesOf(proof).length !== proof.querySelectorAll("br").length + 1)
      say("proof", "a line wraps");
    const ink = shape.getBoundingClientRect();
    if (!near(ink.bottom, floor))
      say("floor", "the shape does not stand on it");
    const names = [
      ...shape.querySelectorAll("text"),
    ].map(box);
    const first =
      Math.min(...names.map(({ bottom }) => bottom)) - box(claim).bottom;
    if (first < group)
      say("names", `the first is ${first.toFixed(0)}px under the claim`);
    const measured = shape.querySelector("[data-measured]");
    const holds =
      Boolean(finding.querySelector(".node")) ||
      finding.querySelector("h2.claim");
    if (Boolean(measured) !== Boolean(holds))
      say("tie", "thick and node do not go together");
    if (measured) {
      const drawn = parseFloat(measured.getAttribute("height"));
      const said =
        Number(measured.dataset.measured) * Number(measured.dataset.scale);
      if (!near(drawn, said, 4))
        say("tie", `${drawn}px drawn for ${said.toFixed(0)} measured`);
      if (
        !near(box(measured).left + box(measured).width / 2, axis - gutter / 2)
      )
        say("tie", "out of the middle of the gutter");
    }
    const runs = [
      ...shape.querySelectorAll("[data-value]"),
    ];
    for (const run of runs) {
      const { bottom: low, top: high } = box(run);
      const said = Number(run.dataset.value) * Number(run.dataset.scale);
      if (!near(floor - (low + high) / 2, said, 1.5))
        say(
          "runs",
          `one of ${run.dataset.value} stands at ${(floor - (low + high) / 2).toFixed(0)}, not ${said.toFixed(0)}`,
        );
    }
    for (const node of shape.querySelectorAll("text")) {
      const { bottom: low, left, right, top: high } = box(node);
      const middle = (low + high) / 2;
      const hit = runs.some(
        (run) =>
          box(run).left < right &&
          box(run).right > left &&
          box(run).top < middle + cap / 2 &&
          box(run).bottom > middle - cap / 2,
      );
      if (hit) say("names", `"${node.textContent}" covers a run`);
    }
    if (names.some(({ right }) => right > margin + thing + 1))
      say("names", "one passes its column");
    if (names.some(({ bottom }) => bottom - 0.2 * cap > floor))
      say("names", "one passes the floor");
  }

  const rising = [
    ...document.querySelectorAll("h1, h2, p, span, text"),
  ]
    .filter((node) =>
      [
        ...node.childNodes,
      ].some((child) => child.nodeType === 3 && child.data.trim()),
    )
    .map((node) => [
      parseFloat(getComputedStyle(node).fontSize),
      node,
    ]);
  const largest = Math.max(...rising.map(([one]) => one));
  const top = rising.filter(
    ([one, node]) => one === largest && !node.closest(".sheet .claim"),
  );
  if (top.length > 1) say("one rises", `${top.length} texts at ${largest}px`);

  const seen = [];
  const walk = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  while (walk.nextNode()) {
    const node = walk.currentNode;
    if (!node.textContent.trim()) continue;
    const size = parseFloat(getComputedStyle(node.parentElement).fontSize);
    const range = document.createRange();
    range.selectNodeContents(node);
    for (const row of range.getClientRects()) {
      const middle = (row.top + row.bottom) / 2;
      seen.push({
        bottom: middle + 0.36 * size,
        left: row.left,
        right: row.right,
        slack: 4 + 0.05 * size,
        text: node.textContent.trim().slice(0, 24),
        top: middle - 0.36 * size,
      });
    }
  }
  for (const row of seen)
    if (
      row.left < margin - 0.12 * token("type-claim-4-size") ||
      row.right > width - margin + 1 ||
      row.bottom > height - margin + row.slack ||
      row.top < margin - row.slack
    )
      say("margin", `"${row.text}" passes it`);
  seen.forEach((one, index) => {
    for (const other of seen.slice(index + 1))
      if (
        one.left < other.right &&
        other.left < one.right &&
        one.top < other.bottom &&
        other.top < one.bottom
      )
        say("overlap", `"${one.text}" and "${other.text}"`);
  });
  return bad;
};

const faults = [
  [
    "slide-water",
    "axis",
    "document.querySelector('.limits').style.marginLeft = '6px'",
  ],
  [
    "slide-water",
    "first line",
    "document.querySelector('.proof').style.position = 'relative'; document.querySelector('.proof').style.top = '9px'",
  ],
  [
    "slide-water",
    "claim",
    "document.querySelector('.claim').style.fontSize = '320px'",
  ],
  [
    "slide-water",
    "claim",
    "document.querySelector('.claim > span').textContent = '388 Mbit/s'",
  ],
  [
    "slide-water",
    "proof",
    "document.querySelector('.proof').append(' and a line that is longer than the label')",
  ],
  [
    "slide-water",
    "groups",
    "document.querySelector('.from').style.marginTop = '40px'",
  ],
  [
    "slide-water",
    "floor",
    "document.querySelector('.whose').style.marginBottom = '12px'",
  ],
  [
    "sheet-garden",
    "floor",
    "document.querySelector('.label section p').append(document.querySelector('.label section p').textContent.repeat(2))",
  ],
  [
    "slide-water",
    "tie",
    "document.querySelector('[data-measured]').setAttribute('height', 120)",
  ],
  [
    "slide-water",
    "tie",
    "document.querySelector('.node').remove()",
  ],
  [
    "slide-unclear",
    "tie",
    "document.querySelector('.claim').insertAdjacentHTML('beforeend', '<span class=node></span>')",
  ],
  [
    "slide-water",
    "node",
    "document.querySelector('.claim').insertAdjacentHTML('beforeend', '<span class=node></span>')",
  ],
  [
    "slide-dry",
    "runs",
    "document.querySelector('[data-value]').setAttribute('y', 300)",
  ],
  [
    "slide-dry",
    "names",
    "document.querySelectorAll('svg text')[1].setAttribute('x', 150)",
  ],
  [
    "slide-long",
    "names",
    "document.querySelector('svg text').textContent = 'Timer set once, on the first day of June, and then never touched again by anyone'",
  ],
  [
    "slide-unclear",
    "overlap",
    "document.querySelectorAll('svg text')[2].setAttribute('y', document.querySelectorAll('svg text')[1].getAttribute('y'))",
  ],
  [
    "cover-result",
    "margin",
    "document.querySelector('.from').lastChild.data = 'monad.example/garden/water'",
  ],
  [
    "slide-decision",
    "one rises",
    "document.querySelector('.title').style.fontSize = '48px'",
  ],
  [
    "cover-result",
    "proof or artwork",
    "document.querySelector('.finding').insertAdjacentHTML('beforeend', '<i data-art></i>')",
  ],
];

const url = (name) => pathToFileURL(`${name}.html`).href;
const size = (name) =>
  pieces[name].canvas ??
  {
    cover: [
      1200,
      630,
    ],
    sheet: [
      794,
      1123,
    ],
    slide: [
      1920,
      1080,
    ],
  }[pieces[name].medium];
const browser = await open();
let failed = 0;
let views = 0;
for (const [name, piece] of Object.entries(pieces))
  for (const theme of piece.theme === "brand" || piece.medium === "sheet"
    ? [
        undefined,
      ]
    : [
        "light",
        "dark",
      ]) {
    await browser.load(url(name), ...size(name), theme);
    const bad = await browser.run(`(${measure})()`);
    views += 1;
    failed += bad.length;
    for (const line of bad)
      process.stdout.write(`FAIL ${name} ${theme ?? ""} ${line}\n`);
  }
let missed = 0;
for (const [name, rule, fault] of faults) {
  await browser.load(url(name), ...size(name));
  await browser.run(`${fault}; 1`);
  const bad = await browser.run(`(${measure})()`);
  if (!bad.some((line) => line.startsWith(rule))) {
    missed += 1;
    process.stdout.write(
      `MISSED ${name} ${rule}: ${fault}\n  it said: ${bad.join(" | ")}\n`,
    );
  }
}
await browser.close();
process.stdout.write(
  `${views} views, ${failed} problems; ${faults.length} faults put in, ${missed} missed\n`,
);
process.exitCode = failed || missed ? 1 : 0;
