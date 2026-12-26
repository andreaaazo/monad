// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { spawn } from "node:child_process";
import { mkdtemp, readdir, readFile, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { pathToFileURL } from "node:url";

const [program, ...asked] = process.argv.slice(2);
if (!program) {
  throw new Error("usage: walk.mjs <headless Chrome> [case …]");
}
const HERE = import.meta.dirname;
const KEYS = {
  ArrowDown: 40,
  Enter: 13,
  Escape: 27,
  Tab: 9,
};
const FOCUSED = `(() => { const now = document.activeElement; return now.closest("[data-layer]")?.id ?? ""; })()`;

const profile = await mkdtemp(join(tmpdir(), "walk-"));
const chrome = spawn(
  program,
  [
    "--remote-debugging-port=0",
    `--user-data-dir=${profile}`,
    "--allow-file-access-from-files",
    "--no-sandbox",
    "--disable-gpu",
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
const address = await new Promise((found, failed) => {
  let said = "";
  chrome.stderr.on("data", (part) => {
    said += part;
    const match = said.match(/ws:\/\/\S+/);
    if (match) found(match[0]);
  });
  chrome.on("exit", () => failed(new Error(said)));
});
const socket = new WebSocket(address);
await new Promise((ready) => socket.addEventListener("open", ready));

const waiting = new Map();
const thrown = [];
let last = 0;
socket.addEventListener("message", ({ data }) => {
  const message = JSON.parse(data);
  if (message.id) {
    waiting.get(message.id)(message);
    waiting.delete(message.id);
  } else if (message.method === "Runtime.exceptionThrown") {
    thrown.push(
      message.params.exceptionDetails.exception?.description ??
        message.params.exceptionDetails.text,
    );
  }
});
const send = (method, params = {}, sessionId = undefined) =>
  new Promise((done, failed) => {
    last += 1;
    waiting.set(last, ({ error, result }) =>
      error ? failed(new Error(`${method}: ${error.message}`)) : done(result),
    );
    socket.send(
      JSON.stringify({
        id: last,
        method,
        params,
        sessionId,
      }),
    );
  });

const { targetId } = await send("Target.createTarget", {
  url: "about:blank",
});
const { sessionId } = await send("Target.attachToTarget", {
  flatten: true,
  targetId,
});
const say = (method, params) => send(method, params, sessionId);
await say("Page.enable");
await say("Runtime.enable");
await say("Emulation.setDeviceMetricsOverride", {
  deviceScaleFactor: 1,
  height: 900,
  mobile: false,
  width: 1440,
});

const evaluate = async (expression) => {
  const { result, exceptionDetails } = await say("Runtime.evaluate", {
    awaitPromise: true,
    expression,
    returnByValue: true,
  });
  if (exceptionDetails) {
    throw new Error(
      exceptionDetails.exception?.description ?? exceptionDetails.text,
    );
  }
  return result.value;
};
const press = async (key, modifiers = 0) => {
  const text = key === "Enter" ? "\r" : undefined;
  const params = {
    code: key,
    key,
    modifiers,
    text,
    windowsVirtualKeyCode: KEYS[key],
  };
  await say("Input.dispatchKeyEvent", {
    type: text ? "keyDown" : "rawKeyDown",
    ...params,
  });
  await say("Input.dispatchKeyEvent", {
    type: "keyUp",
    ...params,
  });
  await evaluate(
    "new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done)))",
  );
};
const go = async (url) => {
  thrown.length = 0;
  await say("Page.navigate", {
    url,
  });
  for (let turn = 0; turn < 200; turn += 1) {
    if (
      await evaluate(
        `location.href === ${JSON.stringify(url)} && "ready" in document.documentElement.dataset`,
      ).catch(() => false)
    ) {
      return;
    }
    await new Promise((later) => setTimeout(later, 25));
  }
  throw new Error(`${url} was never ready: ${thrown.join("; ")}`);
};

const faults = [];
const cases = asked.length
  ? asked
  : (await readdir(join(HERE, "cases"))).map((name) =>
      name.replace(".html", ""),
    );
for (const name of cases) {
  const file = join(HERE, "cases", `${name}.html`);
  const url = pathToFileURL(file).href;
  const views = (await readFile(file, "utf8"))
    .match(/data-views="([^"]+)"/)[1]
    .split(" ");
  const tried = new Set();
  let stops = 0;
  for (const view of views) {
    const fault = (words) => faults.push(`${name}, ${view}: ${words}`);
    await go(`${url}?view=${view}`);
    const openers = await evaluate(
      `[...document.querySelectorAll("[popovertarget], [commandfor][command=show-modal], [data-opens]")].map((control, index) => { control.dataset.walk = index; return { index, layer: control.getAttribute("popovertarget") ?? control.getAttribute("commandfor") ?? control.dataset.opens, inside: control.closest("[data-layer]")?.id ?? "" }; }).filter(({ index, inside }) => !inside && document.querySelector('[data-walk="' + index + '"]').checkVisibility() && !document.querySelector('[data-walk="' + index + '"]').matches(":disabled"))`,
    );
    for (const { index, layer } of openers) {
      if (tried.has(layer)) continue;
      tried.add(layer);
      const shown = `document.getElementById(${JSON.stringify(layer)}).checkVisibility()`;
      const wasShown = await evaluate(shown);
      await evaluate(
        `document.querySelector('[data-walk="${index}"]').focus()`,
      );
      await press("Enter");
      if (!(await evaluate(shown))) {
        fault(`Return does not open ${layer}`);
        continue;
      }
      const kind = await evaluate(
        `document.getElementById(${JSON.stringify(layer)}).className`,
      );
      if (wasShown) continue;
      if (
        /menu|dialog|window/.test(kind) &&
        (await evaluate(FOCUSED)) !== layer
      )
        fault(`${layer} opens without the focus`);
      if (/menu/.test(kind)) {
        await press("ArrowDown");
        if ((await evaluate(FOCUSED)) !== layer)
          fault(`the arrow leaves ${layer}`);
      }
      await press("Escape");
      if (await evaluate(shown)) fault(`Escape does not close ${layer}`);
      if (
        !(await evaluate(
          `document.activeElement === document.querySelector('[data-walk="${index}"]')`,
        ))
      )
        fault(`the focus does not come back from ${layer}`);
    }
    await go(`${url}?view=${view}`);
    const seen = new Set();
    for (let step = 0; step < 600; step += 1) {
      await press("Tab");
      const at = await evaluate(
        `(() => { const now = document.activeElement; if (now === document.body) return ""; now.dataset.stop ??= String(Math.random()); return now.dataset.stop; })()`,
      );
      if (!at || seen.has(at)) break;
      seen.add(at);
      if (!(await evaluate("document.activeElement.checkVisibility()")))
        fault("the focus lands on what is not seen");
    }
    stops = Math.max(stops, seen.size);
    if (thrown.length) fault(`throws ${thrown.join("; ")}`);
  }
  const layers = await evaluate(
    `[...document.querySelectorAll("[data-layer]")].map((layer) => layer.id)`,
  );
  for (const layer of layers) {
    const parent = await evaluate(
      `(() => { const chain = []; let id = ${JSON.stringify(layer)}; while (id) { chain.unshift(id); const control = document.querySelector('[popovertarget="' + id + '"], [commandfor="' + id + '"][command=show-modal], [data-opens="' + id + '"]'); id = control?.closest("[data-layer]")?.id; if (chain.includes(id)) break; } return chain; })()`,
    );
    let opened = false;
    for (const view of views) {
      await go(`${url}?view=${view}&open=${parent.join(",")}`).catch(() => {});
      opened ||= await evaluate(
        `(() => { const layer = document.getElementById(${JSON.stringify(layer)}); return layer.checkVisibility() && (!layer.popover || "from" in layer.dataset); })()`,
      );
      if (opened) break;
    }
    if (!opened)
      faults.push(`${name}: ?open=${parent.join(",")} shows no ${layer}`);
  }
  const pointed = await evaluate(
    `[...new Set([...document.querySelectorAll("[data-menu]")].map((area) => area.dataset.menu))]`,
  );
  for (const menu of pointed) {
    const inside = await evaluate(
      `document.querySelector('[data-menu="${menu}"]').closest("[data-layer]")?.id ?? ""`,
    );
    await go(
      `${url}?view=${views.includes("full") ? "full" : views[0]}&open=${[
        inside,
        menu,
      ]
        .filter(Boolean)
        .join(",")}&at=pointer`,
    );
    if (
      (await evaluate(`document.getElementById("${menu}").dataset.from`)) !==
      "pointer"
    )
      faults.push(`${name}: ${menu} does not open at the pointer`);
  }
  const held = await evaluate(
    `Object.entries(JSON.parse(document.body.dataset.hold)).map(([word, selector]) => [word, document.querySelector(selector)?.closest("[data-layer]")?.id ?? ""])`,
  );
  for (const [word, inside] of held) {
    await go(
      `${url}?view=${views.includes("full") ? "full" : views[0]}${inside ? `&open=${inside}` : ""}&force=hover+pressed:${word}`,
    ).catch(() => {});
    if (
      (await evaluate(
        `document.querySelector('[data-force="hover pressed"]') && document.documentElement.dataset.ready`,
      )) !== ""
    )
      faults.push(`${name}: ${word} cannot be held`);
  }
  console.log(
    `${name}: ${views.length} views, ${tried.size} openers, ${layers.length} layers, ${pointed.length} menus at the pointer, ${held.length} parts to hold, at most ${stops} stops of Tab`,
  );
}
socket.close();
chrome.kill();
await new Promise((gone) => chrome.on("exit", gone));
await rm(profile, {
  force: true,
  recursive: true,
});
if (faults.length) {
  console.error(faults.join("\n"));
  process.exitCode = 1;
}
