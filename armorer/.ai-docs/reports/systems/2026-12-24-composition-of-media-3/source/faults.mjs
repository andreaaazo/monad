// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// The faults put into the pages, each with the rule that must refuse it. A part is moved,
// changed, added, removed, hidden and swapped, since a check that sees one way may miss the
// others. The last group is what the second crit put in, and the checks of the time missed.
const $ = (asks) => `document.querySelector(${JSON.stringify(asks)})`;
const nth = (asks, index) =>
  `document.querySelectorAll(${JSON.stringify(asks)})[${index}]`;
const add = (asks, html) =>
  `${$(asks)}.insertAdjacentHTML("beforeend", ${JSON.stringify(html)})`;
const put = (asks, name, value) =>
  `${$(asks)}.setAttribute("${name}", ${JSON.stringify(value)})`;
const say = (text) =>
  `[...document.querySelectorAll("svg text")].find((one) => one.textContent === ${JSON.stringify(text)})`;
const swap = (a, b, ...names) =>
  `{ const [a, b] = [${say(a)}, ${say(b)}]; for (const name of ${JSON.stringify(names)}) { const kept = a.getAttribute(name); a.setAttribute(name, b.getAttribute(name)); b.setAttribute(name, kept); } }`;
const words = (asks, from, to) =>
  `{ const walk = document.createTreeWalker(${$(asks)}, NodeFilter.SHOW_TEXT); let done = 0; while (walk.nextNode()) if (walk.currentNode.data.includes(${JSON.stringify(from)})) { walk.currentNode.data = walk.currentNode.data.replace(${JSON.stringify(from)}, ${JSON.stringify(to)}); done += 1; } if (!done) throw new Error("no such words"); }`;

const pairs = "slide-water";
const two = "real-slide-read";

