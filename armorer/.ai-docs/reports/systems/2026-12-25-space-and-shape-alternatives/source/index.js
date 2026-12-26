// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
(() => {
  const CASES_AT = "../../../ux/2026-12-25-space-and-shape-cases/source/cases/";
  const LAYERS = {
    corners: "Corners",
    edges: "Edges and states",
    elevation: "Elevation",
    grid: "Grid",
    roles: "Colour roles",
    space: "Spacing",
  };
  const LETTERS = [
    "a",
    "b",
    "c",
  ];
  const WINDOWS = [
    [
      320,
      640,
    ],
    [
      390,
      844,
    ],
    [
      768,
      1024,
    ],
    [
      960,
      600,
    ],
    [
      1024,
      768,
    ],
    [
      1280,
      800,
    ],
    [
      1440,
      900,
    ],
    [
      1920,
      1080,
    ],
    [
      2560,
      1440,
    ],
  ];
  const MODES = {
    whole: "Whole solutions",
    ...Object.fromEntries(
      Object.entries(LAYERS).map(([layer, name]) => [
        layer,
        `Only ${name.toLowerCase()}`,
      ]),
    ),
    covers: "Elevation, grounds, both",
    dialog: "Four ways to cover",
    one: "One pane",
    states: "Lines, grounds, both",
  };
  const APART = {
    covers: "elevation",
    states: "edges",
  };
  const KEYS = "0123456789p";
  const DEFAULTS = {
    base: "c",
    case: window.ARMORER_CASES[0].id,
    mode: "whole",
    motion: "full",
    other: "a",
    size: "1440",
    state: "0",
    text: "100",
    theme: "light",
    together: "1",
    zoom: "fit",
  };
  const form = document.getElementById("controls");
  const panes = document.getElementById("panes");
  const figures = document.getElementById("table");
  const state = {
    ...DEFAULTS,
    ...Object.fromEntries(new URLSearchParams(location.hash.slice(1))),
  };
  let shown = [];

  const caseNow = () =>
    window.ARMORER_CASES.find(({ id }) => id === state.case);
  const make = (tag, properties = {}, ...children) => {
    const element = Object.assign(document.createElement(tag), properties);
    element.append(...children);
    return element;
  };
  const radios = (place, name, entries) =>
    place.replaceChildren(
      ...entries.map(([value, label]) =>
        make(
          "label",
          {},
          make("input", {
            name,
            type: "radio",
            value,
          }),
          ` ${label}`,
        ),
      ),
    );
  const options = (select, entries) =>
    select.replaceChildren(
      ...entries.map(([value, text]) =>
        make("option", {
          text,
          value,
        }),
      ),
    );

  const all = (letter) =>
    Object.fromEntries(
      Object.keys(LAYERS).map((layer) => [
        layer,
        letter,
      ]),
    );
  const choices = () => {
    if (state.mode === "whole") return LETTERS.map(all);
    if (state.mode === "one")
      return [
        all(state.base),
      ];
    if (state.mode === "dialog") {
      return [
        "a",
        "b",
        "c",
        "d",
      ].map((letter) => ({
        ...all(LETTERS.includes(letter) ? letter : "c"),
        elevation: letter,
      }));
    }
    if (APART[state.mode]) {
      const line = {
        [APART[state.mode]]: state.other,
      };
      const ground = {
        roles: state.other,
      };
      return [
        {},
        line,
        ground,
        {
          ...line,
          ...ground,
        },
      ].map((taken) => ({
        ...all(state.base),
        ...taken,
      }));
    }
    return LETTERS.map((letter) => ({
      ...all(state.base),
      [state.mode]: letter,
    }));
  };
  const nameOf = (choice) => {
    const letters = Object.values(choice);
    if (new Set(letters).size === 1) return letters[0].toUpperCase();
    const count = (letter) =>
      letters.filter((other) => other === letter).length;
    const [most] = [
      ...letters,
    ].sort((one, other) => count(other) - count(one));
    const changed = Object.entries(choice)
      .filter(([, letter]) => letter !== most)
      .map(
        ([layer, letter]) =>
          `${LAYERS[layer].toLowerCase()} of ${letter.toUpperCase()}`,
      );
    return `${most.toUpperCase()}, with ${changed.join(", ")}`;
  };

  const twice = () => (state.text === "200" ? 2 : 1);
  const windowNow = () => {
    const [width, height] = WINDOWS.find(
      ([side]) => String(side) === state.size,
    );
    return {
      height: height / twice(),
      width: width / twice(),
    };
  };
  const address = (choice) => {
    const query = new URLSearchParams(caseNow().states[state.state].query);
    for (const [layer, letter] of Object.entries(choice))
      query.set(layer, letter);
    query.set("theme", state.theme);
    query.set("motion", state.motion);
    return `${CASES_AT}${state.case}.html?${query}`;
  };
  const fit = () => {
    const { width, height } = windowNow();
    for (const { frame, scale, stage } of shown) {
      const room = stage.parentElement.clientWidth;
      const by =
        state.zoom === "fit" ? Math.min(room / width, twice()) : twice();
      Object.assign(frame.style, {
        height: `${height}px`,
        transform: `scale(${by})`,
        width: `${width}px`,
      });
      const drawn = Math.min(room, width * by);
      Object.assign(stage.style, {
        height: `${height * by}px`,
        width: `${drawn}px`,
      });
      const percent = Math.round((by / twice()) * 100);
      scale.textContent = `${percent}% of its size${percent < 100 ? ": thin lines may vanish" : ""}`;
    }
  };
  const tell = (pane, message) =>
    pane.frame.contentWindow.postMessage(message, "*");
  const describe = (pane) => {
    pane.title.textContent = nameOf(pane.choice);
    pane.alone.href = address(pane.choice);
    const letters = Object.values(pane.choice);
    for (const select of pane.selects) {
      select.value = pane.choice[select.name];
      select.parentElement.classList.toggle(
        "differs",
        letters.filter((letter) => letter === select.value).length <=
          letters.length / 2,
      );
    }
  };
  const paneOf = (choice) => {
    const pane = {
      choice,
    };
    pane.title = make("h2");
    pane.scale = make("span", {
      className: "scale",
    });
    pane.alone = make("a", {
      target: "_blank",
      textContent: "Open alone",
    });
    pane.selects = Object.entries(LAYERS).map(([layer]) => {
      const select = make("select", {
        name: layer,
      });
      const letters =
        layer === "elevation"
          ? [
              ...LETTERS,
              "d",
            ]
          : LETTERS;
      options(
        select,
        letters.map((letter) => [
          letter,
          letter.toUpperCase(),
        ]),
      );
      select.addEventListener("change", () => {
        pane.choice = {
          ...pane.choice,
          [layer]: select.value,
        };
        describe(pane);
        tell(pane, {
          choice: pane.choice,
          kind: "layers",
        });
      });
      return select;
    });
    pane.frame = make("iframe", {
      src: address(choice),
    });
    pane.stage = make(
      "div",
      {
        className: "stage",
      },
      pane.frame,
    );
    pane.stage.addEventListener("scroll", () => {
      if (state.together !== "1") return;
      for (const { stage } of shown) stage.scrollLeft = pane.stage.scrollLeft;
    });
    pane.element = make(
      "section",
      {
        className: "pane",
      },
      make(
        "header",
        {},
        pane.title,
        pane.scale,
        pane.alone,
        make(
          "div",
          {
            className: "mix",
          },
          ...pane.selects.map((select) =>
            make("label", {}, `${LAYERS[select.name]} `, select),
          ),
        ),
      ),
      pane.stage,
    );
    describe(pane);
    pane.frame.title = pane.title.textContent;
    return pane;
  };

  const table = (heads, rows) =>
    make(
      "table",
      {},
      make(
        "thead",
        {},
        make(
          "tr",
          {},
          ...heads.map((textContent) =>
            make("th", {
              textContent,
            }),
          ),
        ),
      ),
      make(
        "tbody",
        {},
        ...rows.map(([name, ...cells]) =>
          make(
            "tr",
            {},
            make("th", {
              textContent: name,
            }),
            ...cells.map((textContent) =>
              make("td", {
                textContent,
              }),
            ),
          ),
        ),
      ),
    );
  const measure = () => {
    const at200 = state.text === "200";
    const taken = at200
      ? Object.fromEntries(
          LETTERS.map((letter) => [
            letter,
            window.ARMORER_MEASURES_AT_200[state.case]?.[letter]?.[state.size],
          ]),
        )
      : window.ARMORER_MEASURES[state.case]?.[state.size];
    const jumps = window.ARMORER_JUMPS[state.case];
    const said = ({ from, moved, narrower, taller, to }) =>
      [
        `${from} to ${to} px:`,
        [
          narrower && `the text narrows by ${narrower} px`,
          Math.abs(moved) > 40 && `its start moves by ${moved} px`,
          Math.abs(taller) > 12 &&
            `the page is ${Math.abs(taller)}% ${taller > 0 ? "longer" : "shorter"}`,
        ]
          .filter(Boolean)
          .join(", "),
      ].join(" ");
    figures.replaceChildren(
      taken?.a
        ? table(
            [
              "Measure",
              ...LETTERS.map((letter) => letter.toUpperCase()),
            ],
            window.ARMORER_MEASURE_NAMES.map(([key, name]) => [
              name,
              ...LETTERS.map((letter) => String(taken[letter][key])),
            ]),
          )
        : make("p", {
            textContent:
              "Not measured here: text at 200% is measured in the windows of 320 and 1280 px.",
          }),
      ...(jumps
        ? [
            make("h3", {
              textContent: "Jumps while a window grows from 320 to 2560 px",
            }),
            make(
              "ul",
              {},
              ...LETTERS.map((letter) =>
                make("li", {
                  textContent: `${letter.toUpperCase()}: ${jumps[letter].map(said).join("; ") || "none"}.`,
                }),
              ),
            ),
          ]
        : []),
    );
  };
  const draw = () => {
    panes.dataset.zoom = state.zoom;
    shown = choices().map(paneOf);
    panes.style.setProperty("--across", shown.length === 4 ? 2 : shown.length);
    panes.replaceChildren(...shown.map(({ element }) => element));
    fit();
    measure();
  };
  const show = () => {
    options(
      form.elements.state,
      caseNow().states.map(({ name }, index) => [
        String(index),
        name,
      ]),
    );
    for (const [name, value] of Object.entries(state)) {
      const control = form.elements[name];
      if (name === "together") control.checked = value === "1";
      else control.value = value;
    }
    form.elements.base.disabled = [
      "whole",
      "dialog",
    ].includes(state.mode);
    form.elements.other.disabled = !APART[state.mode];
  };
  const change = (next) => {
    const before = {
      ...state,
    };
    Object.assign(state, next);
    if (state.case !== before.case) state.state = "0";
    if (APART[state.mode] && state.other === state.base)
      state.other = LETTERS.find((letter) => letter !== state.base);
    if (next.mode)
      state.zoom = [
        "corners",
        "edges",
        "roles",
        "states",
      ].includes(next.mode)
        ? "1"
        : "fit";
    if (
      [
        "covers",
        "dialog",
      ].includes(state.mode) &&
      before.mode !== state.mode
    ) {
      const covers = caseNow().states.findIndex(({ query }) =>
        query.includes("open="),
      );
      if (covers >= 0 && !caseNow().states[state.state].query.includes("open="))
        state.state = String(covers);
    }
    history.replaceState(null, "", `#${new URLSearchParams(state)}`);
    show();
    const changed = Object.keys(state).filter(
      (name) => state[name] !== before[name],
    );
    if (changed.every((name) => name === "together")) return;
    if (
      changed.every((name) =>
        [
          "theme",
          "motion",
          "zoom",
        ].includes(name),
      )
    ) {
      panes.dataset.zoom = state.zoom;
      for (const pane of shown) {
        describe(pane);
        tell(pane, {
          choice: {
            motion: state.motion,
            theme: state.theme,
          },
          kind: "layers",
        });
      }
      fit();
      return;
    }
    if (
      state.mode === "one" &&
      before.mode === "one" &&
      changed.every((name) => name === "base")
    ) {
      shown[0].choice = all(state.base);
      describe(shown[0]);
      tell(shown[0], {
        choice: shown[0].choice,
        kind: "layers",
      });
      return;
    }
    draw();
  };
  const step = (by) => {
    const at =
      WINDOWS.findIndex(([width]) => String(width) === state.size) + by;
    if (WINDOWS[at])
      change({
        size: String(WINDOWS[at][0]),
      });
  };

  radios(
    document.getElementById("cases"),
    "case",
    window.ARMORER_CASES.map(({ id, name }) => [
      id,
      name,
    ]),
  );
  radios(document.getElementById("modes"), "mode", Object.entries(MODES));
  options(
    form.elements.base,
    LETTERS.map((letter) => [
      letter,
      letter.toUpperCase(),
    ]),
  );
  options(
    form.elements.other,
    LETTERS.map((letter) => [
      letter,
      letter.toUpperCase(),
    ]),
  );
  options(
    form.elements.size,
    WINDOWS.map(([width, height]) => [
      String(width),
      `${width} × ${height}`,
    ]),
  );
  form.addEventListener("change", ({ target }) =>
    change({
      [target.name]:
        target.type === "checkbox"
          ? String(Number(target.checked))
          : target.value,
    }),
  );
  addEventListener("resize", fit);
  addEventListener("message", ({ data, source }) => {
    const from = shown.find(({ frame }) => frame.contentWindow === source);
    if (!from) return;
    if (data?.kind === "at" && state.together === "1") {
      for (const pane of shown)
        if (pane !== from)
          tell(pane, {
            ...data,
            kind: "go",
          });
    }
    if (data?.kind === "key") press(data.key);
  });
  const press = (key) => {
    const mode = KEYS.includes(key) && Object.keys(MODES)[KEYS.indexOf(key)];
    if (mode)
      change({
        mode,
      });
    if (LETTERS.includes(key))
      change({
        base: key,
      });
    if (key === "t")
      change({
        theme: state.theme === "light" ? "dark" : "light",
      });
    if (key === "[") step(-1);
    if (key === "]") step(1);
  };
  addEventListener("keydown", (event) => {
    if (
      event.ctrlKey ||
      event.metaKey ||
      event.altKey ||
      event.target.matches("select")
    )
      return;
    press(event.key);
  });
  document.getElementById("changed").replaceChildren(
    table(
      [
        "Part",
        ...LETTERS.map((letter) => letter.toUpperCase()),
      ],
      window.ARMORER_ROLES.map(({ part, ...used }) => [
        part,
        ...LETTERS.map((letter) => used[letter]),
      ]),
    ),
  );
  show();
  draw();
})();
