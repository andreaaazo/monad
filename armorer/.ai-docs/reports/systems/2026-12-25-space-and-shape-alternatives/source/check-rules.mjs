// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { readFile } from "node:fs/promises";
import { launch } from "./browser.mjs";
import { RULES } from "./rules.js";

const [program, base, letters = "cab", parts = "still,covers"] =
  process.argv.slice(2);
globalThis.window = {};
new Function(await readFile(new URL("cases.js", import.meta.url), "utf8"))();
const CASES = window.ARMORER_CASES;
const PAGES = [
  ...CASES.filter(({ id }) => id !== "controls").map(({ id }) => id),
  "controls",
];
const WINDOWS = [
  [
    390,
    844,
  ],
  [
    768,
    1024,
  ],
  [
    1440,
    900,
  ],
  [
    2560,
    1440,
  ],
];

const states = (rows) => {
  const KINDS = {
    area: ".area",
    btn: ".btn:not(.first, .quiet, .danger)",
    confirm: ".btn.danger.first",
    danger: ".btn.danger:not(.first)",
    entry: ".item",
    field: ".in:not(.search > .in, td > .in)",
    first: ".btn.first:not(.danger)",
    quiet: ".btn.quiet:not(.danger)",
    ring: ".ring",
    row: ".row:not(tr)",
    segment: ".seg-item",
    select: ".select",
    switch: ".switch",
    tab: ".tab",
    tick: ".tick",
  };
  const probe = document.body.appendChild(document.createElement("i"));
  const role = (name) => {
    if (name === "none") return "rgba(0, 0, 0, 0)";
    probe.style.color = `var(--color-${name.replaceAll(".", "-")})`;
    return getComputedStyle(probe).color;
  };
  const line = (style, side) => {
    const width = style[`border${side}Width`];
    return width === "0px"
      ? width
      : `${width} ${style[`border${side}Style`]} ${style[`border${side}Color`]}`;
  };
  const resolve = (text) =>
    text.replace(/(none|[a-z]+(?:\.[a-z]+)+)$/, (name) => role(name));
  const stateOf = (element) => {
    const input = element.querySelector("input") ?? element;
    const force = element.dataset.force ?? "";
    return [
      force.includes("pressed") ? "pressed" : force,
      element.matches(":disabled, [aria-disabled=true]") || input.disabled
        ? "disabled"
        : "",
      element.matches("[aria-invalid=true]") ? "invalid" : "",
      element.matches("[readonly]") ? "read" : "",
      element.matches(".item, .row, .tab")
        ? element.matches("[aria-selected=true], [aria-checked=true]")
          ? "chosen"
          : ""
        : input.matches("input:is(:checked, :indeterminate)") &&
            !(input.type === "radio" && !input.checked)
          ? "chosen"
          : "",
    ]
      .filter(Boolean)
      .join(" ");
  };
  const wrong = [];
  let read = 0;
  for (const row of rows) {
    const [of, state, edge, ground, ink = "text.primary", after, ring] = row
      .split("|")
      .map((part) => part.trim());
    for (const kind of of.split(" ")) {
      const found = [
        ...document.querySelectorAll(KINDS[kind]),
      ].filter(
        (element) =>
          !element.closest("table") &&
          (stateOf(element) || "rest") === state &&
          getComputedStyle(element).display !== "none",
      );
      if (!found.length) wrong.push(`${kind} ${state}: not on the page`);
      for (const element of found) {
        read += 1;
        const own = getComputedStyle(element);
        const mark = getComputedStyle(element, "::after");
        const said = [];
        const sides = [
          "Top",
          "Right",
          "Bottom",
          "Left",
        ].map((side) => line(own, side));
        if (edge.startsWith("under ")) {
          if (sides[2] !== resolve(edge.slice(6)))
            said.push(`under ${sides[2]}`);
        } else if (
          edge !== "any" &&
          sides.some((side) => side !== resolve(edge))
        )
          said.push(`edge ${sides[0]}`);
        if (own.backgroundColor !== role(ground))
          said.push(`ground ${own.backgroundColor}`);
        if (ink !== "any" && ink !== "" && own.color !== role(ink))
          said.push(`ink ${own.color}`);
        if (after && line(mark, "Left") !== resolve(after))
          said.push(
            `mark ${mark.content === "none" ? "none" : line(mark, "Left")}`,
          );
        if (ring) {
          const offset = parseFloat(own.outlineOffset);
          const drawn =
            own.outlineStyle === "solid" &&
            own.outlineWidth === "2px" &&
            own.outlineColor === role("focus.ring");
          if (!drawn || (ring === "inside" ? offset >= 0 : offset !== 2))
            said.push(`ring ${own.outlineWidth} at ${own.outlineOffset}`);
        }
        if (said.length) wrong.push(`${kind} ${state}: ${said.join(", ")}`);
      }
    }
  }
  probe.remove();
  return {
    read,
    wrong,
  };
};

