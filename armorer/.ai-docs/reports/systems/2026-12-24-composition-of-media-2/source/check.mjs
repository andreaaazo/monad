// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Judges each piece, as the browser draws it, against the results and the tokens, never
// against what the page says of itself: node check.mjs views | faults | <piece>...
import { readFileSync } from "node:fs";
import { pathToFileURL } from "node:url";
import { open } from "./browser.mjs";
import { faults } from "./faults.mjs";
import { canvas } from "./shoot.mjs";

const read = (path) => JSON.parse(readFileSync(path, "utf8"));
const pieces = read("pieces.json");
const results = read("results.json");
const works = read("works.json");
const CAP = 0.7273;

const px = (medium) => {
  const { layout, mark } = read(`tokens/medium/${medium}.layout.tokens.json`);
  const { type } = read(`tokens/medium/${medium}.tokens.json`);
  const { space } = read(`tokens/space/${medium}.tokens.json`);
  const size = ({ $value }) => $value.fontSize.value;
  const body = size(type.body);
  const white = Math.round(body * type.body.$value.lineHeight) - CAP * body;
  const gap = Object.values(space)
    .filter(({ $value } = {}) => $value)
    .map(({ $value }) => $value.value)
    .sort((a, b) => a - b)
    .find((step) => step >= white);
  const node = mark.node.$value.value;
  const margin = layout.margin.$value.value;
  const thing = layout.thing.$value.value;
  return {
    axis: margin + thing + 3 * node,
    body,
    cap: CAP * body,
    group: gap + white,
    line: margin + thing + 1.5 * node,
    margin,
    node,
    part: space.part.$value.value,
    sizes: Object.values(type.claim).map(size),
    thing,
    tie: mark.tie.$value.value,
    title: size(type.title),
  };
};

const statistic = {
  mean: (list) => list.reduce((sum, one) => sum + one, 0) / list.length,
  median: (list) => {
    const sorted = [
      ...list,
    ].sort((a, b) => a - b);
    const half = sorted.length / 2;
    return (sorted[Math.floor(half - 0.5)] + sorted[Math.floor(half)]) / 2;
  },
  sum: (list) => list.reduce((sum, one) => sum + one, 0),
};
const said = (value, digits) =>
  (Math.floor(value * 10 ** digits + 0.5 + 1e-9) / 10 ** digits).toLocaleString(
    "en-US",
    {
      maximumFractionDigits: digits,
      minimumFractionDigits: digits,
    },
  );
const holds = ({ groups, rule }) => {
  if ("interval" in rule) return rule.interval[0] > 0 === rule.interval[1] > 0;
  const [first, second] = groups.map(({ runs }) => runs);
  const mixed =
    Math.max(...first) >= Math.min(...second) &&
    Math.max(...second) >= Math.min(...first);
  const from = statistic.median(first);
  const far =
    Math.abs(statistic.median(second) - from) >=
    (Math.abs(from) * rule.percent) / 100;
  return !mixed && far;
};

// What the data asks of the drawing: its runs, its levels, its words.
const asked = ({ of, shape = {} }) => {
  const result = results[of];
  const { digits, unit } = result;
  const zero = shape.bare
    ? "0"
    : `0${unit.startsWith("%") ? "" : " "}${unit}${shape.short ? "" : `, ${result.better} is better`}`;
  if (shape.kind === "trend") {
    const mean = result.beds[0].map((_, day) =>
      statistic.mean(result.beds.map((bed) => bed[day])),
    );
    const levels = result.moments.map((day) => mean[day]);
    return {
      beds: result.beds.flat(),
      levels,
      names: result.names.flat(),
      runs: mean,
      step: levels,
      values: levels.map((level) => `${said(level, 0)}%`),
      zero,
    };
  }
  const levels = result.groups.map(({ runs }) =>
    statistic[result.statistic](runs),
  );
  if (shape.kind === "share")
    return {
      beds: [],
      levels: [
        shape.whole,
        levels[1],
        0,
      ],
      names: [],
      runs: result.groups[1].runs,
      step: [
        levels[1],
        0,
      ],
      values: [
        said(shape.whole, 0),
        said(levels[1], digits),
      ],
      zero,
    };
  return {
    beds: [],
    levels,
    names: shape.bare ? [] : result.groups.flatMap(({ names }) => names),
    runs: result.groups.flatMap(({ runs }) => runs),
    step: levels,
    values: levels.map((level) => said(level, digits)),
    zero,
  };
};

