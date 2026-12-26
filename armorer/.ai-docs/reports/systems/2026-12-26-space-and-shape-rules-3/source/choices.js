// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

(() => {
  const { parts } = globalThis;
  const { close, expand } = parts.signs;
  const dots =
    '<svg class="icon solid" viewBox="0 0 16 16" aria-hidden="true"><path d="M2 7h2v2H2zM7 7h2v2H7zM12 7h2v2h-2z"/></svg>';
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
    `<div class="act"><table><tbody>${rows.map(([name, value], at) => `<tr class="row" ${more(at)}><th scope="row"><button class="go" ${/data-s="[a-z ]+"/.exec(more(at)) ?? ""}>${name}</button></th><td class="number">${value}</td></tr>`).join("")}</tbody></table></div>`;
  const plain = (rows) =>
    `<dl class="values">${rows.map(([name, value]) => `<div><dt>${name}</dt><dd class="number">${value}</dd></div>`).join("")}</dl>`;
  const frame = (word, inside, kind) =>
    `<section class="window ${kind}"><header><span class="label">${word}</span>${button(`${close}Close`, "quiet")}</header><div class="inside">${inside}</div></section>`;
  const menu = (words, on = -1, of = "Barlow") =>
    `<div class="menu"><p class="of">${of}</p><ul>${words.map((word, at) => `<li><button class="entry" ${at === on ? 'aria-checked="true"' : ""}>${word}</button></li>`).join("")}</ul></div>`;
  const lines = faces
    .concat(faces)
    .map(
      ([name, size]) =>
        `<p>Barlow ${name}, ${size} KB, read from the file and checked against its origin</p>`,
    )
    .join("");
  const chooser = (value, more = "", open = false) =>
    `<span class="field" ${more}><button type="button" class="value" ${open ? 'aria-expanded="true"' : ""}>${value}</button>${expand}</span>`;
  const dialog = (inside, more = "", open = false) =>
    `<div class="dialog" role="dialog"><div class="sheet"><div class="says"><h2 class="heading">Remove Barlow Medium?</h2><p>Its 38.4 KB leave the drawer.</p><div class="ask"><span class="label">The titles take</span>${chooser("SemiBold", more, open)}</div></div>${inside}</div></div>`;
  const answers = `<div class="actions">${button("Remove", "danger sure")}${button("Keep it")}</div>`;
  const opens = (sign, before) =>
    `<div class="tools"><span class="label">Sort by</span><span class="field"><select><option>Size</option></select>${sign ? expand : ""}</span>${button("Export")}</div><div class="act"><table><tbody>${faces
      .slice(0, 5)
      .map(
        ([name, value]) =>
          `<tr class="row"><th scope="row"><button class="go">Barlow ${name}</button></th><td class="number">${value}</td><td class="do">${button(sign ? (before ? `${dots}More` : `More${expand}`) : "More", "quiet")}</td></tr>`,
      )
      .join(
        "",
      )}</tbody></table></div><section class="window"><header><span class="label">Barlow Medium</span>${button(sign ? `${close}Close` : "Close", "quiet")}</header></section>`;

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
        `<div class="scene"><div class="under"><div class="actions">${button("Export", "first")}${button("Compare")}<button class="button" disabled>Merge</button></div>${table(faces.slice(0, 6), (at) => (at === 1 ? 'aria-selected="true" aria-current="true"' : ""))}</div><div class="veil"></div>${dialog(answers)}</div>`,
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
              'aria-selected="true" aria-current="true"',
              'data-s="focus"',
              'data-s="pointer pressed"',
              "",
              'aria-selected="true" aria-current="true" data-s="focus"',
            ][at],
        )}<div class="tabs"><button class="tab" data-s="pointer">Files</button><button class="tab" aria-selected="true">Faces</button><button class="tab" data-s="focus">Log</button><button class="tab" data-s="pointer pressed">Tests</button></div><div class="options"><button class="option" data-s="pointer">All</button><button class="option" aria-checked="true">Roman</button><button class="option" data-s="pointer pressed">Italic</button></div><div class="options"><button class="option">All</button><button class="option" aria-checked="true" data-s="focus">Roman</button><button class="option">Italic</button></div><div class="options"><button class="option">All</button><button class="option" aria-checked="true" disabled>Roman</button><button class="option">Italic</button></div>`,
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
        `<div class="actions">${button("Use for titles", "first")}<button class="button" data-s="focus">Compare</button><button class="button" disabled>Merge</button></div><div class="options"><button class="option">Hide it</button><button class="option" aria-checked="true">Fallback</button><button class="option">Keep</button></div><div class="scene hang">${chooser("Medium", "", true)}${menu(
          [
            "Light",
            "Medium",
            "Bold",
          ],
          1,
          "Weight",
        )}</div><div class="holds">${dialog(answers)}</div><label class="mark"><input class="square" type="checkbox" checked>Keep its licence</label>`,
      title: "The corners",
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
              `<div class="scene ${s === "menu" ? "chain" : ""}"><div class="under">${lines}</div><div class="veil"></div>${dialog(answers, s === "focus" ? 'data-s="focus"' : "", s === "menu")}${
                s === "menu"
                  ? menu(
                      [
                        "Regular",
                        "SemiBold",
                        "Bold",
                      ],
                      1,
                      "The titles take",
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
        `<div class="scene">${frame("Files", plain(faces.slice(0, 6)), "behind")}${frame("Barlow Medium", plain(measured), "front")}</div><div class="scene"><div class="under">${lines}</div><div class="veil"></div>${dialog(answers, "", true)}${menu(
          [
            "Regular",
            "SemiBold",
            "Bold",
          ],
          1,
          "The titles take",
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
            "pointer pressed",
            "Pressed",
          ],
          [
            "focus",
            "Focus",
          ],
          [
            "focus pointer pressed",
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
    parting: {
      forms: [
        [
          "grey",
          "One grey for every line, as in the first design",
        ],
        [
          "blue",
          "Chosen: blue parts, grey and ink can be pressed",
        ],
      ],
      one: () =>
        `<div class="narrow"><div class="actions">${button("Use for titles", "first")}${button("Compare")}<button class="button" disabled>Merge</button></div>${table(faces.slice(0, 6), (at) => (at === 2 ? 'aria-selected="true" aria-current="true"' : ""))}<div class="options"><button class="option">Hide it</button><button class="option" aria-checked="true">Fallback</button><button class="option">Keep</button></div></div>`,
      title: "A line that parts, and an edge that can be pressed",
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
    rows: {
      forms: [
        [
          "two",
          "Chosen: 44 px where you press, 36 where you only read",
        ],
        [
          "same",
          "44 px for every row",
        ],
      ],
      one: () =>
        `<div class="narrow">${table(faces, (at) => (at === 2 ? 'aria-selected="true" aria-current="true"' : ""))}${plain(measured)}</div>`,
      title: "The height of a row",
    },
    signs: {
      forms: [
        [
          "bare",
          "Bare words, as in the first design",
        ],
        [
          "arrow",
          "Chosen: one arrow after what opens, a cross before Close",
        ],
        [
          "dots",
          "Three dots before More",
        ],
      ],
      one: (key) => opens(key !== "bare", key === "dots"),
      title: "What a word opens",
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
  globalThis.fitTables(".f-above .compare");
  const ready = () => {
    for (const scene of document.querySelectorAll(".scene:has(> .menu)"))
      globalThis.placeMenu(
        scene.querySelector(".menu"),
        scene.querySelector("[aria-expanded]"),
        scene,
      );
    document.documentElement.dataset.ready = "yes";
  };
  document.fonts
    .load("1em Inter")
    .then(() => document.fonts.ready)
    .then(ready);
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