const corners = ({ px, roundOnly, shadows }) => {
  const wrong = [];
  let read = 0;
  for (const element of document.querySelectorAll("body *"))
    for (const part of [
      null,
      "::before",
      "::after",
    ]) {
      const style = getComputedStyle(element, part);
      if (part && style.content === "none") continue;
      read += 1;
      const name = `${element.tagName}.${element.className.baseVal ?? element.className}${part ?? ""}`;
      const radius = style.borderStartStartRadius;
      const round = radius === "50%" || radius === "18px";
      const allowed = round
        ? !roundOnly || element.matches(roundOnly.replaceAll("::before", ""))
        : px.includes(Math.round(parseFloat(radius)));
      if (!allowed) wrong.push(`${name} radius ${radius}`);
      if (style.boxShadow !== "none" && !(shadows && element.matches(shadows)))
        wrong.push(`${name} shadow`);
    }
  return {
    read,
    wrong,
  };
};

const targets = (least, links) => {
  const wrong = [];
  let read = 0;
  for (const element of document.querySelectorAll(
    "a[href], button, input, select, textarea, summary, [role=treeitem], [role=option]",
  )) {
    const target =
      element.closest("label") ?? element.closest(".search") ?? element;
    if (
      !element.getClientRects().length ||
      element.closest("[popover]:not(:popover-open), dialog:not([open])")
    )
      continue;
    if (
      element.matches("a:not(.btn, .row, .link-alone)") &&
      element.closest("p, dd, figcaption, .help, li:not(nav li, .toc li)")
    )
      continue;
    target.scrollIntoView({
      behavior: "instant",
      block: "center",
      inline: "nearest",
    });
    read += 1;
    const box = target.getBoundingClientRect();
    const answers = (x, y) => {
      const hit = document.elementFromPoint(x, y);
      return (
        hit !== null &&
        (target.contains(hit) || hit.closest("label") === target)
      );
    };
    const count = (from, to, at) => {
      let sum = 0;
      for (let step = from - 30; step < to + 30; step += 1)
        if (at(step)) sum += 1;
      return sum;
    };
    const high = Math.min(
      ...[
        0.2,
        0.5,
        0.8,
      ].map((share) =>
        count(box.top, box.bottom, (y) =>
          answers(box.left + box.width * share, y),
        ),
      ),
    );
    const wide = count(box.left, box.right, (x) =>
      answers(x, box.top + box.height / 2),
    );
    const floor = element.matches("a:not(.btn, .row)") ? links : least;
    if (high < floor - 1 || wide < floor - 1)
      wrong.push(
        `${target.tagName}.${target.className} drawn ${Math.round(box.width)} by ${Math.round(box.height)}, answers ${wide} by ${high}`,
      );
  }
  return {
    read,
    wrong,
  };
};

