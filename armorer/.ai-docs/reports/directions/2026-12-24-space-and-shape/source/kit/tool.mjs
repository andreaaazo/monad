// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { execFileSync, spawn } from "node:child_process";
import {
  existsSync,
  mkdirSync,
  mkdtempSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import { homedir } from "node:os";
import { join, resolve } from "node:path";
import {
  APCAcontrast,
  fontLookupAPCA,
  sRGBtoY,
} from "./apca/package/src/apca-w3.js";
import { drawBars, readGroups, readText } from "./page.js";

const [cmd, first, ...rest] = process.argv.slice(2);
const flags = (list) => {
  const o = {},
    pos = [];
  for (let i = 0; i < list.length; i++) {
    if (!list[i].startsWith("--")) {
      pos.push(list[i]);
      continue;
    }
    const next = list[i + 1];
    o[list[i].slice(2)] =
      next === undefined || next.startsWith("--") ? true : list[++i];
  }
  return {
    o,
    pos,
  };
};
const profile = mkdtempSync(`${homedir()}/snap/chromium/common/space-tool-`);
const chrome = spawn(
  "chromium",
  [
    "--headless=new",
    "--remote-debugging-port=0",
    `--user-data-dir=${profile}`,
    "--no-first-run",
    "--hide-scrollbars",
    "--disable-gpu",
    "--allow-file-access-from-files",
    "--font-render-hinting=none",
    "--disable-renderer-backgrounding",
    "--disable-backgrounding-occluded-windows",
    "--disable-background-timer-throttling",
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
const done = (code) => {
  chrome.on("exit", () => {
    try {
      rmSync(profile, {
        force: true,
        maxRetries: 8,
        recursive: true,
        retryDelay: 100,
      });
    } catch {
      console.error(`left ${profile}`);
    }
    process.exit(code);
  });
  chrome.kill();
};
const port = await new Promise((ok, no) => {
  let b = "";
  const t = setTimeout(() => no(new Error("chromium did not start")), 20000);
  chrome.stderr.on("data", (d) => {
    b += d;
    const m = b.match(/ws:\/\/127\.0\.0\.1:(\d+)/);
    if (m) {
      clearTimeout(t);
      ok(m[1]);
    }
  });
});
const browser = new WebSocket(
  (await (await fetch(`http://127.0.0.1:${port}/json/version`)).json())
    .webSocketDebuggerUrl,
);
await new Promise((r) =>
  browser.addEventListener("open", r, {
    once: true,
  }),
);
let asked = 0;
const window = () =>
  new Promise((ok) => {
    const id = ++asked;
    const hear = (e) => {
      const m = JSON.parse(e.data);
      if (m.id === id) {
        browser.removeEventListener("message", hear);
        ok(m.result.targetId);
      }
    };
    browser.addEventListener("message", hear);
    browser.send(
      JSON.stringify({
        id,
        method: "Target.createTarget",
        params: {
          newWindow: true,
          url: "about:blank",
        },
      }),
    );
  });
const open = async () => {
  const ws = new WebSocket(
    `ws://127.0.0.1:${port}/devtools/page/${await window()}`,
  );
  await new Promise((r) =>
    ws.addEventListener("open", r, {
      once: true,
    }),
  );
  let id = 0;
  const wait = new Map();
  ws.addEventListener("message", (e) => {
    const m = JSON.parse(e.data);
    if (wait.has(m.id)) {
      wait.get(m.id)(m);
      wait.delete(m.id);
    }
  });
  const send = (method, params = {}) =>
    new Promise((ok, no) => {
      const i = ++id;
      wait.set(i, (m) =>
        m.error ? no(new Error(`${method}: ${m.error.message}`)) : ok(m.result),
      );
      ws.send(
        JSON.stringify({
          id: i,
          method,
          params,
        }),
      );
    });
  const ev = async (expression) => {
    const r = await send("Runtime.evaluate", {
      awaitPromise: true,
      expression,
      returnByValue: true,
    });
    if (r.exceptionDetails)
      throw new Error(JSON.stringify(r.exceptionDetails).slice(0, 600));
    return r.result.value;
  };
  await send("Page.enable");
  return {
    ev,
    send,
  };
};
const settle =
  "document.fonts.ready.then(()=>new Promise(r=>{setTimeout(()=>r(1),1500);requestAnimationFrame(()=>requestAnimationFrame(()=>setTimeout(()=>r(1),60)))}))";
const load = async (tab, page, o) => {
  const w = Number(o.w ?? 1440),
    h = Number(o.h ?? 900);
  await tab.send("Emulation.setDeviceMetricsOverride", {
    deviceScaleFactor: Number(o.scale ?? 1),
    height: h,
    mobile: false,
    width: w,
  });
  await tab.send("Emulation.setEmulatedMedia", {
    features: [
      {
        name: "forced-colors",
        value: o.forced ? "active" : "none",
      },
      {
        name: "prefers-color-scheme",
        value: o.theme ?? "light",
      },
    ],
  });
  const url = `file://${resolve(page)}`;
  await tab.send("Page.navigate", {
    url: "about:blank",
  });
  await tab.send("Page.navigate", {
    url,
  });
  for (let i = 0; i < 200; i++) {
    await new Promise((r) => setTimeout(r, 40));
    if (
      (await tab.ev("location.href+document.readyState")) === `${url}complete`
    )
      break;
  }
  if (o.theme)
    await tab.ev(
      `document.documentElement.dataset.theme=${JSON.stringify(o.theme)};1`,
    );
  await tab.ev(settle);
  if (o.open)
    await tab.ev(
      `(()=>{const c=document.querySelector('[data-cover="${o.open}"]');if(!c)throw new Error('no data-cover="${o.open}"');document.querySelector('[data-opens="${o.open}"]')?.scrollIntoView({block:'center'});c.tagName==='DIALOG'?c.showModal():c.showPopover();return 1})()`,
    );
  if (o.zoomtext)
    await tab.ev(`document.documentElement.style.fontSize="${o.zoomtext}%";1`);
  if (o.reader)
    await tab.ev(
      "(()=>{const s=document.createElement('style');s.textContent='*{line-height:1.5!important;letter-spacing:.12em!important;word-spacing:.16em!important}p{margin-bottom:2em!important}';document.head.append(s);return 1})()",
    );
  await tab.ev(settle);
  if (o.bars) await tab.ev(`(${drawBars})()`);
  if (o.y) {
    await tab.ev(`scrollTo(0,${Number(o.y)});1`);
    await tab.ev(settle);
  }
  return {
    h,
    w,
  };
};
const shot = async (tab, page, out, o) => {
  const { h, w } = await load(tab, page, o);
  const height = o.full
    ? await tab.ev(
        "Math.ceil(Math.max(document.documentElement.scrollHeight,innerHeight))",
      )
    : h;
  const clip = o.full
    ? {
        captureBeyondViewport: true,
        clip: {
          height,
          scale: 1,
          width: w,
          x: 0,
          y: 0,
        },
      }
    : {};
  const r = await tab.send("Page.captureScreenshot", {
    format: "png",
    ...clip,
  });
  writeFileSync(resolve(out), Buffer.from(r.data, "base64"));
  return `${out} ${w}x${height}`;
};
const rgb = (c) =>
  c.startsWith("#")
    ? [
        1,
        3,
        5,
      ].map((i) => Number.parseInt(c.slice(i, i + 2), 16))
    : c
        .match(/[\d.]+/g)
        .slice(0, 3)
        .map(Number);
const SINGLE = {
  Barlow: 1.2,
  Inter: 1.21,
  "JetBrains Mono": 1.32,
  Literata: 1.485,
};
const judgeText = (a, o) => {
  const bad = [],
    factor = Number(o.factor ?? 1),
    floor = o.a4 ? 16 : 18,
    sizes = {},
    large = {};
  const f = (k, x) => bad.push(`${k}: ${x}`);
  let low = 999;
  for (const t of a.out) {
    const px = Math.round(t.px * factor * 100) / 100,
      name = `"${t.t}" ${px}px ${t.fam} ${t.wt}`;
    sizes[px] = (sizes[px] ?? 0) + 1;
    if (t.sec) {
      if (px < 12) f("size", `${name} secondary under 12`);
    } else if (t.ui) {
      if (px < 16 || (px < 18 && t.wt < 500))
        f("size", `${name} interface under 16 or under weight 500`);
    } else if (px < floor) f("size", `${name} under ${floor}`);
    if (!(t.fam in SINGLE)) f("family", name);
    if (
      t.fam === "Literata" &&
      ![
        "quote",
        "thesis",
        "opening",
        "judgement",
      ].includes(t.voice)
    )
      f("voice", `${name} Literata without data-voice`);
    if (t.fam === "JetBrains Mono" && !t.code)
      f("voice", `${name} mono outside code`);
    if (t.code && t.fam !== "JetBrains Mono")
      f("voice", `${name} code not in mono`);
    if (px <= 24 && t.ls < -0.001) f("tracking", name);
    if (t.tt !== "none") f("capitals", name);
    if (t.ta === "justify") f("justified", name);
    if (t.deco.includes("underline") && !t.link) f("underline", name);
    if (t.bg === "translucent") {
      f("contrast", `${name} on a translucent ground: declare data-ground`);
      continue;
    }
    const v = Number(APCAcontrast(sRGBtoY(rgb(t.fg)), sRGBtoY(rgb(t.bg)))),
      A = Math.abs(v);
    const need = Number(
      fontLookupAPCA(Math.min(A, 124.9))[
        Math.max(1, Math.min(9, Math.round(t.wt / 100)))
      ],
    );
    low = Math.min(low, A);
    if (A < 45 || need > 400 || Math.max(px, 14) < need)
      f("contrast", `${name} Lc ${v.toFixed(1)} needs ${need}px`);
    if (px > 36 && A > 90.05)
      f("contrast", `${name} Lc ${v.toFixed(1)} over 90 above 36 px`);
    (large[px] ??= []).push(t);
  }
  const order = Object.keys(sizes)
    .map(Number)
    .sort((x, y) => x - y);
  if (order.length > 6 && !o.board)
    f("scale", `${order.length} sizes: ${order.join(" ")}`);
  for (const l of a.lines) {
    if (l.n >= 2 && l.max > 80) f("measure", `${l.max} characters "${l.t}"`);
    if (l.n >= 3 && l.lh < 1.495 && l.px * factor <= 36)
      f("line height", `${l.lh.toFixed(2)} in ${l.n} lines "${l.t}"`);
  }
  for (const p of a.paras)
    if (p.pitch < 2.5 * (SINGLE[p.fam] ?? 1.21) * p.px - 0.6)
      f(
        "paragraph",
        `${p.gap.toFixed(1)} px, asks ${(2.5 * (SINGLE[p.fam] ?? 1.21) * p.px - p.lh).toFixed(1)} "${p.t}"`,
      );
  if (a.sw > a.cw) f("overflow", `${a.sw} in ${a.cw}`);
  if (a.fonts.length) f("font", a.fonts.join());
  return {
    bad: [
      ...new Set(bad),
    ],
    low: Math.round(low * 10) / 10,
    sizes,
  };
};
const judgeGroups = (g, ratio) => {
  const bad = [];
  for (const x of g.groups) {
    if (x.inner <= 0.5 || x.outer === null) continue;
    if (x.outer < ratio * x.inner - 0.6)
      bad.push(
        `group: "${x.name}" ${x.inner} inside, ${x.outer} to "${x.near}": ${(x.outer / x.inner).toFixed(2)}`,
      );
  }
  if (g.depth > 3) bad.push(`levels: ${g.depth} nested groups`);
  return bad;
};
const check = async (tab, page, o) => {
  await load(tab, page, o);
  const text = judgeText(await tab.ev(`(${readText})()`), o);
  const g = await tab.ev(
    `(${readGroups})(${JSON.stringify({
      medium: o.medium ?? "",
    })})`,
  );
  const bad = [
    ...text.bad,
  ];
  if (!o.board) {
    bad.push(...judgeGroups(g, 2));
    if (g.strayGaps.length)
      bad.push(
        `gap out of the set [${g.set.join(" ")}]: ${g.strayGaps.join(", ")}`,
      );
    for (const x of g.noWhy) bad.push(`line without a reason: ${x}`);
    for (const x of g.frames) bad.push(`closed shape: ${x}`);
    for (const x of g.targets) bad.push(`target: ${x}`);
  }
  for (const x of g.shadows) bad.push(`shadow: ${x}`);
  if (!o.fixed && !o.board) {
    for (const [label, more, ratio] of [
      [
        "320 px",
        {
          w: 320,
        },
        2,
      ],
      [
        "200% text",
        {
          zoomtext: 200,
        },
        2,
      ],
      [
        "reader spacing",
        {
          reader: true,
        },
        1,
      ],
    ]) {
      await load(tab, page, {
        ...o,
        ...more,
      });
      const q = await tab.ev(
        "({s:document.documentElement.scrollWidth,c:document.documentElement.clientWidth})",
      );
      if (q.s > q.c) bad.push(`${label}: overflow ${q.s} in ${q.c}`);
      const again = await tab.ev(`(${readGroups})({medium:""})`);
      bad.push(...judgeGroups(again, ratio).map((x) => `${label}: ${x}`));
    }
  }
  const head =
    `${page} ${o.w ?? 1440}x${o.h ?? 900} ${o.theme ?? ""} ${o.open ?? ""}`.trim();
  return [
    `${head}: ${bad.length} problems; lowest Lc ${text.low}; sizes ${JSON.stringify(text.sizes)}`,
    `  lines of alignment, page: ${g.linesPage.map((l) => `${l.x}(${l.n}${l.side})`).join(" ")}; most in one view: ${g.linesView}`,
    `  vertical gaps: ${g.gaps.map(([v, n]) => `${v}×${n}`).join(" ")}`,
    `  groups: ${g.groups.map((x) => `${x.name} ${x.inner}|${x.outer ?? "line"}`).join("; ")}`,
    `  not in a group: ${g.loose.join(" | ") || "none"}`,
    ...bad.map((b) => `  FAIL ${b}`),
  ].join("\n");
};
const pdf = async (tab, page, out) => {
  await load(tab, page, {
    h: 1123,
    w: 794,
  });
  const r = await tab.send("Page.printToPDF", {
    generateDocumentOutline: true,
    generateTaggedPDF: true,
    preferCSSPageSize: true,
    printBackground: true,
  });
  writeFileSync(resolve(out), Buffer.from(r.data, "base64"));
  return out;
};
const pool = async (jobs, size) => {
  const results = [],
    queue = jobs.map((j, i) => [
      i,
      j,
    ]);
  await Promise.all(
    Array.from(
      {
        length: Math.min(size, jobs.length),
      },
      async () => {
        const tab = await open();
        while (queue.length) {
          const [i, job] = queue.shift();
          try {
            results[i] = await Promise.race([
              job(tab),
              new Promise((_, no) =>
                setTimeout(
                  () => no(new Error("no answer in 40 s")),
                  40000,
                ).unref(),
              ),
            ]);
          } catch (e) {
            results[i] = `ERROR ${job.label ?? ""} ${String(e).slice(0, 400)}`;
          }
        }
      },
    ),
  );
  return results;
};
const phone = {
  full: true,
  h: 844,
  w: 390,
};
const SET = [
  [
    "evidence",
    "evidence-light",
    {},
  ],
  [
    "evidence",
    "evidence-full-light",
    {
      full: true,
    },
  ],
  [
    "evidence",
    "evidence-dark",
    {
      theme: "dark",
    },
  ],
  [
    "evidence",
    "evidence-phone",
    phone,
  ],
  [
    "evidence",
    "bars-evidence",
    {
      bars: true,
      full: true,
    },
  ],
  [
    "evidence",
    "bars-evidence-phone",
    {
      ...phone,
      bars: true,
    },
  ],
  [
    "brand",
    "brand",
    {},
  ],
  [
    "brand",
    "brand-full",
    {
      full: true,
    },
  ],
  [
    "brand",
    "brand-phone",
    phone,
  ],
  [
    "brand",
    "bars-brand",
    {
      bars: true,
      full: true,
    },
  ],
  [
    "product",
    "product-light",
    {},
  ],
  [
    "product",
    "product-dark",
    {
      theme: "dark",
    },
  ],
  [
    "product",
    "product-phone",
    phone,
  ],
  [
    "product",
    "bars-product",
    {
      bars: true,
    },
  ],
  ...[
    "menu",
    "dialog",
  ].flatMap((open) => [
    [
      "product",
      `${open}-light`,
      {
        open,
      },
    ],
    [
      "product",
      `${open}-dark`,
      {
        open,
        theme: "dark",
      },
    ],
    [
      "product",
      `${open}-forced-light`,
      {
        forced: true,
        open,
      },
    ],
    [
      "product",
      `${open}-forced-dark`,
      {
        forced: true,
        open,
        theme: "dark",
      },
    ],
    [
      "product",
      `${open}-phone`,
      {
        h: 844,
        open,
        w: 390,
      },
    ],
    [
      "product",
      `${open}-phone-dark`,
      {
        h: 844,
        open,
        theme: "dark",
        w: 390,
      },
    ],
    [
      "product",
      `bars-${open}`,
      {
        bars: true,
        open,
      },
    ],
  ]),
  [
    "cv",
    "cv-screen",
    {
      h: 1123,
      w: 794,
    },
  ],
  [
    "cv",
    "bars-cv",
    {
      bars: true,
      h: 1123,
      w: 794,
    },
  ],
  [
    "slide",
    "slide",
    {
      h: 1080,
      w: 1920,
    },
  ],
  [
    "slide",
    "bars-slide",
    {
      bars: true,
      h: 1080,
      w: 1920,
    },
  ],
  [
    "cover",
    "cover",
    {
      h: 630,
      w: 1200,
    },
  ],
  [
    "cover",
    "bars-cover",
    {
      bars: true,
      h: 630,
      w: 1200,
    },
  ],
  [
    "parts",
    "parts-light",
    {
      full: true,
    },
  ],
  [
    "parts",
    "parts-dark",
    {
      full: true,
      theme: "dark",
    },
  ],
  [
    "stylescape",
    "stylescape",
    {
      h: 1080,
      w: 1920,
    },
  ],
  [
    "unit",
    "unit",
    {
      full: true,
    },
  ],
  [
    "wide-1",
    "wide-1",
    {
      full: true,
    },
  ],
  [
    "wide-2",
    "wide-2",
    {
      full: true,
    },
  ],
];
const CHECKS = [
  [
    "evidence",
    {},
  ],
  [
    "evidence",
    {
      theme: "dark",
    },
  ],
  [
    "evidence",
    {
      h: 844,
      w: 390,
    },
  ],
  [
    "brand",
    {},
  ],
  [
    "brand",
    {
      h: 844,
      w: 390,
    },
  ],
  [
    "product",
    {},
  ],
  [
    "product",
    {
      theme: "dark",
    },
  ],
  [
    "product",
    {
      h: 844,
      w: 390,
    },
  ],
  [
    "product",
    {
      open: "menu",
    },
  ],
  [
    "product",
    {
      open: "dialog",
    },
  ],
  [
    "product",
    {
      h: 844,
      open: "menu",
      w: 390,
    },
  ],
  [
    "product",
    {
      h: 844,
      open: "dialog",
      w: 390,
    },
  ],
  [
    "cv",
    {
      a4: true,
      fixed: true,
      h: 1123,
      medium: "a4",
      w: 794,
    },
  ],
  [
    "slide",
    {
      factor: 0.6667,
      fixed: true,
      h: 1080,
      medium: "slide",
      w: 1920,
    },
  ],
  [
    "cover",
    {
      factor: 0.325,
      fixed: true,
      h: 630,
      medium: "cover",
      w: 1200,
    },
  ],
  [
    "parts",
    {
      board: true,
      fixed: true,
    },
  ],
  [
    "parts",
    {
      board: true,
      fixed: true,
      theme: "dark",
    },
  ],
];
try {
  if (cmd === "set") {
    const { o, pos } = flags(rest),
      only = pos.length ? pos : null,
      out = join(first, "out");
    mkdirSync(out, {
      recursive: true,
    });
    const here = (p) =>
      existsSync(join(first, `${p}.html`)) && (!only || only.includes(p));
    const jobs = [];
    if (!o.checks) {
      for (const [p, name, opt] of SET.filter(([p]) => here(p)))
        jobs.push(
          Object.assign(
            (tab) =>
              shot(
                tab,
                join(first, `${p}.html`),
                join(out, `${name}.png`),
                opt,
              ),
            {
              label: name,
            },
          ),
        );
      if (here("cv"))
        jobs.push((tab) =>
          pdf(tab, join(first, "cv.html"), join(out, "cv.pdf")),
        );
    }
    const shots = jobs.length;
    if (!o.shots)
      for (const [p, opt] of CHECKS.filter(([p]) => here(p)))
        jobs.push(
          Object.assign((tab) => check(tab, join(first, `${p}.html`), opt), {
            label: `check ${p}`,
          }),
        );
    const results = await pool(jobs, 6);
    const text = results.slice(shots).join("\n");
    if (!o.shots) {
      if (!only) writeFileSync(join(out, "check.txt"), `${text}\n`);
      console.log(text);
    }
    console.log(
      results
        .slice(0, shots)
        .filter((r) => r.startsWith("ERROR"))
        .join("\n") || `${shots} renders in ${out}`,
    );
    if (!o.checks) {
      if (here("cv"))
        execFileSync("pdftoppm", [
          "-r",
          "144",
          "-png",
          "-singlefile",
          join(out, "cv.pdf"),
          join(out, "cv"),
        ]);
      if (here("slide"))
        execFileSync("magick", [
          join(out, "slide.png"),
          "-resize",
          "1280x",
          join(out, "slide-1280.png"),
        ]);
      if (here("cover"))
        execFileSync("magick", [
          join(out, "cover.png"),
          "-resize",
          "390x",
          join(out, "cover-390.png"),
        ]);
    }
  } else {
    const { o, pos } = flags(rest),
      tab = await open();
    if (cmd === "shot") console.log(await shot(tab, first, pos[0], o));
    else if (cmd === "check") console.log(await check(tab, first, o));
    else if (cmd === "pdf") console.log(await pdf(tab, first, pos[0]));
    else if (cmd === "eval") {
      await load(tab, first, o);
      console.log(await tab.ev(pos[0]));
    } else throw new Error("set, shot, check, pdf or eval");
  }
  done(0);
} catch (e) {
  console.error(String(e));
  done(1);
}
