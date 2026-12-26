// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

import fs from "node:fs";
import { settle } from "./force.mjs";
import { browser, sleep } from "./shoot.mjs";

const [, , rules = "after", fault = "", only = ""] = process.argv;
const plant = fault ? fs.readFileSync(fault, "utf8") : "";
const here = import.meta.dirname;
const faults = [];
const facts = [];
const signed = JSON.parse(
  fs.readFileSync(`${here}/../../../../../tokens/contrast.json`, "utf8"),
)
  .rules.filter(({ use }) => use !== "nontext")
  .map(({ on, size, token, weight }) => ({
    on: on.map((path) => path.replace(".$root", "").replaceAll(".", "-")),
    size,
    token: token.replace(".$root", "").replaceAll(".", "-"),
    weight,
  }));
const engines = {
  16: await browser({}),
  32: await browser({
    text: 32,
  }),
};

const PROBE = `(() => {
  const shown = (e) => e.checkVisibility({ checkVisibilityCSS: true, checkOpacity: true }) && e.getBoundingClientRect().width > 0;
  const texts = (root, skip) => {
    const found = [];
    const walk = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
    while (walk.nextNode()) {
      const node = walk.currentNode;
      if (skip?.contains(node) || !shown(node.parentElement) || node.parentElement.closest("select, option")) continue;
      for (const hit of node.data.matchAll(/\\S+/g)) {
        const range = document.createRange();
        range.setStart(node, hit.index);
        range.setEnd(node, hit.index + hit[0].length);
        found.push({ rects: [...range.getClientRects()].filter((r) => r.width > 0.5), word: hit[0], size: parseFloat(getComputedStyle(node.parentElement).fontSize) });
      }
    }
    return found;
  };
  const layer = [...document.querySelectorAll(".menu, .dialog")].find(shown);
  const front = document.querySelector(".window.front");
  const all = texts(document.body, layer);
  const cut = (box, words) => words.filter(({ rects: [r], size, word }) => {
    if (!r) return false;
    const middle = (r.top + r.bottom) / 2;
    const top = middle - size * 0.37, bottom = middle + size * (/[gjpqy,;()Q]/.test(word) ? 0.57 : 0.37);
    const w = Math.min(box.right, r.right) - Math.max(box.left, r.left);
    const h = Math.min(box.bottom, bottom) - Math.max(box.top, top);
    if (w <= 0.5 || h <= 0.5) return false;
    return w < r.width - 1 || h < bottom - top - 1;
  }).map(({ word }) => word);
  const targets = [...document.querySelectorAll("button, select, input, a")].filter((e) => shown(e) && !e.closest("[inert]")).map((e) => {
    const holder = e.closest("label.mark, .field, .row .pick, .row:has(> th > .go)") && e.matches("input, select") ? e.closest("label.mark, .field") : e;
    const r = holder.getBoundingClientRect();
    return { h: r.height, name: (e.textContent || e.ariaLabel || e.value || e.name).trim().slice(0, 24), w: r.width, right: r.right, left: r.left };
  });
  const rect = (q) => { const e = document.querySelector(q); if (!e || !shown(e)) return null; const r = e.getBoundingClientRect(); return { b: r.bottom, h: r.height, w: r.width, x: r.left, y: r.top }; };
  const menu = document.querySelector(".menu");
  const compare = document.querySelector(".compare");
  const span = (e) => { const range = document.createRange(); range.selectNodeContents(e); return [...range.getClientRects()].filter((r) => r.width > 0.5); };
  const right = (e) => Math.max(...span(e).map((r) => r.right));
  const name = (e) => (e.textContent || e.className).trim().slice(0, 24);
  const table = document.querySelector(".act table");
  const heads = table && shown(table.tHead) ? [...table.tHead.rows[0].cells].map((e, at) => [e, table.tBodies[0].rows[0].cells[at]]).filter(([e]) => e.classList.contains("number") && shown(e)).map(([e, value]) => [name(e), right(e) - right(value)]) : [];
  const air = [...document.querySelectorAll(".button, .option, .tab, .entry, .go")].filter((e) => shown(e) && e.textContent.trim() && !e.closest("[inert]") && !e.matches("tr:has(.pick) .go")).map((e) => {
    const box = (e.matches(".go") ? e.closest("th") : e).getBoundingClientRect();
    const words = span(e);
    return [name(e), Math.min(...words.map((r) => r.left)) - box.left, e.matches(".go") ? 99 : box.right - Math.max(...words.map((r) => r.right))];
  }).filter(([, a, b]) => Math.min(a, b) < 13.4);
  const holders = [...document.querySelectorAll(".act, .list, .detail, .body, .inside")].filter(shown);
  const from = menu && shown(menu) ? [...document.querySelectorAll("[aria-haspopup][aria-expanded=true]")].find(shown) : null;
  const ledge = from?.closest("header, tr, .field").getBoundingClientRect();
  const signed = ${JSON.stringify(signed)};
  const clear = (colour) => colour === "rgba(0, 0, 0, 0)" || /\\/ 0\\)$/.test(colour);
  const groundOf = (e) => { for (let one = e; one; one = one.parentElement) { const colour = getComputedStyle(one).backgroundColor; if (!clear(colour)) return colour; } return getComputedStyle(document.documentElement).backgroundColor; };
  const pairs = () => {
    const colours = new Map();
    const of = (role) => { if (!colours.has(role)) { const e = document.createElement("i"); e.style.color = "var(--" + role + ")"; document.body.append(e); colours.set(role, getComputedStyle(e).color); e.remove(); } return colours.get(role); };
    const root = parseFloat(getComputedStyle(document.documentElement).fontSize) / 16;
    const wrong = new Set();
    const walk = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
    const holders = [...document.querySelectorAll("input:not([type=checkbox], [type=radio])")];
    while (walk.nextNode()) if (walk.currentNode.data.trim()) holders.push(walk.currentNode.parentElement);
    let read = 0;
    for (const e of new Set(holders)) {
      if (!shown(e) || e.closest("[inert]") || e.matches("option")) continue;
      const style = getComputedStyle(e);
      const [ink, ground, size, weight] = [style.color, groundOf(e), parseFloat(style.fontSize) / root, Number(style.fontWeight)];
      read += 1;
      if (!signed.some((rule) => (!rule.token.endsWith("placeholder") || (e.placeholder && !e.value)) && of(rule.token) === ink && rule.on.some((role) => of(role) === ground) && size >= rule.size - 0.1 && weight >= rule.weight))
        wrong.add((e.textContent.trim() || e.value).slice(0, 20) + ": " + ink + " on " + ground + ", " + size + " px, " + weight);
    }
    return { read, wrong: [...wrong] };
  };
  const under = [];
  const layerOf = (e) => e.closest(".menu, .dialog, .window");
  for (const box of document.querySelectorAll(".button, .field, .mark, .option, .tab")) {
    if (!shown(box)) continue;
    const b = box.getBoundingClientRect();
    const walk = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
    while (walk.nextNode()) {
      const node = walk.currentNode;
      const holder = node.parentElement;
      if (!node.data.trim() || Math.min(holder.clientWidth, holder.clientHeight) === 1 || box.contains(holder) || holder.contains(box) || !shown(holder) || layerOf(holder) !== layerOf(box) || holder.closest(".compare, thead") || box.closest("thead")) continue;
      const range = document.createRange();
      range.selectNodeContents(node);
      const end = holder.closest(".says, .menu ul")?.getBoundingClientRect().bottom ?? Infinity;
      if ([...range.getClientRects()].some((r) => Math.min(r.right, b.right) - Math.max(r.left, b.left) > 1 && Math.min(r.bottom, b.bottom, end) - Math.max(r.top, b.top) > 7)) under.push(node.data.trim().slice(0, 20) + " under " + box.textContent.trim().slice(0, 20));
    }
  }
  const parts = {};
  for (const e of document.querySelectorAll(".first:not([aria-expanded=true]):not(:disabled), .sure:not(:disabled)")) if (shown(e) && !e.closest("[inert]")) { const part = e.closest(".dialog, .detail, .window, .menu")?.className ?? "page"; parts[part] = (parts[part] ?? 0) + 1; }
  const listed = [...document.querySelectorAll(".act .row")];
  const visible = listed.filter(shown).length;
  const claims = document.querySelector(".claims");
  const drawer = claims && shown(claims) ? { all: listed.length, below: claims.querySelector(".proven, .note").getBoundingClientRect().top >= claims.querySelector(".title").getBoundingClientRect().bottom - 1, nodes: [...claims.querySelectorAll(".node")].filter(shown).length, off: listed.filter((row) => row.querySelector(".go").disabled).length, said: claims.querySelector(".proven, .note").innerText, says: claims.dataset.says, sees: shown(claims.querySelector(".proven, .note")), title: claims.querySelector(".title").textContent.replace(/\\s/g, " "), unlike: listed.filter((row) => row.querySelector(".unlike")).map((row) => row.querySelector(".go").textContent.trim()), visible } : null;
  const thick = [[".menu", "outlineWidth"], [".sheet", "borderTopWidth"], [".window.front", "outlineWidth"], [".window.behind", "outlineWidth"]].filter(([q]) => document.querySelector(q) && shown(document.querySelector(q))).map(([q, key]) => [q, getComputedStyle(document.querySelector(q))[key]]);
  const small = targets.filter((t) => t.h < 43.99 || t.w < 43.99);
  const css = (e, key) => getComputedStyle(e)[key];
  const named = (role) => { const e = document.createElement("i"); e.style.color = "var(--" + role + ")"; document.body.append(e); const c = getComputedStyle(e).color; e.remove(); return c; };
  const blue = named("color-border-structure");
  const parting = [".bar", ".row > *", ".act tr", ".act td", ".act th", ".compare td", ".compare tr:not(.over) > th", ".window.behind > header", ".menu > .of", ".asks > .part + .part", ".tabs"].flatMap((q) => [...document.querySelectorAll(q)].filter(shown).flatMap((e) => ["Top", "Bottom"].filter((side) => css(e, "border" + side + "Width") !== "0px" && css(e, "border" + side + "Style") !== "none" && css(e, "border" + side + "Color") !== blue).map(() => q)));
  const pressed = [...document.querySelectorAll(".button, .option, .field, .round, .square")].filter((e) => shown(e) && css(e, "borderBottomWidth") !== "0px" && css(e, "borderBottomColor") === blue).map(name);
  const beside = [...document.querySelectorAll(".asks > .part, .proves > .part:not(.wide, .opens)")].filter((e) => shown(e) && e.querySelector(".name") && css(e, "gridTemplateColumns").split(" ").length === 2).map((e) => e.querySelector(".body").getBoundingClientRect().left - right(e.querySelector(".name")));
  const bars = [...document.querySelectorAll(".row > :first-child")].filter((e) => { const b = getComputedStyle(e, "::before"); return shown(e) && !["none", "normal"].includes(b.content) && b.inlineSize === "4px" && b.backgroundColor !== "rgba(0, 0, 0, 0)"; }).length;
  const errors = [...document.querySelectorAll(".wrong")].filter(shown).filter((e) => { const n = e.parentElement.querySelector(".note.error"); return !(n && shown(n) && shown(n.querySelector("svg")) && n.textContent.trim()); }).length;
  const titleOf = document.querySelector("main .title");
  const opens = document.querySelector(".proves > .opens .title");
  const claim = document.querySelector(".proves > .claim");
  const whose = from ? { head: menu.querySelector(".of") && shown(menu.querySelector(".of")) ? menu.querySelector(".of").innerText.trim() : "", ink: getComputedStyle(from.closest(".field") ?? from, "::before").borderTopWidth, line: menu.querySelector(".apart") ? css(menu.querySelector(".apart"), "borderTopWidth") : "none", row: (from.closest("tr")?.querySelector(".go") ?? from.closest("header")?.querySelector("h2") ?? from.closest(".ask").querySelector(".label")).innerText.trim() } : null;
  const box = compare?.getBoundingClientRect();
  const sliced = compare ? [...compare.querySelectorAll("thead th, tbody td")].filter(shown).filter((e) => span(e).some((r) => r.left < box.right - 0.5 && r.right > box.right + 0.5)).map(name) : [];
  const answer = document.querySelector(".dialog .danger");
  return {
    air, bars, beside, drawer, line: [...document.querySelectorAll(".act .row")].filter(shown).flatMap((row) => { const of = (q) => { const e = row.querySelector(q); if (!e || !shown(e)) return null; const walk = document.createTreeWalker(e, NodeFilter.SHOW_TEXT); while (walk.nextNode()) if (walk.currentNode.data.trim()) { const range = document.createRange(); range.selectNodeContents(walk.currentNode); return range.getClientRects()[0]; } return null; }; const name = of(".go"); return name ? (getComputedStyle(row).display === "table-row" ? [".number", ".do .button"] : []).map((q) => [q, of(q)]).filter(([, r]) => r && Math.abs(r.bottom - name.bottom) > 1).map(([q, r]) => row.querySelector(".go").textContent.trim() + " is " + (name.bottom - r.bottom).toFixed(1) + " px under " + q) : []; }), tools: [...document.querySelectorAll(".tools > *, .tools .field, .claims > .button")].filter(shown).map((e) => { const r = e.getBoundingClientRect(); return [name(e), r.left, r.width]; }), under, pairs: matchMedia("(forced-colors: active)").matches ? { read: 0, wrong: [] } : pairs(), parts, top: listed.find(shown)?.getBoundingClientRect().top ?? null, errors, heads, parting: [...new Set(parting)], pressed, sliced, whose,
    seam: opens && claim && css(claim, "gridTemplateColumns").split(" ").length === 2 ? span(opens)[0].left - claim.querySelector(".body").getBoundingClientRect().left : 0,
    sure: answer && shown(answer) ? css(answer, "backgroundColor") === named("color-action-destructive-pressed") : true,
    titleSize: titleOf && shown(titleOf) ? parseFloat(css(titleOf, "fontSize")) / parseFloat(css(document.documentElement, "fontSize")) : null,
    dashed: [...document.querySelectorAll("*")].filter((e) => shown(e) && ["borderTop", "borderRight", "borderBottom", "borderLeft", "outline"].some((key) => getComputedStyle(e)[key + "Style"] === "dashed" && getComputedStyle(e)[key + "Width"] !== "0px") && !e.matches(":disabled, :has(> :disabled)")).map(name),
    far: [...document.querySelectorAll(".values")].filter(shown).filter((e) => getComputedStyle(e.firstElementChild).display !== "block").map((e) => Math.min(...[...e.querySelectorAll("dd")].map((d) => d.getBoundingClientRect().left)) - Math.max(...[...e.querySelectorAll("dt")].map(right))).map((gap) => (gap * 16) / parseFloat(getComputedStyle(document.documentElement).fontSize)),
    heavy: [...document.querySelectorAll(".number")].filter((e) => shown(e) && Number(getComputedStyle(e).fontWeight) >= 600).map(name),
    hangs: from && !menu.matches(".fills") ? Math.max(menu.getBoundingClientRect().right + 2 - ledge.right, ledge.left - menu.getBoundingClientRect().left + 2) : 0,
    offLine: [...document.querySelectorAll(".asks > .part")].filter((e) => shown(e) && e.querySelector(".name") && css(e, "gridTemplateColumns").split(" ").length === 2).map((e) => { const [a, b] = [e.querySelector(".name"), e.querySelector(".body")].map((part) => { const r = texts(part)[0].rects[0]; return (r.top + r.bottom) / 2; }); return [name(e.querySelector(".name")), a - b]; }).filter(([, by]) => Math.abs(by) > 1),
    hollow: matchMedia("(forced-colors: active)").matches ? [...document.querySelectorAll(".node")].filter((e) => { const i = document.createElement("i"); i.style.color = "Highlight"; document.body.append(i); const c = css(i, "color"); i.remove(); return shown(e) && css(e, "backgroundColor") !== c; }).length : 0,
    openFirst: [...document.querySelectorAll(".first[aria-expanded=true]")].filter(shown).filter((e) => { const line = getComputedStyle(e, "::before"); return line.borderTopWidth !== "2px" || line.top !== "-1px" || line.borderTopColor === css(e, "backgroundColor") || css(e, "backgroundColor") === named("color-action-primary"); }).length,
    saysOpen: document.querySelector(".add") && shown(document.querySelector(".add")) ? (document.querySelector(".add").ariaExpanded ?? "not said") : null,
    title: [...document.querySelectorAll(".window.front > header")].filter(shown).filter((e) => css(e, "borderBottomColor") !== css(e.parentElement, "outlineColor")).length,
    leans: from && !menu.matches(".fills") ? Math.max(menu.getBoundingClientRect().top - 2 - ledge.bottom, ledge.top - menu.getBoundingClientRect().bottom - 2) : null,
    nodes: [...document.querySelectorAll(".node")].filter(shown).length,
    out: holders.flatMap((e) => [...e.children].filter((c) => shown(c) && c.getBoundingClientRect().right > e.getBoundingClientRect().right + 0.6).map((c) => e.className + " holds " + c.tagName + " " + Math.round((c.getBoundingClientRect().right - e.getBoundingClientRect().right) * 10) / 10 + " px wider")),
    thick,
    broken: texts(document.body).filter(({ rects }) => rects.length > 1).map(({ word }) => word),
    cutByLayer: layer?.matches(".menu") ? cut(((r) => ({ bottom: r.bottom + 2, left: r.left - 2, right: r.right + 2, top: r.top - 2 }))(layer.getBoundingClientRect()), all) : [],
    dialog: rect(".dialog"), layer: layer?.className ?? null,
    outside: targets.filter((t) => !document.querySelector(".compare") && (t.right > innerWidth + 0.5 || t.left < -0.5)).map((t) => t.name),
    overflow: document.documentElement.scrollWidth - innerWidth,
    rowsSeen: [...document.querySelectorAll(".act tbody tr")].filter((r) => r.getBoundingClientRect().bottom <= innerHeight && r.getBoundingClientRect().height > 0).length,
    small: small.map((t) => [t.name, Math.round(t.w * 10) / 10, Math.round(t.h * 10) / 10]),
    table: compare ? { hidden: compare.scrollWidth - compare.clientWidth, moved: getComputedStyle(compare).borderRightWidth, note: shown(document.querySelector(".more")) ? document.querySelector(".more").textContent : "" , names: [...compare.querySelectorAll("tbody")].map((b) => [...b.querySelectorAll("th")].filter(shown).map((t) => t.innerText).join("|")) } : null,
    targets: targets.length,
    words: all.length,
  };
})()`;