const distances = (expected) => {
  const PAIRS = {
    "claim to proof": ".unit > .claim:has(+ .proof)",
    "field to field": "form .fields > .field:has(+ .field)",
    "field to help":
      ".field > :is(.in, .select, .btn, .search):has(+ :is(.help, .error))",
    "group to group":
      ".panel > .group:has(+ .group), form .group:has(+ .group)",
    "item to item": ".text li:has(+ li), ul.text > li:has(+ li)",
    "label to field":
      ".field > :is(label, .label):has(+ :is(.in, .select, .btn, .search))",
    "paragraph to paragraph": ".text > p:has(+ p)",
    "part to part": "main > .part:has(+ .part)",
    "title to lead": ".opening > h1:has(+ p)",
    "unit to unit": ".units > .unit:has(+ .unit)",
  };
  const wrong = [];
  let read = 0;
  for (const [name, px] of Object.entries(expected))
    for (const element of document.querySelectorAll(PAIRS[name])) {
      const next = element.nextElementSibling;
      if (!element.getClientRects().length || !next.getClientRects().length)
        continue;
      const above = element.getBoundingClientRect();
      const below = next.getBoundingClientRect();
      const apart = below.top - above.bottom;
      if (apart < 0 || below.left >= above.right || above.left >= below.right)
        continue;
      read += 1;
      if (Math.abs(apart - px) > 0.6)
        wrong.push(`${name}: ${Math.round(apart * 10) / 10}, not ${px}`);
    }
  return {
    read,
    wrong,
  };
};

const page = (rule) => {
  const wrong = [];
  let read = 0;
  const expect = (name, value, wanted) => {
    read += 1;
    if (Math.abs(value - wanted) > 1)
      wrong.push(`${name}: ${Math.round(value)}, not ${wanted}`);
  };
  const seen = (selector) =>
    [
      ...document.querySelectorAll(selector),
    ].filter((element) => element.getClientRects().length);
  const [sheet] = seen(".page");
  if (!sheet)
    return {
      read,
      wrong,
    };
  const margin = rule.margin[innerWidth];
  const start = Math.max(0, (innerWidth - rule.widest) / 2) + margin;
  const names =
    rule.names[document.body.closest("[data-context]")?.dataset.context] ??
    rule.names[document.documentElement.dataset.context] ??
    rule.names.brand;
  const wide = innerWidth >= rule.seamFrom;
  const seam = wide ? start + names + rule.seam : start;
  for (const bar of seen(".top"))
    expect(
      "the top bar at the margin",
      bar.firstElementChild.getBoundingClientRect().left,
      start,
    );
  for (const element of seen(".opening > *"))
    expect(
      "the opening on the seam",
      element.getBoundingClientRect().left,
      seam,
    );
  const range = document.createRange();
  if (wide)
    for (const element of seen(
      ".part > .part-head > :is(h2, h3), .part-body > .group > .group-head > :is(h2, h3), form .group-head > :is(h2, h3), .unit > :is(h3, .claim)",
    )) {
      range.selectNodeContents(element);
      const end = Math.max(
        ...[
          ...range.getClientRects(),
        ].map((rect) => rect.right),
      );
      expect("a name ends before the seam", end, seam - rule.seam);
    }
  for (const element of seen(
    ".part-body > :is(p, .text, .fields), .part-body > .group > :is(p, .text), form .group > .fields, .unit > .proof, .part-head > .help",
  ))
    if (!element.closest(".tile"))
      expect(
        "what is read starts on the seam",
        element.getBoundingClientRect().left,
        seam,
      );
  for (const element of seen("main :is(p, .help, .text li, ul.text > li)")) {
    if (
      element.closest("table, figure, .plot, .tile, .acts, .claim") ||
      element.matches(".row, .entry")
    )
      continue;
    read += 1;
    range.selectNodeContents(element);
    const lines = [
      ...range.getClientRects(),
    ];
    const width =
      Math.max(...lines.map((rect) => rect.right)) -
      Math.min(...lines.map((rect) => rect.left));
    if (width > rule.measure[innerWidth] + 1)
      wrong.push(
        `a line of ${Math.round(width)}, not ${rule.measure[innerWidth]}: ${element.className || element.tagName}`,
      );
  }
  for (const table of seen(".table-wrap table")) {
    const [head, row] = [
      table.tHead?.rows[0],
      table.tBodies[0]?.rows[0],
    ];
    if (!head || !row || getComputedStyle(row).display === "block") continue;
    [
      ...head.cells,
    ].forEach((cell, index) => {
      const under = row.cells[index];
      if (!under || cell.colSpan > 1 || !cell.textContent.trim()) return;
      const a = cell.getBoundingClientRect();
      const b = under.getBoundingClientRect();
      read += 1;
      if (a.left >= b.right || b.left >= a.right)
        wrong.push(
          `the head "${cell.textContent.trim()}" stands over no value of its own`,
        );
    });
  }
  return {
    read,
    wrong,
  };
};

