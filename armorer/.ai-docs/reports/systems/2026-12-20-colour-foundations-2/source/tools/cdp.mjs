// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import {
  APCAcontrast,
  fontLookupAPCA,
  sRGBtoY,
} from "../kit/apca/package/src/apca-w3.js";

const root = new URL("..", import.meta.url).pathname;
const page = (
  await (await fetch("http://127.0.0.1:9334/json/list")).json()
).find((t) => t.type === "page");
const ws = new WebSocket(page.webSocketDebuggerUrl);
await new Promise((r) =>
  ws.addEventListener("open", r, {
    once: true,
  }),
);
let id = 0;
const wait = new Map();
ws.addEventListener("message", (e) => {
  const m = JSON.parse(e.data);
  if (m.id && wait.has(m.id)) {
    wait.get(m.id)(m);
    wait.delete(m.id);
  }
});
const send = (method, params = {}) =>
  new Promise((res, rej) => {
    const i = ++id;
    wait.set(i, (m) =>
      m.error ? rej(new Error(method + ": " + m.error.message)) : res(m.result),
    );
    ws.send(
      JSON.stringify({
        id: i,
        method,
        params,
      }),
    );
  });
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const evaluate = async (expr) =>
  (
    await send("Runtime.evaluate", {
      awaitPromise: true,
      expression: expr,
      returnByValue: true,
    })
  ).result.value;
const shot = async (path) =>
  writeFileSync(
    path,
    Buffer.from(
      (
        await send("Page.captureScreenshot", {
          format: "png",
        })
      ).data,
      "base64",
    ),
  );
const open = async (file, hash) => {
  await send("Page.navigate", {
    url: `file://${root}pages/${file}${hash ? "#" + hash : ""}`,
  });
  await sleep(900);
  await send("Page.reload");
  await sleep(1200);
};
await send("Page.enable");
await send("Runtime.enable");
await send("Emulation.setDeviceMetricsOverride", {
  deviceScaleFactor: 1,
  height: 900,
  mobile: false,
  width: 1440,
});
mkdirSync(root + "work/combos", {
  recursive: true,
});
mkdirSync(root + "work/cvd", {
  recursive: true,
});

const perms = JSON.parse(readFileSync(root + "out/permutations.json", "utf8"));
const roles = Object.keys(perms["light/evidence"]);
const combos = [];
for (const setting of [
  "light",
  "dark",
  "auto",
])
  for (const scheme of [
    "light",
    "dark",
  ])
    for (const context of [
      "evidence",
      "product",
      "brand",
    ]) {
      await send("Emulation.setEmulatedMedia", {
        features: [
          {
            name: "prefers-color-scheme",
            value: scheme,
          },
        ],
      });
      await open("inuse.html", setting === "auto" ? "light" : setting);
      await evaluate(
        `(() => { const d = document.documentElement; ${setting === "auto" ? "delete d.dataset.theme;" : `d.dataset.theme = '${setting}';`} ${context === "evidence" ? "delete d.dataset.context;" : `d.dataset.context = '${context}';`} return true; })()`,
      );
      await sleep(300);
      const got = await evaluate(
        `(() => { const c = getComputedStyle(document.documentElement); return ${JSON.stringify(roles)}.map(k => c.getPropertyValue('--' + k.replaceAll('.', '-')).trim().toUpperCase()); })()`,
      );
      const theme = setting === "auto" ? scheme : setting,
        expected = perms[`${theme}/${context}`];
      const diff = roles.filter((k, i) => got[i] !== expected[k].hex);
      combos.push({
        context,
        diff,
        expected: `${theme}/${context}`,
        ok: diff.length === 0,
        scheme,
        setting,
      });
      await shot(`${root}work/combos/${setting}-${scheme}-${context}.png`);
    }
writeFileSync(
  root + "out/combinations.json",
  JSON.stringify(combos, null, 1) + "\n",
);
console.log(
  "combinations:",
  combos.filter((c) => c.ok).length,
  "of",
  combos.length,
  "match the Resolver",
);
await send("Emulation.setEmulatedMedia", {
  features: [
    {
      name: "prefers-color-scheme",
      value: "light",
    },
  ],
});

