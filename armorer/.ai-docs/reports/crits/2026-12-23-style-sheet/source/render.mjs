// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Usage: node render.mjs BROWSER OUT_DIR, with ImageMagick and Poppler in the PATH.

import { execFileSync, spawn } from "node:child_process";
import { mkdirSync, rmSync, writeFileSync } from "node:fs";
import { resolve } from "node:path";

const [browser, folder] = process.argv.slice(2);
const out = resolve(folder);
const parts = `${out}/parts`;
const here = new URL(".", import.meta.url);
const sample = new URL(
  "../../../reviews/2026-12-23-implementation-css-and-json-outputs/source/page.html",
  here,
);
const controls = new URL("native.html", here);
const sheets = {
  new: new URL("../../../../../tokens/generated/armorer.css", here),
  product: new URL("proposed-product.css", here),
  sheet: new URL("proposed-sheet.css", here),
  signed: new URL(
    "../../../systems/2026-12-21-colour-foundations/source/pages/armorer.css",
    here,
  ),
};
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
    const found = said.match(/DevTools listening on ws:\/\/127\.0\.0\.1:(\d+)/);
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
const open = async (page, side, choice) => {
  const ready = new Promise((done) => {
    loaded = done;
  });
  await send("Page.navigate", {
    url: `${page}?${new URLSearchParams({
      sheet: sheets[side],
      ...choice,
    })}`,
  });
  await ready;
  const settled =
    "document.fonts.ready.then(() => new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done))))";
  await send("Runtime.evaluate", {
    awaitPromise: true,
    expression: settled,
  });
};
const set = async ({
  system = "light",
  forced = "none",
  imposed = false,
  height = 760,
  scale = 1,
}) => {
  const features = [
    {
      name: "prefers-color-scheme",
      value: system,
    },
    {
      name: "forced-colors",
      value: forced,
    },
  ];
  await send("Emulation.setEmulatedMedia", {
    features,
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
const save = (path, data) => writeFileSync(path, Buffer.from(data, "base64"));
const beside = (name, sides, columns) => {
  const images = sides.map((side) => `${parts}/${name}-${side}.png`);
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
const screen = async (name, page, sides, choice, state) => {
  await set(state);
  for (const side of sides) {
    await open(page, side, choice);
    save(
      `${parts}/${name}-${side}.png`,
      (
        await send("Page.captureScreenshot", {
          format: "png",
        })
      ).data,
    );
  }
  beside(name, sides, sides.length);
};
const onPaper = [
  "signed",
  "new",
  "sheet",
  "product",
];
const paper = async (name, page, choice, last = {}) => {
  await set({});
  for (const side of onPaper) {
    const file = `${parts}/${name}-${side}`;
    await open(
      page,
      side,
      side === "product"
        ? {
            ...choice,
            ...last,
          }
        : choice,
    );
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
      "560",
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
  beside(name, onPaper, 2);
};

await send("Page.enable");
await send("Emulation.setFocusEmulationEnabled", {
  enabled: true,
});
const views = {
  brand: {
    context: "brand",
  },
  dark: {
    theme: "dark",
  },
  light: {
    theme: "light",
  },
};
for (const [view, choice] of Object.entries(views)) {
  await screen(
    `controls-${view}-scale-1`,
    controls,
    [
      "signed",
      "new",
      "product",
    ],
    choice,
    {},
  );
}
await screen(
  "controls-dark-scale-2",
  controls,
  [
    "signed",
    "new",
    "product",
  ],
  views.dark,
  {
    scale: 2,
  },
);
await screen(
  "imposed-dark-light-chosen",
  sample,
  [
    "signed",
    "new",
    "sheet",
  ],
  views.light,
  {
    height: 540,
    imposed: true,
    system: "dark",
  },
);
await screen(
  "forced-colours-dark-chosen",
  controls,
  [
    "signed",
    "new",
    "product",
  ],
  views.dark,
  {
    forced: "active",
    system: "dark",
  },
);
await paper("paper-dark", sample, views.dark);
await paper("paper-dark-controls", controls, views.dark);
await paper("paper-brand", sample, views.brand, {
  rule: "@page { margin: 0 }",
});
socket.close();
const ended = new Promise((done) => child.once("exit", done));
child.kill();
await ended;
rmSync(`${out}/profile`, {
  recursive: true,
});