async function look(
  page,
  { width, height = 900, open = "", text = 16, theme = "light", extra = "" },
) {
  const tab = await engines[text].page({
    forced: theme === "forced",
    height,
    theme: theme === "forced" ? "dark" : theme,
    width,
  });
  await tab.open(
    `file://${here}/screen.html?page=${page}&rules=${rules}&open=${open}&${extra}`,
  );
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
  await settle(tab);
  return tab;
}
const widths = [
  320,
  390,
  640,
  768,
  1024,
  1199,
  1200,
  1440,
  1920,
];
const jobs = [];
for (const width of widths) {
  for (const page of [
    "measures",
    "files",
    "settings",
  ])
    jobs.push({
      page,
      width,
    });
  jobs.push(
    {
      open: "menu",
      page: "files",
      width,
    },
    {
      open: "dialog",
      page: "files",
      width,
    },
    {
      open: "add",
      page: "files",
      width,
    },
    {
      extra: "long=1",
      open: "menu",
      page: "files",
      width,
    },
  );
}
for (const width of [
  320,
  390,
  1440,
])
  for (const page of [
    "measures",
    "files",
    "settings",
  ])
    jobs.push({
      page,
      text: 32,
      width,
    });
for (const width of [
  320,
  390,
  768,
  1440,
])
  for (const open of [
    "menu",
    "dialog",
    "pane",
    "add",
  ])
    jobs.push({
      height: 844,
      open,
      page: "files",
      text: 32,
      width,
    });
