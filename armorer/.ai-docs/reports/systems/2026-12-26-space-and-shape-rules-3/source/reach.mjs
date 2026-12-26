// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

import fs from "node:fs";
import path from "node:path";
import { settle } from "./force.mjs";
import { browser, sleep } from "./shoot.mjs";

const [, , folder = ".", only = "", fault = ""] = process.argv;
const drawings = path.resolve(import.meta.dirname, folder, "screen.html");
const plant = fault ? fs.readFileSync(fault, "utf8") : "";
const LAYERS = [
  "menu",
  "long",
  "dialog",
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
    844,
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
const TEXTS = [
  16,
  32,
];
const NO_ROOM = new Set([
  "dialog-320x256-text200",
  "swap-320x256-text200",
]);
const KEYS = {
  ArrowDown: 40,
  ArrowUp: 38,
  Enter: 13,
  Escape: 27,
  Tab: 9,
};
const faults = [];
const facts = [];
const opened = new Set();
const asked = [];

const TOOLS = `(() => {
  const shown = (e) => Boolean(e) && e.checkVisibility({ checkVisibilityCSS: true, checkOpacity: true }) && e.getBoundingClientRect().width > 0;
  const holder = (e) => (e.matches("input, select") ? e.closest("label.mark, .field") ?? e : e);
  const inside = (r) => r.left >= -0.5 && r.top >= -0.5 && r.right <= innerWidth + 0.5 && r.bottom <= innerHeight + 0.5;
  const plain = (e) => (e.textContent.trim() || e.ariaLabel || e.value || e.className).trim().replace(/\\s+/g, " ").slice(0, 28);
  const met = (e) => {
    const r = holder(e).getBoundingClientRect();
    const spots = [[0.5, 0.5], [0, 0], [1, 0], [0, 1], [1, 1]].map(([x, y]) => [r.left + 4 + (r.width - 8) * x, r.top + 4 + (r.height - 8) * y]);
    const covered = spots.filter(([x, y]) => { const hit = document.elementFromPoint(x, y); return !(hit && (holder(e).contains(hit) || hit.contains(e))); }).length;
    return { box: [r.left, r.top, r.right, r.bottom].map(Math.round), covered, inside: inside(r), name: plain(e) };
  };
  const query = { add: ".detail", choice: ".menu", dialog: ".dialog", swap: ".dialog", long: ".menu", menu: ".menu", pane: ".detail" };
  const opener = { add: ".add", choice: ".dialog [aria-haspopup]", swap: ".detail .danger", titles: "[data-file^='Barlow-Medium.'] .go", dialog: ".detail .danger", long: ".row:nth-child(4) [aria-haspopup]", menu: ".row:nth-child(4) [aria-haspopup]", pane: ".row:nth-child(4) .go" };
  return {
    controls: (kind) => [...document.querySelectorAll(query[kind] + " :is(button, input, select, a, textarea)")].filter((e) => shown(e) && !e.disabled && !(e.type === "radio" && !e.checked)).map(plain),
    focused: () => met(document.activeElement),
    focus: (kind) => { const e = document.querySelector(opener[kind]); if (!shown(e)) return false; e.focus(); return document.activeElement === e; },
    has: (kind) => shown(document.querySelector(query[kind])) && (query[kind] !== ".detail" || document.querySelector(".detail").contains(document.activeElement)),
    kept: (kind) => document.querySelector(query[kind]).contains(document.activeElement),
    layer: (kind) => {
      const e = document.querySelector(query[kind]);
      const r = e.getBoundingClientRect();
      const out = kind === "dialog" || kind === "swap" ? 12 : kind === "pane" || kind === "add" ? 0 : 2;
      const wide = [e, ...e.querySelectorAll("*")].filter((x) => shown(x) && !["visible", "clip"].includes(getComputedStyle(x).overflowX) && x.scrollWidth > x.clientWidth + 1 && !x.matches("input, select")).length;
      const answers = kind === "dialog" || kind === "swap" ? [...e.querySelectorAll(".actions button")].map(met).filter((b) => !b.inside || b.covered).map((b) => b.name) : [];
      const title = e.querySelector("h2");
      const list = document.querySelector(".list");
      return { answers, box: [r.left - out, r.top - out, r.right + out, r.bottom + out].map((v) => Math.round(v * 10) / 10), list: shown(list) && list.getBoundingClientRect(), side: r.left, title: title ? met(title) : null, wide };
    },
    on: () => (document.activeElement.matches("h1, h2") ? "title" : document.activeElement.matches(".entry") && document.activeElement === (document.querySelector(".menu .entry[aria-checked=true]") ?? [...document.querySelectorAll(".entry")].find(shown)) ? "first entry" : plain(document.activeElement)),
    opener: (kind) => document.activeElement === document.querySelector(opener[kind]) || (kind === "dialog" && document.activeElement === document.querySelector(".detail .danger")),
    scroll: () => scrollY,
    shown,
  };
})()`;

const isMenu = (kind) =>
  [
    "menu",
    "long",
    "choice",
  ].includes(kind);
const press = async (tab, key, shift = false) => {
  for (const type of [
    "keyDown",
    "keyUp",
  ])
    await tab.send("Input.dispatchKeyEvent", {
      code: key,
      key,
      modifiers: shift ? 8 : 0,
      type,
      windowsVirtualKeyCode: KEYS[key],
      ...(key === "Enter" && type === "keyDown"
        ? {
            text: "\r",
          }
        : {}),
    });
  await settle(tab);
};
const load = async (engine, width, height, address, theme) => {
  const tab = await engine.page({
    height,
    theme,
    width,
  });
  await tab.open(`file://${drawings}?page=files&rules=after&${address}`);
  for (
    let turn = 0;
    turn < 150 &&
    !(await tab.evaluate("document.documentElement.dataset.ready === 'yes'"));
    turn += 1
  )
    await sleep(30);
  if (fault.endsWith(".js")) await tab.evaluate(plant);
  else if (plant)
    await tab.evaluate(
      `document.head.append(Object.assign(document.createElement("style"), { textContent: ${JSON.stringify(plant)} }))`,
    );
  await tab.evaluate(`globalThis.reach = ${TOOLS}; true`);
  await settle(tab);
  return tab;
};
const toSwap = async (tab, kind) => {
  await tab.evaluate("reach.focus('titles')");
  await press(tab, "Enter");
  if (kind === "swap") return;
  await tab.evaluate("reach.focus('swap')");
  await press(tab, "Enter");
};
const look = async (engine, { kind, width, height, text }) => {
  const name = `${kind}-${width}x${height}${text === 32 ? "-text200" : ""}`;
  const say = (what, more) => faults.push(`${what} ${name}: ${more}`);
  const long = kind === "long" ? "long=1" : "";
  let tab = await load(engine, width, height, long);
  if (kind === "dialog" && !(await tab.evaluate("reach.focus('dialog')"))) {
    await tab.evaluate("reach.focus('pane')");
    await press(tab, "Enter");
  }
  if (kind === "swap" || kind === "choice") await toSwap(tab, kind);
  const found = await tab.evaluate(`reach.focus('${kind}')`);
  if (!found) say("no-opener", "what opens it is not on the page");
  const before = await tab.evaluate("reach.scroll()");
  if (found) await press(tab, "Enter");
  const byKeys = found && (await tab.evaluate(`reach.has('${kind}')`));
  if (!byKeys) {
    say("not-by-keyboard", "Enter on what opens it opens nothing");
    await tab.close();
    tab = await load(
      engine,
      width,
      height,
      `${long}&open=${
        {
          long: "menu",
        }[kind] ?? kind
      }`,
    );
    if (
      !(await tab.evaluate(
        `Boolean(document.querySelector('${
          {
            add: ".detail",
            dialog: ".dialog",
            pane: ".detail",
            swap: ".dialog",
          }[kind] ?? ".menu"
        }')?.checkVisibility())`,
      ))
    ) {
      await tab.close();
      return;
    }
  }
  opened.add(name);
  const it = await tab.evaluate(`reach.layer('${kind}')`);
  const [left, top, right, bottom] = it.box;
  if (left < -0.5 || right > width + 0.5)
    say("layer-out-sideways", `from ${left} to ${right} in ${width}`);
  const pane = kind === "pane" || kind === "add";
  if (!pane && (top < -0.5 || bottom > height + 0.5))
    say("layer-out-up-or-down", `from ${top} to ${bottom} in ${height}`);
  if (it.wide) say("scrolls-sideways", `${it.wide} parts of it`);
  if (it.answers.length && !NO_ROOM.has(name))
    say("answers-out-of-sight", it.answers.join(", "));
  if (pane && it.list && Math.abs(it.side - it.list.left) < 1)
    say("pane-far-away", `it stands under the list, at ${top} px`);
  if (pane && byKeys && (!it.title.inside || it.title.covered))
    say("title-out-of-sight", JSON.stringify(it.title.box));
  if (byKeys) {
    const first = await tab.evaluate("reach.on()");
    const wanted = isMenu(kind) ? "first entry" : "title";
    if (first !== wanted) say("first-focus", `${first}, not the ${wanted}`);
  }
  const all = await tab.evaluate(`reach.controls('${kind}')`);
  const met = new Map();
  let away = 0;
  for (let step = 0; step < all.length + (pane ? 1 : 2); step += 1) {
    await press(
      tab,
      isMenu(kind) ? "ArrowDown" : "Tab",
      pane && !it.list && step === 0,
    );
    if (!(await tab.evaluate(`reach.kept('${kind}')`))) {
      away += 1;
      continue;
    }
    const at = await tab.evaluate("reach.focused()");
    met.set(at.name, at);
    if (!at.inside || at.covered > 0)
      say(
        "focus-out-of-sight",
        `${at.name} at ${at.box}${at.covered ? `, ${at.covered} of 5 points covered` : ""}`,
      );
  }
  if (away && !pane)
    say(
      "focus-leaves",
      `${away} of ${all.length + 2} steps go to the page behind`,
    );
  const missed = all.filter((one) => !met.has(one));
  if (missed.length) say("not-reached", missed.join(", "));
  if (byKeys) {
    if (!(await tab.evaluate(`reach.kept('${kind}')`)))
      await press(tab, "Tab", true);
    await press(tab, "Escape");
    const back = await tab.evaluate(`reach.opener('${kind}')`);
    const still = pane ? false : await tab.evaluate(`reach.has('${kind}')`);
    if (still) say("escape", "it stays open");
    else if (kind === "choice" && !(await tab.evaluate("reach.has('swap')")))
      say("escape", "it closes the dialog under it too");
    else if (!back)
      say("no-return", `the focus goes to ${await tab.evaluate("reach.on()")}`);
    else {
      const at = await tab.evaluate("reach.focused()");
      if (!at.inside || at.covered)
        say("return-out-of-sight", `${at.name} at ${at.box}`);
      const moved = Math.abs((await tab.evaluate("reach.scroll()")) - before);
      if (pane && moved > 1)
        say(
          "return-elsewhere",
          `the page is ${moved} px away from where it was`,
        );
    }
  }
  facts.push(
    `${name}: ${met.size} of ${all.length} commands reached${byKeys ? "" : ", opened by its address"}`,
  );
  await tab.close();
};
const ways = async (engine, [width, height], text) => {
  const name = `ways-${width}x${height}${text === 32 ? "-text200" : ""}`;
  asked.push(name);
  opened.add(name);
  const say = (what, more) => faults.push(`${what} ${name}: ${more}`);
  const tab = await load(engine, width, height, "");
  const menu = async () => {
    await tab.evaluate("reach.focus('menu')");
    await press(tab, "Enter");
  };
  await menu();
  await press(tab, "Tab");
  if (await tab.evaluate("reach.has('menu')"))
    say("tab-keeps-menu", "Tab leaves the menu open");
  if (await tab.evaluate("reach.opener('menu')"))
    say("tab-stays", "Tab does not go to what follows the button");
  await menu();
  await press(tab, "Enter");
  if (!(await tab.evaluate("reach.has('pane')")))
    say("entry-does-nothing", '"Open" in the menu shows no pane');
  await press(tab, "Escape");
  if (!(await tab.evaluate("reach.focus('add')")))
    say("no-way-back", "the list does not come back");
  await press(tab, "Enter");
  const typed = "https://example.org/fonts/typed.woff2";
  await tab.evaluate(
    `document.querySelector(".detail input:not([type=radio])").value = ${JSON.stringify(typed)}`,
  );
  await press(tab, "Escape");
  await tab.evaluate("reach.focus('add')");
  await press(tab, "Enter");
  const left = await tab.evaluate(
    'document.querySelector(".detail input:not([type=radio])")?.value',
  );
  if (left !== typed)
    say("typed-lost", `after Escape the field says ${left ?? "nothing"}`);
  await tab.close();
};
const removes = async (engine, [width, height], text) => {
  const name = `removes-${width}x${height}${text === 32 ? "-text200" : ""}`;
  asked.push(name);
  const say = (what, more) => faults.push(`${what} ${name}: ${more}`);
  const tab = await load(engine, width, height, "");
  const said = () =>
    tab.evaluate("document.querySelector('.claims .title').textContent");
  await toSwap(tab, "choice");
  await tab.evaluate("reach.focus('choice')");
  await press(tab, "Enter");
  await press(tab, "ArrowDown");
  const picked = await tab.evaluate("reach.on()");
  await press(tab, "Enter");
  const taken = await tab.evaluate("reach.on()");
  if (taken !== picked)
    say("choice-lost", `the field says ${taken}, not ${picked}`);
  await tab.evaluate("document.querySelector('.dialog .sure').focus()");
  const next = await tab.evaluate(
    "[...document.querySelectorAll('.act .row')].find((row, at, all) => all[at - 1]?.dataset.file.startsWith('Barlow-Medium.')).querySelector('.go').textContent.trim()",
  );
  await press(tab, "Enter");
  opened.add(name);
  if (await tab.evaluate("reach.has('swap')"))
    say("removes-nothing", "the dialog stays open");
  if ((await said()) !== "23 files")
    say("count-false", `the title says "${await said()}" after one is removed`);
  const at = await tab.evaluate("reach.focused()");
  if (at.name !== next)
    say("focus-lost", `it goes to ${at.name}, not to ${next}, the row after`);
  else if (!at.inside || at.covered)
    say("focus-out-of-sight", `${at.name} at ${at.box}`);
  await tab.close();
};
const alone = async (engine, [width, height], text) => {
  const name = `alone-${width}x${height}${text === 32 ? "-text200" : ""}`;
  asked.push(name);
  const say = (what, more) => faults.push(`${what} ${name}: ${more}`);
  const tab = await load(
    engine,
    width,
    height,
    "find=jetbrains%20mono%20italic",
  );
  const go = async (query) => {
    await tab.evaluate(
      `document.querySelector(${JSON.stringify(query)}).focus()`,
    );
    await press(tab, "Enter");
  };
  const now = () =>
    tab.evaluate(`(() => {
      const pane = document.querySelector(".detail");
      const rows = [...document.querySelectorAll(".row")].filter(reach.shown);
      return { current: rows.filter((row) => row.ariaCurrent === "true").map((row) => row.querySelector(".go").textContent.trim()), pane: reach.shown(pane) ? pane.querySelector("h2")?.textContent ?? "" : null, rows: rows.length, title: document.querySelector(".title").textContent.replace(/\\s/g, " ") };
    })()`);
  const after = await tab.evaluate(
    "(() => { const rows = [...document.querySelectorAll('.row')]; const at = rows.findIndex((row) => reach.shown(row)); return (rows[at + 1] ?? rows[at - 1]).querySelector('.go').textContent.trim(); })()",
  );
  if ((await now()).rows !== 1) say("not-alone", "the filter shows more rows");
  await go(".row:not([hidden]) .go");
  await go(".detail .danger");
  await go(".dialog .sure");
  opened.add(name);
  const gone = await now();
  if (gone.title !== "0 of 23 files" || gone.rows !== 0)
    say("count-false", `"${gone.title}" over ${gone.rows} rows`);
  if (gone.pane === "") say("pane-empty", "nothing is in the pane");
  else if (gone.pane !== null && gone.pane !== after)
    say("pane-elsewhere", `it shows ${gone.pane}, not ${after}`);
  const at = await tab.evaluate("reach.focused()");
  if (!at.inside || at.covered || !at.name.startsWith("0 of"))
    say("focus-lost", `it goes to ${at.name}`);
  await go(".every-file");
  const back = await now();
  if (back.title !== "23 files" || back.rows !== 23)
    say("count-false", `"${back.title}" over ${back.rows} rows`);
  if (back.pane === "")
    say("pane-empty", "nothing is in the pane with all the rows");
  if (back.pane !== null && back.current.join() !== back.pane)
    say(
      "current-false",
      `the row of ${back.current.join() || "nothing"} is current, not ${back.pane}`,
    );
  await tab.close();
};
const heads = async (engine, [width, height], text) => {
  const name = `list-${width}x${height}${text === 32 ? "-text200" : ""}`;
  asked.push(name);
  const tab = await load(engine, width, height, "");
  await tab.evaluate("document.querySelectorAll('.go')[20].focus()");
  let hidden = 0;
  let steps = 0;
  for (; steps < 24; steps += 1) {
    await press(tab, "Tab", true);
    const at = await tab.evaluate("reach.focused()");
    if (!at.inside || at.covered) hidden += 1;
  }
  opened.add(name);
  if (hidden)
    faults.push(
      `focus-under-the-head ${name}: ${hidden} of ${steps} steps back`,
    );
  await tab.close();
};
for (const text of TEXTS) {
  const engine = await browser({
    text,
  });
  const queue = [];
  for (const kind of LAYERS)
    for (const [width, height] of WINDOWS) {
      const name = `${kind}-${width}x${height}${text === 32 ? "-text200" : ""}`;
      if (only && !only.split("|").some((part) => name.includes(part)))
        continue;
      asked.push(name);
      queue.push(() =>
        look(engine, {
          height,
          kind,
          text,
          width,
        }),
      );
    }
  if (!only || only.includes("list"))
    for (const size of WINDOWS) queue.push(() => heads(engine, size, text));
  if (!only || only.includes("ways"))
    for (const size of WINDOWS) queue.push(() => ways(engine, size, text));
  if (!only || only.includes("removes"))
    for (const size of WINDOWS) queue.push(() => removes(engine, size, text));
  if (!only || only.includes("alone"))
    for (const size of WINDOWS) queue.push(() => alone(engine, size, text));
  await Promise.all(
    Array.from(
      {
        length: 5,
      },
      async () => {
        while (queue.length) await queue.shift()();
      },
    ),
  );
  await engine.close();
}
if (!opened.size)
  throw new Error(`no view is named by "${only}": nothing was checked`);
const closed = asked.filter((name) => !opened.has(name));
console.log(facts.sort().join("\n"));
console.log(
  `allowed, no room for the answers and a line of text: ${[
    ...NO_ROOM,
  ].join(", ")}`,
);
console.log(
  "not looked at: what a screen reader says, a pointer or a touch, a text a layer hides, which layers-whole.mjs reads, a keyboard with other keys than Tab, Enter, Escape and the arrows",
);
console.log(
  `${opened.size} of ${asked.length} views opened${closed.length ? `, not opened ${closed.join(", ")}` : ""}, ${faults.length} faults`,
);
console.log(
  Object.entries(Object.groupBy(faults, (one) => one.split(" ")[0]))
    .map(([kind, all]) => `${kind}: ${all.length}`)
    .join(", "),
);
console.log(faults.sort().slice(0, 200).join("\n"));
if (faults.length || closed.length) process.exitCode = 1;