const covers = (rule) => {
  const wrong = [];
  const role = (name) => {
    const probe = document.body.appendChild(document.createElement("i"));
    probe.style.color = `var(--color-${name.replaceAll(".", "-")})`;
    const { color } = getComputedStyle(probe);
    probe.remove();
    return color;
  };
  const layers = [
    ...document.querySelectorAll(
      ":is(.menu, .popover, .tip):popover-open, .dialog[open]",
    ),
  ];
  const openerOf = (layer) =>
    [
      ...document.querySelectorAll(
        `[popovertarget="${layer.id}"], [data-opens="${layer.id}"]`,
      ),
    ].find((control) => {
      const at = control.getBoundingClientRect();
      return (
        at.width &&
        Math.abs(at.x - parseFloat(layer.style.getPropertyValue("--at-x"))) <
          1 &&
        Math.abs(at.y - parseFloat(layer.style.getPropertyValue("--at-y"))) < 1
      );
    });
  const blanks = document.querySelectorAll("[data-blank]").length;
  if (!rule.blanks && blanks) wrong.push(`${blanks} groups go blank`);
  for (const layer of layers) {
    const style = getComputedStyle(layer);
    const box = layer.getBoundingClientRect();
    const kind = layer.classList[0];
    const name = `${kind} ${layer.id}`;
    if (style.backgroundColor !== role(rule.ground[kind] ?? "surface.page"))
      wrong.push(`${name}: ground ${style.backgroundColor}`);
    if (
      style.borderTopWidth !== `${rule.edge}px` ||
      style.borderTopStyle !== "solid"
    )
      wrong.push(
        `${name}: edge ${style.borderTopWidth} ${style.borderTopStyle}`,
      );
    if (box.left < rule.side - 1 || box.right > innerWidth - rule.side + 1)
      wrong.push(
        `${name}: past the margin, ${Math.round(box.left)} to ${Math.round(box.right)}`,
      );
    if (kind === "dialog") {
      const inner = parseFloat(style.paddingLeft) + rule.edge;
      if (rule.padding && Math.abs(inner - rule.padding[innerWidth]) > 0.6)
        wrong.push(
          `${name}: words ${inner} px inside, not ${rule.padding[innerWidth]}`,
        );
      if (
        rule.end &&
        (box.top < rule.end - 1 || box.bottom > innerHeight - rule.end + 1)
      )
        wrong.push(
          `${name}: ${Math.round(box.top)} to ${Math.round(box.bottom)}, too near the edge`,
        );
      const seam = document
        .querySelector(".opening > *")
        ?.getBoundingClientRect().left;
      if (
        rule.dialog === "seam" &&
        innerWidth >= 896 &&
        seam &&
        Math.abs(box.left + inner - seam) > 1
      )
        wrong.push(
          `${name}: words at ${Math.round(box.left + inner)}, the seam at ${Math.round(seam)}`,
        );
      if (
        rule.dialog === "centre" &&
        Math.abs(box.left + box.right - innerWidth) > 2
      )
        wrong.push(`${name}: not in the middle`);
      continue;
    }
    const opener = openerOf(layer);
    if (!opener || layer.dataset.from === "pointer") continue;
    const at = opener.getBoundingClientRect();
    const shown = opener.closest(".dialog")?.getBoundingClientRect();
    if (shown && (at.top < shown.top || at.bottom > shown.bottom))
      wrong.push(`${name}: opens from an action out of sight`);
    const under = layers.some(
      (other) => other !== layer && layer.contains(openerOf(other)),
    );
    if (!under && opener.closest("[data-blank]"))
      wrong.push(`${name}: its action goes blank`);
    if (
      at.left < box.right - 1 &&
      at.right > box.left + 1 &&
      at.top < box.bottom - 1 &&
      at.bottom > box.top + 1
    )
      wrong.push(`${name}: stands on its action`);
  }
  if (rule.blanks) {
    const range = document.createRange();
    const walk = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
    while (walk.nextNode()) {
      const element = walk.currentNode.parentElement;
      if (
        !walk.currentNode.data.trim() ||
        !element.checkVisibility() ||
        element.closest("[data-blank], script, style, title, .window")
      )
        continue;
      const host = element.closest(".menu, .popover, .tip, .dialog");
      range.selectNodeContents(walk.currentNode);
      let clip = {
        bottom: innerHeight,
        left: 0,
        right: innerWidth,
        top: 0,
      };
      for (let up = element.parentElement; up; up = up.parentElement)
        if (getComputedStyle(up).overflowY !== "visible") {
          const box = up.getBoundingClientRect();
          clip = {
            bottom: Math.min(clip.bottom, box.bottom),
            left: Math.max(clip.left, box.left),
            right: Math.min(clip.right, box.right),
            top: Math.max(clip.top, box.top),
          };
        }
      for (const layer of layers) {
        if (layer.contains(element)) continue;
        if (host && layer.matches(".dialog")) continue;
        const box = layer.getBoundingClientRect();
        const slack = parseFloat(getComputedStyle(element).fontSize) * 0.3;
        for (const rect of range.getClientRects())
          if (
            Math.max(rect.left, clip.left) <
              Math.min(box.right, rect.right, clip.right) &&
            Math.max(rect.left, box.left) < Math.min(rect.right, clip.right) &&
            Math.max(rect.top + slack, clip.top, box.top) <
              Math.min(rect.bottom - slack, clip.bottom, box.bottom)
          ) {
            wrong.push(
              `${layer.id}: covers "${walk.currentNode.data.trim().slice(0, 24)}" and leaves it`,
            );
            break;
          }
      }
    }
  }
  if (rule.behind && document.querySelector(".dialog:modal")) {
    for (const element of document.querySelectorAll(
      ":is(.page, .app) :is(.btn, .in:not(.search > .in), .select, .area, .search, .tick, .ring:not(:checked), .switch, .seg-item)",
    )) {
      if (!element.checkVisibility()) continue;
      const style = getComputedStyle(element);
      if (
        style.borderTopStyle !== "dashed" ||
        style.backgroundColor !== "rgba(0, 0, 0, 0)"
      )
        wrong.push(
          `behind the dialog a ${element.classList[0]} still answers in its lines or its ground`,
        );
    }
    const inks = new Map();
    const quiet = (element) => {
      const place = element.closest("[data-context]") ?? document.body;
      if (!inks.has(place)) {
        const probe = place.appendChild(document.createElement("i"));
        probe.style.color = "var(--color-text-disabled)";
        inks.set(place, getComputedStyle(probe).color);
        probe.remove();
      }
      return inks.get(place);
    };
    for (const element of document.querySelectorAll(
      ":is(.page, .app) :is(p, a, h1, h2, h3, .word, th, td, dt, dd)",
    ))
      if (
        element.checkVisibility() &&
        getComputedStyle(element).color !== quiet(element)
      )
        wrong.push(
          `behind the dialog the words of a ${element.tagName} keep their ink`,
        );
  }
  return {
    read: layers.length,
    wrong,
  };
};