for (const width of widths)
  jobs.push({
    open: "pane",
    page: "files",
    width,
  });
for (const page of [
  "files",
  "measures",
])
  jobs.push({
    page,
    theme: "forced",
    width: 1440,
  });
for (const theme of [
  "dark",
  "forced",
])
  for (const [page, open, width] of [
    [
      "files",
      "",
      390,
    ],
    [
      "files",
      "menu",
      390,
    ],
    [
      "files",
      "dialog",
      390,
    ],
    [
      "files",
      "choice",
      390,
    ],
    [
      "files",
      "menu",
      1440,
    ],
    [
      "settings",
      "",
      390,
    ],
    [
      "measures",
      "",
      390,
    ],
  ])
    jobs.push({
      open,
      page,
      theme,
      width,
    });
for (const page of [
  "files",
  "settings",
  "measures",
])
  jobs.push({
    page,
    theme: "dark",
    width: 1440,
  });
for (const width of [
  320,
  390,
  768,
  1200,
  1440,
]) {
  jobs.push({
    open: "choice",
    page: "files",
    width,
  });
  for (const extra of [
    "drawer=reading",
    "drawer=unlike",
    "drawer=empty",
    "drawer=one",
    "find=literata",
    "find=roboto",
  ])
    jobs.push({
      extra,
      page: "files",
      width,
    });
  jobs.push({
    open: "removed",
    page: "files",
    width,
  });
}
for (const width of [
  320,
  1440,
])
  for (const extra of [
    "drawer=reading",
    "drawer=unlike",
    "find=literata",
  ])
    jobs.push({
      extra,
      page: "files",
      text: 32,
      width,
    });
