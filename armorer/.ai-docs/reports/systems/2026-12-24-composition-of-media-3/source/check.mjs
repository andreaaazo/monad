// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Judges each piece, as the browser draws it, against the results and the tokens, never
// against what the page says of itself: node check.mjs views | faults | crit | <piece>...
import { readFileSync } from "node:fs";
import { pathToFileURL } from "node:url";
import { open } from "./browser.mjs";
import { crit, faults } from "./faults.mjs";
import { canvas } from "./shoot.mjs";

const read = (path) => JSON.parse(readFileSync(path, "utf8"));
const pieces = read("pieces.json");
const results = read("results.json");
const works = read("works.json");
const CAP = 0.7273;

const px = (medium) => {
  const size = ({ $value }) => $value.fontSize.value;
  const { layout, mark } = read(`tokens/medium/${medium}.layout.tokens.json`);
  const { type } = read(`tokens/medium/${medium}.tokens.json`);
  const { space } = read(`tokens/space/${medium}.tokens.json`);
  const unclear =
    medium === "cover" &&
    size(read("tokens/medium/cover.unclear.tokens.json").type.claim.unclear);
  const { data } = read(`tokens/data/${medium}.tokens.json`);
  const body = size(type.body);
  const white = Math.round(body * type.body.$value.lineHeight) - CAP * body;
  const gap = space[medium === "cover" ? "within" : "next"].$value.value;
  const node = mark.node.$value.value;
  const margin = layout.margin.$value.value;
  const thing = layout.thing.$value.value;
  return {
    axis: margin + thing + 3 * node,
    body,
    cap: CAP * body,
    data: size(type.data),
    group: gap + white,
    heading: size(type.heading),
    line: margin + thing + 1.5 * node,
    lineheight: Math.round(body * type.body.$value.lineHeight),
    margin,
    node,
    part: space.part.$value.value,
    runs: [
      data.run.thickness.$value.value,
      data["run-small"].thickness.$value.value,
    ],
    sizes: [
      ...Object.values(type.claim).map(size),
      ...(unclear
        ? [
            unclear,
          ]
        : []),
    ],
    thing,
    tie: mark.tie.$value.value,
    title: size(type.title),
    unclear,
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
const up = (list) =>
  [
    ...list,
  ].sort((a, b) => a - b);

// What the data asks of the drawing, from the left: its runs, its levels, and each word with the
// level it belongs to. "loose" is a word that says what the drawing is, and has one level too.
const asked = ({ of, shape = {} }, medium, says) => {
  const result = results[of];
  const { digits, pairs, unit } = result;
  const bare = medium === "cover";
  const better = `${result.better} is better`;
  const gap = unit.startsWith("%") ? "" : " ";
  if (pairs) {
    const each = up(
      result.groups[0].runs.map((from, index) => {
        const to = result.groups[1].runs[index];
        return pairs.percent ? (100 * (to - from)) / from : to - from;
      }),
    );
    const mean = statistic.mean(each);
    const value = `${said(Math.abs(mean), pairs.percent ? 0 : digits)}${pairs.percent ? "%" : ""}`;
    const word = `${pairs.percent ? "" : ` ${unit}`} ${mean > 0 ? "more" : "less"}`;
    return {
      beds: [],
      groups: [
        each,
      ],
      levels: [
        0,
        mean,
      ],
      step: [
        0,
        mean,
      ],
      words: [
        [
          bare ? value : `Mean ${value}${word}`,
          mean,
        ],
        [
          bare ? "0" : "0, no difference",
          0,
        ],
      ],
    };
  }
  if (shape.kind === "trend") {
    const line = result.beds[0].map((_, day) =>
      statistic.mean(result.beds.map((bed) => bed[day])),
    );
    const levels = [
      statistic.median(line.slice(0, result.ends)),
      statistic.median(line.slice(-result.ends)),
    ];
    return {
      beds: result.beds,
      groups: [
        line,
      ],
      levels: [
        ...levels,
        0,
      ],
      step: levels,
      words: [
        ...levels.map((level, index) => {
          const value = `${said(level, digits)}%`;
          const row = `${value} ${index ? "last" : "first"} ${result.ends} days`;
          return [
            says.includes(row) ? row : value,
            level,
          ];
        }),
        [
          `0${gap}${unit}, ${better}`,
          0,
        ],
      ],
    };
  }
  const levels = result.groups.map(({ runs }) =>
    statistic[result.statistic](runs),
  );
  if (shape.kind === "share")
    return {
      beds: [],
      groups: [
        up(result.groups[1].runs),
      ],
      levels: [
        result.whole,
        levels[1],
        0,
      ],
      step: [
        levels[1],
        0,
      ],
      words: [
        [
          `${said(result.whole, 0)} ${unit} in all`,
          result.whole,
        ],
        [
          `${said(levels[1], digits)} ${shape.part}`,
          levels[1],
        ],
        [
          `0${gap}${unit}, ${better}`,
          0,
        ],
      ],
    };
  const nought = levels.some(
    (level) => said(level, digits) === said(0, digits),
  );
  const figure = nought ? "" : "0";
  const long = `${figure}${figure && gap}${unit}, ${better}`;
  const short = `${figure}${figure && gap}${unit}`;
  const zero = bare ? figure : says.includes(long) ? long : short;
  const words = result.groups.flatMap(({ names }, index) => {
    const value = said(levels[index], digits);
    const row = `${value} ${names[0]}`;
    const parts =
      bare || says.includes(row)
        ? [
            bare ? value : row,
          ]
        : [
            value,
            ...names,
          ];
    return parts.map((text) => [
      text,
      levels[index],
      index,
    ]);
  });
  return {
    beds: [],
    groups: result.groups.map(({ runs }) => up(runs)),
    levels: [
      ...levels,
      0,
    ],
    short: zero === short && !bare && zero !== long,
    step: levels,
    words: zero
      ? [
          ...words,
          [
            zero,
            0,
          ],
        ]
      : words,
  };
};

// What the browser drew, with no judgement.
const look = () => {
  const colour = (value) => {
    const probe = document.createElement("i");
    probe.style.color = value;
    document.querySelector("main").append(probe);
    const seen = getComputedStyle(probe).color;
    probe.remove();
    return seen;
  };
  const seen = (node) => {
    let opacity = 1;
    let hidden = false;
    for (let one = node; one instanceof Element; one = one.parentElement) {
      const style = getComputedStyle(one);
      opacity *= Number(style.opacity);
      hidden ||=
        style.visibility !== "visible" ||
        style.display === "none" ||
        style.filter !== "none" ||
        style.clipPath !== "none";
    }
    return opacity === 1 && !hidden;
  };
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
    const ends = [];
    for (const one of range.getClientRects())
      if (
        one.width > 0.5 &&
        !ends.some((known) => Math.abs(known - one.bottom) < one.height / 3)
      )
        ends.push(one.bottom);
    return ends.length;
  };
  const role = (node) => {
    const at = (asks) => node.closest(asks);
    const sheet = document.body.className === "sheet";
    const cover = document.body.className === "cover";
    if (at("svg"))
      return [
        "data",
        "text-primary",
      ];
    if (at(".claim"))
      return [
        "claim",
        "text-display",
      ];
    if (at(".title"))
      return [
        "title",
        sheet || cover ? "text-primary" : "text-display",
      ];
    if (at(".heading"))
      return [
        "heading",
        "text-primary",
      ];
    return [
      "body",
      at(".from, .owner") && !sheet ? "text-secondary" : "text-primary",
    ];
  };
  const words = [];
  const walk = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  while (walk.nextNode()) {
    const node = walk.currentNode;
    if (!node.textContent.trim()) continue;
    const parent = node.parentElement;
    const style = getComputedStyle(parent);
    const size = parseFloat(style.fontSize);
    const [step, ink] = role(parent);
    const paint = parent.closest("svg") ? style.fill : style.color;
    const range = document.createRange();
    range.selectNodeContents(node);
    for (const row of range.getClientRects()) {
      const middle = (row.top + row.bottom) / 2;
      words.push({
        bottom: middle + 0.36 * size,
        claim: Boolean(parent.closest(".claim")),
        inked: paint === colour(`var(--color-${ink})`) && seen(parent),
        left: row.left,
        right: row.right,
        size,
        step,
        text: node.textContent.trim(),
        top: middle - 0.36 * size,
      });
    }
  }
  const inks = {
    bed: "data-series-3",
    lead: "border-structure",
    level: "border-structure",
    mean: "data-series-1",
    node: "mark-node",
    run: "data-series",
    step: "data-step",
    tie: "border-structure",
  };
  const pale = [];
  for (const node of all(
    document,
    ".finding .node, .finding .lead, .shape rect",
  )) {
    const kind = node.classList[node.classList.length - 1];
    const style = getComputedStyle(node);
    const paint = node.closest("svg") ? style.fill : style.backgroundColor;
    if (paint !== colour(`var(--color-${inks[kind]})`) || !seen(node))
      pale.push(kind);
  }
  return {
    art: all(document, "[data-art]").length,
    findings: all(document, ".finding").map((finding) => ({
      beds: all(finding, ".bed").map(box),
      box: box(finding),
      claim: all(finding, ".claim").map((node) => ({
        ...box(node),
        label: node.getAttribute("aria-label"),
        rows: rows(node.querySelector("span")),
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
      })),
      shape: all(finding, ".shape svg").map((node) => ({
        ...box(node),
        label: node.getAttribute("aria-label"),
      }))[0],
      step: all(finding, ".step").map(box),
      tie: all(finding, ".tie").map(box),
    })),
    fonts: [
      ...document.fonts,
    ]
      .filter(({ status }) => status === "error")
      .map(({ family }) => family),
    pale,
    tags: all(document, "h1, h2, h3").map(({ tagName }) => tagName),
    text: document.querySelector("main").innerText.replace(/\s+/g, " "),
    title: all(document, ".title").map(box)[0],
    words,
  };
};

// The number a claim starts with, and the words of direction that go with it.
const gapOf = ({ of }) => {
  const { groups, pairs, statistic: by } = results[of];
  const [first, second] = groups.map(({ runs }) => statistic[by](runs));
  const percent = pairs?.percent
    ? statistic.mean(pairs.differences)
    : (100 * (second - first)) / first;
  return {
    gap: second - first,
    percent,
    second,
  };
};
const claimed = (one) => {
  const result = results[one.of];
  if (one.shape?.kind === "trend") {
    const line = result.beds[0].map((_, day) =>
      statistic.mean(result.beds.map((bed) => bed[day])),
    );
    const fall =
      statistic.median(line.slice(-result.ends)) -
      statistic.median(line.slice(0, result.ends));
    const points = said(Math.abs(fall), result.digits);
    return `${points} ${points === "1" ? "point" : "points"}`;
  }
  const { gap, percent, second } = gapOf(one);
  if (one.shape?.kind === "share")
    return `${said((100 * second) / result.whole, 0)}% of days`;
  const inPercent = result.pairs
    ? result.pairs.percent
    : Math.round(Math.abs(percent)) < 100 && result.each === "run";
  return inPercent
    ? `${said(Math.abs(percent), 0)}%`
    : said(Math.abs(gap), result.digits);
};
const ways = (one) => {
  if (one.shape?.kind) return [];
  const { words } = results[one.of];
  const { gap } = gapOf(one);
  const list = words
    ? words.words
    : [
        "fewer",
        "more",
      ];
  const plain = gap > 0 ? "more" : "less";
  return [
    `(${list[Number(gap > 0)]}|${plain})`,
  ];
};

const near = (a, b, by = 1) => Math.abs(a - b) <= by;
const middle = ({ bottom, top }) => (bottom + top) / 2;
const centre = ({ left, right }) => (left + right) / 2;

const judgeShape = (say, piece, drawn, at) => {
  const { beds, box, claim, levels, runs, says, shape, step, tie } = drawn;
  const result = results[piece.of];
  const floor = box.bottom;
  if (!shape || !near(shape.bottom, floor))
    return say("floor", "the shape does not stand on it");
  const want = asked(
    piece,
    at.medium,
    says.map(({ text }) => text),
  );
  // The scale comes from the run furthest from zero: every other mark must agree with it.
  const lines = levels.map(middle).sort((a, b) => a - b);
  const down = result.pairs && Math.min(...want.levels) < 0;
  const zero = result.pairs
    ? (lines.at(down ? 0 : -1) ?? floor)
    : floor - at.tie / 2;
  const all = want.groups.flat();
  const far = all.reduce(
    (best, value, index) =>
      Math.abs(value) > Math.abs(all[best]) ? index : best,
    0,
  );
  const scale = runs[far] ? (zero - middle(runs[far])) / all[far] : 1;
  const y = (value) => zero - value * scale;
  if (runs.length !== all.length)
    say("runs", `${runs.length} runs drawn of ${all.length}`);
  else
    for (const [index, run] of runs.entries())
      if (!near(middle(run), y(all[index]), 1.5)) {
        say(
          "runs",
          `the one at place ${index + 1} is not at ${said(all[index], 1)}`,
        );
        break;
      }
  const lane = Math.min(...runs.map(({ width }) => width));
  for (const [index, run] of runs.entries()) {
    if (index && run.left < runs[index - 1].right - 0.5) {
      say("runs", "two stand on one place");
      break;
    }
    if (
      run.width < 1.3 * run.height ||
      run.width > lane + 2.5 ||
      !at.runs.some((thick) => near(run.height, thick, 0.5))
    ) {
      say("runs", `one is ${run.width.toFixed(0)} by ${run.height.toFixed(0)}`);
      break;
    }
  }
  if (want.groups.length === 2 && runs.length === all.length) {
    const [first] = want.groups;
    const between = runs[first.length].left - runs[first.length - 1].right;
    if (between < lane) say("runs", "the two groups stand as one");
  }
  const bedded = want.beds.flat();
  if (beds.length !== bedded.length)
    say("runs", `${beds.length} beds drawn of ${bedded.length}`);
  else if (beds.some((bed, index) => !near(middle(bed), y(bedded[index]), 1.5)))
    say("runs", "a bed is off its value");
  for (const value of want.levels) {
    const found = levels.filter((level) => near(middle(level), y(value), 1.5));
    if (!found.length) say("levels", `none at ${said(value, 1)}`);
    if (
      want.step.includes(value) &&
      !found.some(({ right }) => near(right, at.line, at.tie + 1))
    )
      say("levels", `the one at ${said(value, 1)} does not reach the tie`);
    if (
      found.length &&
      !found.some(({ left }) => near(left, at.margin, 1.5)) &&
      !(want.groups.length === 2 && value === want.levels[1])
    )
      say(
        "levels",
        `the one at ${said(value, 1)} does not start at the margin`,
      );
  }
  for (const level of levels)
    if (
      !want.levels.some((value) => near(middle(level), y(value), 1.5)) ||
      level.height > at.tie + 0.5
    )
      say("levels", "one stands where the data has none, or is too thick");
  const [high, low] = want.step.map(y).sort((a, b) => a - b);
  const start =
    claim.size === at.unclear ? claim.bottom + at.group / 2 : claim.bottom;
  if (
    tie.length !== 1 ||
    !near(centre(tie[0]), at.line, 1) ||
    !near(tie[0].width, at.tie, 0.5) ||
    !near(tie[0].top, start, 1.5) ||
    !near(tie[0].bottom, low, at.tie / 2 + 1.5)
  )
    say("tie", "it does not run from the claim to the lower level");
  if (step.length !== Number(holds(result)))
    say("verdict", `${step.length} thick part, against the rule of the result`);
  for (const one of step)
    if (
      !near(one.top, high, at.tie / 2 + 1.5) ||
      !near(one.bottom, low, at.tie / 2 + 1.5) ||
      !near(one.width, 4 * at.tie, 0.5) ||
      !near(centre(one), at.line, 1)
    )
      say("step", "it is not the length the number names");
  const wanted = want.words.map(([text]) => text).sort();
  const have = says.map(({ text }) => text).sort();
  if (wanted.join("|") !== have.join("|"))
    say(
      "names",
      `the drawing says ${have.join(", ")}, the data ${wanted.join(", ")}`,
    );
  if (
    want.short &&
    !new RegExp(`${result.better} is better`, "i").test(drawn.told)
  )
    say("names", "the zero is short, and nothing says which way is better");
  const cap = 0.7273 * at.data;
  const inked = (word) => ({
    bottom: middle(word) + cap / 2,
    left: word.left,
    right: word.right,
    top: middle(word) - cap / 2,
  });
  const groups =
    want.groups.length === 2 && runs.length === all.length
      ? want.groups.map((own, index) => {
          const from = index * want.groups[0].length;
          return {
            left: runs[from].left,
            right: runs[from + own.length - 1].right,
          };
        })
      : [];
  for (const [text, value, group] of want.words) {
    const same = says.filter((one) => one.text === text);
    if (!same.length) continue;
    const level = y(value);
    const off = (word, line) =>
      Math.max(inked(word).top - line, line - inked(word).bottom, 0);
    const word =
      same.length > 1 && group !== undefined
        ? same.toSorted((a, b) => a.left - b.left)[group]
        : same.toSorted((a, b) => off(a, level) - off(b, level))[0];
    if (off(word, level) > 2.9 * cap + 1)
      say(
        "values",
        `"${text}" stands ${off(word, level).toFixed(0)}px off its level`,
      );
    const other = levels.find(
      (line) =>
        !near(middle(line), level, 1.5) &&
        line.left < word.right &&
        off(word, middle(line)) <= off(word, level),
    );
    if (other) say("values", `"${text}" is nearer to another level`);
    if (group !== undefined && groups.length) {
      const own = groups[group];
      const shared =
        Math.min(word.right, own.right) - Math.max(word.left, own.left);
      if (shared < Math.min(word.width, own.right - own.left) / 2 - 2)
        say("values", `"${text}" stands off the runs it names`);
    }
  }
  const figure = 0.6 * at.data;
  for (const [index, word] of says.entries()) {
    const own = inked(word);
    if (
      [
        ...runs,
        ...beds,
        ...levels,
      ].some(
        (mark) =>
          mark.left < own.right &&
          mark.right > own.left &&
          mark.top < own.bottom &&
          mark.bottom > own.top,
      )
    )
      say("covers", `"${word.text}" covers a mark`);
    if (word.right > at.margin + at.thing + 1 || word.left < at.margin - 1)
      say("covers", `"${word.text}" passes the column`);
    if (own.top - claim.bottom < at.group - 2)
      say(
        "covers",
        `"${word.text}" is ${(own.top - claim.bottom).toFixed(0)}px under the claim`,
      );
    for (const next of says.slice(index + 1)) {
      const other = inked(next);
      if (
        own.left - figure < other.right &&
        other.left - figure < own.right &&
        own.top < other.bottom &&
        other.top < own.bottom
      )
        say("air", `"${word.text}" and "${next.text}" read as one`);
    }
  }
  const value = said(
    result.pairs
      ? Math.abs(want.step[1])
      : statistic[result.statistic](
          result.groups?.[1].runs ?? [
            0,
          ],
        ),
    result.pairs?.percent ? 0 : result.digits,
  );
  const numbers =
    piece.shape?.kind === "trend"
      ? want.step.map((level) => `${said(level, result.digits)}%`)
      : [
          value,
          ...(result.pairs || piece.shape?.kind === "share"
            ? []
            : result.groups.map(({ names, runs: own }) => {
                const each = up(own)
                  .map((run) => String(run))
                  .join(", ");
                return `${names.join(" ")}, from the lowest: ${each}`;
              })),
        ];
  for (const number of numbers)
    if (!shape.label.includes(number))
      say("alt", `the drawing in words leaves out ${number}`);
  if (result.pairs)
    for (const one of want.groups[0]) {
      const text = `${one < 0 ? "-" : "+"}${Math.abs(one).toFixed(result.pairs.percent ? 0 : 1)}`;
      if (!shape.label.includes(text))
        say("alt", `the drawing in words leaves out the pair ${text}`);
    }
};

const judge = (piece, seen, [width, height]) => {
  const bad = [];
  const say = (rule, text) => bad.push(`${rule}: ${text}`);
  const listed = piece.findings ?? [
    piece,
  ];
  const at = {
    ...px(piece.medium),
    medium: piece.medium,
  };
  const first = listed.findIndex(({ of }) => of && holds(results[of]));
  for (const family of seen.fonts) say("font", `${family} did not load`);
  for (const kind of new Set(seen.pale))
    say("visible", `a ${kind} has not the colour of its role, or is not seen`);
  for (const { inked, size, step, text } of seen.words) {
    if (!inked)
      say("visible", `"${text.slice(0, 24)}" has not the ink of its role`);
    const right =
      step === "claim" ? at.sizes.includes(size) : near(size, at[step], 0.1);
    if (!right) say("size", `"${text.slice(0, 24)}" is ${size}px`);
  }
  if (piece.form === "proof" || piece.form === "sheet")
    for (const asks of new Set(
      listed.flatMap(({ of }) => results[of].says[piece.medium] ?? []),
    ))
      if (!seen.text.toLowerCase().includes(asks.toLowerCase()))
        say("says", `"${asks}" is not said`);
  if (seen.art && seen.findings.some(({ shape }) => shape))
    say("proof or artwork", "both on one piece");
  if (seen.findings.length !== (piece.form === "brand" ? 0 : listed.length))
    say("findings", `${seen.findings.length} of ${listed.length}`);
  const tags = piece.form === "sheet" ? /^H1(H2(H3)+)+$/ : /^H1(H2)*$/;
  if (piece.form !== "brand" && !tags.test(seen.tags.join("")))
    say("headings", seen.tags.join(" "));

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
      const last =
        piece.form === "open" ? /^from name$/ : /^(limits )*from name$/;
      if (!last.test(order)) say("order", `the label holds ${order}`);
      const name = label.at(-1);
      if (name && !near(name.bottom, box.bottom))
        say(
          "floor",
          `the name ends ${(name.bottom - box.bottom).toFixed(0)}px off`,
        );
      if (!/^Monad\b/.test(name?.text ?? "")) say("order", "no name");
      const work = works[piece.work];
      if (work.invented && !label.some(({ text }) => text.includes(work.from)))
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
    if (
      claim.span.right >
      at.margin + at.thing + (claim.size === at.unclear ? 3 * at.node : 1)
    )
      say("claim", "wider than its column");
    const unclear = claim.text === "Not clear";
    const small = piece.medium === "cover" && unclear;
    if (claim.rows !== 1) say("claim", `on ${claim.rows} rows`);
    if (small !== (claim.size === at.unclear))
      say("claim", `"${claim.text}" at ${claim.size}px`);
    const two = piece.medium !== "slide" && !small;
    const foot = two ? box.top + at.cap + at.lineheight : proof.bottom;
    if (!small && !near(claim.bottom, foot, 1.5))
      say(
        "claim",
        `${claim.height.toFixed(0)}px tall beside a proof of ${proof.height.toFixed(0)}`,
      );
    if (!claim.label?.startsWith(claim.text.split(" ")[0]))
      say("alt", `the claim in words is "${claim.label}"`);
    if (proof.rows < 2 || (one.proof && proof.rows !== one.proof.length))
      say(
        "proof",
        `${proof.rows} lines of ${one.proof?.length ?? "two or more"}`,
      );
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
      judgeShape(
        say,
        one,
        {
          ...drawn,
          told: seen.text,
        },
        at,
      );
      if (unclear === holds(results[one.of]))
        say("verdict", `"${claim.text}" against the rule of the result`);
      const number = claimed(one);
      if (!unclear && !claim.text.startsWith(number))
        say("claim", `it says "${claim.text}", and the data ${number}`);
      if (!unclear && !claim.label?.startsWith(number))
        say("alt", `the claim in words is "${claim.label}"`);
      for (const way of ways(one)) {
        const asks = new RegExp(`\\b${way}\\b`);
        if (!asks.test(`${claim.text} ${proof.text}`))
          say("claim", `neither it nor its proof says "${way}"`);
        if (!asks.test(claim.label))
          say("alt", `the claim in words does not say "${way}"`);
      }
      if (piece.medium === "cover")
        for (const { runs, short } of results[one.of].groups) {
          const value = said(
            statistic[results[one.of].statistic](runs),
            results[one.of].digits,
          );
          if (
            !new RegExp(`\\b${short} ${value}(?![\\d.,]\\d)`).test(proof.text)
          )
            say("both things", `the cover does not say ${short} ${value}`);
        }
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
const tried = [
  ...(only("faults") ? faults : []),
  ...(only("crit") ? crit : []),
];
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
