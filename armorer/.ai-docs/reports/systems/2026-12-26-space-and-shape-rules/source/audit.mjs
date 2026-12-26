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
const engines = {
  16: await browser({
    port: 9801 + Math.floor(Math.random() * 90),
  }),
  32: await browser({
    port: 9901 + Math.floor(Math.random() * 90),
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
  const cut = (box, words) => words.filter(({ rects: [r], size }) => {
    if (!r) return false;
    const middle = (r.top + r.bottom) / 2;
    const top = middle - size * 0.37, bottom = middle + size * 0.37;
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
  const from = menu && shown(menu) ? document.querySelector("[aria-expanded=true]") : null;
  const ledge = from?.closest("header, tr").getBoundingClientRect();
  const thick = [[".menu", "outlineWidth"], [".dialog", "borderTopWidth"], [".window.front", "outlineWidth"], [".window.behind", "outlineWidth"]].filter(([q]) => document.querySelector(q) && shown(document.querySelector(q))).map(([q, key]) => [q, getComputedStyle(document.querySelector(q))[key]]);
  const small = targets.filter((t) => t.h < 43.99 || t.w < 43.99);
  return {
    air, heads,
    dashed: [...document.querySelectorAll("*")].filter((e) => shown(e) && ["borderTop", "borderRight", "borderBottom", "borderLeft", "outline"].some((key) => getComputedStyle(e)[key + "Style"] === "dashed" && getComputedStyle(e)[key + "Width"] !== "0px") && !e.matches(":disabled, :has(> :disabled)")).map(name),
    far: [...document.querySelectorAll(".values")].filter(shown).filter((e) => getComputedStyle(e.firstElementChild).display !== "block").map((e) => Math.min(...[...e.querySelectorAll("dd")].map((d) => d.getBoundingClientRect().left)) - Math.max(...[...e.querySelectorAll("dt")].map(right))).map((gap) => (gap * 16) / parseFloat(getComputedStyle(document.documentElement).fontSize)),
    heavy: [...document.querySelectorAll(".number")].filter((e) => shown(e) && Number(getComputedStyle(e).fontWeight) >= 600).map(name),
    leans: from ? Math.max(menu.getBoundingClientRect().top - 2 - ledge.bottom, ledge.top - menu.getBoundingClientRect().bottom - 2) : null,
    nodes: [...document.querySelectorAll(".node")].filter(shown).length,
    out: holders.flatMap((e) => [...e.children].filter((c) => shown(c) && c.getBoundingClientRect().right > e.getBoundingClientRect().right + 0.6).map((c) => e.className + " holds " + c.tagName + " " + Math.round((c.getBoundingClientRect().right - e.getBoundingClientRect().right) * 10) / 10 + " px wider")),
    thick,
    title: shown(document.querySelector(".dialog") ?? document.body) && document.querySelector(".dialog h2") ? (span(document.querySelector(".dialog h2")).length === 1 ? 1 : document.querySelector(".dialog h2").getBoundingClientRect().width / document.querySelector(".dialog header").getBoundingClientRect().width) : null,
    broken: texts(document.body).filter(({ rects }) => rects.length > 1).map(({ word }) => word),
    cutByLayer: layer?.matches(".menu") ? cut(layer.getBoundingClientRect(), all) : [],
    dialog: rect(".dialog"), layer: layer?.className ?? null,
    entry: menu && shown(menu) && menu.scrollHeight > menu.clientHeight + 2 ? (menu.clientHeight / menu.querySelector(".entry").offsetHeight) % 1 : null,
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
])
  jobs.push({
    height: 844,
    open: "dialog",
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
const run = async (job) => {
  const name = [
    job.page,
    job.width,
    job.open,
    job.extra,
    job.text && "text200",
  ]
    .filter(Boolean)
    .join("-");
  if (only && !name.includes(only)) return;
  const tab = await look(job.page, job);
  const it = await tab.evaluate(PROBE);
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
  if (job.extra && it.entry !== null && (it.entry < 0.25 || it.entry > 0.75))
    say("menu-looks-whole", `the last entry shows ${it.entry.toFixed(2)}`);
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
  if (it.far.some((gap) => gap > 28.5))
    say("value-far", `${Math.max(...it.far).toFixed(0)} px`);
  if (it.heavy.length) say("heavy-number", it.heavy.slice(0, 3).join(", "));
  if (it.leans !== null && it.leans < 4)
    say("menu-leans", `${it.leans.toFixed(1)} px from the line above`);
  if (it.nodes > 1) say("nodes", `${it.nodes} in one view`);
  if (it.out.length) say("out-of-column", it.out[0]);
  if (
    it.thick.length &&
    it.thick.filter(([, width]) => width === "2px").length !== 1
  )
    say("not-one-in-front", JSON.stringify(it.thick));
  if (it.title !== null && job.open === "dialog" && job.text && it.title < 0.95)
    say("title-shares-line", it.title.toFixed(2));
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
        const now = await tab.evaluate(
          `(() => { const r = document.querySelector(${JSON.stringify(query)}).getBoundingClientRect(); return [r.left, r.width]; })()`,
        );
        if (before) {
          const [x, w] = [
            Math.abs(now[0] - before[0]),
            now[1] - before[1],
          ];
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
      if (worst.shrink[0] > 2)
        faults.push(
          `text-narrows ${page}: ${worst.shrink[0].toFixed(0)} px at ${worst.shrink[1]}`,
        );
      await tab.close();
    }),
  );
}
await Promise.all(Object.values(engines).map((one) => one.close()));
console.log(facts.sort().join("\n"));
console.log(`${Object.keys(plain).length} views, ${faults.length} faults`);
console.log(
  Object.entries(Object.groupBy(faults, (fault) => fault.split(" ")[0]))
    .map(([kind, all]) => `${kind}: ${all.length}`)
    .join(", "),
);
console.log(faults.sort().slice(0, 400).join("\n"));