const rgbHex = (s) => {
  const m = s.match(
    /rgba?\(([\d.]+),\s*([\d.]+),\s*([\d.]+)(?:,\s*([\d.]+))?\)/,
  );
  return m
    ? {
        a: m[4] === undefined ? 1 : +m[4],
        hex:
          "#" +
          [
            m[1],
            m[2],
            m[3],
          ]
            .map((v) => Math.round(+v).toString(16).padStart(2, "0"))
            .join("")
            .toUpperCase(),
      }
    : null;
};
const collect = `(() => {
  const out = [], bgOf = el => { for (let e = el; e; e = e.parentElement) { if (e instanceof SVGElement && e.tagName !== 'svg') continue; const b = getComputedStyle(e).backgroundColor; if (b && !/rgba\\(0, 0, 0, 0\\)|transparent/.test(b)) return b; } return getComputedStyle(document.documentElement).backgroundColor; };
  const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  for (let n = walker.nextNode(); n; n = walker.nextNode()) {
    if (!n.textContent.trim()) continue; const el = n.parentElement; if (el.closest('[data-audit="counter-example"]') || el.closest('script,style')) continue;
    const cs = getComputedStyle(el), r = el.getBoundingClientRect(); if (r.width === 0 || cs.visibility === 'hidden') continue;
    out.push({ text: n.textContent.trim().slice(0, 40), color: el instanceof SVGElement ? cs.fill : cs.color, bg: bgOf(el), size: parseFloat(cs.fontSize), weight: +cs.fontWeight });
  } return out; })()`;
const views = JSON.parse(readFileSync(root + "out/views.json", "utf8"));
const lc = (f, b) =>
  Number(
    APCAcontrast(
      sRGBtoY(
        [
          1,
          3,
          5,
        ].map((i) => parseInt(f.slice(i, i + 2), 16)),
      ),
      sRGBtoY(
        [
          1,
          3,
          5,
        ].map((i) => parseInt(b.slice(i, i + 2), 16)),
      ),
    ),
  );
const px = (a, w) =>
  Number(fontLookupAPCA(a)[Math.min(9, Math.max(1, Math.round(w / 100)))]);
const audit = [];
for (const [file, hash, view] of [
  [
    "inuse.html",
    "light",
    "light",
  ],
  [
    "inuse.html",
    "dark",
    "dark",
  ],
  [
    "data.html",
    "light",
    "light",
  ],
  [
    "data.html",
    "dark",
    "dark",
  ],
  [
    "node.html",
    "light",
    "light",
  ],
  [
    "node.html",
    "dark",
    "dark",
  ],
  [
    "roles.html",
    "light",
    "light",
  ],
  [
    "roles.html",
    "dark",
    "dark",
  ],
  [
    "roles.html",
    "brand",
    "brand",
  ],
  [
    "brand.html",
    "",
    "brand",
  ],
]) {
  await open(file, hash);
  const spots = new Set([
    views[view]["color.text.disabled"].hex,
    views[view]["color.text.placeholder"].hex,
  ]);
  for (const t of await evaluate(collect)) {
    const f = rgbHex(t.color),
      b = rgbHex(t.bg);
    const a = Math.abs(lc(f.hex, b.hex));
    let rule, ok;
    if (spots.has(f.hex)) {
      rule = "non-fluent";
      ok = a >= 30 && px(a + 20, t.weight) <= t.size;
    } else if (t.size > 36) {
      rule = "large";
      ok = a <= 90 && px(a, t.weight) <= t.size;
    } else {
      rule = "lookup";
      ok = a >= 45 && px(a, t.weight) <= t.size;
    }
    audit.push({
      bg: b.hex,
      fg: f.hex,
      lc: Math.round(lc(f.hex, b.hex) * 10) / 10,
      ok,
      page: `${file}#${hash}`,
      rule,
      size: t.size,
      text: t.text,
      weight: t.weight,
    });
  }
}
writeFileSync(
  root + "out/render-audit.json",
  JSON.stringify(audit, null, 1) + "\n",
);
console.log(
  "render audit:",
  audit.length,
  "text runs,",
  audit.filter((a) => !a.ok).length,
  "failing",
);
for (const a of audit.filter((x) => !x.ok))
  console.log(
    "FAIL",
    a.page,
    JSON.stringify(a.text),
    a.fg,
    a.bg,
    a.size,
    a.weight,
    a.lc,
    a.rule,
  );

for (const [file, view] of [
  [
    "inuse.html",
    "light",
  ],
  [
    "inuse.html",
    "dark",
  ],
  [
    "data.html",
    "light",
  ],
  [
    "data.html",
    "dark",
  ],
]) {
  await open(file, view);
  for (const type of [
    "none",
    "protanopia",
    "deuteranopia",
    "tritanopia",
    "achromatopsia",
  ]) {
    await send("Emulation.setEmulatedVisionDeficiency", {
      type,
    });
    await sleep(300);
    await shot(
      `${root}work/cvd/${file.replace(".html", "")}-${view}-${type}.png`,
    );
  }
  await send("Emulation.setEmulatedVisionDeficiency", {
    type: "none",
  });
}
ws.close();
console.log("cvd done");
