// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

import path from "node:path";

const [, , source, only = ""] = process.argv;
const { browser } = await import(path.resolve(source, "shoot.mjs"));
const LAYERS = [
  "dialog",
  "menu",
  "long",
  "pane",
  "add",
];
const WINDOWS = [
  [
    320,
    256,
  ],
  [
    320,
    480,
  ],
  [
    320,
    844,
  ],
  [
    390,
    667,
  ],
  [
    390,
    844,
  ],
  [
    844,
    390,
  ],
  [
    768,
    1024,
  ],
  [
    1440,
    900,
  ],
];
const CODES = {
  ArrowDown: 40,
  End: 35,
  PageDown: 34,
  Tab: 9,
};
const faults = [];
const seen = [];
const byPage = [];
const TOOLS = `(() => {
  const root = () => {
    const form = document.querySelector(".detail");
    return [document.querySelector(".dialog"), document.querySelector(".menu"), form].find((one) => one && !one.hidden && one.checkVisibility());
  };
  const lines = (within) => {
    const found = [];
    const walk = document.createTreeWalker(within, NodeFilter.SHOW_TEXT);
    while (walk.nextNode()) {
      const node = walk.currentNode;
      if (!node.data.trim() || !node.parentElement.checkVisibility()) continue;
      const range = document.createRange();
      range.selectNodeContents(node);
      const size = parseFloat(getComputedStyle(node.parentElement).fontSize);
      [...range.getClientRects()].filter((box) => box.width > 1).forEach((box, at) => {
        const middle = (box.top + box.bottom) / 2;
        found.push({ at, bottom: middle + 0.36 * size, node, top: middle - 0.36 * size });
      });
    }
    return found;
  };
  const limits = (element) => {
    let [top, bottom] = [0, innerHeight];
    for (let one = element; one && one !== document.documentElement; one = one.parentElement)
      if (getComputedStyle(one).overflowY !== "visible") {
        const box = one.getBoundingClientRect();
        top = Math.max(top, box.top + one.clientTop);
        bottom = Math.min(bottom, box.top + one.clientTop + one.clientHeight);
      }
    return [top, bottom];
  };
  const read = new Map();
  const name = ({ node, at }) => node.data.trim().slice(0, 24) + " #" + at;
  return {
    look() {
      for (const line of lines(root())) {
        const [top, bottom] = limits(line.node.parentElement);
        if (line.top >= top - 1 && line.bottom <= bottom + 1) read.set(name(line), true);
        else if (!read.has(name(line))) read.set(name(line), false);
      }
    },
    forget() { read.clear(); },
    cuts: () => [root(), ...root().querySelectorAll("*")].some((one) => getComputedStyle(one).overflowY !== "visible" && !one.closest("input, select, svg")),
    unread: () => [...read].filter(([, was]) => !was).map(([line]) => line),
    whole() {
      const layer = root();
      const wrong = [];
      for (const area of [layer, ...layer.querySelectorAll("*")]) {
        if (getComputedStyle(area).overflowY === "visible" || area.scrollHeight - area.clientHeight <= 1 || area.matches("input, select")) continue;
        const edge = limits(area)[1];
        const all = lines(area);
        const under = all.filter((line) => line.bottom > edge + 1);
        if (!under.length) continue;
        const cut = under.some((line) => { const share = (edge - line.top) / (line.bottom - line.top); return share > 0.15 && share < 0.85; });
        const box = [...area.querySelectorAll("button")].some((one) => { const b = one.getBoundingClientRect(); return b.top < edge - 2 && b.bottom > edge + 2; }) && !area.matches("ul");
        const says = /\\d+ (entries|more)/.test(layer.innerText);
        if (!cut && !box && !says) wrong.push(under.length + " of " + all.length + " lines hidden under a clean edge in " + (area.className || area.tagName.toLowerCase()));
      }
      return wrong;
    },
  };
})()`;
const pause = (ms) => new Promise((done) => setTimeout(done, ms));
for (const text of [
  16,
  32,
]) {
  const engine = await browser({
    port: 9801 + Math.floor(Math.random() * 180),
    text,
  });
  const queue = LAYERS.flatMap((kind) =>
    WINDOWS.map(([width, height]) => async () => {
      const name = `${kind}-${width}x${height}${text === 32 ? "-text200" : ""}`;
      if (only && !only.split("|").some((part) => name.includes(part))) return;
      const tab = await engine.page({
        height,
        width,
      });
      const press = async (key) => {
        for (const type of [
          "rawKeyDown",
          "keyUp",
        ])
          await tab.send("Input.dispatchKeyEvent", {
            code: key,
            key,
            type,
            windowsVirtualKeyCode: CODES[key],
          });
        await pause(40);
        await tab.evaluate("layer.look()");
      };
      await tab.open(
        `file://${path.resolve(source, "screen.html")}?page=files&rules=after&open=${kind === "long" ? "menu&long=1" : kind}`,
      );
      while (
        !(await tab.evaluate(
          "document.documentElement.dataset.ready === 'yes'",
        ))
      )
        await pause(20);
      await tab.evaluate(
        `document.head.append(Object.assign(document.createElement("style"), { textContent: "* { scroll-behavior: auto !important; }" })); globalThis.layer = ${TOOLS}; 0`,
      );
      for (const wrong of await tab.evaluate("layer.whole()"))
        faults.push(`looks-whole ${name}: ${wrong}`);
      if (kind === "menu" || kind === "long") {
        await tab.evaluate("layer.look()");
        const steps = await tab.evaluate(
          "document.querySelectorAll('.menu .entry').length",
        );
        for (let step = 0; step < steps; step += 1) await press("ArrowDown");
      } else if (await tab.evaluate("layer.cuts()")) {
        await press("Tab");
        await tab.evaluate("layer.forget(); layer.look()");
        const stops = kind === "dialog" ? 4 : 9;
        for (let stop = 0; stop < stops; stop += 1) {
          for (let step = 0; step < 14; step += 1) await press("ArrowDown");
          await press("Tab");
          if (
            !(await tab.evaluate(
              "(() => { const layer = document.querySelector('.dialog:not([hidden])') ?? document.querySelector('.detail'); return layer.contains(document.activeElement); })()",
            ))
          )
            break;
        }
      } else byPage.push(name);
      const unread = await tab.evaluate("layer.unread()");
      if (unread.length)
        faults.push(
          `unread-by-keys ${name}: ${unread.length} lines, as "${unread[0]}"`,
        );
      seen.push(name);
      await tab.close();
    }),
  );
  await Promise.all(
    Array.from(
      {
        length: 6,
      },
      async () => {
        while (queue.length) await queue.shift()();
      },
    ),
  );
  await engine.close();
}
if (!seen.length)
  throw new Error(`no view is named by "${only}": nothing was checked`);
console.log(`${seen.length} views, ${faults.length} faults`);
console.log(
  `${byPage.length} views whose layer the page itself scrolls, so nothing of it is cut`,
);
console.log(faults.sort().join("\n"));
if (faults.length) process.exitCode = 1;
