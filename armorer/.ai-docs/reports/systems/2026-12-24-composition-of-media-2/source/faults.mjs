// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// The faults put into the pages, each with the rule that must refuse it. A part is moved,
// changed, added and removed, since a check that sees one way may miss the other three.
const $ = (asks) => `document.querySelector(${JSON.stringify(asks)})`;
const nth = (asks, index) =>
  `document.querySelectorAll(${JSON.stringify(asks)})[${index}]`;
const more = (asks, html) =>
  `${$(asks)}.insertAdjacentHTML("beforeend", ${JSON.stringify(html)})`;

export const faults = [
  [
    "slide-water",
    "step",
    `${$(".step")}.setAttribute("y", 700)`,
  ],
  [
    "slide-water",
    "step",
    `${$(".step")}.setAttribute("height", 120)`,
  ],
  [
    "slide-water",
    "verdict",
    `${$(".step")}.remove()`,
  ],
  [
    "slide-unclear",
    "verdict",
    `${$("svg")}.insertAdjacentHTML("beforeend", '<rect class="step" x="1096" y="300" width="8" height="90"/>')`,
  ],
  [
    "sheet-garden",
    "verdict",
    `${nth(".step", 1)}.remove()`,
  ],
  [
    "slide-water",
    "levels",
    `${nth(".level", 1)}.setAttribute("y", 700)`,
  ],
  [
    "slide-water",
    "levels",
    `${nth(".level", 1)}.remove()`,
  ],
  [
    "slide-water",
    "levels",
    `${nth(".level", 1)}.setAttribute("width", 400)`,
  ],
  [
    "slide-water",
    "levels",
    `${$("svg")}.insertAdjacentHTML("beforeend", '<rect class="level" x="0" y="560" width="1064" height="2"/>')`,
  ],
  [
    "slide-water",
    "tie",
    `${$(".tie")}.remove()`,
  ],
  [
    "slide-water",
    "tie",
    `${$(".tie")}.setAttribute("x", 820)`,
  ],
  [
    "slide-water",
    "line",
    `${$(".lead")}.style.left = "1080px"`,
  ],
  [
    "slide-water",
    "line",
    `${$(".lead")}.style.left = "300px"`,
  ],
  [
    "slide-water",
    "line",
    `${$(".lead")}.style.bottom = "90px"`,
  ],
  [
    "slide-water",
    "verdict",
    `${$(".lead")}.remove()`,
  ],
  [
    "slide-water",
    "node",
    `${$(".node")}.style.left = "400px"`,
  ],
  [
    "cover-result",
    "node",
    `${$(".node")}.style.bottom = "-90px"`,
  ],
  [
    "slide-water",
    "verdict",
    `${$(".node")}.remove()`,
  ],
  [
    "slide-water",
    "verdict",
    more(".claim", '<i class="node"></i>'),
  ],
  [
    "slide-unclear",
    "verdict",
    more(".claim", '<i class="lead"></i><i class="node"></i>'),
  ],
  [
    "sheet-garden",
    "verdict",
    `${nth(".claim", 1)}.append(${$(".node")}, ${$(".lead")})`,
  ],
  [
    "sheet-unclear-first",
    "verdict",
    `${$(".claim")}.append(${$(".node")}, ${$(".lead")})`,
  ],
  [
    "slide-dry",
    "runs",
    `${$(".run")}.setAttribute("y", 300)`,
  ],
  [
    "slide-dry",
    "runs",
    `${$(".run")}.remove()`,
  ],
  [
    "slide-dry",
    "runs",
    `${$("svg")}.append(${$(".run")}.cloneNode())`,
  ],
  [
    "slide-trend",
    "runs",
    `${nth(".bed", 40)}.remove()`,
  ],
  [
    "slide-dry",
    "values",
    `${nth(".value", 0)}.textContent = "9.9"`,
  ],
  [
    "slide-water",
    "values",
    `${nth(".value", 1)}.textContent = "900"`,
  ],
  [
    "slide-water",
    "values",
    `${nth(".value", 1)}.parentElement.setAttribute("y", 640)`,
  ],
  [
    "cover-worse",
    "values",
    `${nth(".value", 1)}.parentElement.setAttribute("y", Number(${nth(".value", 1)}.parentElement.getAttribute("y")) + 84)`,
  ],
  [
    "slide-water",
    "values",
    `${nth(".value", 1)}.parentElement.remove()`,
  ],
  [
    "slide-water",
    "values",
    `const [a, b] = document.querySelectorAll(".value"); [a.textContent, b.textContent] = [b.textContent, a.textContent]`,
  ],
  [
    "slide-water",
    "names",
    `${nth("svg .name", 0)}.textContent = "Controller"`,
  ],
  [
    "slide-water",
    "names",
    `${nth("svg .name", 1)}.parentElement.remove()`,
  ],
  [
    "slide-water",
    "names",
    `${$("svg text:last-of-type .name")}.textContent = "0 litres, more is better"`,
  ],
  [
    "slide-dry",
    "covers",
    `${nth("svg text", 2)}.setAttribute("x", 820)`,
  ],
  [
    "slide-long",
    "covers",
    `${nth("svg .name", 0)}.textContent = "Timer set once, on the first day of June, and then never touched again by anyone"`,
  ],
  [
    "slide-unclear",
    "covers",
    `${nth("svg text", 0)}.setAttribute("y", 30)`,
  ],
  [
    "slide-water",
    "claim",
    `${$(".claim")}.style.left = "30px"`,
  ],
  [
    "slide-water",
    "claim",
    `${$(".claim")}.style.fontSize = "320px"`,
  ],
  [
    "slide-water",
    "claim",
    `${$(".claim > span")}.textContent = "388 Mbit/s"`,
  ],
  [
    "slide-water",
    "verdict",
    `${$(".claim > span")}.textContent = "Not clear"`,
  ],
  [
    "slide-unclear",
    "verdict",
    `${$(".claim > span")}.textContent = "5% fewer"`,
  ],
  [
    "slide-water",
    "proof",
    `${$(".proof")}.append(" and a line that is longer than the label")`,
  ],
  [
    "slide-decision",
    "proof",
    `${$(".proof")}.lastChild.remove()`,
  ],
  [
    "slide-decision",
    "verdict",
    more(".claim", '<i class="lead"></i><i class="node"></i>'),
  ],
  [
    "slide-decision",
    "claim",
    `${$(".claim")}.style.fontSize = "60px"`,
  ],
  [
    "cover-unclear",
    "claim",
    `${$(".claim > span")}.textContent = "Not clear"`,
  ],
  [
    "cover-unclear",
    "claim",
    `${$(".claim")}.style.fontSize = "92px"`,
  ],
  [
    "cover-unclear",
    "groups",
    `${$(".label")}.style.marginTop = "-190px"`,
  ],
  [
    "cover-worse",
    "both things",
    `${$(".proof")}.lastChild.data = "9.6 a bed, not 5.3"`,
  ],
  [
    "cover-result",
    "both things",
    `${$(".proof")}.lastChild.data = "304, timer 478"`,
  ],
  [
    "slide-water",
    "axis",
    `${$(".limits")}.style.marginLeft = "6px"`,
  ],
  [
    "slide-water",
    "axis",
    `${$(".proof")}.style.position = "relative"; ${$(".proof")}.style.top = "9px"`,
  ],
  [
    "slide-water",
    "groups",
    `${$(".from")}.style.marginTop = "40px"`,
  ],
  [
    "slide-water",
    "order",
    `${$(".label")}.prepend(${$(".from")})`,
  ],
  [
    "slide-water",
    "order",
    `${$(".whose")}.remove()`,
  ],
  [
    "slide-water",
    "order",
    `${$(".from")}.remove()`,
  ],
  [
    "slide-method",
    "source",
    `${$(".from")}.textContent = "monad.example/garden"`,
  ],
  [
    "slide-decision",
    "source",
    `${$(".from")}.textContent = "monad.example/garden"`,
  ],
  [
    "cover-result",
    "source",
    `${$(".from")}.textContent = "monad.example/garden"`,
  ],
  [
    "slide-water",
    "floor",
    `${$(".whose")}.style.marginBottom = "12px"`,
  ],
  [
    "sheet-garden",
    "floor",
    `${$(".label section p")}.append(${$(".label section p")}.textContent.repeat(2))`,
  ],
  [
    "sheet-garden",
    "title",
    `${$(".title")}.remove()`,
  ],
  [
    "sheet-garden",
    "title",
    `${$(".title")}.style.marginBottom = "50px"`,
  ],
  [
    "sheet-garden",
    "headings",
    `const old = ${$("h2")}; const h = document.createElement("h1"); h.className = "claim"; h.style.cssText = old.style.cssText; h.append(...old.childNodes); old.replaceWith(h)`,
  ],
  [
    "sheet-garden",
    "one rises",
    `${$(".title")}.style.fontSize = "52px"`,
  ],
  [
    "slide-method",
    "one rises",
    `${$(".title")}.style.fontSize = "48px"`,
  ],
  [
    "slide-water",
    "one rises",
    `${$(".proof")}.style.fontSize = "277px"`,
  ],
  [
    "slide-unclear",
    "overlap",
    `${nth("svg text", 3)}.setAttribute("y", ${nth("svg text", 1)}.getAttribute("y")); ${nth("svg text", 3)}.setAttribute("x", 0)`,
  ],
  [
    "cover-result",
    "margin",
    `${$(".from")}.lastChild.data = "monad.example/garden/water"`,
  ],
  [
    "cover-result",
    "proof or artwork",
    more(".finding", "<i data-art></i>"),
  ],
  [
    "sheet-garden",
    "findings",
    `${nth(".finding", 1)}.remove()`,
  ],
];
