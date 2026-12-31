// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Usage: node dialog.mjs <chrome-headless-shell> <the folder armorer> <where the pictures go> <a folder for profiles> [case,case]
// Draws a page with a dialog in each case, with the rules of docs/web.md, before it opens and after.

import { spawn } from "node:child_process";
import { mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";

const [chrome, armorer, out, profiles, only] = process.argv.slice(2);
const link = (name) => `<link rel="stylesheet" href="file://${armorer}/${name}">`;
const blocks = [...readFileSync(`${armorer}/docs/web.md`, "utf8").matchAll(/```css\n(.*?)```/gs)].map(([, css]) => css);
const given = blocks.join("\n");
const without = given.replace(/^dialog:modal::backdrop \{.*?^\}\n\n@media print \{.*?^\}\n/ms, "");
const veil = /dialog:modal::backdrop \{.*?\}/s.test(given);

const partOf = (choice) => `<div ${choice} style="position:absolute;left:560px;top:340px;padding:10px 14px;display:flex;gap:14px;align-items:center;background:var(--color-surface-page);color:var(--color-text-primary)"><span class="type-body" id="partwords">A section</span><input class="field type-body" style="inline-size:120px" id="partfield" value="Inter" aria-label="Find"></div>`;
const page = (attributes, section, ruled, kind) => `<!doctype html><html lang="en" ${attributes}><meta charset="utf-8">
${link("fonts/fonts.css")}${link("tokens/generated/armorer.css")}<style>.highlight { background-color: var(--color-surface-highlight); color: var(--color-text-inverse); }
${ruled ? given : without}
body { margin: 0; padding: 24px 32px; }
.row { display: flex; gap: 14px; align-items: center; margin-block: 14px; }
.button, .field { padding: 9px 13px; }
.field { inline-size: 170px; }
table { border-collapse: collapse; inline-size: 520px; }
th, td { padding: 8px 10px; text-align: start; border-block-end: var(--edge-rest) solid var(--color-border-structure); }
.chosen { background-color: var(--color-surface-raised); }
hr { border: 0; border-top: var(--edge-rest) solid var(--color-border-structure); }
dialog { box-sizing: border-box; inline-size: 330px; margin: 120px 24px auto auto; padding: 28px; border: var(--edge-attention) solid var(--color-border-layer-front); outline: none; background-color: var(--color-surface-page); color: var(--color-text-primary); }
dialog p { margin: 0; }
dialog h2 { outline: none; }</style>
<h1 class="type-title" style="margin:0">24 files</h1>
<p class="type-body"><span id="words">Four families, by the size of a file.</span></p><hr>
<div class="row"><button class="button filled type-label" id="filled">Use for titles</button><input class="field type-body" id="field" value="Inter" aria-label="Find"><input class="field type-body" placeholder="Any weight" aria-label="Weight"></div>
<p class="type-body"><span class="highlight" id="highlight">Highlighted words</span> beside others, <span style="color:var(--color-text-secondary)">and what explains them</span></p>
<table><tr class="type-label"><th>Face<th>Weights<th>KB</tr><tr class="type-data"><td>Literata<td>200–900<td>386.9</tr><tr class="type-data chosen"><td>Inter<td>100–900<td>344.0</tr><tr class="type-data"><td>JetBrains Mono<td>100–800<td>296.0</tr></table>
<div class="row"><button class="button type-label">Compare</button><button class="button type-label" disabled>Remove</button><span class="type-label" style="color:var(--color-state-error)">One file does not match</span></div>
<section ${section}><dialog><h2 class="type-heading" style="margin:0" tabindex="-1" autofocus>Remove Inter?</h2><p class="type-body">23 files stay.</p><div class="row" style="margin-block-end:0"><button class="button type-label">Keep it</button></div></dialog></section>${kind?.startsWith("data-") ? partOf(kind) : ""}</html>`;

const cases = {
  light: ["data-theme=light", "", true, {}],
  dark: ["data-theme=dark", "", true, {}],
  brand: ["data-context=brand", "", true, {}],
  "light-no-rule": ["data-theme=light", "", false, {}],
  "dark-no-rule": ["data-theme=dark", "", false, {}],
  "brand-no-rule": ["data-context=brand", "", false, {}],
  "dark-section-in-light": ["data-theme=light", "data-theme=dark", true, {}],
  "light-section-in-dark": ["data-theme=dark", "data-theme=light", true, {}],
  "brand-section-in-light": ["data-theme=light", "data-context=brand", true, {}],
  "forced-light": ["", "", true, { "forced-colors": "active" }],
  "forced-dark": ["", "", true, { "forced-colors": "active", "prefers-color-scheme": "dark" }],
  "light-on-paper": ["data-theme=light", "", true, {}, "paper"],
  "dark-on-paper": ["data-theme=dark", "", true, {}, "paper"],
  "no-rule-on-paper": ["data-theme=light", "", false, {}, "paper"],
  "brand-on-paper": ["data-context=brand", "", true, {}, "paper"],
  "forced-light-on-paper": ["", "", true, { "forced-colors": "active" }, "paper"],
  "light-part-in-dark": ["data-theme=dark", "", true, {}, "data-theme=light"],
  "brand-part-in-light": ["data-theme=light", "", true, {}, "data-context=brand"],
  "dark-part-in-light": ["data-theme=light", "", true, {}, "data-theme=dark"],
  popover: ["data-theme=light", "", true, {}, "popover"],
  "imposed-light": ["data-theme=light", "", true, {}, "imposed"],
};

const start = async (flags) => {
  const child = spawn(chrome, ["--headless", "--no-sandbox", "--remote-debugging-port=0", `--user-data-dir=${mkdtempSync(join(profiles, "p"))}`, "--hide-scrollbars", "--allow-file-access-from-files", ...flags, "about:blank"], { stdio: ["ignore", "ignore", "pipe"] });
  const address = await new Promise((resolve) => {
    let said = "";
    child.stderr.on("data", (chunk) => {
      said += chunk;
      const found = said.match(/ws:\S+/);
      if (found) resolve(found[0]);
    });
  });
  const socket = new WebSocket(address);
  await new Promise((resolve) => { socket.onopen = resolve; });
  const waiting = new Map();
  let last = 0;
  socket.onmessage = ({ data }) => {
    const message = JSON.parse(data);
    waiting.get(message.id)?.(message);
  };
  const send = (method, params = {}, sessionId) => new Promise((resolve, reject) => {
    waiting.set(++last, (message) => (message.error ? reject(new Error(`${method}: ${message.error.message}`)) : resolve(message.result)));
    socket.send(JSON.stringify({ id: last, method, params, sessionId }));
  });
  const { targetId } = await send("Target.createTarget", { url: "about:blank" });
  const { sessionId } = await send("Target.attachToTarget", { targetId, flatten: true });
  const ask = (method, params) => send(method, params, sessionId);
  await ask("Emulation.setDeviceMetricsOverride", { width: 900, height: 560, deviceScaleFactor: 1, mobile: false });
  return { ask, child };
};

const run = async (names, flags) => {
  const { ask, child } = await start(flags);
  for (const name of names) {
    const [attributes, section, ruled, media, kind] = cases[name];
    const file = join(out, `${name}.html`);
    writeFileSync(file, page(attributes, section, ruled, kind));
    await ask("Emulation.setEmulatedMedia", { features: ["prefers-color-scheme", "forced-colors"].map((feature) => ({ name: feature, value: media[feature] ?? (feature === "forced-colors" ? "none" : "light") })) });
    await ask("Page.navigate", { url: `file://${file}` });
    const evaluate = async (expression) => (await ask("Runtime.evaluate", { expression, awaitPromise: true, returnByValue: true })).result.value;
    for (let tries = 0; tries < 80 && !(await evaluate("location.protocol === 'file:' && document.readyState === 'complete'")); tries++) await new Promise((resolve) => setTimeout(resolve, 25));
    await evaluate("document.fonts.ready.then(() => 1)");
    const picture = async (suffix) => writeFileSync(join(out, `${name}${suffix}.png`), Buffer.from((await ask("Page.captureScreenshot", { format: "png" })).data, "base64"));
    if (kind !== "paper" && kind !== "popover" && ruled) await picture("-before");
    const color = await evaluate(kind === "popover" ? "const shown = document.querySelector('dialog'); shown.popover = 'auto'; shown.showPopover(); new Promise(requestAnimationFrame).then(() => getComputedStyle(shown, '::backdrop').backgroundColor)" : "document.querySelector('dialog').showModal(); new Promise(requestAnimationFrame).then(() => getComputedStyle(document.querySelector('dialog'), '::backdrop').backgroundColor)");
    const boxes = await evaluate("JSON.stringify(Object.fromEntries(['words','field','filled','highlight','partwords','partfield'].filter((id) => document.getElementById(id)).map((id) => [id, document.getElementById(id).getBoundingClientRect()])))");
    writeFileSync(join(out, `${name}.json`), boxes);
    if (kind === "paper") {
      for (const [suffix, printBackground] of [["", false], ["-with-grounds", true]]) writeFileSync(join(out, `${name}${suffix}.pdf`), Buffer.from((await ask("Page.printToPDF", { printBackground, preferCSSPageSize: true })).data, "base64"));
    } else await picture("");
    console.log(`${name} | ${color}`);
  }
  child.kill();
};
if (!veil) console.log("docs/web.md has no rule for a dialog");
for (const name of Object.keys(cases)) if (only && !only.split(",").includes(name)) delete cases[name];
const imposed = Object.keys(cases).filter((name) => cases[name][4] === "imposed");
await Promise.all([run(Object.keys(cases).filter((name) => !imposed.includes(name)), []), run(imposed, ["--blink-settings=forceDarkModeEnabled=true"])]);
