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
      "Drawer",
      [
        [
          "",
          "Whole",
        ],
        [
          "find=literata",
          "Filtered",
        ],
        [
          "find=roboto",
          "Nothing found",
        ],
        [
          "drawer=empty",
          "Empty",
        ],
        [
          "drawer=reading",
          "Being read",
        ],
        [
          "drawer=unlike",
          "A file that does not match",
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
        [
          "low",
          "844 × 390",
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
          "pane",
          "A file",
        ],
        [
          "add",
          "A form",
        ],
        [
          "dialog",
          "A dialog",
        ],
        [
          "swap",
          "A dialog with a choice",
        ],
        [
          "choice",
          "A menu over it",
        ],
      ],
    ],
  ];
  const allowed = {
    files: [
      "",
      "menu",
      "pane",
      "add",
      "dialog",
      "swap",
      "choice",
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
  const added = [
    "swap",
    "choice",
  ];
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
    low: 390,
  };
  const wides = {
    low: 844,
  };
  const first = "../2026-12-26-space-and-shape-rules/source";
  const rules = [
    [
      "parting",
      654,
      "A line that parts is blue, an edge you can press is grey or ink",
      "New. One grey did both, and the tools had nothing of their own. Now Flux Blue parts rows, sections and the bar, and what can be pressed is closed on its four sides.",
    ],
    [
      "chosen",
      798,
      "The bar of 4 px is on the current row alone",
      "The row whose details are open has the bar, the one that is current. The others you chose have their tick, the raised ground and a heavier name. The node leaves the controls, and says one thing: this sentence has its proof.",
    ],
    [
      "layers",
      2932,
      "One thing is in front, and it has 2 px of ink",
      "Today a layer has the grey of any other edge, and the rows it touches lose their words. Now the layer that answers takes the ink, and every word outside it stays. A menu says at its head whose it is.",
    ],
    [
      "dialog",
      1228,
      "A dialog follows the same rule",
      "Its inner outline is 2 px of ink while it answers. With a menu open over it, that line goes down to 1 px. It holds a question, with one choice at most: a form stands in a panel. In a low window its text scrolls, and its answers stay in sight.",
    ],
    [
      "behind",
      710,
      "Behind a dialog the page recedes, whole",
      "One veil in the colour of the page dims it whole. The dashes keep one meaning: this does not answer.",
    ],
    [
      "signs",
      638,
      "What opens something has an arrow",
      "New. “More” was a bare word beside other words. One arrow stands after all that opens a list, and a cross before “Close”.",
    ],
    [
      "rows",
      803,
      "One density, two rows",
      "A row that is pressed is 44 px high, one that is only read is 36. There is no second density: it moved the rows by few pixels, and nobody asked for it.",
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
      "Its dashes were as strong as a live edge. Its tick and its dot are dim too. A test with people is ready for this one.",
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
      1065,
      "Every corner is square",
      "Inner corners too. Only a circle is round: the mark of a choice, and the node. The form in the middle, with corners of 2 px, was dropped.",
    ],
    [
      "claim",
      1396,
      "Three compositions, by the room a part gets",
      "Where a page proves, a result ends half a line from its proof, and the title stands on the same line. Where one sets or works, a name ends half a line from its value.",
    ],
    [
      "compare",
      2052,
      "A table to compare keeps its columns",
      "In a narrow window the name goes above its row. The cut falls between two columns, never inside a figure, and a sentence says how many follow.",
    ],
    [
      "act",
      1536,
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
    const drawer = state.Screen === "files" ? state.Drawer : "";
    const asks = allowed[state.Screen].includes(state.Open) ? state.Open : "";
    const open = drawer ? "" : asks;
    return themes()
      .map(
        (theme) =>
          `<div class="couple ${width === "390" ? "phone" : ""}">${(drawer ||
          added.includes(open)
            ? [
                "after",
              ]
            : [
                "before",
                "after",
              ]
          )
            .map((side) => {
              const src = `${side === "before" ? first : "source"}/screen.html?page=${state.Screen}&rules=${side}&theme=${theme}${open && !(side === "before" && open === "pane") ? `&open=${open}` : ""}${drawer ? `&open=&${drawer}` : ""}`;
              const name = `${words[side]}, ${words[theme]}`;
              return `<figure><figcaption class="label">${name}<a class="link" href="${src}">Open it whole</a></figcaption>${frame(src, wides[width] ?? width, heights[width], name)}</figure>`;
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
              `<figure><figcaption class="label">${words[side]}, ${words[theme]}</figcaption>${frame(`${side === "before" ? first : "source"}/matrix.html?rules=${side}&theme=${theme}`, side === "before" ? 1440 : 1600, side === "before" ? 1637 : 2428, `Every state, ${words[side]}, ${words[theme]}`)}</figure>`,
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
        (name === "Open" &&
          (!allowed[state.Screen].includes(value) ||
            (state.Screen === "files" && state.Drawer !== "" && value))) ||
        (name === "Drawer" && state.Screen !== "files" && value !== "");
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
