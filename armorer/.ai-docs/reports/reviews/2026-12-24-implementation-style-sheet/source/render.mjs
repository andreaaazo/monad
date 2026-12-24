// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Usage: node render.mjs BROWSER OUT_DIR, with ImageMagick and Poppler in the PATH.

import { execFileSync, spawn } from "node:child_process";
import { mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { resolve } from "node:path";
import process from "node:process";

const [browser, folder] = process.argv.slice(2);
const out = resolve(folder);
const parts = `${out}/parts`;
const here = new URL(".", import.meta.url);
const root = new URL("../../../../../", here);
const sample = new URL(
  "../../2026-12-23-implementation-css-and-json-outputs/source/page.html",
  here,
);
const controls = new URL("controls.html", here);
const long = new URL(
  "../../../crits/2026-12-24-style-sheet/source/long.html",
  here,
);
const readme = readFileSync(new URL("README.md", root), "utf8");
const versions = [
  {
    margin: "@page { margin: 0 }",
    rules: readFileSync(new URL("before-rules.css", here), "utf8"),
    sheet: new URL("before.css", here),
  },
  {
    margin: readme.match(/`(@page \{.*?\})`/su)[1],
    rules: [
      ...readme.matchAll(/```css\n(.*?)```/gsu),
    ]
      .map((one) => one[1])
      .join("\n"),
    sheet: new URL("tokens/generated/armorer.css", root),
  },
];
mkdirSync(parts, {
  recursive: true,
});

const flags = [
  "--no-sandbox",
  "--remote-debugging-port=0",
  `--user-data-dir=${out}/profile`,
  "--allow-file-access-from-files",
];
const child = spawn(
  browser,
  [
    ...flags,
    "about:blank",
  ],
  {
    stdio: [
      "ignore",
      "ignore",
      "pipe",
    ],
  },
);
const port = await new Promise((done) => {
  let said = "";
  child.stderr.on("data", (part) => {
    said += part;
    const found = said.match(
      /DevTools listening on ws:\/\/127\.0\.0\.1:(\d+)/u,
    );
    if (found) done(found[1]);
  });
});
const targets = await (
  await fetch(`http://127.0.0.1:${port}/json/list`)
).json();
const socket = new WebSocket(
  targets.find((one) => one.type === "page").webSocketDebuggerUrl,
);
await new Promise((done) =>
  socket.addEventListener("open", done, {
    once: true,
  }),
);

let last = 0;
let loaded = () => {};
const waiting = new Map();
socket.addEventListener("message", ({ data }) => {
  const said = JSON.parse(data);
  if (said.id) waiting.get(said.id)(said);
  else if (said.method === "Page.loadEventFired") loaded();
});
const send = (method, params = {}) =>
  new Promise((done, fail) => {
    last += 1;
    waiting.set(last, (said) =>
      said.error
        ? fail(new Error(`${method}: ${said.error.message}`))
        : done(said.result),
    );
    socket.send(
      JSON.stringify({
        id: last,
        method,
        params,
      }),
    );
  });
const open = async (page, sheet, choice) => {
  const ready = new Promise((done) => {
    loaded = done;
  });
  await send("Page.navigate", {
    url: `${page}?${new URLSearchParams([
      [
        "sheet",
        sheet,
      ],
      ...choice,
    ])}`,
  });
  await ready;
  const settled =
    "document.fonts.ready.then(() => new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done))))";
  await send("Runtime.evaluate", {
    awaitPromise: true,
    expression: settled,
  });
};
const save = (path, data) => writeFileSync(path, Buffer.from(data, "base64"));
const beside = (name, count, gap) => {
  const images = Array.from(
    {
      length: count,
    },
    (_, at) => `${parts}/${name}-${at}.png`,
  );
  execFileSync("magick", [
    "montage",
    ...images,
    "-tile",
    `${count}x`,
    "-geometry",
    `+${gap}+${gap}`,
    "-background",
    "#808080",
    "-strip",
    `${out}/${name}.png`,
  ]);
};
const prepare = async ({
  forced = "none",
  height,
  imposed,
  scale = 1,
  system = "light",
}) => {
  await send("Emulation.setEmulatedMedia", {
    features: [
      {
        name: "prefers-color-scheme",
        value: system,
      },
      {
        name: "forced-colors",
        value: forced,
      },
    ],
  });
  await send(
    "Emulation.setAutoDarkModeOverride",
    imposed
      ? {
          enabled: true,
        }
      : {},
  );
  await send("Emulation.setDeviceMetricsOverride", {
    deviceScaleFactor: scale,
    height,
    mobile: false,
    width: 390,
  });
};
const press = async (type) => {
  const { result } = await send("Runtime.evaluate", {
    expression:
      "Object.values(document.querySelector('.button').getBoundingClientRect().toJSON())",
    returnByValue: true,
  });
  const [x, y] = result.value;
  await send("Input.dispatchMouseEvent", {
    button: "left",
    clickCount: 1,
    type,
    x: x + 9,
    y: y + 9,
  });
};
const screen = async (name, page, choice, systems) => {
  let at = 0;
  for (const system of systems)
    for (const { rules, sheet } of versions) {
      await prepare(system);
      await open(page, sheet, [
        [
          "rules",
          rules,
        ],
        ...choice,
      ]);
      for (const type of system.mouse ?? []) await press(type);
      for (let tabs = 0; tabs < (system.tabs ?? 0); tabs += 1)
        for (const type of [
          "keyDown",
          "keyUp",
        ])
          await send("Input.dispatchKeyEvent", {
            code: "Tab",
            key: "Tab",
            type,
            windowsVirtualKeyCode: 9,
          });
      await send("Runtime.evaluate", {
        awaitPromise: true,
        expression:
          "new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done)))",
      });
      save(
        `${parts}/${name}-${at}.png`,
        (
          await send("Page.captureScreenshot", {
            format: "png",
          })
        ).data,
      );
      at += 1;
    }
  beside(name, at, 0);
};
const print = async (
  file,
  { last = "1", resolution, printBackground = false },
) => {
  save(
    `${file}.pdf`,
    (
      await send("Page.printToPDF", {
        paperHeight: 11.69,
        paperWidth: 8.27,
        printBackground,
      })
    ).data,
  );
  execFileSync("pdftoppm", [
    "-r",
    resolution,
    "-png",
    "-singlefile",
    "-f",
    last,
    `${file}.pdf`,
    file,
  ]);
};

await send("Page.enable");
await send("Emulation.setScrollbarsHidden", {
  hidden: true,
});
const light = [
  [
    "theme",
    "light",
  ],
  [
    "section",
    "theme-",
  ],
  [
    "section",
    "theme-dark",
  ],
  [
    "section",
    "context-brand",
  ],
  [
    "selected",
    "1",
  ],
];
const dark = [
  [
    "theme",
    "dark",
  ],
  [
    "section",
    "theme-",
  ],
  [
    "section",
    "theme-light",
  ],
  [
    "selected",
    "1",
  ],
];
const free = [
  [
    "section",
    "theme-",
  ],
  [
    "selected",
    "0",
  ],
];
for (const scale of [
  1,
  2,
]) {
  await screen(`controls-light-page-scale-${scale}`, controls, light, [
    {
      height: 1480,
      scale,
    },
  ]);
  await screen(`controls-dark-page-scale-${scale}`, controls, dark, [
    {
      height: 980,
      scale,
    },
  ]);
}
await screen("controls-pressed", controls, free, [
  {
    height: 470,
    mouse: [
      "mouseMoved",
      "mousePressed",
    ],
  },
  {
    height: 470,
    mouse: [
      "mouseMoved",
      "mousePressed",
    ],
    system: "dark",
  },
]);
for (const [part, tabs] of [
  [
    "field",
    3,
  ],
  [
    "button",
    11,
  ],
])
  await screen(`controls-focused-${part}`, controls, free, [
    {
      height: 470,
      tabs,
    },
    {
      height: 470,
      system: "dark",
      tabs,
    },
  ]);
await screen("controls-forced-colours", controls, free, [
  {
    forced: "active",
    height: 470,
    system: "dark",
  },
  {
    forced: "active",
    height: 470,
  },
]);
await screen("controls-imposed-dark", controls, free, [
  {
    height: 470,
    imposed: true,
  },
  {
    height: 470,
    imposed: true,
    system: "dark",
  },
]);
await screen(
  "sample-imposed-dark",
  sample,
  [],
  [
    {
      height: 540,
      imposed: true,
    },
    {
      height: 540,
      imposed: true,
      system: "dark",
    },
  ],
);

await prepare({
  height: 540,
});
let sheets = 0;
for (const { margin, sheet } of versions)
  for (const last of [
    "1",
    "2",
  ]) {
    await open(long, sheet, [
      [
        "rules",
        margin,
      ],
    ]);
    await print(`${parts}/paper-brand-two-sheets-${sheets}`, {
      last,
      resolution: "48",
    });
    sheets += 1;
  }
beside("paper-brand-two-sheets", sheets, 3);
let papers = 0;
for (const printBackground of [
  false,
  true,
])
  for (const { rules, sheet } of versions) {
    await open(controls, sheet, [
      [
        "rules",
        rules,
      ],
      [
        "theme",
        "dark",
      ],
      [
        "section",
        "theme-",
      ],
      [
        "section",
        "context-brand",
      ],
      [
        "selected",
        "0",
      ],
    ]);
    await print(`${parts}/paper-controls-${papers}`, {
      printBackground,
      resolution: "72",
    });
    papers += 1;
  }
beside("paper-controls", papers, 3);
const [before, after] = versions;
const forced = [
  before,
  {
    ...after,
    rules: after.rules.replace("screen and ", ""),
  },
  after,
];
await prepare({
  forced: "active",
  height: 470,
});
for (const [at, { rules, sheet }] of forced.entries()) {
  await open(controls, sheet, [
    [
      "rules",
      rules,
    ],
    [
      "section",
      "theme-",
    ],
    [
      "section",
      "context-brand",
    ],
    [
      "selected",
      "0",
    ],
  ]);
  await print(`${parts}/paper-forced-colours-${at}`, {
    resolution: "72",
  });
}
beside("paper-forced-colours", forced.length, 3);
socket.close();
const ended = new Promise((done) => child.once("exit", done));
child.kill();
await ended;
rmSync(`${out}/profile`, {
  recursive: true,
});