const ends = async () => {
  const wrong = [];
  const layers = [
    ...document.querySelectorAll(
      ":is(.menu, .popover, .tip):popover-open, .dialog[open]",
    ),
  ].filter((layer) => layer.scrollHeight > layer.clientHeight + 1);
  for (const layer of layers) {
    layer.scrollTop = layer.scrollHeight;
    for (let frame = 0; frame < 4; frame += 1)
      await new Promise((done) => requestAnimationFrame(done));
    const left = layer.scrollHeight - layer.clientHeight - layer.scrollTop;
    if (left > 1)
      wrong.push(
        `${layer.classList[0]} ${layer.id}: ${Math.round(left)} px of it cannot be reached`,
      );
  }
  return {
    read: layers.length,
    wrong,
  };
};

const forced = () => {
  const wrong = [];
  const probe = document.body.appendChild(document.createElement("i"));
  probe.style.color = "GrayText";
  const { color: gray } = getComputedStyle(probe);
  probe.remove();
  const off = [
    ...document.querySelectorAll(
      ':is(.btn, .item, .tab, .in, .select, .area):disabled, :is(.btn, .item, .row)[aria-disabled="true"], :is(.seg-item, .opt):has(:disabled)',
    ),
  ].filter((control) => control.checkVisibility());
  for (const control of off)
    if (getComputedStyle(control).color !== gray)
      wrong.push(
        `a disabled ${control.classList[0]} has words like the others`,
      );
  return {
    read: off.length,
    wrong,
  };
};

