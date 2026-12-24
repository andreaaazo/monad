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
  "../../../reviews/2026-12-23-implementation-css-and-json-outputs/source/page.html",
  here,
);
const controls = new URL("controls.html", here);
const long = new URL("long.html", here);
const sheet = new URL("tokens/generated/armorer.css", root);
const today = readFileSync(new URL("README.md", root), "utf8").match(
  /```css\n(.*?)```/s,
)[1];
const proposed = readFileSync(new URL("proposed-rules.css", here), "utf8");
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
const screen = async (name, views, { height, scale = 1 }) => {
  for (const [
    at,
    { choice, forced = "none", imposed = false, page, system = "light" },
  ] of views.entries()) {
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
    await open(page, sheet, choice);
    save(
      `${parts}/${name}-${at}.png`,
      (
        await send("Page.captureScreenshot", {
          format: "png",
        })
      ).data,
    );
  }
  beside(name, views.length, 0);
};

await send("Page.enable");
await send("Emulation.setScrollbarsHidden", {
  hidden: true,
});
const ruled = (rules) => [
  [
    "rules",
    rules,
  ],
];
for (const scale of [
  1,
  2,
]) {
  await screen(
    `controls-scale-${scale}`,
    [
      {
        choice: ruled(""),
        page: controls,
      },
      {
        choice: ruled(today),
        page: controls,
      },
      {
        choice: ruled(proposed),
        page: controls,
      },
    ],
    {
      height: 970,
      scale,
    },
  );
}
await screen(
  "forced-colours",
  [
    "dark",
    "light",
  ].flatMap((system) => [
    {
      choice: ruled(today),
      forced: "active",
      page: controls,
      system,
    },
    {
      choice: ruled(proposed),
      forced: "active",
      page: controls,
      system,
    },
  ]),
  {
    height: 316,
  },
);
const only = [
  [
    "rule",
    ":root { color-scheme: only light dark }",
  ],
];
await screen(
  "no-attribute-imposed-dark",
  [
    "light",
    "dark",
  ].flatMap((system) => [
    {
      choice: [],
      imposed: true,
      page: sample,
      system,
    },
    {
      choice: only,
      imposed: true,
      page: sample,
      system,
    },
  ]),
  {
    height: 540,
  },
);

await send("Emulation.setAutoDarkModeOverride", {});
await send("Emulation.setEmulatedMedia", {
  features: [
    {
      name: "prefers-color-scheme",
      value: "light",
    },
  ],
});
const sheets = [
  "",
  "@page { margin: 0 }",
  "@page { background-color: var(--color-surface-page) }",
];
for (const [at, rules] of sheets.entries()) {
  const file = `${parts}/brand-${at}`;
  await open(long, sheet, ruled(rules));
  save(
    `${file}.pdf`,
    (
      await send("Page.printToPDF", {
        paperHeight: 11.69,
        paperWidth: 8.27,
        printBackground: false,
      })
    ).data,
  );
  for (const [side, first] of [
    [
      0,
      "1",
    ],
    [
      1,
      "2",
    ],
  ])
    execFileSync("pdftoppm", [
      "-r",
      "48",
      "-png",
      "-singlefile",
      "-f",
      first,
      `${file}.pdf`,
      `${parts}/paper-brand-two-sheets-${at * 2 + side}`,
    ]);
}
beside("paper-brand-two-sheets", sheets.length * 2, 3);
socket.close();
const ended = new Promise((done) => child.once("exit", done));
child.kill();
await ended;
rmSync(`${out}/profile`, {
  recursive: true,
});
