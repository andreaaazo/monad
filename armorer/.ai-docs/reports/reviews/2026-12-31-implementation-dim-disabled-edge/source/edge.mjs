// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Usage: node edge.mjs <chrome-headless-shell> <the folder armorer before> <the one after> <a new folder> <scale>
// Draws a button, a field and a chosen mark, live and then disabled, by the rules of docs/web.md, before and
// after: in light, dark and Brand on the page and on a raised ground, in forced colours, and on paper.
// The mark has no rule yet: it is drawn here from the tokens, as the sheets of the states drew it.

import { spawn } from "node:child_process";
import { mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";

const [chrome, before, after, out, scale] = process.argv.slice(2);
const isAfter = (armorer) => readFileSync(`${armorer}/tokens/generated/armorer.css`, "utf8").includes("--color-border-control-disabled");
const tick = '<svg viewBox="0 0 24 24"><path d="M5 12.5 10 17.5 19 7" fill="none" stroke="currentColor" stroke-width="2.5"/></svg>';
const controls = `<button class="button">Export</button><button class="button" disabled>Export</button><input class="field" value="Barlow" size="6" aria-label="Face"><input class="field" value="Barlow" size="6" disabled aria-label="Face"><span class="mark">${tick}</span><span class="mark off">${tick}</span>`;
const page = (armorer, said, views) => `<!doctype html><html lang="en"><meta charset="utf-8">
<link rel="stylesheet" href="file://${armorer}/fonts/fonts.css"><link rel="stylesheet" href="file://${armorer}/tokens/generated/armorer.css">
<style>${[...readFileSync(`${armorer}/docs/web.md`, "utf8").matchAll(/```css\n(.*?)```/gs)].slice(0, 2).map(([, css]) => css).join("\n")}
@page { margin: 0; size: 1430px 64px; }
body { margin: 0; font: 500 18px/28px Inter; }
section { display: flex; align-items: center; padding: 0 16px; }
p { flex: none; margin: 0; width: 170px; }
section > div { display: flex; align-items: center; gap: 14px; padding: 10px 14px; }
.plate { background: var(--color-surface-raised); }
.button, .field { font: inherit; padding: 7px 13px; margin: 0; }
.mark { box-sizing: border-box; display: grid; width: var(--mark-choice, 24px); height: var(--mark-choice, 24px); border: var(--edge-rest) solid var(--color-border-control); color: var(--color-text-primary); }
.off { border: var(--edge-rest) var(--edge-disabled) var(--color-border-control${isAfter(armorer) ? "-disabled" : ""}); color: var(--color-text-disabled); }
@media screen and (forced-colors: active) { .mark { forced-color-adjust: none; border-color: ButtonBorder; color: CanvasText; } .off { border-color: GrayText; color: GrayText; } }</style>
${views.map(([attributes, name]) => `<section ${attributes}><p>${name}, ${said}</p><div>${controls}</div><div class="plate">${controls}</div></section>`).join("")}</html>`;

const child = spawn(chrome, ["--headless", "--no-sandbox", "--remote-debugging-port=0", `--user-data-dir=${mkdtempSync(join(out, "p"))}`, "--hide-scrollbars", "--allow-file-access-from-files", "about:blank"], { stdio: ["ignore", "ignore", "pipe"] });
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

const themes = [["data-theme=light", "light"], ["data-theme=dark", "dark"], ["data-context=brand", "Brand"]];
for (const [name, views, features, tall] of [
  ["themes", themes, {}, 64 * 3],
  ["forced-light", [["", "forced"]], { "forced-colors": "active" }, 64],
  ["forced-dark", [["", "forced"]], { "forced-colors": "active", "prefers-color-scheme": "dark" }, 64],
  ["paper", [["data-theme=light", "paper"]], {}, 0],
]) {
  for (const [said, armorer] of [["before", before], ["after", after]]) {
    const file = join(out, `${name}-${said}.html`);
    writeFileSync(file, page(armorer, said, views));
    await ask("Emulation.setDeviceMetricsOverride", { width: 1430, height: tall || 64, deviceScaleFactor: Number(scale), mobile: false });
    await ask("Emulation.setEmulatedMedia", { features: ["prefers-color-scheme", "forced-colors"].map((feature) => ({ name: feature, value: features[feature] ?? (feature === "forced-colors" ? "none" : "light") })) });
    await ask("Page.navigate", { url: `file://${file}` });
    const evaluate = async (expression) => (await ask("Runtime.evaluate", { expression, awaitPromise: true, returnByValue: true })).result.value;
    for (let tries = 0; tries < 80 && !(await evaluate(`location.pathname.endsWith(${JSON.stringify(`${name}-${said}.html`)}) && document.readyState === 'complete'`)); tries++) await new Promise((resolve) => setTimeout(resolve, 25));
    await evaluate("document.fonts.ready.then(() => 1)");
    if (tall) writeFileSync(join(out, `${name}-${said}.png`), Buffer.from((await ask("Page.captureScreenshot", { format: "png" })).data, "base64"));
    else writeFileSync(join(out, `${name}-${said}.pdf`), Buffer.from((await ask("Page.printToPDF", { printBackground: false, preferCSSPageSize: true })).data, "base64"));
  }
}
child.kill();
