// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

(() => {
  const { files, measure } = globalThis;
  const families = [
    "Barlow",
    "Inter",
    "Literata",
    "JetBrains Mono",
  ];
  const roles = {
    Barlow: "Titles",
    Inter: "Text, controls",
    "JetBrains Mono": "Code",
    Literata: "Long reading",
  };
  const signs = {
    close:
      '<svg class="icon" viewBox="0 0 16 16" aria-hidden="true"><path d="M3.5 3.5l9 9M12.5 3.5l-9 9"/></svg>',
    error:
      '<svg class="icon solid" viewBox="0 0 16 16" aria-hidden="true"><path fill-rule="evenodd" d="M4.881 1.22A0.75 0.75 0 0 1 5.411 1L10.589 1A0.75 0.75 0 0 1 11.119 1.22L14.78 4.881A0.75 0.75 0 0 1 15 5.411L15 10.589A0.75 0.75 0 0 1 14.78 11.119L11.119 14.78A0.75 0.75 0 0 1 10.589 15L5.411 15A0.75 0.75 0 0 1 4.881 14.78L1.22 11.119A0.75 0.75 0 0 1 1 10.589L1 5.411A0.75 0.75 0 0 1 1.22 4.881zM8 6.939L10.37 4.57L11.43 5.63L9.061 8L11.43 10.37L10.37 11.43L8 9.061L5.63 11.43L4.57 10.37L6.939 8L4.57 5.63L5.63 4.57z"/></svg>',
    expand:
      '<svg class="icon" viewBox="0 0 16 16" aria-hidden="true"><path d="M3.5 6l4.5 4.5L12.5 6"/></svg>',
    previous:
      '<svg class="icon" viewBox="0 0 16 16" aria-hidden="true"><path d="M14 8H3M7.5 3.5L3 8l4.5 4.5"/></svg>',
  };
  const one = (value, places) => value.toFixed(places);
  const sum = (list) => list.reduce((total, file) => total + file.kb, 0);
  const roman = Object.fromEntries(
    families.map((name) => [
      name,
      files.filter((file) => file.family === name && !file.italic),
    ]),
  );
  const medium = files.find((file) => file.file === "Barlow-Medium.woff2");
  const shown = Object.fromEntries(
    families.map((name) => [
      name,
      name === "Barlow" ? medium : roman[name][0],
    ]),
  );
  const size = Object.fromEntries(
    families.map((name) => [
      name,
      sum(files.filter((file) => file.family === name)),
    ]),
  );

  const bar = (now) => `
<header class="bar"><div><a class="home" href="#">Type drawer</a><nav class="tabs" role="tablist" aria-label="Pages">
${[
  [
    "measures",
    "Measures",
  ],
  [
    "files",
    "Files",
  ],
  [
    "settings",
    "Settings",
  ],
]
  .map(
    ([key, word]) =>
      `<button class="tab" role="tab" aria-selected="${key === now}">${word}</button>`,
  )
  .join("")}</nav></div></header>`;

  const columns = [
    [
      "Glyphs",
      (name) => shown[name].glyphs.toLocaleString("en"),
      true,
    ],
    [
      "Characters",
      (name) => shown[name].chars.toLocaleString("en"),
      true,
    ],
    [
      "All files, KB",
      (name) => one(size[name], 1),
      true,
    ],
    [
      "Files",
      (name) => files.filter((file) => file.family === name).length,
      true,
    ],
    [
      "Weights",
      (name) => (name === "Barlow" ? "9 of 9" : `${shown[name].weight}`),
      true,
    ],
    [
      "Height of x",
      (name) => one(shown[name].x, 3),
      true,
    ],
    [
      "Height of H",
      (name) => one(shown[name].cap, 3),
      true,
    ],
    [
      "Width of 0",
      (name) => one(shown[name].figure, 3),
      true,
    ],
    [
      "Own line",
      (name) => one(shown[name].line, 3),
      true,
    ],
    [
      "Use",
      (name) => roles[name],
      false,
    ],
  ];

  const compare = `
<div class="compare" role="region" aria-label="The four families, measured" tabindex="0"><table>
<thead><tr><th scope="col">Family</th>${columns.map(([word, , number]) => `<th scope="col" class="${number ? "number" : ""}">${word}</th>`).join("")}</tr></thead>
${families
  .map(
    (
      name,
    ) => `<tbody><tr class="over"><th scope="rowgroup" colspan="${columns.length}"><span>${name}</span></th></tr>
<tr><th scope="row">${name}</th>${columns.map(([word, read, number]) => `<td data-name="${word}" class="${number ? "number" : ""}">${read(name)}</td>`).join("")}</tr></tbody>`,
  )
  .join("")}</table></div><p class="more" hidden></p>`;

  const claims = `<section class="part claim"><h2 class="name big">${Math.round(sum(roman.Inter))} KB</h2><div class="body"><p class="text">One file of Inter, upright: every weight from 100 to 900, and ${shown.Inter.glyphs.toLocaleString("en")} glyphs in each of them. A page takes this file once, and all of its weights come with it.<i class="node"></i></p></div></section>
<section class="part"><h2 class="name heading">Barlow has one file for each weight</h2><div class="body"><div class="text proof">
<p>Its nine upright files weigh ${Math.round(sum(roman.Barlow))} KB, and each has ${medium.glyphs} glyphs. The file of the titles, Medium, weighs ${one(medium.kb, 1)} KB, and it is the one a page needs.</p></div></div></section>
<section class="part"><h2 class="name heading">Barlow and Literata have the smaller letters</h2><div class="body"><div class="text proof">
<p>The x of Barlow is ${one(medium.x, 3)} of the size and that of Literata ${one(shown.Literata.x, 3)}, against ${one(shown.Inter.x, 3)} for Inter and ${one(shown["JetBrains Mono"].x, 3)} for JetBrains Mono. At 18 px that is ${one(medium.x * 18, 1)} px for Barlow and ${one(shown.Inter.x * 18, 1)} for Inter.</p>
<p>A label in Barlow therefore looks smaller than one in Inter at the same size, so Barlow stays with the titles.</p></div></div></section>`;
  const measures = `${bar("measures")}<main class="proves">
<div class="part opens"><div class="body"><h1 class="title">Four families, 24 files</h1>
<p class="text lead">Each number is read from the files of this drawer, not from the pages of their projects.</p></div></div>
${claims}
<section class="part wide"><h2 class="name heading">The four side by side</h2><div class="body whole">${compare}</div></section>
</main>`;

  const order = [
    "Name",
    "Size",
    "Glyphs",
    "Weight",
  ];
  const nameOf = (file) =>
    file.file
      .replace(/\.(woff2|ttf)$/, "")
      .replace(/\[.*\]/, "")
      .replace("Variable", "")
      .replace("-Italic", " Italic")
      .replace("-", " ")
      .replace("JetBrainsMono", "JetBrains Mono")
      .replace(/([a-z])([A-Z])/g, (_, a, b) =>
        [
          "t",
          "a",
          "i",
        ].includes(a) && b === "M"
          ? a + b
          : `${a} ${b}`,
      )
      .replace("Jet Brains", "JetBrains")
      .replace("Extra Bold", "ExtraBold")
      .replace("Extra Light", "ExtraLight")
      .replace("Semi Bold", "SemiBold");
  const listed = [
    ...files,
  ].sort((a, b) => b.kb - a.kb);
  const lasting = [
    3,
    5,
    7,
  ];
  const off = `<svg class="icon solid unlike" viewBox="0 0 16 16" role="img" aria-label="is not the file of its origin">${signs.error.slice(signs.error.indexOf("<path"))}`;
  const cellsOf = (file, read) => ({
    Glyphs: read ? file.glyphs.toLocaleString("en") : "",
    Weight: read ? file.weight : "",
  });
  const rowOf = (file, { on = false, read = true, unlike = false } = {}) => {
    const live = read ? "" : "disabled";
    return `<tr class="row" data-file="${file.file}" ${on ? 'aria-selected="true"' : ""}><td class="pick"><label class="mark"><input class="square" type="checkbox" ${on ? "checked" : ""} ${live} aria-label="Choose ${nameOf(file)}"></label></td><th scope="row"><button class="go" ${live}>${nameOf(file)}${unlike ? off : ""}</button></th><td class="number" data-name="Weight">${cellsOf(file, read).Weight}</td><td class="number" data-name="Glyphs">${cellsOf(file, read).Glyphs}</td><td class="number" data-name="Size, KB">${one(file.kb, 1)}</td><td class="do"><button class="button quiet" aria-haspopup="menu" aria-expanded="false" ${live}>More${signs.expand}</button></td></tr>`;
  };
  const actOf = ({
    all = listed,
    names = true,
    read = all.length,
    unlike = [],
  } = {}) => {
    const live = read < all.length ? "disabled" : "";
    return `
<div class="tools"><label class="sort"><span class="label">Sort by</span><span class="field"><select ${live}>${order.map((word) => `<option ${word === "Size" ? "selected" : ""}>${word}</option>`).join("")}</select>${signs.expand}</span></label>
<label class="mark all"><input class="square" type="checkbox" ${live}>Choose all</label>
${names ? `<label class="sort find"><span class="label">Find</span><span class="field"><input type="text" size="4" spellcheck="false" autocomplete="off" ${live}></span></label>` : ""}
<button class="button export" ${live}>Export</button><button class="button" disabled>Merge</button></div>
<div class="none" hidden><p class="nothing"></p><button class="button every-file">Show all ${all.length} files</button></div>
<div class="act"><table><thead><tr><th class="pick"><label class="mark"><input class="square" type="checkbox" ${live} aria-label="Choose all"></label></th><th scope="col">Face</th><th scope="col" class="number">Weight</th><th scope="col" class="number">Glyphs</th><th scope="col" class="number">Size, KB</th><th></th></tr></thead><tbody>
${all
  .map((file, at) =>
    rowOf(file, {
      on: lasting.includes(at),
      read: at < read,
      unlike: unlike.includes(file.file),
    }),
  )
  .join("")}</tbody></table></div>`;
  };
  const act = actOf({
    names: false,
  });
  const chosen = listed[3];
  const back = (count) =>
    `<button type="button" class="button back">${signs.previous}Back to the ${count < 2 ? "drawer" : `${count} files`}</button>`;
  const titles = "Barlow-Medium.woff2";
  const detailOf = (file, { all = files, unlike = false } = {}) => {
    const used = file.file === titles;
    return `${back(all.length)}
<h2 class="heading" tabindex="-1">${nameOf(file)}</h2>
<dl class="values">${[
      [
        "Family",
        file.family,
      ],
      [
        "Weights",
        file.weight,
      ],
      [
        "Glyphs",
        file.glyphs.toLocaleString("en"),
      ],
      [
        "Characters",
        file.chars.toLocaleString("en"),
      ],
      [
        "Height of x",
        one(file.x, 3),
      ],
      [
        "Version",
        file.version,
      ],
      ...(used
        ? [
            [
              "Use",
              "Titles",
            ],
          ]
        : []),
    ]
      .map(
        ([word, value]) =>
          `<div><dt>${word}</dt><dd class="number">${value}</dd></div>`,
      )
      .join("")}</dl>
${
  unlike
    ? `<p class="note error">${signs.error}<span>Its SHA\u2011256 is not that of the file of its origin.</span></p>`
    : `<p class="proven">Its SHA-256 is that of the file of its <span class="keep">origin.<i class="node"></i></span></p>`
}
<div class="actions">${unlike ? '<button class="button first">Fetch it again</button>' : `${used ? "" : '<button class="button first">Use for titles</button>'}<button class="button">Compare</button>`}<button class="button danger">Remove</button></div>`;
  };
  const detail = detailOf(chosen);
  const menuOf = (name, words) =>
    `<div class="menu" hidden><p class="of" id="of">${name}</p><ul role="menu" aria-labelledby="of">${words
      .map(
        (word) =>
          `<li role="none" ${word === "Remove" ? 'class="apart"' : ""}><button class="entry" role="menuitem" tabindex="-1">${word}</button></li>`,
      )
      .join("")}</ul></div>`;
  const does = [
    "Open",
    "Compare with…",
    "Copy its name",
    "Copy its SHA\u2011256",
    "Remove",
  ];
  const menu = menuOf(nameOf(chosen), does);
  const stay = (file, all) => {
    const left = all.filter((other) => other.file !== file.file);
    if (left.length === 0) return "and none stays.";
    const kin = left.filter(({ family }) => family === file.family);
    const stays = `and ${left.length} ${left.length === 1 ? "file stays" : "files stay"}`;
    if (kin.length === 0) return `${stays}, none of ${file.family}.`;
    if (kin.length === 1) return `${stays}. ${nameOf(kin[0])} is one of them.`;
    return `${stays}, ${kin.length} of them of ${file.family}.`;
  };
  const heirs = listed.filter(
    ({ family, file, italic }) =>
      family === "Barlow" && file !== titles && !italic,
  );
  const heir = heirs.find(({ weight }) => weight === "600");
  const choice = `<div class="ask"><span class="label" id="take">The titles take</span><span class="field"><button type="button" class="value" aria-haspopup="menu" aria-expanded="false" aria-labelledby="take taken"><span id="taken">${nameOf(heir)}</span></button>${signs.expand}</span></div>`;
  const askOf = (file, all = files) => `
<div class="sheet"><div class="says"><h2 class="heading" id="ask" tabindex="-1">Remove ${nameOf(file)} from the drawer?</h2>
<p id="why">Its ${one(file.kb, 1)} KB leave the drawer, ${stay(file, all)}</p>${file.file === titles ? choice : ""}</div>
<div class="actions"><button type="button" class="button danger sure">Remove</button><button type="button" class="button keep">Keep it</button></div></div>`;
  const dialog = `
<div class="veil" hidden></div><div class="dialog" role="dialog" aria-modal="true" aria-labelledby="ask" aria-describedby="why" hidden>${askOf(chosen)}</div>`;
  const addingTo = (
    count,
  ) => `${back(count)}<h2 class="heading" tabindex="-1">Add a face</h2>
<form class="form"><label class="ask"><span class="label">Family</span><span class="field"><select><option>Barlow</option></select>${signs.expand}</span></label>
<label class="ask"><span class="label">Address of the file</span><span class="field wrong"><input value="https://example.org/fonts/Barlow-Medium.woff"></span><span class="note error">${signs.error}The drawer takes WOFF2 and TTF. This file is a WOFF.</span></label>
<fieldset class="ask"><legend class="label">Style</legend><div class="choices"><label class="mark"><input class="round" type="radio" name="style" checked>Upright</label><label class="mark"><input class="round" type="radio" name="style">Italic</label></div></fieldset>
<div class="actions"><button type="button" class="button first">Add the face</button><button type="button" class="button">Cancel</button></div></form>`;
  const drawers = {
    empty: {
      all: [],
    },
    one: {
      all: [
        chosen,
      ],
    },
    reading: {
      read: 9,
    },
    unlike: {
      unlike: [
        chosen.file,
      ],
    },
    whole: {},
  };
  const filesOf = (kind) => {
    const { all = listed, read = all.length, unlike = [] } = drawers[kind];
    return `${bar("files")}<main class="works"><div class="split" data-drawer="${kind}"><div class="list"><div class="claims"><h1 class="title" tabindex="-1" aria-live="polite" aria-atomic="true">${measure.title(
      {
        all: all.length,
        found: all.length,
        read,
      },
    )}</h1><p class="proven"></p><button class="button first add" aria-expanded="false">Add a face</button></div>${actOf(
      {
        all,
        read,
        unlike,
      },
    )}</div><aside class="detail">${
      all.includes(chosen)
        ? detailOf(chosen, {
            all,
            unlike: unlike.includes(chosen.file),
          })
        : ""
    }</aside></div></main>${dialog}${menu}`;
  };
  const ask = (word, inside, note = "") =>
    `<label class="ask"><span class="label">${word}</span>${inside}${note ? `<span class="note">${note}</span>` : ""}</label>`;
  const field = (value, kind = "long", extra = "") =>
    `<span class="field ${kind}"><input value="${value}" ${extra}></span>`;
  const settings = `${bar("settings")}<main class="asks"><div class="part"><div class="body"><h1 class="title">Settings of Barlow</h1></div></div>
<section class="part"><h2 class="name heading">In the style sheet</h2><div class="body form">
${ask("Name of the family", field("Barlow"))}
${ask("Face used when Barlow does not load", field("Inter, sans-serif"), "The first one that the reader’s machine has is taken.")}
<fieldset class="ask"><legend class="label">Show the text while the file loads</legend><div class="options" role="radiogroup"><button type="button" class="option" role="radio" aria-checked="false">Hide it</button><button type="button" class="option" role="radio" aria-checked="true">Fallback</button><button type="button" class="option" role="radio" aria-checked="false">Fallback, then keep</button></div></fieldset></div></section>
<section class="part"><h2 class="name heading">Size and weight</h2><div class="body form"><div class="pair">
${ask("Smallest size, px", field("24", "short", 'inputmode="numeric"'))}
${ask("Heaviest weight", '<span class="field short wrong"><input value="950" inputmode="numeric"></span><span class="note error">' + signs.error + "Barlow stops at 900.</span>")}</div>
<fieldset class="ask"><legend class="label">Weights to load</legend><div class="choices">${[
    "400",
    "500",
    "600",
  ]
    .map(
      (word) =>
        `<label class="mark"><input class="square" type="checkbox" ${word === "500" ? "checked" : ""}>${word}</label>`,
    )
    .join(
      "",
    )}<label class="mark"><input class="square" type="checkbox" checked disabled>700, set by the theme</label></div></fieldset></div></section>
<section class="part"><h2 class="name heading">Origin</h2><div class="body form"><dl class="values"><div><dt>Version</dt><dd>${medium.version}</dd></div><div><dt>Licence</dt><dd>SIL Open Font License 1.1</dd></div><div><dt>Files</dt><dd>18</dd></div></dl></div></section>
<section class="part"><h2 class="name heading">Keep these settings</h2><div class="body form"><div class="actions"><button class="button first">Save</button><button class="button" disabled>Undo</button></div></div></section>
<section class="part"><h2 class="name heading">Remove Barlow</h2><div class="body form"><p class="text">Its 18 files leave the drawer.</p><div class="actions"><button class="button danger">Remove the family</button></div></div></section></main>`;

  const box = (word, inside, name) =>
    `<section class="window ${name}"><header><h2 class="label">${word}</h2><span><button class="button quiet" aria-haspopup="menu" aria-expanded="false">More${signs.expand}</button><button class="button quiet">${signs.close}Close</button></span></header><div class="inside">${inside}</div></section>`;
  const rows = (list) =>
    `<dl class="values">${list.map(([a, b]) => `<div><dt>${a}</dt><dd class="number">${b}</dd></div>`).join("")}</dl>`;
  const windows = `<main class="desk">${box(
    "Files, 24",
    rows(
      listed.slice(0, 14).map((file) => [
        nameOf(file),
        `${one(file.kb, 1)} KB`,
      ]),
    ),
    "behind",
  )}${box(
    nameOf(chosen),
    `<dl class="values">${[
      [
        "Family",
        chosen.family,
      ],
      [
        "Weights",
        chosen.weight,
      ],
      [
        "Glyphs",
        chosen.glyphs.toLocaleString("en"),
      ],
      [
        "Characters",
        chosen.chars.toLocaleString("en"),
      ],
      [
        "Height of H",
        one(chosen.cap, 3),
      ],
      [
        "Height of x",
        one(chosen.x, 3),
      ],
      [
        "Width of 0",
        one(chosen.figure, 3),
      ],
      [
        "Own line",
        one(chosen.line, 3),
      ],
      [
        "Version",
        chosen.version,
      ],
    ]
      .map(
        ([word, value]) =>
          `<div><dt>${word}</dt><dd class="number">${value}</dd></div>`,
      )
      .join("")}</dl>`,
    "front",
  )}${menuOf(nameOf(chosen), [
    "Open",
    "Compare with…",
    "Copy its name",
    "Remove",
  ])}</main>`;

  globalThis.screens = {
    files: filesOf,
    measures,
    settings,
    windows,
  };
  globalThis.parts = {
    act,
    addingTo,
    askOf,
    cellsOf,
    claims,
    compare,
    detail,
    detailOf,
    drawers,
    heirs,
    listed,
    nameOf,
    off,
    signs,
  };
})();
