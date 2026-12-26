// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { spawn } from "node:child_process";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { pathToFileURL } from "node:url";

const [, , browser, configPath, root, out, solution, pageName, theme, print] =
  process.argv;
const [mode, scaleText = "1"] = print.split("@");
const scale = Number(scaleText);
const config = JSON.parse(fs.readFileSync(configPath, "utf8"));
const page = config.pages.find(({ name }) => name === pageName);
const query = config.solutions[solution];
if (!page || query === undefined) {
  console.error(`capture: no page ${pageName} or no solution ${solution}`);
  process.exit(2);
}
const PADDING = 16;
const DOING = [
  "rest",
  "hover",
  "focus",
  "focus+hover",
  "pressed",
  "focus+pressed",
  "focus+hover+pressed",
];
const SHORT = DOING.slice(0, 5);
const folder = path.join(out, "raw", solution, pageName, `${theme}-${print}`);
fs.rmSync(folder, {
  force: true,
  recursive: true,
});
fs.mkdirSync(folder, {
  recursive: true,
});
const profile = fs.mkdtempSync(path.join(os.tmpdir(), "armorer-measure-"));
const chrome = spawn(
  browser,
  [
    "--headless",
    "--no-sandbox",
    "--host-resolver-rules=MAP * ~NOTFOUND, EXCLUDE 127.0.0.1",
    "--disable-gpu",
    "--disable-frame-rate-limit",
    "--disable-gpu-vsync",
    "--hide-scrollbars",
    "--no-first-run",
    "--allow-file-access-from-files",
    "--force-color-profile=srgb",
    `--force-device-scale-factor=${scale}`,
    "--remote-debugging-port=0",
    `--user-data-dir=${profile}`,
    ...(mode === "text200"
      ? [
          "--blink-settings=defaultFontSize=32,defaultFixedFontSize=26",
        ]
      : []),
    "about:blank",
  ],
  {
    stdio: "ignore",
  },
);
const stop = (code) => {
  chrome.once("exit", () => {
    fs.rmSync(profile, {
      force: true,
      maxRetries: 5,
      recursive: true,
      retryDelay: 100,
    });
    process.exit(code);
  });
  chrome.kill("SIGTERM");
};
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const portFile = path.join(profile, "DevToolsActivePort");
for (
  let i = 0;
  i < 100 && chrome.exitCode === null && !fs.existsSync(portFile);
  i++
)
  await sleep(50);
if (!fs.existsSync(portFile)) {
  console.error("capture: the browser did not start");
  process.exit(1);
}
await sleep(50);
const port = fs.readFileSync(portFile, "utf8").split("\n")[0];
const tab = await (
  await fetch(`http://127.0.0.1:${port}/json/new?about:blank`, {
    method: "PUT",
  })
).json();
const socket = new WebSocket(tab.webSocketDebuggerUrl);
await new Promise((r) => {
  socket.onopen = r;
});
let last = 0;
const waiting = new Map();
socket.onmessage = ({ data }) => {
  const answer = JSON.parse(data);
  if (!answer.id) return;
  const { bad, good } = waiting.get(answer.id);
  waiting.delete(answer.id);
  if (answer.error) bad(new Error(JSON.stringify(answer.error)));
  else good(answer.result);
};
const send = (method, params = {}) =>
  new Promise((good, bad) => {
    last += 1;
    waiting.set(last, {
      bad,
      good,
    });
    socket.send(
      JSON.stringify({
        id: last,
        method,
        params,
      }),
    );
  });
const ask = async (expression) => {
  const { exceptionDetails, result } = await send("Runtime.evaluate", {
    awaitPromise: true,
    expression,
    returnByValue: true,
  });
  if (exceptionDetails)
    throw new Error(
      exceptionDetails.exception?.description ?? exceptionDetails.text,
    );
  return result.value;
};
const call = (name, ...given) =>
  ask(
    `armorerMeasure.${name}(${given.map((g) => JSON.stringify(g)).join(",")})`,
  );
const frame = () =>
  ask(
    "new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(() => r(1))))",
  );
const view = ({ height, width }) =>
  send("Emulation.setDeviceMetricsOverride", {
    deviceScaleFactor: 0,
    height,
    mobile: false,
    width,
  });
const mouse = (type, { x, y }) =>
  send("Input.dispatchMouseEvent", {
    button: type === "mouseMoved" ? "none" : "left",
    buttons: type === "mousePressed" ? 1 : 0,
    clickCount: type === "mouseMoved" ? 0 : 1,
    type,
    x,
    y,
  });
const key = (type, name, code) =>
  send("Input.dispatchKeyEvent", {
    code: name,
    key: name === "Space" ? " " : name,
    type,
    windowsVirtualKeyCode: code,
  });