// What the browser drew, with no judgement.
const look = () => {
  const box = (node) => {
    const { bottom, height, left, right, top, width } =
      node.getBoundingClientRect();
    return {
      bottom,
      height,
      left,
      right,
      top,
      width,
    };
  };
  const all = (root, asks) => [
    ...root.querySelectorAll(asks),
  ];
  const rows = (node) => {
    const range = document.createRange();
    range.selectNodeContents(node);
    const seen = [];
    for (const one of range.getClientRects())
      if (
        one.width > 0.5 &&
        !seen.some((known) => Math.abs(known - one.bottom) < one.height / 3)
      )
        seen.push(one.bottom);
    return seen.length;
  };
  const words = [];
  const walk = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  while (walk.nextNode()) {
    const node = walk.currentNode;
    if (!node.textContent.trim()) continue;
    const size = parseFloat(getComputedStyle(node.parentElement).fontSize);
    const range = document.createRange();
    range.selectNodeContents(node);
    for (const row of range.getClientRects()) {
      const middle = (row.top + row.bottom) / 2;
      words.push({
        bottom: middle + 0.36 * size,
        claim: Boolean(node.parentElement.closest(".claim")),
        left: row.left,
        right: row.right,
        size,
        text: node.textContent.trim(),
        top: middle - 0.36 * size,
      });
    }
  }
  return {
    art: all(document, "[data-art]").length,
    findings: all(document, ".finding").map((finding) => ({
      beds: all(finding, ".bed").map(box),
      box: box(finding),
      claim: all(finding, ".claim").map((node) => ({
        ...box(node),
        size: parseFloat(getComputedStyle(node).fontSize),
        span: box(node.querySelector("span")),
        tag: node.tagName,
        text: node.querySelector("span").textContent,
      }))[0],
      label: all(finding, ".label > *").map((node) => ({
        ...box(node),
        part: node.dataset.part,
        text: node.innerText,
      })),
      lead: all(finding, ".lead").map(box),
      levels: all(finding, ".level").map(box),
      node: all(finding, ".node").map(box),
      proof: all(finding, ".proof").map((node) => ({
        ...box(node),
        rows: rows(node),
        text: node.innerText,
      }))[0],
      runs: all(finding, ".run").map(box),
      says: all(finding, ".shape text").map((node) => ({
        ...box(node),
        text: node.textContent,
        value: node.querySelector(".value")?.textContent,
      })),
      shape: all(finding, ".shape svg").map(box)[0],
      step: all(finding, ".step").map(box),
      tie: all(finding, ".tie").map(box),
    })),
    fonts: [
      ...document.fonts,
    ]
      .filter(({ status }) => status === "error")
      .map(({ family }) => family),
    tags: all(document, "h1, h2, h3").map(({ tagName }) => tagName),
    title: all(document, ".title").map(box)[0],
    words,
  };
};

const near = (a, b, by = 1) => Math.abs(a - b) <= by;
const middle = ({ bottom, top }) => (bottom + top) / 2;
const centre = ({ left, right }) => (left + right) / 2;