export const faults = Object.entries({
  air: [
    [
      "real-slide-pieces",
      `${say("0 pieces, less is better")}.setAttribute("x", 360)`,
    ],
  ],
  alt: [
    [
      two,
      put("svg", "aria-label", "disko default 1,291 MiB/s, monados 395 MiB/s"),
    ],
    [
      pairs,
      put("svg", "aria-label", "The controller uses less water"),
    ],
    [
      pairs,
      put("h1", "aria-label", "36% more water with the controller"),
    ],
    [
      pairs,
      put("h1", "aria-label", "63% less water with the controller"),
    ],
  ],
  axis: [
    [
      pairs,
      `${$(".limits")}.style.marginLeft = "6px"`,
    ],
    [
      pairs,
      `${$(".proof")}.style.position = "relative"; ${$(".proof")}.style.top = "9px"`,
    ],
  ],
  "both things": [
    [
      "cover-worse",
      words(".proof", "controller 9.6, timer 5.3", "9.6 a bed, not 5.3"),
    ],
    [
      "cover-worse",
      words(".proof", "controller 9.6, timer 5.3", "controller 5.3, timer 9.6"),
    ],
    [
      "real-cover-name",
      words(".proof", "NixOS 33", "default 33"),
    ],
  ],
  claim: [
    [
      pairs,
      `${$(".claim")}.style.left = "30px"`,
    ],
    [
      pairs,
      `${$(".claim")}.style.fontSize = "320px"`,
    ],
    [
      pairs,
      `${$(".claim > span")}.textContent = "388 Mbit/s"`,
    ],
    [
      pairs,
      `${$(".claim > span")}.textContent = "63% less"`,
    ],
    [
      pairs,
      `${$(".claim > span")}.textContent = "36% more"`,
    ],
    [
      "slide-decision",
      `${$(".claim")}.style.fontSize = "60px"`,
    ],
    [
      "cover-unclear",
      `${$(".claim")}.style.fontSize = "158px"`,
    ],
    [
      "cover-unclear",
      `${$(".claim > span")}.innerHTML = "Not<br>clear"`,
    ],
    [
      "cover-unclear",
      `${$(".claim")}.style.fontSize = "92px"`,
    ],
    [
      "cover-result",
      `${$(".claim")}.style.fontSize = "112px"`,
    ],
  ],
  covers: [
    [
      "slide-dry",
      `${nth("svg text", 0)}.setAttribute("x", 420)`,
    ],
    [
      "slide-long",
      `${say("Timer")}.firstChild.textContent = "Timer set once, on the first day of June, and then never touched again by anyone at all"`,
    ],
    [
      "slide-unclear",
      `${nth("svg text", 0)}.setAttribute("y", 30)`,
    ],
  ],
  findings: [
    [
      "sheet-garden",
      `${nth(".finding", 1)}.remove()`,
    ],
  ],
  floor: [
    [
      pairs,
      `${$(".whose")}.style.marginBottom = "12px"`,
    ],
    [
      "sheet-garden",
      `${$(".label section p")}.append(${$(".label section p")}.textContent.repeat(2))`,
    ],
  ],
  groups: [
    [
      pairs,
      `${$(".from")}.style.marginTop = "40px"`,
    ],
    [
      "cover-unclear",
      `${$(".label")}.style.marginTop = "-190px"`,
    ],
  ],
  headings: [
    [
      "sheet-garden",
      `const old = ${$("h2")}; const h = document.createElement("h1"); h.className = "claim"; h.style.cssText = old.style.cssText; h.append(...old.childNodes); old.replaceWith(h)`,
    ],
  ],
  levels: [
    [
      two,
      `${nth(".level", 1)}.setAttribute("y", 700)`,
    ],
    [
      two,
      `${nth(".level", 1)}.remove()`,
    ],
    [
      two,
      `${nth(".level", 1)}.setAttribute("width", 400)`,
    ],
    [
      pairs,
      `${nth(".level", 1)}.setAttribute("y", 400)`,
    ],
    [
      pairs,
      `${nth(".level", 0)}.remove()`,
    ],
    [
      pairs,
      `${nth(".level", 0)}.setAttribute("x", 700)`,
    ],
    [
      pairs,
      add("svg", '<rect class="level" x="0" y="560" width="1064" height="2"/>'),
    ],
    [
      "slide-trend",
      `${nth(".level", 2)}.setAttribute("y", 350)`,
    ],
  ],
  line: [
    [
      pairs,
      `${$(".lead")}.style.left = "1080px"`,
    ],
    [
      pairs,
      `${$(".lead")}.style.left = "300px"`,
    ],
    [
      pairs,
      `${$(".lead")}.style.bottom = "90px"`,
    ],
  ],
  margin: [
    [
      "cover-result",
      words(".from", "monad.example/garden", "monad.example/garden/water"),
    ],
  ],
  names: [
    [
      two,
      `${say("disko default")}.firstChild.textContent = "NixOS default"`,
    ],
    [
      two,
      `${say("monados")}.remove()`,
    ],
    [
      two,
      words("svg", "0 MiB/s, more is better", "0 MiB/s, less is better"),
    ],
    [
      two,
      `${say("395")}.firstChild.textContent = "495"`,
    ],
    [
      pairs,
      add(
        "svg",
        '<text x="600" y="500"><tspan class="name">+12% better</tspan></text>',
      ),
    ],
    [
      pairs,
      words("svg", "no difference", "the same"),
    ],
    [
      pairs,
      words("svg", "Mean ", "Median "),
    ],
    [
      "slide-trend",
      words("svg", "first 5 days", "first 9 days"),
    ],
  ],
  node: [
    [
      pairs,
      `${$(".node")}.style.left = "400px"`,
    ],
    [
      "cover-result",
      `${$(".node")}.style.bottom = "-90px"`,
    ],
    [
      "real-cover-read",
      `${$(".node")}.style.bottom = "-70px"`,
    ],
  ],
  "one rises": [
    [
      "sheet-garden",
      `${$(".title")}.style.fontSize = "52px"`,
    ],
    [
      "slide-method",
      `${$(".title")}.style.fontSize = "48px"`,
    ],
    [
      pairs,
      `${$(".proof")}.style.fontSize = "277px"`,
    ],
  ],
  order: [
    [
      pairs,
      `${$(".label")}.prepend(${$(".from")})`,
    ],
    [
      pairs,
      `${$(".whose")}.remove()`,
    ],
    [
      pairs,
      `${$(".from")}.remove()`,
    ],
    [
      "cover-open",
      `${$(".from")}.remove()`,
    ],
  ],
  overlap: [
    [
      two,
      `${say("395")}.setAttribute("y", ${say("0 MiB/s, more is better")}.getAttribute("y")); ${say("395")}.setAttribute("x", 900)`,
    ],
  ],
  proof: [
    [
      pairs,
      `${$(".proof")}.append(" and a line that is longer than the label")`,
    ],
    [
      "slide-decision",
      `${$(".proof")}.lastChild.remove()`,
    ],
  ],
  "proof or artwork": [
    [
      "cover-result",
      add(".finding", "<i data-art></i>"),
    ],
  ],
  runs: [
    [
      "slide-dry",
      `${$(".run")}.setAttribute("y", 300)`,
    ],
    [
      "slide-dry",
      `${$(".run")}.remove()`,
    ],
    [
      "slide-dry",
      `${$("svg")}.append(${$(".run")}.cloneNode())`,
    ],
    [
      "slide-trend",
      `${nth(".bed", 40)}.remove()`,
    ],
    [
      "slide-trend",
      `${nth(".bed", 40)}.setAttribute("y", 300)`,
    ],
    [
      two,
      `${nth(".run", 3)}.after(${nth(".run", 0)})`,
    ],
  ],
  says: [
    [
      "slide-share",
      words(".limits", "from the lowest", "one by one"),
    ],
    [
      "real-cover-name",
      words(".limits", "after 20 s idle", "by cable"),
    ],
    [
      "real-slide-read",
      words(".limits", "median", "mean"),
    ],
    [
      "sheet-unclear-first",
      `for (const one of document.querySelectorAll(".finding p, .finding text")) one.innerHTML = one.innerHTML.replace(/mean/gi, "sum")`,
    ],
    [
      pairs,
      `${nth(".limits", 1)}.remove()`,
    ],
  ],
  size: [
    [
      pairs,
      `${$(".limits")}.style.fontSize = "14px"`,
    ],
    [
      "cover-result",
      `${$(".from")}.style.fontSize = "28px"`,
    ],
  ],
  source: [
    [
      "slide-method",
      `${$(".from")}.textContent = "monad.example/garden"`,
    ],
    [
      "slide-decision",
      `${$(".from")}.textContent = "monad.example/garden"`,
    ],
    [
      "cover-result",
      `${$(".from")}.textContent = "monad.example/garden"`,
    ],
    [
      "slide-open",
      `${$(".from")}.textContent = "monad.example/garden"`,
    ],
  ],
  step: [
    [
      pairs,
      `${$(".step")}.setAttribute("y", 700)`,
    ],
    [
      pairs,
      `${$(".step")}.setAttribute("height", 120)`,
    ],
  ],
  tie: [
    [
      pairs,
      `${$(".tie")}.remove()`,
    ],
    [
      pairs,
      `${$(".tie")}.setAttribute("x", 820)`,
    ],
    [
      "cover-unclear",
      `${$(".tie")}.setAttribute("height", Number(${$(".tie")}.getAttribute("height")) + 32); ${$(".tie")}.setAttribute("y", 0)`,
    ],
  ],
  title: [
    [
      "sheet-garden",
      `${$(".title")}.remove()`,
    ],
    [
      "sheet-garden",
      `${$(".title")}.style.marginBottom = "50px"`,
    ],
  ],
  values: [
    [
      two,
      `${say("1,291")}.setAttribute("y", 640)`,
    ],
    [
      "cover-worse",
      `${say("4.3")}.setAttribute("y", Number(${say("4.3")}.getAttribute("y")) + 84)`,
    ],
    [
      two,
      swap("1,291", "395", "x", "y"),
    ],
  ],
  verdict: [
    [
      pairs,
      `${$(".step")}.remove()`,
    ],
    [
      "slide-unclear",
      add("svg", '<rect class="step" x="1096" y="300" width="8" height="90"/>'),
    ],
    [
      "sheet-garden",
      `${nth(".step", 1)}.remove()`,
    ],
    [
      pairs,
      `${$(".lead")}.remove()`,
    ],
    [
      pairs,
      `${$(".node")}.remove()`,
    ],
    [
      pairs,
      add(".claim", '<i class="node"></i>'),
    ],
    [
      "slide-unclear",
      add(".claim", '<i class="lead"></i><i class="node"></i>'),
    ],
    [
      "cover-unclear",
      add(".claim", '<i class="lead"></i><i class="node"></i>'),
    ],
    [
      "sheet-garden",
      `${nth(".claim", 1)}.append(${$(".node")}, ${$(".lead")})`,
    ],
    [
      "sheet-unclear-first",
      `${$(".claim")}.append(${$(".node")}, ${$(".lead")})`,
    ],
    [
      pairs,
      `${$(".claim > span")}.textContent = "Not clear"`,
    ],
    [
      "slide-unclear",
      `${$(".claim > span")}.textContent = "4% fewer"`,
    ],
    [
      "slide-decision",
      add(".claim", '<i class="lead"></i><i class="node"></i>'),
    ],
  ],
  visible: [
    [
      pairs,
      `${$(".tie")}.style.visibility = "hidden"`,
    ],
    [
      pairs,
      `${$(".shape")}.style.opacity = 0.3`,
    ],
    [
      "slide-trend",
      `${nth(".bed", 40)}.style.fill = "none"`,
    ],
    [
      "cover-result",
      `${$(".from")}.style.color = "#333"`,
    ],
  ],
}).flatMap(([rule, list]) =>
  list.map(([name, fault]) => [
    name,
    rule,
    fault,
  ]),
);