const shoot = async (name, clip) => {
  const { data } = await send("Page.captureScreenshot", {
    captureBeyondViewport: false,
    ...(clip
      ? {
          clip: {
            height: clip.height,
            scale: 1,
            width: clip.width,
            x: clip.x + clip.left,
            y: clip.y + clip.top,
          },
        }
      : {}),
    format: "png",
  });
  fs.writeFileSync(
    path.join(folder, `${name}.png`),
    Buffer.from(data, "base64"),
  );
};
const AWAY = {
  x: 0,
  y: 0,
};
const open = async (size, extra = "") => {
  await view(size);
  const url = pathToFileURL(path.resolve(root, page.path));
  url.search = [
    query,
    `theme=${theme}`,
    page.query,
    extra,
  ]
    .filter(Boolean)
    .join("&");
  await send("Page.navigate", {
    url: "about:blank",
  });
  await send("Page.navigate", {
    url: url.href,
  });
  for (
    let i = 0;
    i < 100 &&
    !(await ask(
      "document.readyState === 'complete' && location.protocol !== 'about:'",
    ));
    i++
  )
    await sleep(50);
  await ask(
    `(async () => { document.documentElement.dataset.theme = ${JSON.stringify(theme)}; await Promise.all([...document.fonts].map((f) => f.load())); await document.fonts.ready; return 1; })()`,
  );
  if (page.ready)
    for (
      let i = 0;
      i < 100 &&
      !(await ask(
        `Boolean(document.querySelector(${JSON.stringify(page.ready)}))`,
      ));
      i++
    )
      await sleep(50);
  await mouse("mouseMoved", AWAY);
  await sleep(150);
  await call("running");
  await frame();
};
const settle = async () => {
  await ask("new Promise((r) => requestAnimationFrame(() => r(1)))");
  const moves = await call("running");
  await frame();
  return moves;
};
const reach = async (doing, { is, kind }) => {
  const wants = doing.split("+");
  if (is.includes("disabled") && wants.includes("focus")) return "refused";
  if (
    wants.includes("pressed") &&
    [
      "select",
      "combobox",
    ].includes(kind)
  )
    return "opens";
  await key("rawKeyDown", "Shift", 16);
  await key("keyUp", "Shift", 16);
  if (wants.includes("focus") && !(await call("focus"))) return "refused";
  const at = await call("point");
  const byKey = wants.includes("focus") && wants.includes("pressed");
  if (wants.includes("hover") || (wants.includes("pressed") && !byKey)) {
    if (!at) return "covered";
    await mouse("mouseMoved", at);
  }
  if (wants.includes("pressed") && !byKey) await mouse("mousePressed", at);
  if (byKey) await key("rawKeyDown", "Space", 32);
  return "reached";
};
const undo = async (doing) => {
  const wants = doing.split("+");
  if (wants.includes("pressed") && !wants.includes("focus"))
    await mouse("mouseReleased", AWAY);
  await call("rest");
  if (wants.includes("pressed") && wants.includes("focus"))
    await key("keyUp", "Space", 32);
  await mouse("mouseMoved", AWAY);
  await call("rest");
  await settle();
};
const states = async () => {
  const size = page.views[0];
  const records = [];
  await open(size);
  await call("quiet");
  for (const selector of page.openFirst ?? []) {
    await ask(
      `document.querySelector(${JSON.stringify(selector)}).showPopover?.()`,
    );
  }
  const seen = new Set();
  for (const control of await call("discover", page.scope)) {
    const what = [
      control.kind,
      control.class,
      control.is.join("+"),
    ].join("|");
    if (seen.has(what)) continue;
    seen.add(what);
    await call("bring", control.index);
    await mouse("mouseMoved", AWAY);
    await call("rest");
    await settle();
    await call("keep");
    const still = await call("facts");
    const even = (n) => Math.floor(n / 2) * 2;
    const x = Math.max(0, even(still.root.x - PADDING));
    const y = Math.max(0, even(still.root.y - PADDING));
    const clip = {
      height: Math.min(
        size.height - y,
        even(still.root.h + still.root.y - y + PADDING + 2),
      ),
      ...still.scroll,
      width: Math.min(
        size.width - x,
        even(still.root.w + still.root.x - x + PADDING + 2),
      ),
      x,
      y,
    };
    for (const doing of scale === 1 ? DOING : SHORT) {
      const how = await reach(doing, control);
      const moves = await settle();
      const facts = await call("facts");
      const file = `${control.index}-${doing}`;
      if (how === "reached") {
        await shoot(file, clip);
        await call("words", false);
        await shoot(`${file}-bare`, clip);
        await call("words", true);
      }
      records.push({
        ...control,
        clip,
        doing,
        facts,
        file,
        how,
        moves,
        scale,
      });
      await undo(doing);
    }
  }
  return records;
};
const views = async () => {
  const records = [];
  for (const size of page.views) {
    await open(size);
    const targets = await call("targets");
    await ask("scrollTo({ behavior: 'instant', left: 0, top: 0 })");
    const frames = await call("frames");
    const name = `view-${size.width}`;
    await shoot(name);
    await call("hide");
    await frame();
    await shoot(`${name}-bare`);
    records.push({
      frames,
      name,
      size,
      targets,
      wide: await ask("document.documentElement.scrollWidth"),
    });
  }
  return records;
};
const layers = async () => {
  const records = [];
  for (const layer of page.layers ?? []) {
    const size = layer.view ?? page.views[0];
    await open(size, layer.query ?? "");
    for (const step of layer.before ?? []) {
      await mouse("mouseMoved", await call("spot", step));
      await mouse("mousePressed", await call("spot", step));
      await mouse("mouseReleased", await call("spot", step));
      await settle();
    }
    const shut = `layer-${layer.name}-shut`;
    await shoot(shut);
    const readings = [];
    const moves = [];
    for (const step of layer.open ?? []) {
      const at = await call("spot", step);
      if (!at) throw new Error(`no ${step} on ${page.name}`);
      const was = await call("reading", layer.covers);
      await mouse("mouseMoved", at);
      await mouse("mousePressed", at);
      await mouse("mouseReleased", at);
      await sleep(60);
      moves.push(...(await settle()));
      await sleep(250);
      await settle();
      readings.push([
        was,
        await call("reading", layer.covers),
      ]);
    }
    if (layer.reopen) {
      const names = layer.reopen.replace("open=", "").split(",");
      const asked = names.map((_, count) =>
        count ? `open=${names.slice(0, count).join(",")}` : "",
      );
      for (const [index, before] of asked.entries()) {
        const now = asked[index + 1] ?? layer.reopen;
        await open(size, now);
        const top = await ask("scrollY");
        await open(size, before);
        await ask(`scrollTo({ top: ${top}, behavior: "instant" })`);
        await settle();
        const was = await call("reading", layer.covers);
        await open(size, now);
        readings.push([
          was,
          await call("reading", layer.covers),
        ]);
      }
    }
    if (layer.hover) {
      const at = await call("spot", layer.hover);
      const was = await call("reading", layer.covers);
      await mouse("mouseMoved", at);
      await sleep(400);
      readings.push([
        was,
        await call("reading", layer.covers),
      ]);
    } else await mouse("mouseMoved", AWAY);
    await settle();
    const covers = [];
    for (const selector of layer.covers)
      covers.push({
        selector,
        ...(await call("cover", selector)),
      });
    const file = `layer-${layer.name}`;
    await shoot(file);
    await call("hide", layer.covers.join(","));
    await frame();
    await shoot(`${file}-bare`);
    records.push({
      covers,
      file,
      moves,
      name: layer.name,
      readings,
      scale,
      shut,
      size,
    });
  }
  return records;
};
try {
  await send("Page.enable");
  await send("Emulation.setFocusEmulationEnabled", {
    enabled: true,
  });
  await send("Emulation.setEmulatedMedia", {
    features: [
      {
        name: "prefers-color-scheme",
        value: theme,
      },
      {
        name: "forced-colors",
        value: mode === "forced" ? "active" : "none",
      },
      {
        name: "prefers-reduced-motion",
        value: mode === "reduced" ? "reduce" : "no-preference",
      },
    ],
  });
  await send("Page.addScriptToEvaluateOnNewDocument", {
    source: fs.readFileSync(
      path.join(import.meta.dirname, "inpage.js"),
      "utf8",
    ),
  });
  const wants = page.measure ?? [
    "states",
    "views",
    "layers",
  ];
  const found = {
    layers: wants.includes("layers") ? await layers() : [],
    mode,
    page: pageName,
    scale,
    solution,
    states: wants.includes("states") ? await states() : [],
    theme,
    views:
      wants.includes("views") && mode !== "reduced" && scale === 1
        ? await views()
        : [],
  };
  fs.writeFileSync(
    path.join(folder, "facts.json"),
    JSON.stringify(found, null, 1),
  );
  console.log(
    `${solution} ${pageName} ${theme} ${print}: ${found.states.length} states, ${found.views.length} views, ${found.layers.length} layers`,
  );
  stop(0);
} catch (error) {
  console.error(
    `capture: ${solution} ${pageName} ${theme} ${print}: ${error.stack}`,
  );
  stop(1);
}
