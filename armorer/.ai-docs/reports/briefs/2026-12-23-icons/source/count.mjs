// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { spawn } from "node:child_process";
import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { homedir } from "node:os";
import { join } from "node:path";

const [out, port, ...pages] = process.argv.slice(2);
const profile = mkdtempSync(join(homedir(), "snap/chromium/common/count."));
const browser = spawn(
  "chromium",
  [
    "--headless=new",
    `--user-data-dir=${profile}`,
    `--remote-debugging-port=${port}`,
    "--disable-gpu",
    "--hide-scrollbars",
    "--window-size=1440,900",
    "about:blank",
  ],
  {
    stdio: "ignore",
  },
);
const wait = (ms) => new Promise((done) => setTimeout(done, ms));

function count() {
  const seen = (e) => {
    const r = e.getBoundingClientRect();
    const s = getComputedStyle(e);
    return (
      r.width > 1 &&
      r.height > 1 &&
      s.visibility !== "hidden" &&
      s.opacity !== "0" &&
      r.right > 0 &&
      r.left < innerWidth
    );
  };
  const small = (e) => {
    const r = e.getBoundingClientRect();
    return r.width >= 8 && r.width <= 40 && r.height >= 8 && r.height <= 40;
  };
  const graphic = (e) => {
    if (!seen(e) || !small(e)) return false;
    if (e.matches("svg,img")) return !e.closest("svg svg");
    const s = getComputedStyle(e);
    if (s.maskImage !== "none" || s.webkitMaskImage !== "none") return true;
    if (e.textContent.trim() === "" && s.backgroundImage.includes("url("))
      return true;
    return /icon|symbols|awesome/i.test(s.fontFamily);
  };
  const words = (e) => {
    let text = "";
    const walk = document.createTreeWalker(e, NodeFilter.SHOW_TEXT);
    while (walk.nextNode()) {
      const p = walk.currentNode.parentElement;
      if (p.closest("svg,style,script")) continue;
      const range = document.createRange();
      range.selectNodeContents(walk.currentNode);
      const r = range.getBoundingClientRect();
      const s = getComputedStyle(p);
      if (/icon|symbols|awesome/i.test(s.fontFamily)) continue;
      let shown = r.width > 2 && r.height > 2;
      for (let a = p; shown && a; a = a === e ? null : a.parentElement) {
        const b = a.getBoundingClientRect();
        const c = getComputedStyle(a);
        if (
          c.visibility === "hidden" ||
          c.opacity === "0" ||
          (c.display !== "contents" &&
            c.display !== "inline" &&
            (b.width <= 2 || b.height <= 2)) ||
          /rect\(0|rect\(1px|inset\(50%|inset\(100%/.test(c.clip + c.clipPath)
        )
          shown = false;
      }
      if (shown) text += walk.currentNode.textContent;
    }
    return text.trim();
  };
  const controls = [
    ...document.querySelectorAll(
      "a[href],button,summary,[role=button],[role=tab],[role=menuitem]",
    ),
  ].filter((e) => seen(e) && !e.parentElement.closest("a[href],button"));
  const all = controls.map((e) => ({
    icons: [
      e,
      ...e.querySelectorAll("*"),
    ].filter(graphic).length,
    name: (
      e.getAttribute("aria-label") ||
      e.title ||
      e.textContent.trim() ||
      ""
    ).slice(0, 40),
    text: words(e),
    top: e.getBoundingClientRect().top + scrollY,
  }));
  const first = all.filter((c) => c.top < 900);
  const sum = (list) => ({
    alone: list.filter((c) => c.icons && !c.text).length,
    controls: list.length,
    icon: list.filter((c) => c.icons).length,
    words: list.filter((c) => !c.icons && c.text).length,
  });
  return {
    alone: [
      ...new Set(first.filter((c) => c.icons && !c.text).map((c) => c.name)),
    ].slice(0, 25),
    first: sum(first),
    page: sum(all),
    title: document.title,
  };
}

async function measure(name, url) {
  const made = await fetch(
    `http://127.0.0.1:${port}/json/new?${encodeURIComponent("about:blank")}`,
    {
      method: "PUT",
    },
  ).then((r) => r.json());
  const socket = new WebSocket(made.webSocketDebuggerUrl);
  await new Promise((done) => {
    socket.onopen = done;
  });
  let id = 0;
  const open = new Map();
  socket.onmessage = (m) => {
    const d = JSON.parse(m.data);
    if (d.id) open.get(d.id)?.(d.result ?? d.error);
  };
  const call = (method, params = {}) =>
    new Promise((done) => {
      id += 1;
      open.set(id, done);
      socket.send(
        JSON.stringify({
          id,
          method,
          params,
        }),
      );
    });
  await call("Emulation.setDeviceMetricsOverride", {
    deviceScaleFactor: 1,
    height: 900,
    mobile: false,
    width: 1440,
  });
  await call("Page.enable");
  await call("Page.navigate", {
    url,
  });
  await wait(9000);
  await call("Runtime.evaluate", {
    expression: `document.querySelectorAll("dialog,.cc-banner,[class*=cookie i],[id*=cookie i],[class*=consent i]").forEach((e) => e.remove()); document.documentElement.style.overflow = document.body.style.overflow = "auto"`,
  });
  await wait(1500);
  const read = await call("Runtime.evaluate", {
    expression: `(${count})()`,
    returnByValue: true,
  });
  const shot = await call("Page.captureScreenshot", {
    format: "png",
  });
  writeFileSync(join(out, `${name}.png`), Buffer.from(shot.data, "base64"));
  socket.close();
  return {
    name,
    url,
    ...read.result?.value,
  };
}

try {
  for (let i = 0; i < 60; i += 1) {
    try {
      await fetch(`http://127.0.0.1:${port}/json/version`);
      break;
    } catch {
      await wait(250);
    }
  }
  const jobs = pages.map((p) => {
    const at = p.indexOf("=");
    return measure(p.slice(0, at), p.slice(at + 1)).catch((e) => ({
      error: String(e),
      name: p.slice(0, at),
    }));
  });
  const rows = await Promise.all(jobs);
  writeFileSync(
    join(out, `count-${port}.json`),
    JSON.stringify(rows, null, "\t"),
  );
  for (const r of rows)
    console.log(
      r.name,
      JSON.stringify(r.first),
      JSON.stringify(r.page),
      (r.alone ?? []).join(" | ").slice(0, 330) || r.error,
    );
} finally {
  browser.kill();
  await wait(500);
  rmSync(profile, {
    force: true,
    recursive: true,
  });
}
