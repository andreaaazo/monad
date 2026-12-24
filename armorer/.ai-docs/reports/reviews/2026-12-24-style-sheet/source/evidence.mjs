// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

import { execFileSync, spawn } from "node:child_process";
import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { argv, stdout } from "node:process";
import { setTimeout as wait } from "node:timers/promises";

const [, , browser, out] = argv;
const work = mkdtempSync(join(tmpdir(), "evidence-"));

const reviewed = (path) =>
  execFileSync(
    "git",
    [
      "show",
      `f2fa873:armorer/${path}`,
    ],
    {
      encoding: "utf8",
    },
  );

const today = [
  ...reviewed("README.md").matchAll(/```css\n(.*?)```/gsu),
]
  .map((block) => block[1])
  .join("\n");

const swap = (text, from, to) => {
  if (text.split(from).length !== 2) {
    throw new Error(`not once in the README: ${from}`);
  }
  return text.replace(from, () => to);
};

const filled = `.filled {
  background-color: var(--color-action-primary);
  color: var(--color-text-inverse);
}
.filled:hover {
  background-color: var(--color-action-primary-hover);
}
.filled:active {
  background-color: var(--color-action-primary-pressed);
}
`;

const highlight = `.highlight {
  background-color: Highlight;
  color: HighlightText;
}
`;

const paper = `@media print and (forced-colors: active) {
  input,
  progress {
    accent-color: auto;
  }
}
`;

const fixed = [
  [
    "a {\n  color: var(--color-text-primary);",
    "a {\n  color: inherit;",
  ],
  [
    ".button:disabled,\n.field:disabled {\n  border-style: dashed;",
    `${filled}.button:disabled,\n.field:disabled {\n  border: 1px dashed var(--color-border-control);`,
  ],
  [
    "  .bar {\n",
    `${highlight}  .bar {\n`,
  ],
].reduce((text, [from, to]) => swap(text, from, to), today + paper);

const product = `body { margin: 0; font: 16px system-ui; }
section { padding: 6px 14px; }
p { margin: 6px 0; }
.highlight { background-color: var(--color-surface-highlight); color: var(--color-text-inverse); }
`;

const plainFilled = `.filled { background-color: var(--color-action-primary); color: var(--color-text-inverse); }
`;

const states = `<p>Words <span class="highlight">highlighted with a <a href="#x">link</a> in them</span>, and a <a href="#y">link</a></p>
<p><button class="button">Rest</button>
<button class="button" data-active>Pressed</button>
<button class="button" disabled>Off</button>
<button class="button" disabled data-active>Off, pressed</button>
<button class="button filled">Filled</button>
<button class="button filled" data-active>Filled, pressed</button></p>`;

const marks = `<input type="checkbox"> <input type="checkbox" checked>
<input type="radio"> <input type="radio" checked>
<input type="range"> <progress value="0.6"></progress>`;

const page = (rules, part) =>
  `<!doctype html><meta charset="utf-8"><style>${reviewed("tokens/generated/armorer.css")}</style><style>${product}${rules}</style>${[
    "",
    'data-theme="dark"',
    'data-context="brand"',
  ]
    .map((choice) => `<section ${choice}>${part}</section>`)
    .join("")}`;

const started = spawn(
  browser,
  [
    "--no-sandbox",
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
  if (waiting.has(message.id)) {
    waiting.get(message.id)(message.result);
  }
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

const open = async (rules, part, system, forced) => {
  const file = join(work, "page.html");
  writeFileSync(file, page(rules, part));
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
  await send("Page.navigate", {
    url: `file://${file}`,
  });
  await wait(400);
};

const press = async () => {
  const { root } = await send("DOM.getDocument", {
    depth: -1,
  });
  const { nodeIds } = await send("DOM.querySelectorAll", {
    nodeId: root.nodeId,
    selector: "[data-active]",
  });
  for (const nodeId of nodeIds) {
    await send("CSS.forcePseudoState", {
      forcedPseudoClasses: [
        "active",
      ],
      nodeId,
    });
  }
  await wait(200);
};

await send("Page.enable");
await send("DOM.enable");
await send("CSS.enable");
await send("Emulation.setDeviceMetricsOverride", {
  deviceScaleFactor: 1,
  height: 222,
  mobile: false,
  width: 660,
});

const versions = [
  [
    "today",
    today + plainFilled,
  ],
  [
    "fixed",
    fixed,
  ],
];

for (const [image, forced] of [
  [
    "states",
    "none",
  ],
  [
    "states-forced-colours",
    "active",
  ],
]) {
  const files = [];
  for (const [name, rules] of versions) {
    await open(rules, states, "light", forced);
    await press();
    const { data } = await send("Page.captureScreenshot", {
      format: "png",
    });
    files.push(join(work, `${image}-${name}.png`));
    writeFileSync(files.at(-1), Buffer.from(data, "base64"));
  }
  execFileSync("magick", [
    ...files,
    "+append",
    join(out, `${image}.png`),
  ]);
}

const prints = [];
for (const system of [
  "light",
  "dark",
]) {
  for (const [name, rules] of versions) {
    await open(rules, marks, system, "active");
    const { data } = await send("Page.printToPDF", {
      paperHeight: 2.6,
      paperWidth: 6.4,
      preferCSSPageSize: false,
    });
    const file = join(work, `paper-${system}-${name}`);
    writeFileSync(`${file}.pdf`, Buffer.from(data, "base64"));
    execFileSync("pdftoppm", [
      "-r",
      "96",
      "-png",
      "-singlefile",
      `${file}.pdf`,
      file,
    ]);
    prints.push(`${file}.png`);
  }
}
execFileSync("magick", [
  "montage",
  ...prints,
  "-tile",
  "2x2",
  "-geometry",
  "+1+1",
  "-background",
  "gray",
  join(out, "paper-forced-colours.png"),
]);

for (const [name, rules] of versions) {
  await open(rules, states, "light", "none");
  const read = async () => {
    const { result } = await send("Runtime.evaluate", {
      expression: `(() => {
        const button = document.querySelector(".button:disabled");
        const box = button.getBoundingClientRect();
        return { x: box.x + 8, y: box.y + 8, active: button.matches(":active"), edge: getComputedStyle(button).borderTopColor };
      })()`,
      returnByValue: true,
    });
    return result.value;
  };
  const rest = await read();
  await send("Input.dispatchMouseEvent", {
    button: "left",
    clickCount: 1,
    type: "mousePressed",
    x: rest.x,
    y: rest.y,
  });
  const pressed = await read();
  stdout.write(
    `${name}: a disabled button, active ${pressed.active}, edge ${rest.edge} at rest, ${pressed.edge} pressed\n`,
  );
}

socket.close();
started.kill();
await new Promise((done) => {
  started.once("exit", done);
});
rmSync(work, {
  force: true,
  recursive: true,
});
