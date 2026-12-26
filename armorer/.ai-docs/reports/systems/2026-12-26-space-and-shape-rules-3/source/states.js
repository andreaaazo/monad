// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

(() => {
  const word = "Medium";
  const strip = (row) => `<table class="act"><tbody>${row}</tbody></table>`;
  const row = (more, on = "") =>
    strip(
      `<tr class="row" ${more}><td class="pick"><label class="mark"><input class="square" type="checkbox" ${on}></label></td><th scope="row"><button class="go">${word}</button></th><td class="number">38.4</td></tr>`,
    );
  const pair = (kind, inside) => (middle) =>
    `<div class="${kind}">${middle}${inside("Bold", "")}</div>`;
  const option = (name, more) =>
    `<button class="option" ${more}>${name}</button>`;
  const tab = (name, more) => `<button class="tab" ${more}>${name}</button>`;
  const options = pair("options", option);
  const tabs = pair("tabs", tab);
  const arrow =
    '<svg class="icon" viewBox="0 0 16 16" aria-hidden="true"><path d="M3.5 6l4.5 4.5L12.5 6"/></svg>';
  const opener = (more) =>
    `<span class="field short" data-it><button type="button" class="value" ${more}>${word}</button>${arrow}</span>`;
  const inRow = (more) =>
    strip(
      `<tr class="row"><td class="number">37.4</td><td class="do"></td></tr><tr class="row"><td class="number">38.4</td><td class="do"><button class="button quiet" data-it ${more}>More${arrow}</button></td></tr><tr class="row"><td class="number">39.7</td><td class="do"></td></tr>`,
    );
  const field = (kind, more = "") =>
    `<span class="field ${kind}"><input size="8" value="${word}" ${more}></span>`;
  const mark = (type, kind, more = "") =>
    `<label class="mark"><input class="${type}" type="${type === "round" ? "radio" : "checkbox"}" ${more}>${word}</label>`;
  const chosen = 'data-it aria-checked="true"';

  const controls = [
    {
      html: `<button class="button" data-it>${word}</button>`,
      name: "Button",
    },
    {
      html: `<button class="button first" data-it>${word}</button>`,
      name: "First button",
    },
    {
      html: `<button class="button first" aria-expanded="true" data-it>${word}</button>`,
      lasts: "Button",
      name: "First button, open",
    },
    {
      html: `<button class="button danger" data-it>${word}</button>`,
      lasts: "Button",
      name: "Destructive",
    },
    {
      html: `<button class="button danger sure" data-it>${word}</button>`,
      lasts: "Button",
      name: "Destructive, confirmed",
    },
    {
      html: `<button class="button quiet" data-it>${word}</button>`,
      name: "Quiet button",
    },
    {
      html: `<button class="button quiet" aria-expanded="true" data-it>${word}</button>`,
      lasts: "Quiet button",
      name: "Quiet button, open",
    },
    {
      html: inRow(""),
      name: "Button in a row",
    },
    {
      html: inRow('aria-expanded="true"'),
      lasts: "Button in a row",
      name: "Button in a row, open",
    },
    {
      html: options(option(word, "data-it")),
      name: "Option",
    },
    {
      html: options(option(word, chosen)),
      lasts: "Option",
      name: "Option, chosen",
    },
    {
      focus: "input",
      html: field("short").replace("<span", "<span data-it"),
      name: "Field",
      still: [
        "pressed",
      ],
    },
    {
      focus: "input",
      html: field("short wrong").replace("<span", "<span data-it"),
      lasts: "Field",
      name: "Field, wrong",
      still: [
        "pressed",
      ],
    },
    {
      focus: "button",
      html: opener(""),
      name: "Field that opens",
      still: [
        "pressed",
      ],
    },
    {
      focus: "button",
      html: opener('aria-expanded="true"'),
      lasts: "Field that opens",
      name: "Field, open",
      still: [
        "pressed",
      ],
    },
    {
      html: tabs(tab(word, "data-it")),
      name: "Tab",
    },
    {
      html: tabs(tab(word, 'data-it aria-selected="true"')),
      lasts: "Tab",
      name: "Tab, chosen",
    },
    {
      focus: ".go",
      html: row("data-it"),
      name: "Row",
    },
    {
      focus: ".go",
      html: row('data-it aria-selected="true"', "checked"),
      lasts: "Row",
      name: "Row, chosen",
    },
    {
      focus: ".go",
      html: row('data-it aria-selected="true" aria-current="true"', "checked"),
      lasts: "Row, chosen",
      name: "Row, current",
    },
    {
      html: `<button class="entry" data-it>${word}</button>`,
      name: "Entry of a menu",
    },
    {
      html: `<span class="apart"><button class="entry" data-it>${word}</button></span>`,
      name: "Entry that removes",
    },
    {
      html: `<button class="entry" ${chosen}>${word}</button>`,
      lasts: "Entry of a menu",
      name: "Entry, chosen",
    },
    {
      focus: "input",
      html: mark("round", "").replace("<label", "<label data-it"),
      name: "Choice of one",
    },
    {
      focus: "input",
      html: mark("round", "", "checked").replace("<label", "<label data-it"),
      lasts: "Choice of one",
      name: "Choice, chosen",
    },
    {
      focus: "input",
      html: mark("square", "").replace("<label", "<label data-it"),
      name: "Choice of many",
    },
    {
      focus: "input",
      html: mark("square", "", "checked").replace("<label", "<label data-it"),
      lasts: "Choice of many",
      name: "Choice of many, chosen",
    },
    {
      focus: "input",
      html: mark("square", "", "data-some").replace("<label", "<label data-it"),
      lasts: "Choice of many",
      name: "Choice of many, some",
    },
    {
      html: `<a class="link" href="#" data-it>${word}</a>`,
      name: "Link",
    },
  ];
  const off = "data-it disabled";
  const still = [
    {
      html: `<button class="button" ${off}>${word}</button>`,
      name: "Button, disabled",
    },
    {
      html: `<button class="button first" ${off}>${word}</button>`,
      name: "First button, disabled",
    },
    {
      html: `<button class="button danger" ${off}>${word}</button>`,
      name: "Destructive, disabled",
    },
    {
      html: `<button class="button quiet" ${off}>${word}</button>`,
      name: "Quiet button, disabled",
    },
    {
      html: options(option(word, off)),
      name: "Option, disabled",
    },
    {
      html: options(option(word, `${off} aria-checked="true"`)),
      name: "Option, chosen, disabled",
    },
    {
      html: tabs(tab(word, off)),
      name: "Tab, disabled",
    },
    {
      html: field("short", "disabled").replace("<span", "<span data-it"),
      name: "Field, disabled",
    },
    {
      html: mark("round", "", "disabled").replace("<label", "<label data-it"),
      name: "Choice of one, disabled",
    },
    {
      html: mark("round", "", "checked disabled").replace(
        "<label",
        "<label data-it",
      ),
      name: "Choice, chosen, disabled",
    },
    {
      html: mark("square", "", "disabled").replace("<label", "<label data-it"),
      name: "Choice of many, disabled",
    },
    {
      html: mark("square", "", "checked disabled").replace(
        "<label",
        "<label data-it",
      ),
      name: "Choice of many, chosen, disabled",
    },
    {
      html: `<dl class="values" data-it><div><dt>Weight</dt><dd>500</dd></div></dl>`,
      name: "Read only",
    },
    {
      html: `<button class="button first" aria-disabled="true" data-it>Adding…</button>`,
      name: "Waiting",
    },
  ];
  const passing = [
    [
      "Rest",
      [],
    ],
    [
      "Pointer",
      [
        "hover",
      ],
    ],
    [
      "Pressed",
      [
        "hover",
        "active",
      ],
    ],
    [
      "Focus",
      [
        "focus",
      ],
    ],
    [
      "Focus, pointer",
      [
        "hover",
        "focus",
      ],
    ],
    [
      "Focus, pressed",
      [
        "hover",
        "active",
        "focus",
      ],
    ],
  ];
  globalThis.matrix = {
    controls,
    passing,
    still,
  };
})();
