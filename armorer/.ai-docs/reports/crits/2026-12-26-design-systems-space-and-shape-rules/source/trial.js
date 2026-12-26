// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

(async () => {
  const { pairs, screens } = globalThis;
  const asked = new URLSearchParams(location.search);
  const page = asked.get("page") ?? "landing";
  const root = document.documentElement;
  const cure = asked.get("cure") ?? "0";
  root.dataset.cure = cure;
  root.dataset.rows = asked.get("rows") ?? "blue";
  root.dataset.context = [
    "landing",
    "measures",
  ].includes(page)
    ? "evidence"
    : "product";

  const landing = `
<div class="opening" data-context="brand"><header class="bar"><a class="home" href="#">Armorer</a><nav class="tabs" aria-label="Pages"><button class="tab">Colour</button><button class="tab">Type</button><button class="tab">Space</button></nav></header>
<div class="first-view"><h1 class="opens">Armorer</h1><p class="voice">The design system of Monad. In its pages the proof is as easy to read as the claim.</p>
<div class="actions"><button class="button first">Read the tokens</button><button class="button">Read how they are checked</button></div></div></div>
<main class="proves">
<section class="part"><h2 class="name big">7.3 KB</h2><div class="body"><p class="text">The whole style sheet: 32 roles of colour in light, dark and Brand, with the lengths of the page. Measured on the file as it is, not compressed.<i class="node"></i></p></div></section>
<section class="part"><h2 class="name heading">Four families, all open</h2><div class="body"><p class="text">Barlow, Inter, Literata and JetBrains Mono, in 24 files. A test holds each one to the file of its origin, and refuses any other.</p></div></section>
<section class="part"><h2 class="name heading">Every pair of colours is measured</h2><div class="body"><p class="text">In a chart, 50 pairs in five views. The nearest to its limit is the violet node on the page in light: 45.1, where 45 is asked.</p></div></section>
</main>`;

  const short = [
    ...pairs,
  ].slice(0, 40);
  const views = [
    ...new Set(pairs.map((pair) => pair.view)),
  ];
  const panel = `<header class="bar"><a class="home" href="#">Contrast</a><nav class="tabs" role="tablist" aria-label="Pages"><button class="tab" role="tab" aria-selected="true">Pairs</button><button class="tab" role="tab" aria-selected="false">Grounds</button><button class="tab" role="tab" aria-selected="false">Checks</button></nav></header>
<main><div class="split"><div class="list"><h1 class="title">Pairs</h1>
<div class="tools"><div class="options" role="radiogroup" aria-label="Views"><button class="option" role="radio" aria-checked="true">All 50</button><button class="option" role="radio" aria-checked="false">Light</button><button class="option" role="radio" aria-checked="false">Dark</button></div><button class="button">Measure again</button></div>
<div class="act read" data-density="compact"><table><thead><tr><th scope="col">What</th><th scope="col">View</th><th scope="col">On</th><th scope="col" class="number">Asked</th><th scope="col" class="number">Lc</th><th scope="col" class="number">Over</th></tr></thead><tbody>${short
    .map(
      (pair) =>
        `<tr><th scope="row">${pair.what[0].toUpperCase()}${pair.what.slice(1)}</th><td>${pair.view[0].toUpperCase()}${pair.view.slice(1)}</td><td>${pair.ground}</td><td class="number">${pair.least}</td><td class="number">${pair.lc.toFixed(1)}</td><td class="number">${(pair.lc - pair.least).toFixed(1)}</td></tr>`,
    )
    .join("")}</tbody></table></div></div>
<aside class="detail"><h2 class="heading">Least over the limit</h2><dl class="values" data-density="compact">${views
    .map(
      (view) =>
        `<div><dt>${view[0].toUpperCase()}${view.slice(1)}</dt><dd class="number">${Math.min(...pairs.filter((pair) => pair.view === view).map((pair) => pair.lc - pair.least)).toFixed(1)}</dd></div>`,
    )
    .join(
      "",
    )}</dl><h2 class="heading">State</h2><dl class="values" data-density="compact"><div><dt>Under the limit</dt><dd class="number">0</dd></div><div><dt>Measured</dt><dd class="number">50</dd></div></dl></aside></div></main>`;

  const faces = globalThis.files.filter((file) => file.family === "Barlow");
  const styles = [
    [
      "Upright",
      false,
    ],
    [
      "Italic",
      true,
    ],
  ].map(([name, italic]) => ({
    name,
    points: faces
      .filter((file) => file.italic === italic)
      .sort((a, b) => a.weight - b.weight)
      .map((file) => [
        (Number(file.weight) - 100) * 0.33 + 40,
        (44 - file.kb) * 32 + 16,
      ]),
  }));
  const chart = `<header class="bar"><a class="home" href="#">Type drawer</a></header><main><div class="split"><div class="list"><h1 class="title">Barlow by weight</h1>
<div class="act read"><table><thead><tr><th scope="col">Weight</th><th scope="col" class="number">Upright, KB</th><th scope="col" class="number">Italic, KB</th></tr></thead><tbody>${[
    1,
    2,
    3,
    4,
    5,
    6,
    7,
    8,
    9,
  ]
    .map((step) => {
      const of = (italic) =>
        faces.find(
          (file) =>
            Number(file.weight) === step * 100 && file.italic === italic,
        ).kb;
      return `<tr><th scope="row">${step * 100}</th><td class="number">${of(false).toFixed(1)}</td><td class="number">${of(true).toFixed(1)}</td></tr>`;
    })
    .join("")}</tbody></table></div></div>
<aside class="detail"><h2 class="heading">Size of each file, KB</h2><svg class="plot" viewBox="0 0 398 300" role="img" aria-label="Upright and italic files of Barlow, by weight">${[
    36,
    38,
    40,
    42,
    44,
  ]
    .map(
      (kb) =>
        `<line class="grid" x1="32" x2="312" y1="${(44 - kb) * 32 + 16}" y2="${(44 - kb) * 32 + 16}"/><text x="0" y="${(44 - kb) * 32 + 22}">${kb}</text>`,
    )
    .join("")}${styles
    .map(
      ({ name, points }, at) =>
        `<g class="series-${at + 1}"><polyline points="${points.join(" ")}"/>${points.map(([x, y]) => (at ? `<rect x="${x - 5}" y="${y - 5}" width="10" height="10"/>` : `<circle cx="${x}" cy="${y}" r="5.5"/>`)).join("")}</g><text x="322" y="${points.at(-1)[1] + 6}">${name}</text>`,
    )
    .join("")}</svg></aside></div></main>`;

  document.body.innerHTML =
    {
      chart,
      landing,
      panel,
    }[page] ?? screens[page];
  document.body.dataset.page = page;
  globalThis.reserve();
  const files = () => {
    const rows = [
      ...document.querySelectorAll(".row"),
    ];
    for (const at of [
      5,
      7,
    ]) {
      rows[at].setAttribute("aria-selected", "true");
      rows[at].querySelector("input").checked = true;
    }
    rows[3].setAttribute("aria-current", "true");
  };
  if (page === "files" && asked.get("many")) files();
  if (cure !== "0") {
    if (page === "files") {
      document
        .querySelector(".row[aria-selected=true]")
        .setAttribute("aria-current", "true");
      document
        .querySelector(".detail .values")
        .insertAdjacentHTML(
          "afterend",
          '<p class="proven">Its SHA-256 is that of the file of its <span class="keep">origin.<i class="node"></i></span></p>',
        );
      document.querySelector(".dialog .danger").classList.add("sure");
      if (asked.get("open") === "pane") {
        document.querySelector(".list").hidden = true;
        document
          .querySelector(".detail")
          .insertAdjacentHTML(
            "afterbegin",
            '<button class="button back">Back to the 24 files</button>',
          );
      }
    }
    if (page === "panel")
      document
        .querySelectorAll(".detail .values")[1]
        .insertAdjacentHTML(
          "afterend",
          '<p class="proven">Each pair is over its <span class="keep">limit.<i class="node"></i></span></p>',
        );
    if (page === "settings") {
      const main = document.querySelector("main");
      const acts = main.querySelector(".actions");
      const remove = acts.querySelector(".danger");
      const part = (name, inside) => {
        const box = document.createElement("section");
        box.className = "part";
        box.innerHTML = `<h2 class="name heading">${name}</h2><div class="body form"></div>`;
        box.querySelector(".body").append(...inside);
        main.append(box);
      };
      const text = document.createElement("p");
      text.className = "text";
      text.textContent = "Its 18 files leave the drawer.";
      const own = document.createElement("div");
      own.className = "actions";
      own.append(remove);
      part("Keep these settings", [
        acts,
      ]);
      part("Remove Barlow", [
        text,
        own,
      ]);
    }
  }
  for (const box of document.querySelectorAll(".compare"))
    box.nextElementSibling?.remove();
  if (asked.get("open") === "dialog") {
    document.querySelector(".veil").hidden = false;
    document.querySelector(".dialog").hidden = false;
  }
  await document.fonts.ready;
  root.dataset.ready = "yes";
})();