export const crit = [
  [
    two,
    "values",
    swap("disko default", "monados", "x", "y"),
  ],
  [
    two,
    "values",
    `${say("monados")}.setAttribute("y", 800)`,
  ],
  [
    "slide-dry",
    "runs",
    `const [a, b] = [${nth(".run", 0)}, ${nth(".run", 9)}]; const x = a.getAttribute("x"); a.setAttribute("x", b.getAttribute("x")); b.setAttribute("x", x)`,
  ],
  [
    pairs,
    "runs",
    `document.querySelectorAll(".run").forEach((one) => one.setAttribute("x", 0))`,
  ],
  [
    pairs,
    "runs",
    `document.querySelectorAll(".run").forEach((one) => { one.setAttribute("height", 2); one.setAttribute("y", Number(one.getAttribute("y")) + 5); })`,
  ],
  [
    pairs,
    "step",
    `${$(".step")}.setAttribute("width", 2); ${$(".step")}.setAttribute("x", Number(${$(".step")}.getAttribute("x")) + 3)`,
  ],
  [
    pairs,
    "visible",
    `${$(".step")}.style.fill = "transparent"`,
  ],
  [
    pairs,
    "visible",
    `${$(".node")}.style.opacity = 0`,
  ],
  [
    "slide-unclear",
    "tie",
    `${$(".tie")}.setAttribute("width", 8); ${$(".tie")}.setAttribute("x", ${$(".tie")}.getAttribute("x") - 3)`,
  ],
  [
    two,
    "alt",
    put("svg", "aria-label", "Timer mean 304 litres, controller 478 litres"),
  ],
  [
    pairs,
    "alt",
    put("h1", "aria-label", "36% more water with the controller"),
  ],
  [
    pairs,
    "claim",
    `${$(".claim > span")}.textContent = "63% less"`,
  ],
  [
    pairs,
    "names",
    add(
      "svg",
      '<text x="600" y="500"><tspan class="name">+12% better</tspan></text>',
    ),
  ],
  [
    "slide-trend",
    "values",
    `${say("18% last 5 days")}.setAttribute("y", 560)`,
  ],
  [
    "slide-trend",
    "covers",
    `${say("36% first 5 days")}.setAttribute("x", 20)`,
  ],
  [
    "slide-share",
    "levels",
    `${nth(".level", 1)}.setAttribute("x", 700); ${nth(".level", 1)}.setAttribute("width", ${nth(".level", 1)}.getAttribute("width") - 700)`,
  ],
  [
    "cover-worse",
    "both things",
    words(".proof", "controller 9.6, timer 5.3", "controller 5.3, timer 9.6"),
  ],
  [
    pairs,
    "visible",
    `${$(".proof")}.style.color = "#ddd"`,
  ],
  [
    pairs,
    "size",
    `${$(".limits")}.style.fontSize = "14px"`,
  ],
];
