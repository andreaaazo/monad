// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

import fs from "node:fs";
import path from "node:path";

const [, , source = ".", only = "", fault = ""] = process.argv;
const plant = fault ? fs.readFileSync(fault, "utf8") : "";
const { browser } = await import(path.resolve(source, "shoot.mjs"));
const LAYERS = [
  "dialog",
  "menu",
  "long",
  "pane",
  "add",
  "swap",
  "choice",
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
    return [document.querySelector(".menu"), document.querySelector(".dialog"), form].find((one) => one && !one.hidden && one.checkVisibility());
  };
  const areaOf = (element) => { let one = element; while (one && getComputedStyle(one).overflowY === "visible") one = one.parentElement; return one; };
  const lines = (within) => {
    const found = [];
    const walk = document.createTreeWalker(within, NodeFilter.SHOW_TEXT);
    while (walk.nextNode()) {
      const node = walk.currentNode;
      if (!node.data.trim() || !node.parentElement.checkVisibility({ visibilityProperty: true })) continue;
      const range = document.createRange();
      range.selectNodeContents(node);
      const size = parseFloat(getComputedStyle(node.parentElement).fontSize);
      [...range.getClientRects()].filter((box) => box.width > 1).forEach((box, at) => {
        const middle = (box.top + box.bottom) / 2;
        found.push({ at, area: areaOf(node.parentElement), bottom: middle + 0.36 * size, node, top: middle - 0.36 * size });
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
        const all = lines(area).filter((line) => line.area === area);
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
        `document.head.append(Object.assign(document.createElement("style"), { textContent: ${JSON.stringify(`* { scroll-behavior: auto !important; } ${fault.endsWith(".js") ? "" : plant}`)} })); globalThis.layer = ${TOOLS}; ${fault.endsWith(".js") ? plant : ""}; 0`,
      );
      const whole = async (at) => {
        for (const wrong of await tab.evaluate("layer.whole()"))
          faults.push(`looks-whole ${name}, ${at}: ${wrong}`);
      };
      await whole("open");
      if (kind === "menu" || kind === "long" || kind === "choice") {
        await tab.evaluate("layer.look()");
        const steps = await tab.evaluate(
          "document.querySelectorAll('.menu .entry').length",
        );
        for (let step = 1; step <= steps; step += 1) {
          await press("ArrowDown");
          await whole(`${step} down`);
        }
      } else if (await tab.evaluate("layer.cuts()")) {
        await press("Tab");
        await tab.evaluate("layer.forget(); layer.look()");
        const stops = kind === "dialog" || kind === "swap" ? 5 : 9;
        for (let stop = 0; stop < stops; stop += 1) {
          for (let step = 0, at = ""; step < 60; step += 1) {
            await press("ArrowDown");
            const now = await tab.evaluate(
              "JSON.stringify([...document.querySelectorAll('.dialog, .dialog *, .detail')].map((one) => one.scrollTop).concat(scrollY))",
            );
            if (now === at) break;
            at = now;
          }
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
console.log(
  "not looked at: the edge of a text once it has been scrolled, a layer opened by the pointer, a touch that scrolls, the words of a layer other than these seven, dark and forced colours, a text between 100% and 200%",
);
console.log(faults.sort().join("\n"));
if (faults.length) process.exitCode = 1;