const judgeShape = (say, piece, drawn, at) => {
  const { beds, box, claim, levels, runs, says, shape, step, tie } = drawn;
  const want = asked(piece);
  const floor = box.bottom;
  if (!shape || !near(shape.bottom, floor))
    return say("floor", "the shape does not stand on it");
  const top = Math.max(...want.runs);
  const highest = runs.length
    ? Math.min(...runs.map(middle))
    : claim.bottom + at.group;
  const zero = floor - at.tie / 2;
  const scale = (zero - highest) / top;
  const y = (value) => zero - value * scale;
  for (const [kind, list, data] of [
    [
      "runs",
      runs,
      want.runs,
    ],
    [
      "beds",
      beds,
      want.beds,
    ],
  ]) {
    if (list.length !== data.length)
      say("runs", `${list.length} ${kind} drawn of ${data.length}`);
    const ys = list.map(middle).sort((a, b) => a - b);
    const wanted = data.map(y).sort((a, b) => a - b);
    const off = ys.filter((one, index) => !near(one, wanted[index], 1.5));
    if (ys.length === wanted.length && off.length)
      say("runs", `${off.length} ${kind} off their value`);
  }
  const lines = [
    ...want.levels,
    0,
  ];
  for (const value of want.levels) {
    const found = levels.filter((level) => near(middle(level), y(value), 1.5));
    if (!found.length) say("levels", `none at ${said(value, 1)}`);
    if (!found.some(({ right }) => near(right, at.line, at.tie + 1)))
      say("levels", `the one at ${said(value, 1)} does not reach the tie`);
  }
  for (const level of levels)
    if (!lines.some((value) => near(middle(level), y(value), 1.5)))
      say("levels", "one stands where the data has none");
  const [high, low] = want.step.map(y).sort((a, b) => a - b);
  if (
    tie.length !== 1 ||
    !near(centre(tie[0]), at.line, 1) ||
    !near(tie[0].top, claim.bottom, 1.5) ||
    !near(tie[0].bottom, low, at.tie / 2 + 1.5)
  )
    say("tie", "it does not run from the claim to the lower level");
  if (step.length !== Number(holds(results[piece.of])))
    say("verdict", `${step.length} thick part, against the rule of the result`);
  for (const one of step)
    if (
      !near(one.top, high, at.tie / 2 + 1.5) ||
      !near(one.bottom, low, at.tie / 2 + 1.5) ||
      !near(centre(one), at.line, 1)
    )
      say("step", "it is not the length the number names");
  const values = says.filter(({ value }) => value);
  if (
    values.map(({ value }) => value).join() !== want.values.join() &&
    values
      .map(({ value }) => value)
      .sort()
      .join() !==
      [
        ...want.values,
      ]
        .sort()
        .join()
  )
    say(
      "values",
      `the drawing says ${values.map(({ value }) => value)}, the data ${want.values}`,
    );
  for (const [index, value] of want.values.entries()) {
    const word = values.find((one) => one.value === value);
    if (!word) continue;
    const level = y(want.levels[index]);
    const over = level - (middle(word) + at.cap / 2);
    const under = middle(word) - at.cap / 2 - level;
    const away = piece.shape?.kind === "trend" ? 2.4 : 1.4;
    if (Math.max(over, under) > away * at.cap)
      say(
        "values",
        `${value} stands ${Math.max(over, under).toFixed(0)}px off its level`,
      );
    const other = levels.find(
      (line) =>
        !near(middle(line), level, 1.5) &&
        line.left < word.right &&
        line.right > word.left &&
        Math.abs(middle(word) - middle(line)) <= Math.abs(middle(word) - level),
    );
    if (other && piece.shape?.kind !== "trend")
      say("values", `${value} is nearer to another level`);
  }
  for (const name of [
    ...want.names,
    want.zero,
  ])
    if (!says.some(({ text }) => text === name))
      say("names", `"${name}" is not in the drawing`);
  const marks = [
    ...runs,
    ...beds,
    ...levels,
  ];
  for (const word of says) {
    const cap = {
      bottom: middle(word) + at.cap / 2,
      top: middle(word) - at.cap / 2,
    };
    if (
      marks.some(
        (mark) =>
          mark.left < word.right &&
          mark.right > word.left &&
          mark.top < cap.bottom &&
          mark.bottom > cap.top,
      )
    )
      say("covers", `"${word.text}" covers a mark`);
    if (word.right > at.margin + at.thing + 1 || word.left < at.margin - 1)
      say("covers", `"${word.text}" passes the column`);
    if (cap.top - claim.bottom < at.group - 2)
      say(
        "covers",
        `"${word.text}" is ${(cap.top - claim.bottom).toFixed(0)}px under the claim`,
      );
  }
};

