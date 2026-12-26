// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

(() => {
  const { parts } = globalThis;
  const faces = [
    [
      "Light",
      "38.0",
    ],
    [
      "Regular",
      "38.2",
    ],
    [
      "Medium",
      "38.4",
    ],
    [
      "SemiBold",
      "39.6",
    ],
    [
      "Bold",
      "39.7",
    ],
    [
      "Black",
      "39.3",
    ],
    [
      "Thin",
      "37.4",
    ],
  ];
  const measured = [
    [
      "Height of H",
      "0.700",
    ],
    [
      "Height of x",
      "0.509",
    ],
    [
      "Glyphs",
      "694",
    ],
    [
      "Width of 0",
      "0.566",
    ],
    [
      "Version",
      "1.408",
    ],
  ];
  const button = (word, more = "") =>
    `<button class="button ${more}">${word}</button>`;
  const table = (rows, more = () => "") =>
    `<div class="act" data-density="compact"><table><tbody>${rows.map(([name, value], at) => `<tr class="row" ${more(at)}><th scope="row"><button class="go">${name}</button></th><td class="number">${value}</td></tr>`).join("")}</tbody></table></div>`;
  const plain = (rows) =>
    `<table class="plain">${rows.map(([name, value]) => `<tr><th scope="row">${name}</th><td class="number">${value}</td></tr>`).join("")}</table>`;
  const frame = (word, inside, kind) =>
    `<section class="window ${kind}"><header><span class="label">${word}</span>${button("Close", "quiet")}</header><div class="inside" data-density="compact">${inside}</div></section>`;
  const menu = (words, on = -1) =>
    `<ul class="menu">${words.map((word, at) => `<li><button class="entry" ${at === on ? 'aria-checked="true"' : ""}>${word}</button></li>`).join("")}</ul>`;
  const lines = faces
    .concat(faces)
    .map(
      ([name, size]) =>
        `<p>Barlow ${name}, ${size} KB, read from the file and checked against its origin</p>`,
    )
    .join("");
  const dialog = (inside) =>
    `<div class="dialog" role="dialog"><header><h2 class="heading">Add a face</h2></header><p class="label">Weight</p><span class="field"><input value="Medium"></span><p class="after">The file is checked first.</p>${inside}</div>`;

  const sheets = {
    act: {
      forms: [
        [
          "above",
          "Chosen: the name above its row, the head once",
        ],
        [
          "records",
          "Records: each value says its name",
        ],
        [
          "cut",
          "The columns cut, as in a wide window",
        ],
      ],
      one: () =>
        `<div class="narrow">${parts.act.replaceAll("24", "8").replace(/((?:<tr class="row"[\s\S]*?<\/tr>){8})[\s\S]*<\/tbody>/, "$1</tbody>")}</div>`,
      title: "A table to act on, in 348 px",
    },
    behind: {
      forms: [
        [
          "today",
          "Today: the ink and the dashes of what is off",
        ],
        [
          "veil",
          "Chosen: one veil, the colour of the page",
        ],
        [
          "black",
          "A black veil, 40%",
        ],
      ],
      one: () =>
        `<div class="scene"><div class="under"><div class="actions">${button("Export", "first")}${button("Compare")}<button class="button" disabled>Merge</button></div>${table(faces.slice(0, 6), (at) => (at === 1 ? 'aria-selected="true"' : ""))}</div><div class="veil"></div>${dialog("")}</div>`,
      title: "The page behind a dialog",
    },
    chosen: {
      forms: [
        [
          "bar",
          "Chosen: a bar on one side",
        ],
        [
          "bracket",
          "A bracket",
        ],
        [
          "dot",
          "The node, as today",
        ],
        [
          "box",
          "A box",
        ],
      ],
      one: () =>
        `${table(
          faces.slice(0, 6),
          (at) =>
            [
              'data-s="pointer"',
              'aria-selected="true"',
              'data-s="focus"',
              'data-s="pressed"',
              "",
              'aria-selected="true" data-s="focus"',
            ][at],
        )}<div class="tabs"><button class="tab" data-s="pointer">Files</button><button class="tab" aria-selected="true">Faces</button><button class="tab" data-s="focus">Log</button><button class="tab" data-s="pressed">Tests</button></div><div class="options"><button class="option" data-s="pointer">All</button><button class="option" aria-checked="true">Roman</button><button class="option" data-s="pressed">Italic</button></div><div class="options"><button class="option">All</button><button class="option" aria-checked="true" data-s="focus">Roman</button><button class="option">Italic</button></div><div class="options"><button class="option">All</button><button class="option" aria-checked="true" disabled>Roman</button><button class="option">Italic</button></div>`,
      title: "What is chosen",
    },
    claim: {
      forms: [
        [
          "seam",
          "Chosen: the claim ends half a line from its proof",
        ],
        [
          "margin",
          "The claim starts at the margin, as a name does",
        ],
      ],
      one: () => `<div class="proves">${parts.claims}</div>`,
      title: "Where a claim stands",
    },
    compare: {
      forms: [
        [
          "above",
          "Chosen: the name above its row, the columns stay",
        ],
        [
          "frozen",
          "The names stay still at the side",
        ],
        [
          "records",
          "Records: a list for each family",
        ],
      ],
      one: () => `<div class="narrow">${parts.compare}</div>`,
      title: "A table to compare, in 348 px",
    },
    corners: {
      forms: [
        [
          "square",
          "Chosen: square, every one",
        ],
        [
          "two",
          "2 px, wider on each line outside",
        ],
        [
          "six",
          "6 px, wider on each line outside",
        ],
      ],
      one: () =>
        `<div class="actions">${button("Use for titles", "first")}<button class="button" data-s="focus">Compare</button><button class="button" disabled>Merge</button></div><div class="options"><button class="option">Hide it</button><button class="option" aria-checked="true">Fallback</button><button class="option">Keep</button></div><div class="holds"><span class="field"><input value="Medium"></span>${menu(
          [
            "Light",
            "Medium",
            "Bold",
          ],
          1,
        )}</div><div class="holds">${dialog(`<label class="mark"><input class="square" type="checkbox" checked>Keep its licence</label><div class="actions">${button("Remove", "danger")}${button("Cancel")}</div>`)}</div>`,
      title: "The corners",
    },
    density: {
      forms: [
        [
          "compact",
          "Compact: to find and to compare",
        ],
        [
          "comfortable",
          "Comfortable: to read and to decide",
        ],
      ],
      one: (key) =>
        `<div class="narrow">${table(faces, (at) => (at === 2 ? 'aria-selected="true"' : "")).replace('data-density="compact"', `data-density="${key}"`)}<div data-density="${key}">${plain(measured)}</div></div>`,
      title:
        "Two densities, one text: what is pressed is 44 px in both, a line only read is 36 px in the compact one",
    },
    dialog: {
      forms: [
        [
          "ink",
          "Chosen: the inner outline is 2 px of ink while it answers, 1 px under its menu",
        ],
        [
          "outlines",
          "Three thin outlines, as Motion draws them",
        ],
      ],
      one: () =>
        `${[
          "",
          "focus",
          "menu",
        ]
          .map(
            (s) =>
              `<div class="scene ${s === "menu" ? "chain" : ""}"><div class="under">${lines}</div><div class="veil"></div>${dialog(`<div class="actions"><button class="button first">Add it</button>${button("Cancel")}</div>`).replace('<span class="field">', `<span class="field" data-s="${s === "focus" ? "focus" : ""}">`)}${
                s === "menu"
                  ? menu(
                      [
                        "Light",
                        "Regular",
                        "Medium",
                        "SemiBold",
                      ],
                      2,
                    )
                  : ""
              }</div>`,
          )
          .join("")}`,
      title:
        "The outlines of a dialog: alone, with a field in focus, with a menu open over it",
    },
    disabled: {
      forms: [
        [
          "strong",
          "Today: dashed, as strong as a live edge",
        ],
        [
          "dim",
          "Chosen: dashed and dim",
        ],
        [
          "solid",
          "Solid and dim",
        ],
      ],
      one: () =>
        `<div class="actions">${[
          "Add",
          "Rename",
          "Merge!",
          "Export",
          "Print!",
          "Compare!",
          "Share",
          "Send!",
          "Copy",
          "Restore",
        ]
          .map(
            (word, at) =>
              `<button class="button ${at === 0 ? "first" : ""}" ${word.endsWith("!") ? "disabled" : ""}>${word.replace("!", "")}</button>`,
          )
          .join(
            "",
          )}</div><label class="ask"><span class="label">Name</span><span class="field"><input value="Barlow Medium"></span></label><label class="ask"><span class="label">Origin</span><span class="field"><input value="The tag of its project" disabled></span></label><div class="options"><button class="option">All</button><button class="option" aria-checked="true" disabled>Roman</button><button class="option">Italic</button></div>`,
      title: "What does not answer",
    },
    layers: {
      forms: [
        [
          "today",
          "Today: 2 px, the grey of any edge",
        ],
        [
          "strong",
          "Chosen: 2 px of ink, in front alone",
        ],
        [
          "double",
          "Two lines of ink, 4 px apart",
        ],
        [
          "raised",
          "2 px of ink and the raised ground",
        ],
        [
          "shadow",
          "1 px and a shadow",
        ],
      ],
      one: () =>
        `<div class="scene">${frame("Files", plain(faces.slice(0, 6)), "behind")}${frame("Barlow Medium", plain(measured), "front")}</div><div class="scene"><div class="under">${lines}</div><div class="veil"></div>${dialog("")}${menu(
          [
            "Light",
            "Regular",
            "Medium",
            "SemiBold",
            "Bold",
          ],
        )}</div>`,
      title: "What is on top",
    },
    order: {
      forms: [
        [
          "keep",
          "Chosen: what passes adds a line, inside",
        ],
        [
          "take",
          "What passes takes the line, as today",
        ],
      ],
      one: () =>
        `<div class="grid">${[
          [
            "",
            "At rest",
          ],
          [
            "pointer",
            "Pointer",
          ],
          [
            "pressed",
            "Pressed",
          ],
          [
            "focus",
            "Focus",
          ],
          [
            "focus pressed",
            "Focus, pressed",
          ],
        ]
          .map(
            ([s, word]) =>
              `<span class="label">${word}</span><span class="field wrong" data-s="${s}"><input size="6" value="950"></span><span class="options"><button class="option" aria-checked="true" data-s="${s}">Roman</button><button class="option">Italic</button></span>${button("Add", `first" data-s="${s}`)}`,
          )
          .join("")}</div>`,
      title:
        "What passes over what lasts: a wrong field, a chosen option, the first button",
    },
    "read-only": {
      forms: [
        [
          "plain",
          "Chosen: plain text",
        ],
        [
          "under",
          "A line under the value",
        ],
        [
          "edge",
          "An edge with no ground",
        ],
      ],
      one: () =>
        `<dl class="mixed">${[
          [
            "Family",
            "Barlow",
            1,
          ],
          [
            "Version",
            "1.408",
            0,
          ],
          [
            "Weight",
            "500",
            1,
          ],
          [
            "Glyphs",
            "694",
            0,
          ],
          [
            "Licence",
            "OFL 1.1",
            0,
          ],
          [
            "Fallback",
            "sans-serif",
            1,
          ],
        ]
          .map(
            ([name, value, live]) =>
              `<dt class="label">${name}</dt><dd>${live ? `<span class="field"><input value="${value}"></span>` : `<span class="only">${value}</span>`}</dd>`,
          )
          .join("")}</dl>`,
      title: "What can only be read",
    },
    round: {
      forms: [
        [
          "thick",
          "Chosen: 2 px, 24 px wide",
        ],
        [
          "thin",
          "Today: 1 px, 18 px wide",
        ],
      ],
      one: () =>
        `<div class="choices">${[
          "Upright",
          "Italic",
          "Both",
        ]
          .map(
            (word, at) =>
              `<label class="mark"><input class="round" type="radio" name="${Math.random()}" ${at === 1 ? "checked" : ""}>${word}</label>`,
          )
          .join("")}</div>`,
      title: "The line of a round mark",
    },
  };
  const asked = new URLSearchParams(location.search);
  const name = asked.get("sheet") ?? "layers";
  const sheet = sheets[name];
  if (asked.get("theme"))
    document.documentElement.dataset.theme = asked.get("theme");
  document.body.dataset.sheet = name;
  document.body.innerHTML = `<h1 class="title">${sheet.title}</h1><div class="forms">${sheet.forms.map(([key, words]) => `<section class="form-of f-${key}"><h2 class="label">${words}</h2>${sheet.one(key)}</section>`).join("")}</div>`;
  globalThis.reserve();
  document.documentElement.dataset.ready = "yes";
  if (parent !== window)
    document.fonts.ready.then(() =>
      parent.postMessage(
        {
          height: Math.ceil(document.body.getBoundingClientRect().height),
        },
        "*",
      ),
    );
})();