jobs.push(
  {
    page: "windows",
    width: 1440,
  },
  {
    open: "menu",
    page: "windows",
    width: 1440,
  },
);

const plain = {};
let read = 0;
const run = async (job) => {
  const name = [
    job.page,
    job.width,
    job.open,
    job.extra,
    job.text && "text200",
    job.theme,
  ]
    .filter(Boolean)
    .join("-");
  if (only && !only.split("|").some((part) => name.includes(part))) return;
  const tab = await look(job.page, job);
  const it = await tab.evaluate(PROBE);
  if (it.table?.hidden > 1)
    for (it.views = 1; it.views < 12; it.views += 1) {
      const moved = await tab.evaluate(
        "(() => { const c = document.querySelector('.compare'); const at = c.scrollLeft; c.scrollBy({ behavior: 'instant', left: c.clientWidth / 2 }); return Math.abs(c.scrollLeft - at) > 1; })()",
      );
      if (!moved) break;
      await sleep(60);
      it.sliced.push(...(await tab.evaluate(PROBE)).sliced);
    }
  await tab.close();
  const say = (kind, what) => faults.push(`${kind} ${name}: ${what}`);
  if (it.overflow > 0) say("overflow", `${it.overflow} px`);
  if (it.small.length)
    say(
      "target-under44",
      `${it.small.length} of ${it.targets}, as ${JSON.stringify(it.small[0])}`,
    );
  if (it.outside.length)
    say("target-outside", it.outside.slice(0, 3).join(", "));
  if (it.cutByLayer.length)
    say(
      "cut",
      `${it.cutByLayer.length}: ${it.cutByLayer.slice(0, 5).join(" ")}`,
    );
  if (it.broken.length) say("broken-word", it.broken.slice(0, 3).join(" "));
  read += it.pairs.read;
  if (it.pairs.wrong.length)
    say("pair-not-signed", `${it.pairs.wrong.length}, as ${it.pairs.wrong[0]}`);
  if (it.line.length)
    say("off-the-line", `${it.line.length}, as ${it.line[0]}`);
  if (it.under.length) say("text-under", it.under.slice(0, 3).join("; "));
  for (const [part, filled] of Object.entries(it.parts))
    if (filled > 1) say("two-filled", `${filled} in ${part}`);
  if (it.drawer) {
    const { all, nodes, off, said, says, sees, title, unlike, visible } =
      it.drawer;
    const files = `${all} ${all === 1 ? "file" : "files"}`;
    const wanted =
      all === 0
        ? "No files yet"
        : off > 0
          ? `Reading ${files}`
          : visible < all
            ? `${visible} of ${all} files`
            : files;
    const told = unlike.length > 0 ? `${wanted}. ${said.trim()}` : wanted;
    if (title !== told) say("count-false", `"${title}", not "${told}"`);
    if (nodes > 0 && (unlike.length > 0 || off > 0 || visible === 0))
      say("proof-false", "the node closes a sentence that does not hold");
    if (unlike.length > 0 && !(sees && says === "wrong"))
      say("wrong-unsaid", unlike.join(", "));
    if (unlike.length === 1 && !said.includes(unlike[0]))
      say("wrong-unsaid", `the sentence does not name ${unlike[0]}`);
    if (off > 0 && sees && !said.startsWith(`${all - off} `))
      say("count-false", `"${said}", and ${all - off} are read`);
  }
  if (
    it.dialog &&
    (it.dialog.x < 11 || it.dialog.x + it.dialog.w > job.width - 11)
  )
    say("dialog-lines-outside", JSON.stringify(it.dialog));
  if (
    it.table &&
    it.table.hidden > 1 &&
    (!it.table.note || it.table.moved === "0px")
  )
    say("table-cut-unseen", `${it.table.hidden} px`);
  if (it.table && it.table.names.some((n) => !n || n.includes("|")))
    say("table-names", it.table.names.join(" / "));
  for (const [head, by] of it.heads)
    if (Math.abs(by) > 0.6)
      say(
        "head-off-column",
        `${head} ends ${by.toFixed(1)} px from its numbers`,
      );
  if (it.air.length)
    say("no-air", `${it.air.length}, as ${JSON.stringify(it.air[0])}`);
  if (it.dashed.length) say("dashed-alive", it.dashed.slice(0, 3).join(", "));
  if (it.far.some((gap) => Math.abs(gap - 14) > 0.6))
    say("value-far", `${Math.max(...it.far).toFixed(0)} px`);
  if (it.heavy.length) say("heavy-number", it.heavy.slice(0, 3).join(", "));
  if (it.leans !== null && it.leans < 4)
    say("menu-leans", `${it.leans.toFixed(1)} px from the line above`);
  if (it.nodes > 1) say("nodes", `${it.nodes} in one view`);
  if (it.hangs > 0.6) say("menu-overhangs", `${it.hangs.toFixed(1)} px`);
  if (it.offLine.length)
    say(
      "name-off-its-line",
      it.offLine.map(([one, by]) => `${one} ${by.toFixed(1)} px`).join(", "),
    );
  if (it.hollow) say("node-hollow", `${it.hollow} in forced colours`);
  if (it.openFirst) say("open-unseen", "the first button that opened a form");
  if (it.saysOpen !== null && it.saysOpen !== String(job.open === "add"))
    say("open-unsaid", `aria-expanded is ${it.saysOpen}`);
  if (it.title) say("title-line-not-ink", "the window in front");
  if (it.out.length) say("out-of-column", it.out[0]);
  if (
    it.thick.length &&
    it.thick.filter(([, width]) => width === "2px").length !== 1
  )
    say("not-one-in-front", JSON.stringify(it.thick));
  const text = (job.text ?? 16) / 16;
  if (it.parting.length)
    say("parting-not-blue", it.parting.slice(0, 4).join(", "));
  if (it.pressed.length && job.theme !== "forced")
    say("edge-is-blue", it.pressed.slice(0, 4).join(", "));
  if (it.beside.some((gap) => Math.abs(gap / text - 14) > 0.6))
    say(
      "name-far-from-value",
      it.beside.map((gap) => gap.toFixed(1)).join(", "),
    );
  if (job.page === "files") {
    const hidden = [
      "find=",
      "drawer=empty",
    ].some((one) => job.extra?.startsWith(one));
    const besides =
      job.width >= 1199 && text === 1 && job.open !== "add" && !hidden;
    const alone =
      [
        "pane",
        "choice",
      ].includes(job.open) && !besides;
    if (!alone && it.bars !== Number(besides))
      say("bars-on-rows", `${it.bars}, not ${Number(besides)}`);
  }
  if (it.errors) say("error-without-sign-or-sentence", `${it.errors}`);
  if (
    it.whose &&
    (it.whose.head !== it.whose.row ||
      it.whose.ink !== "2px" ||
      (!job.extra && job.open !== "choice" && it.whose.line !== "1px"))
  )
    say("menu-of-whom", JSON.stringify(it.whose));
  if (it.sliced.length)
    say("figure-cut", `${it.sliced.length}, as ${it.sliced[0]}`);
  if (Math.abs(it.seam) > 1) say("title-off-the-seam", `${it.seam} px`);
  if (!it.sure) say("answer-not-filled", "the answer that removes");
  const large = job.width >= 1200 * text && job.page !== "measures";
  if (
    it.titleSize !== null &&
    Math.abs(it.titleSize - (large ? 3.625 : 1.875)) > 0.01
  )
    say("title-size", `${it.titleSize} rem`);
  if (it.views)
    facts.push(`the wide table, ${name}: ${it.views} places looked at`);
  plain[name] = it;
  if (job.page === "files" && !job.open)
    facts.push(`rows whole in the window, ${name}: ${it.rowsSeen}`);
};
const queue = [
  ...jobs,
];
await Promise.all(
  Array.from(
    {
      length: 6,
    },
    async () => {
      while (queue.length) await run(queue.shift());
    },
  ),
);
for (const [name, it] of Object.entries(plain)) {
  const base = plain[name.replace(/-(menu|dialog)(-long=1)?/, "")];
  if (
    base &&
    base !== it &&
    it.layer?.includes("menu") &&
    it.words !== base.words
  )
    faults.push(`blanked ${name}: ${base.words - it.words} words`);
}