const judge = (piece, seen, [width, height]) => {
  const bad = [];
  const say = (rule, text) => bad.push(`${rule}: ${text}`);
  const at = px(piece.medium);
  const listed = piece.findings ?? [
    piece,
  ];
  const first = listed.findIndex(({ of }) => of && holds(results[of]));
  for (const family of seen.fonts) say("font", `${family} did not load`);
  if (seen.art && seen.findings.some(({ shape }) => shape))
    say("proof or artwork", "both on one piece");
  if (seen.findings.length !== (piece.form === "brand" ? 0 : listed.length))
    say("findings", `${seen.findings.length} of ${listed.length}`);
  const tags = {
    sheet: `H1${listed.map((one) => `H2${"H3".repeat(one.parts?.length ?? 0)}`).join("")}`,
  }[piece.form];
  if (tags && seen.tags.join("") !== tags) say("headings", seen.tags.join(" "));

  for (const [index, drawn] of seen.findings.entries()) {
    const one = listed[index];
    const { box, claim, label, lead, node, proof } = drawn;
    for (const part of label)
      if (!near(part.left, at.axis))
        say("axis", `"${part.text.slice(0, 20)}" starts at ${part.left}`);
    for (const [place, part] of label.entries()) {
      const before = place ? label[place - 1] : (proof ?? undefined);
      const gap = before ? part.top - before.bottom : at.group;
      if (gap < at.group - 1)
        say("groups", `${gap.toFixed(0)}px before "${part.text.slice(0, 20)}"`);
    }
    if (index === seen.findings.length - 1) {
      const order = label.map(({ part }) => part).join(" ");
      const last = piece.form === "open" ? /^name$/ : /^(limits )*from name$/;
      if (!last.test(order)) say("order", `the label holds ${order}`);
      const name = label.at(-1);
      if (name && !near(name.bottom, box.bottom))
        say(
          "floor",
          `the name ends ${(name.bottom - box.bottom).toFixed(0)}px off`,
        );
      if (!/^Monad\b/.test(name?.text ?? "")) say("order", "no name");
      const work = works[piece.work];
      if (
        piece.form !== "open" &&
        work.invented &&
        !label.some(({ text }) => text.includes(work.from))
      )
        say("source", "invented data that does not say so");
    }
    if (label.some(({ bottom }) => bottom > box.bottom + 1))
      say("floor", "the label passes it");
    const marked = one.of !== undefined && index === first;
    if (node.length !== Number(marked) || lead.length !== Number(marked))
      say(
        "verdict",
        `${node.length} node and ${lead.length} line, and it ${marked ? "is the first that holds" : "asks for none"}`,
      );
    if (!claim) continue;
    if (
      !near(proof.left, at.axis) ||
      !near(proof.top, box.top) ||
      !near(claim.top, box.top)
    )
      say("axis", "claim and proof do not start together at the axis");
    if (
      claim.span.left < at.margin - 0.09 * claim.size ||
      claim.span.left > at.margin + 1 ||
      !near(claim.left, at.margin)
    )
      say("claim", `it starts at ${claim.span.left.toFixed(0)}`);
    if (claim.span.right > at.margin + at.thing + 1)
      say("claim", "wider than its column");
    const second =
      piece.medium === "cover" && claim.text === "Notclear" ? claim.size : 0;
    if (!near(claim.bottom - second, proof.bottom, 1.5))
      say(
        "claim",
        `${claim.height.toFixed(0)}px tall beside a proof of ${proof.height.toFixed(0)}`,
      );
    if (!at.sizes.includes(claim.size))
      say("claim", `${claim.size}px is no size of a claim`);
    if (proof.rows !== one.proof.length || proof.rows < 2)
      say("proof", `${proof.rows} lines of ${one.proof.length}`);
    for (const mark of node)
      if (
        !near(centre(mark), at.line) ||
        !near(mark.bottom, claim.bottom, 1.5) ||
        !near(mark.width, at.node)
      )
        say("node", "it is not at the foot of the claim, in the gutter");
    for (const line of lead)
      if (
        line.left < claim.span.right ||
        line.left - claim.span.right > at.node ||
        !near(line.right, at.line, at.node / 2 + 1) ||
        !near(middle(line), claim.bottom - at.node / 2, 1.5)
      )
        say("line", "it does not join the claim to its node");
    if (one.of) {
      judgeShape(say, one, drawn, at);
      if (
        (claim.text.replace(" ", "") === "Notclear") ===
        holds(results[one.of])
      )
        say("verdict", `"${claim.text}" against the rule of the result`);
      if (piece.medium === "cover")
        for (const { short } of results[one.of].groups)
          if (!proof.text.includes(short))
            say("both things", `the cover does not name ${short}`);
    } else if (drawn.shape || drawn.levels.length)
      say("verdict", "a drawing where nothing is measured");
  }
  if (piece.form === "sheet") {
    const [one] = seen.findings;
    if (!seen.title) say("title", "the page has none");
    else if (one && one.box.top - seen.title.bottom < at.part - 1)
      say(
        "title",
        `${(one.box.top - seen.title.bottom).toFixed(0)}px over the first finding`,
      );
  }
  const largest = Math.max(...seen.words.map(({ size }) => size), 0);
  const top = new Set(
    seen.words.filter(({ size }) => size === largest).map(({ text }) => text),
  );
  if (top.has("Not") && top.has("clear")) top.delete("clear");
  const several = seen.words.filter(({ size }) => size === largest);
  if (piece.form === "sheet" && several.some(({ claim }) => !claim))
    say("one rises", "something is as large as a claim");
  if (
    [
      "proof",
      "decision",
    ].includes(piece.form) &&
    top.size > 1
  )
    say("one rises", `${top.size} texts at ${largest}px`);
  if (
    [
      "open",
      "words",
    ].includes(piece.form) &&
    largest !== at.title
  )
    say("one rises", `the title is not the largest: ${largest}px`);
  for (const [index, row] of seen.words.entries()) {
    const slack = 4 + 0.05 * row.size;
    if (
      row.left < at.margin - 0.12 * Math.max(...at.sizes) ||
      row.right > width - at.margin + 1 ||
      row.bottom > height - at.margin + slack ||
      row.top < at.margin - slack
    )
      say("margin", `"${row.text.slice(0, 24)}" passes it`);
    for (const other of seen.words.slice(index + 1))
      if (
        row.left < other.right - 0.5 &&
        other.left < row.right - 0.5 &&
        row.top < other.bottom &&
        other.top < row.bottom
      )
        say(
          "overlap",
          `"${row.text.slice(0, 24)}" and "${other.text.slice(0, 24)}"`,
        );
  }
  return bad;
};

