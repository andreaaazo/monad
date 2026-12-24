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
const before = new URL("before.css", here);
const after = new URL("tokens/generated/armorer.css", root);
const advice = readFileSync(new URL("README.md", root), "utf8").match(
  /```css\n(.*?)```/s,
)[1];
const kept = ".node, .bars i, button { print-color-adjust: exact }";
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
const beside = (name, count, columns) => {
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
    `${columns}x`,
    "-geometry",
    "+0+0",
    "-strip",
    `${out}/${name}.png`,
  ]);
};
const screen = async (name, columns, views, { height, scale = 1 }) => {
  for (const [
    at,
    { choice, imposed = false, page, sheet, system = "light" },
  ] of views.entries()) {
    await send("Emulation.setEmulatedMedia", {
      features: [
        {
          name: "prefers-color-scheme",
          value: system,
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
  beside(name, views.length, columns);
};
const paper = async (name, columns, views, height) => {
  await send("Emulation.setEmulatedMedia", {
    features: [
      {
        name: "prefers-color-scheme",
        value: "light",
      },
    ],
  });
  await send("Emulation.setAutoDarkModeOverride", {});
  for (const [at, { choice, page, sheet }] of views.entries()) {
    const file = `${parts}/${name}-${at}`;
    await open(page, sheet, choice);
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
    execFileSync("pdftoppm", [
      "-r",
      "96",
      "-png",
      "-singlefile",
      "-H",
      `${height}`,
      `${file}.pdf`,
      file,
    ]);
    execFileSync("magick", [
      "mogrify",
      "-shave",
      "1x1",
      "-bordercolor",
      "#808080",
      "-border",
      "1",
      `${file}.png`,
    ]);
  }
  beside(name, views.length, columns);
};

await send("Page.enable");
await send("Emulation.setFocusEmulationEnabled", {
  enabled: true,
});
const pages = {
  dark: [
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
      "0",
    ],
  ],
  light: [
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
  ],
};
const advised = [
  "advice",
  advice,
];
for (const scale of [
  1,
  2,
]) {
  await screen(
    `controls-light-page-scale-${scale}`,
    2,
    [
      {
        choice: pages.light,
        page: controls,
        sheet: after,
      },
      {
        choice: [
          ...pages.light,
          advised,
        ],
        page: controls,
        sheet: after,
      },
    ],
    {
      height: 1092,
      scale,
    },
  );
  await screen(
    `controls-dark-page-scale-${scale}`,
    2,
    [
      {
        choice: pages.dark,
        page: controls,
        sheet: after,
      },
      {
        choice: [
          ...pages.dark,
          advised,
        ],
        page: controls,
        sheet: after,
      },
    ],
    {
      height: 728,
      scale,
    },
  );
}
const light = [
  [
    "theme",
    "light",
  ],
];
const dark = [
  [
    "theme",
    "dark",
  ],
];
await screen(
  "imposed-dark",
  4,
  [
    {
      choice: light,
      imposed: true,
      page: sample,
      sheet: before,
      system: "dark",
    },
    {
      choice: light,
      imposed: true,
      page: sample,
      sheet: after,
      system: "dark",
    },
    {
      choice: dark,
      imposed: true,
      page: sample,
      sheet: before,
    },
    {
      choice: dark,
      imposed: true,
      page: sample,
      sheet: after,
    },
  ],
  {
    height: 540,
  },
);
await paper(
  "paper-dark",
  3,
  [
    {
      choice: dark,
      page: sample,
      sheet: before,
    },
    {
      choice: dark,
      page: sample,
      sheet: after,
    },
    {
      choice: [
        ...dark,
        [
          "rule",
          kept,
        ],
      ],
      page: sample,
      sheet: after,
    },
  ],
  560,
);
const brand = [
  [
    "context",
    "brand",
  ],
];
await paper(
  "paper-brand",
  3,
  [
    {
      choice: brand,
      page: sample,
      sheet: before,
    },
    {
      choice: brand,
      page: sample,
      sheet: after,
    },
    {
      choice: [
        ...brand,
        [
          "rule",
          "@page { margin: 0 }",
        ],
      ],
      page: sample,
      sheet: after,
    },
  ],
  560,
);
const sections = [
  ...pages.dark.slice(0, 2),
  [
    "section",
    "context-brand",
  ],
  [
    "selected",
    "0",
  ],
];
await paper(
  "paper-controls",
  3,
  [
    {
      choice: sections,
      page: controls,
      sheet: before,
    },
    {
      choice: sections,
      page: controls,
      sheet: after,
    },
    {
      choice: [
        ...sections,
        advised,
      ],
      page: controls,
      sheet: after,
    },
  ],
  760,
);
socket.close();
const ended = new Promise((done) => child.once("exit", done));
child.kill();
await ended;
rmSync(`${out}/profile`, {
  recursive: true,
});
