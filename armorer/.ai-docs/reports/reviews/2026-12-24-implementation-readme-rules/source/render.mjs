// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Usage: node render.mjs BROWSER OUT_DIR, with ImageMagick and Poppler in the PATH.

import { execFileSync, spawn } from "node:child_process";
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { argv } from "node:process";
import { setTimeout as wait } from "node:timers/promises";

const [, , browser, out] = argv;
const work = mkdtempSync(join(tmpdir(), "render-"));
const root = new URL("../../../../../", import.meta.url);
const sheet = readFileSync(
  new URL("tokens/generated/armorer.css", root),
  "utf8",
);
const blocks = (text) =>
  [
    ...text.matchAll(/```css\n(.*?)```/gsu),
  ]
    .map((block) => block[1])
    .join("\n");
const before = blocks(
  execFileSync(
    "git",
    [
      "show",
      "889cb19:armorer/README.md",
    ],
    {
      encoding: "utf8",
    },
  ),
);
const after = blocks(readFileSync(new URL("README.md", root), "utf8"));

const product = `html { font: 15px/20px system-ui; }
body { margin: 0; }
section { padding: 6px 12px; }
table { border-collapse: collapse; }
td { height: 36px; padding: 0 8px 0 0; white-space: nowrap; }
input, button, select { font: inherit; }
input.field { width: 64px; }
input[type="range"], progress { width: 74px; }
.bar { display: inline-block; width: 70px; height: 8px; background-color: var(--color-data-series); }
.highlight { background-color: var(--color-surface-highlight); color: var(--color-text-inverse); }
.node { display: inline-block; box-sizing: border-box; width: 14px; height: 14px; border-radius: 50%; background-color: var(--color-mark-node); }
.bar, .highlight, .node { print-color-adjust: exact; }
`;
const plainFilled = `.filled { background-color: var(--color-action-primary); color: var(--color-text-inverse); print-color-adjust: exact; }
`;
const versions = [
  [
    "before",
    product + before + plainFilled,
  ],
  [
    "after",
    product + after,
  ],
];

const states = [
  [
    "Rest",
    "",
    "",
  ],
  [
    "Hover",
    "hover",
    "",
  ],
  [
    "Press",
    "hover active",
    "",
  ],
  [
    "Focus",
    "focus focus-visible",
    "",
  ],
  [
    "Focus, press",
    "focus focus-visible hover active",
    "",
  ],
  [
    "Off",
    "",
    "disabled",
  ],
  [
    "Off, press",
    "hover active",
    "disabled",
  ],
];
const controls = [
  (state) => `<a href="#x" ${state}>A link</a>`,
  (state) =>
    `<span class="highlight">See <a href="#x" ${state}>a link</a></span>`,
  (state) => `<button class="button" ${state}>Button</button>`,
  (state) => `<button class="button filled" ${state}>Filled</button>`,
  (state) => `<input class="button" type="submit" value="Submit" ${state}>`,
  (state) => `<input class="field" placeholder="Hint" ${state}>`,
  (state) => `<input class="field" value="Text" ${state}>`,
  (state) => `<select class="field" ${state}><option>Choice</select>`,
  (state) =>
    `<input type="checkbox" ${state}><input type="checkbox" checked ${state}><input type="radio" ${state}><input type="radio" checked ${state}>`,
  (state) => `<input type="range" ${state}>`,
];
const table = `<table><tr>${states.map(([name]) => `<td>${name}`).join("")}${controls
  .map(
    (control) =>
      `<tr>${states.map(([, pseudo, off]) => `<td>${control(`data-state="${pseudo}" ${off}`)}`).join("")}`,
  )
  .join("")}</table>
<progress value="0.6"></progress> <span class="bar"></span> <span class="node"></span>`;
const page = (rules, nested) =>
  `<!doctype html><meta charset="utf-8"><style>${sheet}</style><style>${rules}</style>${[
    "",
    `data-theme="${nested}"`,
    'data-context="brand"',
  ]
    .map((choice) => `<section ${choice}>${table}</section>`)
    .join("")}`;