const browser = await open();
const view = async (name, theme, fault) => {
  await browser.load(
    pathToFileURL(`${name}.html`).href,
    ...canvas(name),
    theme,
  );
  if (fault) await browser.run(`{ ${fault} } 1`);
  return judge(pieces[name], await browser.run(`(${look})()`), canvas(name));
};
const chosen = process.argv.slice(2);
const only = (part) => !chosen.length || chosen[0] === part;
const named = chosen.filter((name) => name in pieces);
const viewed = only("views") ? Object.keys(pieces) : named;
let failed = 0;
let views = 0;
for (const name of viewed) {
  const { medium, theme: fixed } = pieces[name];
  for (const theme of fixed === "brand" || medium === "sheet"
    ? [
        undefined,
      ]
    : [
        "light",
        "dark",
      ]) {
    const bad = await view(name, theme);
    views += 1;
    failed += bad.length;
    for (const line of bad)
      process.stdout.write(`FAIL ${name} ${theme ?? ""} ${line}\n`);
  }
}
let missed = 0;
const tried = only("faults") ? faults : [];
for (const [name, rule, fault] of tried) {
  const bad = await view(name, undefined, fault);
  if (!bad.some((line) => line.startsWith(`${rule}:`))) {
    missed += 1;
    process.stdout.write(
      `MISSED ${name} ${rule}: ${fault}\n  it said: ${bad.join(" | ")}\n`,
    );
  }
}
await browser.close();
process.stdout.write(
  `${views} views, ${failed} problems; ${tried.length} faults put in, ${missed} missed\n`,
);
process.exitCode = failed || missed ? 1 : 0;
