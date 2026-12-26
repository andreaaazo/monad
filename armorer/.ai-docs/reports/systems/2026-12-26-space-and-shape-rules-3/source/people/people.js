// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

(() => {
  const { words } = globalThis;
  const asked = new URLSearchParams(location.search);
  const test = asked.get("test");
  const person = Number(asked.get("person") ?? 1);
  const timed = asked.get("time") !== "0";
  const only = asked.get("form");
  const root = document.documentElement;
  root.lang = words.lang;
  root.dataset.context = "product";
  const lines = [];
  const note = (form, picture, right, what, seconds = "", said = "") =>
    lines.push(
      `| P${person} | ${test} | ${form} | ${picture} | ${right ? words.right : words.wrong} | ${what} | ${seconds} | ${said} |`,
    );
  const sleep = (ms) => new Promise((done) => setTimeout(done, ms));
  const show = (html, theme = "light") => {
    root.dataset.theme = theme;
    document.body.innerHTML = html;
    scrollTo(0, 0);
  };
  const key = (...keys) =>
    new Promise((done) => {
      const heard = (event) => {
        const found = keys.find((one) => one === event.key.toLowerCase());
        if (!found) return;
        event.preventDefault();
        removeEventListener("keydown", heard);
        done(found);
      };
      addEventListener("keydown", heard);
    });
  const wait = async (sentence, theme) => {
    show(`<p class="wait">${sentence}</p>`, theme);
    await key(" ");
  };
  const boxes = (query) => {
    const from = document.querySelector(".stage").getBoundingClientRect();
    return [
      ...document.querySelectorAll(query),
    ].map((one) => {
      const box = one.getBoundingClientRect();
      return {
        bottom: box.bottom - from.top,
        left: box.left - from.left,
        name: one.dataset.name,
        right: box.right - from.left,
        top: box.top - from.top,
      };
    });
  };
  const away = (box, x, y) =>
    Math.hypot(
      Math.max(box.left - x, 0, x - box.right),
      Math.max(box.top - y, 0, y - box.bottom),
    );
  const hit = (places, x, y) =>
    places.reduce((best, one) =>
      away(one, x, y) <= away(best, x, y) ? one : best,
    );
  const pressed = (event) => {
    const from = document.querySelector(".stage").getBoundingClientRect();
    return [
      event.clientX - from.left,
      event.clientY - from.top,
    ];
  };
  const turn = (list, by) => list.map((_, at) => list[(at + by) % list.length]);

  const spots = {
    layers: [
      [
        380,
        260,
      ],
      [
        120,
        230,
      ],
      [
        250,
        40,
      ],
    ],
    windows: [
      [
        [
          120,
          60,
        ],
        [
          380,
          200,
        ],
      ],
      [
        [
          420,
          60,
        ],
        [
          160,
          210,
        ],
      ],
      [
        [
          130,
          240,
        ],
        [
          370,
          60,
        ],
      ],
    ],
  };
  const layerAt = (scene, form, theme) => {
    const spot = (person + form + theme) % 3;
    const flip = (x, wide) => (theme % 2 ? 960 - wide - x : x);
    if (scene === 0)
      return spots.windows[spot].map(([x, y]) => [
        flip(x, 420),
        y,
      ]);
    const [x, y] = [
      [
        570,
        250,
      ],
      [
        170,
        210,
      ],
      [
        560,
        60,
      ],
    ][spot];
    return [
      [
        flip(x, 220),
        y,
      ],
    ];
  };
  const windowOf = (at, kind, [x, y]) => {
    const [title, rows] = words.windows[at];
    return `<section class="window ${kind}" data-name="${words.parts[kind]}" style="inset:${y}px auto auto ${x}px"><header><span class="label">${title}</span><span class="button quiet">×</span></header><div class="inside"><dl class="values">${rows.map(([name, value]) => `<div><dt>${name}</dt><dd class="number">${value}</dd></div>`).join("")}</dl></div></section>`;
  };
  const layer = (scene, form, theme) => {
    const at = layerAt(scene, form, theme);
    if (scene === 0)
      return `<div class="stage f${form}">${windowOf(theme % 2, "behind", at[0])}${windowOf(1 - (theme % 2), "front", at[1])}</div>`;
    const { after, field, title, value } = words.dialog;
    return `<div class="stage f${form}"><div class="under">${`<p>${words.page}</p>`.repeat(20)}</div><div class="veil"></div><div class="dialog" data-name="${words.parts.dialog}"><div class="sheet"><div class="says"><h2 class="heading">${title}</h2><p class="label">${field}</p><span class="field"><input value="${value}"></span><p>${after}</p></div></div></div><div class="menu" data-name="${words.parts.menu}" style="inset:${at[0][1]}px auto auto ${at[0][0]}px"><ul>${words.menu.map((word) => `<li><span class="entry" style="display:flex;align-items:center">${word}</span></li>`).join("")}</ul></div></div>`;
  };
  const layers = () =>
    [
      "light",
      "dark",
      "dark",
    ].flatMap((theme, block) => {
      const all = [
        0,
        1,
      ].flatMap((scene) =>
        [
          0,
          1,
          2,
        ].map((form) => ({
          answer: words.parts[scene ? "menu" : "front"],
          form,
          html: layer(scene, form, block),
          low: block === 2,
          name: `${block * 6 + scene * 3 + form + 1}`,
          places: scene ? ".dialog, .menu" : ".behind, .front",
          theme,
        })),
      );
      const order = [
        0,
        4,
        2,
        3,
        1,
        5,
      ];
      return turn(order, person * 2 + block).map((at) => all[at]);
    });

  const chosenAt = (kind, theme) => (person * 2 + kind * 3 + theme * 4 + 1) % 6;
  const chosen = () =>
    [
      "light",
      "dark",
    ].flatMap((theme, dark) =>
      turn(
        [
          0,
          1,
          2,
        ],
        person + dark,
      ).map((kind) => {
        const at = chosenAt(kind, dark);
        const free = [
          "pointer",
          "focus",
          "pressed",
          "",
          "",
        ];
        const set = turn(free, person + kind + dark);
        let next = 0;
        const states = [
          0,
          1,
          2,
          3,
          4,
          5,
        ].map((to) => (to === at ? "chosen" : set[next++]));
        const mark = (to, how) =>
          states[to] === "chosen"
            ? `${how}="true" ${how === "aria-selected" ? 'aria-current="true"' : ""}`
            : states[to]
              ? `data-s="${states[to]}"`
              : "";
        const rows = words.lists
          .map(
            ([name, value], to) =>
              `<tr class="row" data-name="${name}" ${mark(to, "aria-selected")}><th scope="row"><span class="go" ${/data-s="[a-z]+"/.exec(mark(to, "aria-selected")) ?? ""} style="display:flex;align-items:center">${name}</span></th><td class="number">${value}</td></tr>`,
          )
          .join("");
        const tabs = words.tabs
          .map(
            (name, to) =>
              `<button class="tab" tabindex="-1" data-name="${name}" ${mark(to, "aria-selected")}>${name}</button>`,
          )
          .join("");
        const options = words.options
          .map(
            (name, to) =>
              `<button class="option" tabindex="-1" data-name="${name}" ${mark(to, "aria-checked")}>${name}</button>`,
          )
          .join("");
        const html = [
          `<div class="act"><table><tbody>${rows}</tbody></table></div>`,
          `<div class="tabs">${tabs}</div>`,
          `<div class="options">${options}</div>`,
        ][kind];
        const names = [
          words.lists.map(([name]) => name),
          words.tabs,
          words.options,
        ][kind];
        const held = names[states.indexOf("pressed")];
        return {
          answer: names[at],
          form: 0,
          held,
          html: `<div class="stage">${html}</div>`,
          name: `${dark * 3 + kind + 1}`,
          places: "[data-name]",
          showPlaces: true,
          theme,
        };
      }),
    );
  const quick = async (pictures) => {
    let low = false;
    for (const one of pictures) {
      if (only !== null && String(one.form) !== only) continue;
      await wait(one.low && !low ? words.low : words.ready, one.theme);
      low = one.low;
      show(one.html, one.theme);
      await document.fonts.ready;
      const places = boxes(one.places);
      if (timed) {
        await sleep(1000);
        show(
          `<div class="stage">${one.showPlaces ? places.map((box) => `<div class="place" style="inset:${box.top}px auto auto ${box.left}px;inline-size:${box.right - box.left}px;block-size:${box.bottom - box.top}px"></div>`).join("") : ""}<div class="touch"></div><div class="foot"><button class="button" id="unknown">${words.unknown}</button></div></div>`,
          one.theme,
        );
      } else
        document
          .querySelector(".stage")
          .insertAdjacentHTML(
            "beforeend",
            `<div class="touch"></div><div class="foot"><button class="button" id="unknown">${words.unknown}</button></div>`,
          );
      const event = await new Promise((done) => {
        document.querySelector(".stage").addEventListener("click", done, {
          once: true,
        });
      });
      const got =
        event.target.id === "unknown"
          ? words.unknown
          : hit(places, ...pressed(event)).name;
      note(words.forms[test][one.form], one.name, got === one.answer, got);
    }
  };

  const offs = [
    [
      1,
      4,
      6,
      9,
    ],
    [
      2,
      3,
      5,
      8,
    ],
    [
      1,
      5,
      7,
      8,
    ],
  ];
  const reads = [
    [
      1,
      3,
      5,
      7,
    ],
    [
      0,
      2,
      5,
      6,
    ],
  ];
  const use = () => [
    ...turn(
      [
        0,
        1,
        2,
      ],
      person,
    ).map((form) => {
      const off = offs[(person + form) % 3];
      return {
        asks: [
          [
            ".ten [data-name]",
            words.buttons.filter((_, at) => !off.includes(at)),
          ],
          [
            ".three [data-name]",
            words.fields.map(([name]) => name),
          ],
        ],
        form: words.forms[4][form],
        html: `<div class="stage e${form}"><div class="ten">${words.buttons.map((word, at) => `<button class="button ${at ? "" : "first"}" tabindex="-1" data-name="${word}" ${off.includes(at) ? "disabled" : ""}>${word}</button>`).join("")}</div><div class="three">${words.fields.map(([name, value]) => `<label class="ask"><span class="label">${name}</span><span class="field" data-name="${name}"><input value="${value}" disabled></span></label>`).join("")}</div></div>`,
        name: `${form + 1}`,
      };
    }),
    ...turn(
      [
        0,
        1,
      ],
      person,
    ).map((form) => {
      const read = reads[(person + form) % 2];
      return {
        asks: [
          [
            ".eight [data-name]",
            words.values
              .filter((_, at) => !read.includes(at))
              .map(([name]) => name),
          ],
        ],
        form: words.forms["4b"][form],
        html: `<div class="stage v${form}"><div class="eight">${words.values.map(([name, value], at) => `<span class="label">${name}</span>${read.includes(at) ? `<span class="only" data-name="${name}">${value}</span>` : `<span class="field" data-name="${name}"><input tabindex="-1" value="${value}"></span>`}`).join("")}</div></div>`,
        name: `${form + 4}`,
      };
    }),
  ];
  const free = async (pictures) => {
    for (const one of pictures) {
      await wait(words.ready);
      for (const [query, right] of one.asks) {
        show(one.html);
        await document.fonts.ready;
        const stage = document.querySelector(".stage");
        stage.insertAdjacentHTML(
          "beforeend",
          `<div class="touch"></div><div class="foot second">${words.finish}</div>`,
        );
        const places = boxes(query);
        const taken = new Set();
        stage.querySelector(".touch").addEventListener("click", (event) => {
          const [x, y] = pressed(event);
          const place = hit(places, x, y);
          if (away(place, x, y) > 12) return;
          if (taken.delete(place.name))
            stage.querySelector(`.pointed[data-of="${place.name}"]`).remove();
          else {
            taken.add(place.name);
            stage.insertAdjacentHTML(
              "beforeend",
              `<i class="pointed" data-of="${place.name}" style="inset:${place.top}px auto auto ${place.left}px"></i>`,
            );
          }
        });
        await key("enter");
        const wrongly = [
          ...taken,
        ].filter((name) => !right.includes(name));
        const missed = right.filter((name) => !taken.has(name));
        const what =
          [
            wrongly.length ? `${words.taken}: ${wrongly.join(", ")}` : "",
            missed.length ? `${words.missed}: ${missed.join(", ")}` : "",
          ]
            .filter(Boolean)
            .join("; ") || `${places.length}/${places.length}`;
        note(one.form, one.name, !wrongly.length && !missed.length, what);
      }
    }
  };

  const runsOf = (set) => {
    const { days, disks, result } = words.runs;
    const [longest, failed] = [
      [
        23,
        3,
      ],
      [
        25,
        4,
      ],
    ][set];
    const twelve = [
      4,
      9,
      14,
      18,
      27,
      31,
      36,
    ].map((at) => at + set * 2);
    const bads = [
      0,
      2,
      4,
      6,
    ]
      .slice(0, failed)
      .map((at) => twelve[at]);
    return Array.from(
      {
        length: 40,
      },
      (_, at) => {
        const disk = disks[(at + set) % 5 === 3 ? 0 : (at * 3 + set) % 4];
        const day = twelve.includes(at)
          ? days[2]
          : days[
              [
                0,
                1,
                3,
              ][(at + set) % 3]
            ];
        const bad = twelve.includes(at)
          ? bads.includes(at)
          : (at + set) % 7 === 2;
        const minutes = 20 + ((at * 37 + set * 11) % 41);
        return at === longest
          ? [
              `${118 + set * 40 + at}`,
              disks[0],
              day,
              "74",
              result[bad ? 1 : 0],
            ]
          : [
              `${118 + set * 40 + at}`,
              disk,
              day,
              `${disk === disks[0] ? minutes : minutes + 25}`,
              result[bad ? 1 : 0],
            ];
      },
    );
  };
  const runAnswers = (set) => {
    const rows = runsOf(set);
    const nova = rows
      .filter((row) => row[1] === words.runs.disks[0])
      .sort((a, b) => b[3] - a[3]);
    return [
      nova[0][0],
      rows.filter(
        (row) =>
          row[2] === words.runs.days[2] && row[4] === words.runs.result[1],
      ).length,
      nova[0][3] - nova[1][3],
    ];
  };
  const runsTable = (form, set) =>
    `<div class="scroll h${form}" tabindex="0"><table><thead><tr>${words.runs.heads.map((head, at) => `<th scope="col" ${at === 3 ? 'class="number"' : ""}>${head}</th>`).join("")}</tr></thead><tbody>${runsOf(
      set,
    )
      .map(
        (row) =>
          `<tr>${row.map((cell, at) => `<td ${at === 3 ? 'class="number"' : ""}>${cell}</td>`).join("")}</tr>`,
      )
      .join("")}</tbody></table></div>`;
  const worse = [
    4,
    1,
  ];
  const board = (form, set) =>
    `<div class="board b${form}">${words.groups.map(([name, rows], at) => `<section><h2 class="label">${name}</h2><table>${rows.map((row, to) => `<tr><th scope="row" class="second">${row}</th><td class="number">${((at * 17 + to * 29 + set * 13) % 90) + 10}</td><td class="number">${words.change[at === worse[set] && to === (set + 1) % 3 ? 1 : 0]}</td></tr>`).join("")}</table></section>`).join("")}</div>`;
  const dense = () => {
    const by = person - 1;
    const first = by % 2;
    const data = (by >> 1) % 2;
    const box = (by >> 2) % 2;
    return [
      ...[
        0,
        1,
      ].map((to) => {
        const form = to ? 1 - first : first;
        const set = to ? 1 - data : data;
        return {
          answers: runAnswers(set).slice(0, 2),
          form: words.forms[2][form],
          html: runsTable(form, set),
          name: `${form + 1}${"ab"[set]}`,
        };
      }),
      ...[
        0,
        1,
      ].map((to) => {
        const form = to ? 1 - ((first + box) % 2) : (first + box) % 2;
        const set = to ? 1 - data : data;
        return {
          answers: [
            words.groups[worse[set]][0],
          ],
          form: words.forms["2b"][form],
          html: board(form, set),
          name: `${form + 3}${"ab"[set]}`,
        };
      }),
    ];
  };
  const clocked = async (pictures) => {
    for (const one of pictures) {
      await wait(words.ready);
      for (const [at] of one.answers.entries()) {
        show(`${one.html}<p class="tell">${words.ask}</p>`);
        await key(" ");
        const from = performance.now();
        document.querySelector(".tell").textContent = words.stop;
        await key(" ");
        const seconds = ((performance.now() - from) / 1000).toFixed(1);
        document.querySelector(".tell").textContent = words.judge;
        note(
          one.form,
          `${one.name}, ${at + 1}`,
          (await key("g", "s")) === "g",
          "",
          seconds,
        );
      }
    }
  };

  const phoneRows = (set) => {
    const { disks, month, result } = words.phone;
    const writes = [
      [
        212,
        388,
        251,
        467,
        304,
        198,
        455,
        276,
        341,
        229,
        402,
      ],
      [
        317,
        244,
        471,
        208,
        396,
        262,
        351,
        483,
        225,
        289,
        410,
      ],
    ][set];
    const twelve = [
      7,
      4,
    ][set];
    return turn(disks, set * 4).map((disk, at) => [
      disk,
      `${
        at === twelve
          ? 12
          : [
              2,
              3,
              5,
              6,
              8,
              9,
              10,
              14,
              15,
              17,
              18,
            ][at]
      } ${month}`,
      result[at === twelve || at === (twelve + 5) % 11 ? 1 : 0],
      `${520 + ((at * 83 + set * 40) % 210)}`,
      `${writes[at]}`,
      `${((at * 7 + set * 3) % 19) + 4}`,
      `${((at * 11 + set * 5) % 37) + 12}`,
    ]);
  };
  const phoneAnswers = (set) => {
    const rows = phoneRows(set);
    const fast = rows.slice().sort((a, b) => b[4] - a[4]);
    return [
      fast[0][0],
      fast[1][0],
      rows.find((row) => row[1].startsWith("12 "))[0],
    ];
  };
  const phone = (form, set) => {
    const { again, heads } = words.phone;
    const rows = phoneRows(set);
    const button = (name) =>
      `<button class="button" data-again="${name}">${again}</button>`;
    if (form === 1)
      return `<main class="phone">${rows
        .map(
          (row) =>
            `<section class="record"><h2 class="label">${row[0]}</h2><dl>${row
              .slice(1)
              .map(
                (cell, at) =>
                  `<div><dt>${heads[at + 1]}</dt><dd class="number">${cell}</dd></div>`,
              )
              .join("")}</dl>${button(row[0])}</section>`,
        )
        .join("")}</main>`;
    return `<main class="phone"><div class="compare" tabindex="0"><table><thead><tr>${heads
      .slice(1)
      .map((head) => `<th scope="col">${head}</th>`)
      .join("")}</tr></thead><tbody>${rows
      .map(
        (row) =>
          `<tr class="over"><th colspan="7"><span>${row[0]}</span></th></tr><tr>${row
            .slice(1)
            .map(
              (cell, at) =>
                `<td ${at > 1 ? 'class="number"' : ""}>${cell}</td>`,
            )
            .join("")}<td>${button(row[0])}</td></tr>`,
      )
      .join("")}</tbody></table></div><p class="more"></p></main>`;
  };
  const cut = () => {
    const box = document.querySelector(".compare");
    if (!box) return;
    const more = document.querySelector(".more");
    const heads = [
      ...box.querySelectorAll("thead th"),
    ];
    const tell = () => {
      const hidden = heads.filter(
        (head) =>
          head.getBoundingClientRect().right >
          box.getBoundingClientRect().right + 1,
      ).length;
      box.toggleAttribute("data-cut", hidden > 0);
      more.textContent = hidden
        ? words.phone.more.replace("{n}", hidden).replace("{all}", heads.length)
        : "";
    };
    box.addEventListener("scroll", tell);
    tell();
  };
  const inHand = async () => {
    const first = (person - 1) % 2;
    const data = ((person - 1) >> 1) % 2;
    for (const to of [
      0,
      1,
    ]) {
      const form = to ? 1 - first : first;
      const set = to ? 1 - data : data;
      show(
        `${phone(form, set)}<p class="phone"><button class="button" id="next">${words.end.split(",")[0]}</button></p>`,
      );
      await document.fonts.ready;
      cut();
      const taps = [];
      await new Promise((done) => {
        document.addEventListener("click", function heard({ target }) {
          const button = target.closest("button");
          if (button?.dataset.again) {
            taps.push(button.dataset.again);
            button.textContent = words.phone.started;
          } else if (button?.id === "next") {
            document.removeEventListener("click", heard);
            done();
          }
        });
      });
      const answer = phoneAnswers(set)[2];
      note(
        words.forms[3][form],
        `${form + 1}${"ab"[set]}`,
        taps.at(-1) === answer,
        `${words.taps}: ${taps.join(", ") || words.none}`,
      );
    }
  };

  const real = async () => {
    for (const form of turn(
      [
        0,
        1,
      ],
      person,
    )) {
      show(
        `<main class="set s${form}">${words.settings.map(([name, options, at]) => `<div role="radiogroup" aria-label="${name}"><span class="label">${name}</span><div class="options">${options.map((word, to) => `<button class="option" role="radio" aria-checked="${to === at}">${word}</button>`).join("")}</div></div>`).join("")}<div><button class="button" id="next">${words.end.split(",")[0]}</button></div></main>`,
      );
      const touched = [];
      await new Promise((done) => {
        document.addEventListener("click", function heard({ target }) {
          const button = target.closest("button");
          if (button?.id === "next") {
            document.removeEventListener("click", heard);
            done();
          } else if (button) {
            for (const one of button.parentElement.children)
              one.setAttribute("aria-checked", String(one === button));
            touched.push(
              `${button.closest("[role=radiogroup]").getAttribute("aria-label")}: ${button.textContent}`,
            );
          }
        });
      });
      const [name, options] = words.settings[2];
      note(
        words.forms[6][form],
        `${form + 1}`,
        touched.filter((one) => one.startsWith(`${name}: `)).at(-1) ===
          `${name}: ${options[2]}`,
        touched.join("; ") || words.none,
      );
    }
  };

  const answers = () => {
    const people = [
      1,
      2,
      3,
      4,
      5,
      6,
      7,
      8,
    ];
    return {
      board: worse.map((at) => words.groups[at][0]),
      people,
      phone: [
        0,
        1,
      ].map(phoneAnswers),
      runs: [
        0,
        1,
      ].map(runAnswers),
    };
  };
  const start = () => {
    const link = (number, one) =>
      `<td><a class="link" href="?test=${number}&person=${one}">${words.test} ${number}</a></td>`;
    const table = (numbers, people) =>
      `<table>${people.map((one) => `<tr><th scope="row">P${one}</th>${numbers.map((number) => link(number, one)).join("")}</tr>`).join("")}</table>`;
    show(
      `<main class="start"><h1 class="title">${words.title}</h1>${table(
        [
          1,
          5,
          4,
        ],
        [
          1,
          2,
          3,
          4,
          5,
        ],
      )}${table(
        [
          2,
        ],
        [
          1,
          2,
          3,
          4,
          5,
          6,
          7,
          8,
        ],
      )}${table(
        [
          3,
        ],
        [
          1,
          2,
          3,
          4,
          5,
        ],
      )}${table(
        [
          6,
        ],
        [
          1,
          2,
        ],
      )}</main>`,
    );
  };
  const tests = {
    1: () => quick(layers()),
    2: () => clocked(dense()),
    3: inHand,
    4: () => free(use()),
    5: () => quick(chosen()),
    6: real,
  };
  globalThis.people = {
    answers,
    chosen,
    dense,
    layers,
    lines,
    use,
  };
  const run = async () => {
    if (!test) return start();
    if (
      [
        "1",
        "2",
        "4",
        "5",
      ].includes(test) &&
      (innerWidth < 1000 || innerHeight < 700)
    )
      return show(`<p class="wait">${words.small}</p>`);
    await document.fonts.load('500 18px "Inter"');
    await tests[test]();
    show(
      `<main class="start"><p class="title">${words.end}</p><p class="label">${words.notes}</p><pre class="code">${lines.join("\n")}</pre></main>`,
    );
    root.dataset.ended = "yes";
  };
  run();
})();