for (const [name, it] of Object.entries(plain)) {
  const state = /-(find=literata|drawer=(reading|unlike))/.exec(name)?.[0];
  if (!state) continue;
  const base = plain[name.replace(state, "")];
  if (!base) continue;
  for (const [at, [tool, left, wide]] of it.tools.entries()) {
    const [, was, width] = base.tools[at];
    if (Math.abs(left - was) > 0.5 || Math.abs(wide - width) > 0.5)
      faults.push(
        `tool-moves ${name}: ${tool} from ${was.toFixed(1)}, ${width.toFixed(1)} wide, to ${left.toFixed(1)}, ${wide.toFixed(1)}`,
      );
  }
  const below = state.includes("unlike") && it.drawer.below;
  if (below)
    facts.push(
      `the sentence of an error, ${name}: ${(it.top - base.top).toFixed(0)} px over the list`,
    );
  if (!below && Math.abs(it.top - base.top) > 1)
    faults.push(
      `list-moves ${name}: its first row goes ${(it.top - base.top).toFixed(0)} px down with ${state.slice(1)}`,
    );
}

let swept = 0;
if (!only || only === "sweep") {
  await Promise.all(
    [
      [
        "measures",
        ".proof p",
      ],
      [
        "settings",
        ".form .field",
      ],
    ].map(async ([page, query]) => {
      const tab = await look(page, {
        width: 320,
      });
      let before = null;
      const jumps = [];
      const worst = {
        shrink: [
          0,
          0,
        ],
        w: [
          0,
          0,
        ],
        x: [
          0,
          0,
        ],
      };
      for (let width = 320; width <= 1920; width += 1) {
        await tab.size(width, 900);
        swept += 1;
        const now = await tab.evaluate(
          `(() => { const r = document.querySelector(${JSON.stringify(query)}).getBoundingClientRect(); return [r.left, r.width]; })()`,
        );
        if (before) {
          const [x, w] = [
            Math.abs(now[0] - before[0]),
            now[1] - before[1],
          ];
          if (x > 4) jumps.push(`${x.toFixed(0)} px at ${width}`);
          if (x > worst.x[0])
            worst.x = [
              x,
              width,
            ];
          if (w > worst.w[0])
            worst.w = [
              w,
              width,
            ];
          if (-w > worst.shrink[0])
            worst.shrink = [
              -w,
              width,
            ];
          if (width === 1200)
            facts.push(
              `1199 to 1200, ${page}: the text moves ${x.toFixed(2)} px, changes width by ${w.toFixed(2)}`,
            );
        }
        before = now;
      }
      facts.push(
        `320 to 1920, ${page}: most the text moves ${worst.x[0].toFixed(1)} px at ${worst.x[1]}, most it shrinks ${worst.shrink[0].toFixed(1)} px at ${worst.shrink[1]}`,
      );
      if (jumps.length > 1)
        faults.push(
          `text-jumps ${page}: ${jumps.length} times, ${jumps.join(", ")}`,
        );
      if (worst.shrink[0] > 2)
        faults.push(
          `text-narrows ${page}: ${worst.shrink[0].toFixed(0)} px at ${worst.shrink[1]}`,
        );
      await tab.close();
    }),
  );
  const tab = await look("files", {
    width: 320,
  });
  const steps = [];
  let last = null;
  for (let width = 320; width <= 1920; width += 1) {
    await tab.size(width, 900);
    swept += 1;
    const now = await tab.evaluate(
      "(() => { const list = document.querySelector('.list').getBoundingClientRect(); return [list.width, Math.max(...[...document.querySelectorAll('.act .row')].map((row) => row.getBoundingClientRect().height))]; })()",
    );
    if (last && now[0] < last[0] - 2)
      steps.push(
        `${last[0].toFixed(0)} to ${now[0].toFixed(0)} px at ${width}`,
      );
    if (last && now[1] > last[1] + 1)
      faults.push(
        `list-wraps files: a row grows from ${last[1].toFixed(0)} to ${now[1].toFixed(0)} px at ${width}`,
      );
    last = now;
  }
  facts.push(`320 to 1920, files: the list narrows ${steps.join(", ")}`);
  if (steps.length > 1)
    faults.push(`list-narrows files: ${steps.length} times`);
  await tab.close();
}
await Promise.all(Object.values(engines).map((one) => one.close()));
console.log(facts.sort().join("\n"));
if (!swept && !Object.keys(plain).length)
  throw new Error(`no view is named by "${only}": nothing was checked`);
console.log(`${read} texts read against the pairs of tokens/contrast.json`);
console.log(
  "not looked at: what is under the bottom of a page that scrolls, but for its texts; the colours of an image; a word that is false, but for the count and the file that does not match; the texts under a veil and in forced colours; a layer that is cut, which layers-whole.mjs reads",
);
const looked = [
  Object.keys(plain).length && `${Object.keys(plain).length} views`,
  swept && `three pages at ${swept / 3} widths each`,
]
  .filter(Boolean)
  .join(" and ");
console.log(`${looked}, ${faults.length} faults`);
console.log(
  Object.entries(Object.groupBy(faults, (fault) => fault.split(" ")[0]))
    .map(([kind, all]) => `${kind}: ${all.length}`)
    .join(", "),
);
console.log(faults.sort().slice(0, 400).join("\n"));
if (faults.length) process.exitCode = 1;
