// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

(() => {
  const asked = new URLSearchParams(location.search);
  const picks = [
    [
      "Theme",
      [
        [
          "both",
          "Light and dark",
        ],
        [
          "light",
          "Light",
        ],
        [
          "dark",
          "Dark",
        ],
      ],
    ],
    [
      "Screen",
      [
        [
          "files",
          "Files",
        ],
        [
          "measures",
          "Measures",
        ],
        [
          "settings",
          "Settings",
        ],
        [
          "windows",
          "Windows",
        ],
      ],
    ],
    [
      "Window",
      [
        [
          "1440",
          "1440 px",
        ],
        [
          "768",
          "768 px",
        ],
        [
          "390",
          "390 px",
        ],
      ],
    ],
    [
      "Open",
      [
        [
          "",
          "Nothing",
        ],
        [
          "menu",
          "A menu",
        ],
        [
          "add",
          "A form",
        ],
        [
          "dialog",
          "A dialog",
        ],
      ],
    ],
  ];
  const allowed = {
    files: [
      "",
      "menu",
      "add",
      "dialog",
    ],
    measures: [
      "",
    ],
    settings: [
      "",
    ],
    windows: [
      "",
      "menu",
    ],
  };
  const state = Object.fromEntries(
    picks.map(([name, [[first]]]) => [
      name,
      asked.get(name) ?? first,
    ]),
  );
  if (!asked.has("Window") && innerWidth < 800) state.Window = "390";
  const heights = {
    390: 844,
    768: 1024,
    1440: 900,
  };
  const rules = [
    [
      "layers",
      2842,
      "One thing is in front, and it has 2 px of ink",
      "Today a layer has the grey of any other edge, and the rows it touches lose their words. Now the layer that answers takes the ink, the window under its menu goes down to 1 px, and every word outside the layer stays.",
    ],
    [
      "dialog",
      1132,
      "A dialog follows the same rule",
      "Its inner outline is 2 px of ink while it answers, inside the two thin ones that its motion already draws. With a menu open over it, that line goes down to 1 px.",
    ],
    [
      "behind",
      710,
      "Behind a dialog the page recedes, whole",
      "Today the page puts on the dashes and the ink of what is switched off. Now one veil in the colour of the page dims it whole. The dashes keep one meaning: this does not answer.",
    ],
    [
      "chosen",
      700,
      "What is chosen has a bar of 4 px on one side",
      "The violet node leaves the controls, and says one thing: this sentence has its proof. The bar moves no word and stays in every state. The name gets heavier, its numbers do not.",
    ],
    [
      "order",
      544,
      "What passes never takes the line of what lasts",
      "Under the pointer a wrong field keeps its red line and a chosen option keeps its bar: the passing line is drawn beside them.",
    ],
    [
      "disabled",
      686,
      "What does not answer is dashed and dim",
      "Its dashes were as strong as a live edge. Without dashes, only the tone would tell it apart, too little in the dark. A test with people is ready for this one.",
    ],
    [
      "read-only",
      574,
      "What can only be read is text",
      "It has no edge, and stands on the same line as the fields beside it.",
    ],
    [
      "round",
      284,
      "A round mark has a line of 2 px and a width of 24 px",
      "A thin curve loses its contrast between the pixels: at 18 px and 1 px it falls under the signed Lc 45.",
    ],
    [
      "corners",
      951,
      "Every corner is square",
      "Inner corners too. Only a circle is round: the mark of a choice, and the node.",
    ],
    [
      "density",
      947,
      "Two densities, by the task",
      "Compact to find and to compare, comfortable to read and to decide. The text has one size, and what is pressed has 44 px in both. A line that is only read goes down to 36 px.",
    ],
    [
      "claim",
      900,
      "Three compositions, by the room a part gets",
      "Where a page proves, a result ends half a line from its proof. Where it is read or set, names stand at the side. Where one works, the panes fill the window.",
    ],
    [
      "compare",
      2064,
      "A table to compare keeps its columns",
      "In a narrow window the name goes above its row, and a line and a sentence say that more columns follow.",
    ],
    [
      "act",
      1550,
      "A table to act on fits its window",
      "In a narrow window the name and its action take one line, the values the next, and the head is said once.",
    ],
  ];
  const themes = () =>
    state.Theme === "both"
      ? [
          "light",
          "dark",
        ]
      : [
          state.Theme,
        ];
  const words = {
    after: "Proposed",
    before: "Today",
    dark: "dark",
    light: "light",
  };
  const frame = (src, width, height, name) =>
    `<div class="hold" data-width="${width}" data-height="${height}"><iframe src="${src}" title="${name}" width="${width}" height="${height}" loading="lazy"></iframe></div>`;
  const screens = () => {
    const width = state.Window;
    const open = allowed[state.Screen].includes(state.Open) ? state.Open : "";
    return themes()
      .map(
        (theme) =>
          `<div class="couple ${width === "390" ? "phone" : ""}">${[
            "before",
            "after",
          ]
            .map((side) => {
              const src = `source/screen.html?page=${state.Screen}&rules=${side}&theme=${theme}${open ? `&open=${open}` : ""}`;
              const name = `${words[side]}, ${words[theme]}`;
              return `<figure><figcaption class="label">${name}<a class="link" href="${src}">Open it whole</a></figcaption>${frame(src, width, heights[width], name)}</figure>`;
            })
            .join("")}</div>`,
      )
      .join("");
  };
  const sheets = () =>
    rules
      .map(
        ([sheet, height, title, text]) =>
          `<li><h3 class="heading">${title}</h3><p class="text">${text}</p>${themes()
            .map(
              (theme) =>
                `<figure><figcaption class="label">In ${words[theme]}<a class="link" href="source/choices.html?sheet=${sheet}&theme=${theme}">Open it whole</a></figcaption>${frame(`source/choices.html?sheet=${sheet}&theme=${theme}`, 1440, height, `${title}, ${words[theme]}`)}</figure>`,
            )
            .join("")}</li>`,
      )
      .join("");
  const matrix = () =>
    themes()
      .map((theme) =>
        [
          "before",
          "after",
        ]
          .map(
            (side) =>
              `<figure><figcaption class="label">${words[side]}, ${words[theme]}</figcaption>${frame(`source/matrix.html?rules=${side}&theme=${theme}`, 1440, 1900, `Every state, ${words[side]}, ${words[theme]}`)}</figure>`,
          )
          .join(""),
      )
      .join("");
  const fit = () => {
    for (const hold of document.querySelectorAll(".hold")) {
      const width = +hold.dataset.width;
      const scale = Math.min(1, hold.parentElement.clientWidth / width);
      hold.style.inlineSize = `${width * scale}px`;
      hold.style.blockSize = `${hold.dataset.height * scale}px`;
      hold.firstElementChild.style.transform = `scale(${scale})`;
    }
  };
  const draw = (whole) => {
    if (state.Theme === "both") delete document.documentElement.dataset.theme;
    else document.documentElement.dataset.theme = state.Theme;
    for (const option of document.querySelectorAll(".option")) {
      const { name, value } = option.dataset;
      option.setAttribute("aria-checked", String(state[name] === value));
      option.disabled =
        name === "Open" && !allowed[state.Screen].includes(value);
    }
    document.querySelector("#screens").innerHTML = screens();
    if (whole) {
      document.querySelector("#rules").innerHTML = sheets();
      document.querySelector("#states").innerHTML = matrix();
    }
    fit();
  };
  document.querySelector(".controls").innerHTML = picks
    .map(
      ([name, values]) =>
        `<div role="radiogroup" aria-label="${name}"><span class="label">${name}</span><div class="options">${values.map(([value, word]) => `<button class="option" role="radio" data-name="${name}" data-value="${value}">${word}</button>`).join("")}</div></div>`,
    )
    .join("");
  document.addEventListener("click", ({ target }) => {
    const option = target.closest(".option");
    if (!option) return;
    state[option.dataset.name] = option.dataset.value;
    draw(option.dataset.name === "Theme");
  });
  addEventListener("message", ({ data, source }) => {
    const held = [
      ...document.querySelectorAll("iframe"),
    ].find((one) => one.contentWindow === source);
    if (!held || typeof data?.height !== "number") return;
    held.height = data.height;
    held.parentElement.dataset.height = data.height;
    fit();
  });
  new ResizeObserver(fit).observe(document.querySelector("main"));
  draw(true);
  document.documentElement.dataset.ready = "yes";
})();
