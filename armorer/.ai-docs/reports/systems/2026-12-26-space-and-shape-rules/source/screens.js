// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

(() => {
  const { files } = globalThis;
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
<header class="bar"><a class="home" href="#">Type drawer</a><nav class="tabs" role="tablist" aria-label="Pages">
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
  .join("")}</nav></header>`;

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
<div class="part"><div class="body whole"><h1 class="title">Four families, 24 files</h1>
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
  const act = `
<div class="tools"><label class="sort"><span class="label">Sort by</span><span class="field"><select>${order.map((word) => `<option ${word === "Size" ? "selected" : ""}>${word}</option>`).join("")}</select></span></label>
<label class="mark all"><input class="square" type="checkbox">Choose all 24</label>
<button class="button">Export</button><button class="button" disabled>Merge</button></div>
<div class="act" data-density="compact"><table><thead><tr><th class="pick"><label class="mark"><input class="square" type="checkbox" aria-label="Choose all"></label></th><th scope="col">Face</th><th scope="col" class="number">Weight</th><th scope="col" class="number">Glyphs</th><th scope="col" class="number">Size, KB</th><th></th></tr></thead><tbody>
${listed
  .map((file, at) => {
    const on = at === 3;
    return `<tr class="row" ${on ? 'aria-selected="true"' : ""}><td class="pick"><label class="mark"><input class="square" type="checkbox" ${on ? "checked" : ""} aria-label="Choose ${nameOf(file)}"></label></td><th scope="row"><button class="go">${nameOf(file)}</button></th><td class="number" data-name="Weight">${file.weight}</td><td class="number" data-name="Glyphs">${file.glyphs.toLocaleString("en")}</td><td class="number" data-name="Size, KB">${one(file.kb, 1)}</td><td class="do"><button class="button quiet" aria-haspopup="menu">More</button></td></tr>`;
  })
  .join("")}</tbody></table></div>`;
  const chosen = listed[3];
  const detail = `
<h2 class="heading">${nameOf(chosen)}</h2>
<dl class="values" data-density="compact">${[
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
      "Height of x",
      one(chosen.x, 3),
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
    .join("")}</dl>
<div class="actions"><button class="button first">Use for titles</button><button class="button">Compare</button><button class="button danger">Remove</button></div>`;
  const menu = `<ul class="menu" role="menu" hidden>${[
    "Open",
    "Compare with…",
    "Copy its name",
    "Copy its SHA-256",
    "Remove",
  ]
    .map(
      (word) =>
        `<li><button class="entry" role="menuitem">${word}</button></li>`,
    )
    .join("")}</ul>`;
  const dialog = `
<div class="veil" hidden></div><div class="dialog" role="dialog" aria-modal="true" aria-labelledby="ask" aria-describedby="why" hidden>
<header><h2 class="title" id="ask">Remove ${nameOf(chosen)} from the drawer?</h2><button class="button quiet close">Close</button></header>
<p id="why">Its ${one(chosen.kb, 1)} KB leave the drawer, and ${files.length - 1} files stay. ${chosen.family} Italic is one of them.</p>
<div class="actions"><button type="button" class="button danger">Remove</button><button type="button" class="button">Keep it</button></div></div>`;
  const adding = `<h2 class="heading">Add a face</h2>
<form class="form"><label class="ask"><span class="label">Family</span><span class="field"><select><option>Barlow</option></select></span></label>
<label class="ask"><span class="label">Address of the file</span><span class="field wrong"><input value="https://example.org/fonts/Barlow-Medium.woff"></span><span class="note error">The drawer takes WOFF2 and TTF. This file is a WOFF.</span></label>
<fieldset class="ask"><legend class="label">Style</legend><div class="choices"><label class="mark"><input class="round" type="radio" name="style" checked>Upright</label><label class="mark"><input class="round" type="radio" name="style">Italic</label></div></fieldset>
<div class="actions"><button type="button" class="button first">Add the face</button><button type="button" class="button">Cancel</button></div></form>`;
  const filesPage = `${bar("files")}<main><div class="split"><div class="list"><h1 class="title">Files <button class="button first add">Add a face</button></h1>${act}</div><aside class="detail">${detail}</aside></div></main>${menu}${dialog}`;

  const ask = (word, inside, note = "") =>
    `<label class="ask"><span class="label">${word}</span>${inside}${note ? `<span class="note">${note}</span>` : ""}</label>`;
  const field = (value, kind = "long", extra = "") =>
    `<span class="field ${kind}"><input value="${value}" ${extra}></span>`;
  const settings = `${bar("settings")}<main class="asks"><div class="part"><div class="body whole"><h1 class="title">Settings of Barlow</h1></div></div>
<section class="part"><h2 class="name heading">In the style sheet</h2><div class="body form">
${ask("Name of the family", field("Barlow"))}
${ask("Face used when Barlow does not load", field("Inter, sans-serif"), "The first one that the reader’s machine has is taken.")}
<fieldset class="ask"><legend class="label">Show the text while the file loads</legend><div class="options" role="radiogroup"><button type="button" class="option" role="radio" aria-checked="false">Hide it</button><button type="button" class="option" role="radio" aria-checked="true">Fallback</button><button type="button" class="option" role="radio" aria-checked="false">Fallback, then keep</button></div></fieldset></div></section>
<section class="part"><h2 class="name heading">Size and weight</h2><div class="body form"><div class="pair">
${ask("Smallest size, px", field("24", "short", 'inputmode="numeric"'))}
${ask("Heaviest weight", '<span class="field short wrong"><input value="950" inputmode="numeric"></span><span class="note error">Barlow stops at 900.</span>')}</div>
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
<section class="part"><h2 class="name heading">Origin</h2><div class="body form"><dl class="values" data-density="compact"><div><dt>Version</dt><dd>${medium.version}</dd></div><div><dt>Licence</dt><dd>SIL Open Font License 1.1</dd></div><div><dt>Files</dt><dd>18</dd></div></dl>
<div class="actions"><button class="button first">Save</button><button class="button" disabled>Undo</button><button class="button danger">Remove the family</button></div></div></section></main>`;

  const box = (word, inside, name) =>
    `<section class="window ${name}"><header><h2 class="label">${word}</h2><span><button class="button quiet" aria-haspopup="menu">More</button><button class="button quiet">Close</button></span></header><div class="inside" data-density="compact">${inside}</div></section>`;
  const rows = (list) =>
    `<table class="plain">${list.map(([a, b]) => `<tr><th scope="row">${a}</th><td class="number">${b}</td></tr>`).join("")}</table>`;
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
  )}<ul class="menu" role="menu" hidden>${[
    "Open",
    "Compare with…",
    "Copy its name",
    "Remove",
  ]
    .map(
      (word) =>
        `<li><button class="entry" role="menuitem">${word}</button></li>`,
    )
    .join("")}</ul></main>`;

  globalThis.screens = {
    files: filesPage,
    measures,
    settings,
    windows,
  };
  globalThis.parts = {
    act,
    claims,
    compare,
    detail,
    pane: adding,
  };
})();