const started = spawn(
  browser,
  [
    "--no-sandbox",
    "--disable-partial-raster",
    "--remote-debugging-port=0",
    `--user-data-dir=${join(work, "profile")}`,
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
  started.stderr.on("data", (chunk) => {
    said += chunk;
    const found = said.match(/127\.0\.0\.1:(\d+)/u);
    if (found) {
      done(found[1]);
    }
  });
});
const targets = await (
  await fetch(`http://127.0.0.1:${port}/json/list`)
).json();
const socket = new WebSocket(
  targets.find((target) => target.type === "page").webSocketDebuggerUrl,
);
await new Promise((done) => {
  socket.onopen = done;
});
const waiting = new Map();
let last = 0;
socket.onmessage = (event) => {
  const message = JSON.parse(event.data);
  if (message.error) {
    throw new Error(message.error.message);
  }
  waiting.get(message.id)?.(message.result);
};
const send = (method, params = {}) =>
  new Promise((done) => {
    last += 1;
    waiting.set(last, done);
    socket.send(
      JSON.stringify({
        id: last,
        method,
        params,
      }),
    );
  });

const open = async (
  rules,
  { dark = false, forced = false, imposed = false },
) => {
  const file = join(work, "page.html");
  writeFileSync(file, page(rules, dark ? "light" : "dark"));
  await send("Emulation.setAutoDarkModeOverride", {
    enabled: imposed,
  });
  await send("Emulation.setEmulatedMedia", {
    features: [
      {
        name: "prefers-color-scheme",
        value: dark ? "dark" : "light",
      },
      {
        name: "forced-colors",
        value: forced ? "active" : "none",
      },
    ],
  });
  await send("Page.navigate", {
    url: `file://${file}`,
  });
  await wait(300);
  const { root: top } = await send("DOM.getDocument", {
    depth: -1,
  });
  for (const pseudo of new Set(states.map(([, name]) => name))) {
    const { nodeIds } = await send("DOM.querySelectorAll", {
      nodeId: top.nodeId,
      selector: `[data-state="${pseudo}"]`,
    });
    for (const nodeId of pseudo === "" ? [] : nodeIds) {
      await send("CSS.forcePseudoState", {
        forcedPseudoClasses: pseudo.split(" "),
        nodeId,
      });
    }
  }
  await wait(150);
  await send("Runtime.evaluate", {
    awaitPromise: true,
    expression:
      "new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done)))",
  });
};

const beside = (files, name) =>
  execFileSync("magick", [
    ...files,
    "-strip",
    "+append",
    join(out, `${name}.png`),
  ]);

const screen = async (name, system, scale = 1) => {
  await send("Emulation.setDeviceMetricsOverride", {
    deviceScaleFactor: scale,
    height: 1290,
    mobile: false,
    width: 690,
  });
  const files = [];
  for (const [version, rules] of versions) {
    await open(rules, system);
    const { data } = await send("Page.captureScreenshot", {
      format: "png",
    });
    files.push(join(work, `${name}-${version}.png`));
    writeFileSync(files.at(-1), Buffer.from(data, "base64"));
  }
  beside(files, name);
};

const paper = async (name, system, grounds) => {
  const files = [];
  for (const [version, rules] of versions) {
    await open(rules, system);
    const { data } = await send("Page.printToPDF", {
      marginBottom: 0.2,
      marginLeft: 0.2,
      marginRight: 0.2,
      marginTop: 0.2,
      paperHeight: 14,
      paperWidth: 7.6,
      printBackground: grounds,
    });
    const file = join(work, `${name}-${version}`);
    writeFileSync(`${file}.pdf`, Buffer.from(data, "base64"));
    execFileSync("pdftoppm", [
      "-r",
      "96",
      "-png",
      "-singlefile",
      `${file}.pdf`,
      file,
    ]);
    files.push(`${file}.png`);
  }
  beside(files, name);
};

await send("Page.enable");
await send("DOM.enable");
await send("CSS.enable");
await screen("light-page-scale-1", {});
await screen("dark-page-scale-1", {
  dark: true,
});
await screen("imposed-dark", {
  imposed: true,
});
await screen("forced-colours-light", {
  forced: true,
});
await screen("forced-colours-dark", {
  dark: true,
  forced: true,
});
await paper("paper-without-grounds", {}, false);
await paper("paper-with-grounds", {}, true);
await paper(
  "paper-forced-colours-light",
  {
    forced: true,
  },
  false,
);
await paper(
  "paper-forced-colours-dark",
  {
    dark: true,
    forced: true,
  },
  false,
);
await screen("light-page-scale-2", {}, 2);
await screen(
  "dark-page-scale-2",
  {
    dark: true,
  },
  2,
);
socket.close();
started.kill();
await new Promise((done) => {
  started.once("exit", done);
});
rmSync(work, {
  force: true,
  recursive: true,
});