const browser = await launch(program);
const tab = await browser.open();
const show = async (id, query, width, height) => {
  await tab.size(width, height);
  await tab.go(`${base}${id}.html?${query}&motion=reduced`);
};
const run = (check, ...values) =>
  tab.evaluate(
    `(${check})(${values.map((value) => JSON.stringify(value)).join(", ")})`,
  );
const print = (title, where, { read, wrong }) => {
  const counted = {};
  for (const line of wrong) counted[line] = (counted[line] ?? 0) + 1;
  for (const [line, times] of Object.entries(counted))
    console.log(
      `  WRONG ${title}, ${where}: ${line}${times > 1 ? `, ${times} times` : ""}`,
    );
  return [
    read,
    wrong.length,
  ];
};
for (const letter of letters) {
  const rule = RULES[letter];
  const total = {};
  const add = (title, where, answer) => {
    const [read, wrong] = print(title, where, answer);
    total[title] ??= [
      0,
      0,
    ];
    total[title][0] += read;
    total[title][1] += wrong;
  };
  console.log(`${letter.toUpperCase()}`);
  for (const theme of parts.includes("still")
    ? [
        "light",
        "dark",
      ]
    : []) {
    await show("controls", `view=full&all=${letter}&theme=${theme}`, 1440, 900);
    add("states", theme, await run(states, rule.states));
    await tab.prefer({
      "forced-colors": "active",
      "prefers-color-scheme": theme,
    });
    add("states in forced colours", theme, await run(forced));
    await tab.prefer({});
  }
  for (const id of parts.includes("still") ? PAGES : []) {
    for (const [width, height] of WINDOWS) {
      await show(id, `view=full&all=${letter}`, width, height);
      const where = `${id} ${width}`;
      if (width === 1440)
        add("corners and shadows", where, await run(corners, rule.corners));
      const compact = rule.targets.compactCases?.includes(id);
      const least = compact ? rule.targets.compact : rule.targets.least;
      const {
        narrow = {},
        narrowUnder = 0,
        of,
        work = {},
        workCases = [],
      } = rule.distances;
      add(
        "distances",
        where,
        await run(distances, {
          ...of,
          ...(workCases.includes(id) ? work : {}),
          ...(width < narrowUnder ? narrow : {}),
        }),
      );
      if (rule.page && id !== "desktop")
        add("page", where, await run(page, rule.page));
      add(
        "targets",
        where,
        await run(targets, least, rule.targets.linksWithAMouse ?? least),
      );
    }
  }
  for (const { id, states: open } of parts.includes("covers") ? CASES : [])
    for (const { name, query } of open.filter((state) =>
      /open=/.test(state.query),
    ))
      for (const [width, height, theme] of [
        [
          1440,
          900,
          "light",
        ],
        [
          390,
          844,
          "dark",
        ],
        [
          320,
          700,
          "light",
        ],
      ]) {
        await show(id, `${query}&all=${letter}&theme=${theme}`, width, height);
        await new Promise((done) => setTimeout(done, 60));
        add(
          "what covers",
          `${id}, ${name}, ${width} ${theme}`,
          await run(covers, rule.covers),
        );
        add(
          "the end of what covers",
          `${id}, ${name}, ${width} ${theme}`,
          await run(ends),
        );
      }
  for (const [title, [read, wrong]] of Object.entries(total))
    console.log(`  ${title}: ${read} read, ${wrong} wrong`);
}
await browser.close();
