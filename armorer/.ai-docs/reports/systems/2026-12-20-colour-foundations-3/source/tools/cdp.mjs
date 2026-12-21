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
  await (await fetch("http://127.0.0.1:9335/json/list")).json()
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
const metrics = (width, height) =>
  send("Emulation.setDeviceMetricsOverride", {
    deviceScaleFactor: 1,
    height,
    mobile: false,
    width,
  });
const media = (scheme, forced = "none") =>
  send("Emulation.setEmulatedMedia", {
    features: [
      {
        name: "prefers-color-scheme",
        value: scheme,
      },
      {
        name: "forced-colors",
        value: forced,
      },
    ],
  });
const shot = async (path, full = false) => {
  if (full) {
    const h = await evaluate(
      "Math.ceil(document.documentElement.scrollHeight)",
    );
    await metrics(1440, h);
    await sleep(300);
  }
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
  if (full) await metrics(1440, 900);
};
const setAttrs = (theme, context) =>
  evaluate(
    `(() => { const d = document.documentElement; ${theme ? `d.dataset.theme = '${theme}';` : "delete d.dataset.theme;"} ${context && context !== "evidence" ? `d.dataset.context = '${context}';` : "delete d.dataset.context;"} if (window.relabel) relabel(); return true; })()`,
  );
const open = async (file, hash = "", theme, context) => {
  await send("Page.navigate", {
    url: `file://${root}pages/${file}${hash ? "#" + hash : ""}`,
  });
  await sleep(900);
  await send("Page.reload");
  await sleep(1300);
  if (theme !== undefined || context) {
    await setAttrs(theme, context);
    await sleep(300);
  }
};
await send("Page.enable");
await send("Runtime.enable");
await metrics(1440, 900);
await media("light");
for (const d of [
  "work/combos",
  "work/cvd",
  "work/forced",
  "renders",
])
  mkdirSync(root + d, {
    recursive: true,
  });

const perms = JSON.parse(readFileSync(root + "out/permutations.json", "utf8")),
  views = JSON.parse(readFileSync(root + "out/views.json", "utf8"));
const roles = Object.keys(perms["light/evidence"]);
const readVars = (sel) =>
  evaluate(
    `(() => { const c = getComputedStyle(document.querySelector('${sel}')); return ${JSON.stringify(roles)}.map(k => c.getPropertyValue('--' + k.replaceAll('.', '-')).trim().toUpperCase()); })()`,
  );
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
      await media(scheme);
      await open(
        "inuse.html",
        "light",
        setting === "auto" ? null : setting,
        context,
      );
      const got = await readVars("html"),
        theme = setting === "auto" ? scheme : setting,
        exp = perms[`${theme}/${context}`];
      const diff = roles.filter((k, i) => got[i] !== exp[k].hex);
      combos.push({
        context,
        diff,
        expected: `${theme}/${context}`,
        kind: "root",
        ok: !diff.length,
        scheme,
        setting,
      });
      await shot(`${root}work/combos/${setting}-${scheme}-${context}.png`);
    }
const nested = [
  [
    "light",
    "light",
    {
      context: "brand",
    },
    "dark/brand",
  ],
  [
    "dark",
    "dark",
    {
      context: "brand",
    },
    "dark/brand",
  ],
  [
    null,
    "dark",
    {
      context: "brand",
    },
    "dark/brand",
  ],
  [
    null,
    "light",
    {
      context: "brand",
    },
    "dark/brand",
  ],
  [
    "light",
    "light",
    {
      theme: "dark",
    },
    "dark/evidence",
  ],
  [
    "dark",
    "dark",
    {
      theme: "light",
    },
    "light/evidence",
  ],
  [
    null,
    "dark",
    {
      theme: "light",
    },
    "light/evidence",
  ],
  [
    null,
    "light",
    {
      theme: "dark",
    },
    "dark/evidence",
  ],
];
for (const [rootTheme, scheme, attrs, expected] of nested) {
  await media(scheme);
  await open("inuse.html", "light", rootTheme, "evidence");
  await evaluate(
    `(() => { const s = document.createElement('section'); s.id = 'nest'; ${attrs.context ? `s.dataset.context = '${attrs.context}';` : ""} ${attrs.theme ? `s.dataset.theme = '${attrs.theme}';` : ""} document.body.appendChild(s); return true; })()`,
  );
  const got = await readVars("#nest"),
    exp = perms[expected],
    diff = roles.filter((k, i) => got[i] !== exp[k].hex);
  combos.push({
    diff,
    expected,
    kind: "nested",
    ok: !diff.length,
    root: rootTheme ?? "auto",
    scheme,
    section: attrs,
  });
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
  "match the Resolver (root",
  combos.filter((c) => c.kind === "root" && c.ok).length + ", nested",
  combos.filter((c) => c.kind === "nested" && c.ok).length + ")",
);
await media("light");

const toHex = (s) => {
  const m =
    s && s.match(/rgba?\(([\d.]+),\s*([\d.]+),\s*([\d.]+)(?:,\s*([\d.]+))?\)/);
  return m
    ? {
        a: m[4] === undefined ? 1 : +m[4],
        rgb: [
          +m[1],
          +m[2],
          +m[3],
        ],
      }
    : null;
};
const hexOf = (rgb) =>
  "#" +
  rgb
    .map((v) => Math.round(v).toString(16).padStart(2, "0"))
    .join("")
    .toUpperCase();
const over = (f, b, a) => f.map((c, i) => c * a + b[i] * (1 - a));
const lc = (f, b) =>
  Number(APCAcontrast(sRGBtoY(f.map(Math.round)), sRGBtoY(b.map(Math.round))));
const px = (a, w) =>
  Number(fontLookupAPCA(a)[Math.min(9, Math.max(1, Math.round(w / 100)))]);
const collect = `(() => {
  const bgOf = el => { for (let e = el; e; e = e.parentElement) { if (e instanceof SVGElement) continue; const b = getComputedStyle(e).backgroundColor; if (b && !/rgba\\(0, 0, 0, 0\\)|transparent/.test(b)) return b; } return getComputedStyle(document.documentElement).backgroundColor; };
  const skip = el => el.closest('[data-audit="counter-example"]') || el.closest('script,style,head');
  const text = [], graphic = [];
  const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  for (let n = walker.nextNode(); n; n = walker.nextNode()) {
    if (!n.textContent.trim()) continue; const el = n.parentElement; if (skip(el)) continue;
    const cs = getComputedStyle(el), r = el.getBoundingClientRect(); if (!r.width || cs.visibility === 'hidden') continue;
    text.push({ text: n.textContent.trim().slice(0, 40), color: el instanceof SVGElement ? cs.fill : cs.color, bg: bgOf(el), size: parseFloat(cs.fontSize), weight: +cs.fontWeight, declared: el.closest('[data-use]')?.dataset.use ?? null });
  }
  for (const el of document.body.querySelectorAll('*')) {
    if (skip(el) || el.closest('defs,symbol')) continue; const cs = getComputedStyle(el), r = el.getBoundingClientRect(); if (!r.width && !r.height) continue;
    const gap = el.dataset?.graphic === 'core' && cs.boxShadow !== 'none' ? cs.boxShadow.match(/rgba?\\([^)]*\\)/)?.[0] : null;
    const ground = gap ?? bgOf(el.parentElement ?? el), op = +cs.opacity;
    if (!(el instanceof SVGElement)) {
      if (parseFloat(cs.borderTopWidth) > 0 && cs.borderTopStyle !== 'none') graphic.push({ what: el.tagName.toLowerCase() + '.' + el.className + ' border', fg: cs.borderTopColor, bg: ground, op, ring: el.dataset.graphic === 'core' });
      if (cs.outlineStyle !== 'none' && parseFloat(cs.outlineWidth) > 0) graphic.push({ what: el.tagName.toLowerCase() + '.' + el.className + ' outline', fg: cs.outlineColor, bg: parseFloat(cs.outlineOffset) < 0 ? bgOf(el) : ground, op });
      const edged = parseFloat(cs.borderTopWidth) > 0 && cs.borderTopStyle !== 'none' && !/rgba\\(0, 0, 0, 0\\)/.test(cs.borderTopColor);
      if (el.hasAttribute('data-graphic') && (el.dataset.graphic === 'core' || !edged) && !/rgba\\(0, 0, 0, 0\\)|transparent/.test(cs.backgroundColor)) graphic.push({ what: el.tagName.toLowerCase() + '.' + el.className + ' fill', fg: cs.backgroundColor, bg: el.dataset.graphic === 'core' ? cs.borderTopColor : ground, op });
    } else if (['line', 'polyline', 'rect', 'circle', 'path', 'svg'].includes(el.tagName) && !el.hasAttribute('data-gap')) {
      const hasStroke = cs.stroke !== 'none' && parseFloat(cs.strokeWidth) > 0 && (el.tagName !== 'svg' || el.classList.contains('ico') || el.classList.contains('chk'));
      const hasFill = ['rect', 'circle', 'path'].includes(el.tagName) && cs.fill !== 'none' && !/rgba\\(0, 0, 0, 0\\)/.test(cs.fill);
      if (hasFill) graphic.push({ what: 'svg ' + el.tagName + ' fill', fg: cs.fill, bg: hasStroke ? cs.stroke : ground, op: op * +cs.fillOpacity });
      if (hasStroke) graphic.push({ what: 'svg ' + el.tagName + ' stroke', fg: cs.stroke, bg: ground, op: op * +cs.strokeOpacity });
    }
  }
  return { text, graphic }; })()`;
const auditPage = async (label, view) => {
  const { text, graphic } = await evaluate(collect),
    V = views[view] ?? views.light,
    out = [];
  const spots = new Set([
    V["color.text.disabled"].hex,
    V["color.text.placeholder"].hex,
  ]);
  const listed = new Set(
    JSON.parse(readFileSync(root + "out/matrix.json", "utf8"))
      .filter((m) => m.view === view && m.use === "nontext")
      .map((m) => m.fgHex + m.bgHex),
  );
  for (const t of text) {
    const f = toHex(t.color),
      b = toHex(t.bg);
    if (!f || !b) continue;
    const fr = over(f.rgb, b.rgb, f.a),
      a = Math.abs(lc(fr, b.rgb)),
      fh = hexOf(fr);
    let rule, ok;
    if (t.declared === "non-fluent") {
      rule = spots.has(fh)
        ? "non-fluent"
        : "declared non-fluent in another colour";
      ok = spots.has(fh) && a >= 30 && px(a + 20, t.weight) <= t.size;
    } else if (t.size > 36) {
      rule = "large";
      ok = a <= 90 && px(a, t.weight) <= t.size;
    } else {
      rule = "lookup";
      ok = a >= 45 && px(a, t.weight) <= t.size;
    }
    out.push({
      bg: hexOf(b.rgb),
      fg: fh,
      kind: "text",
      lc: Math.round(lc(fr, b.rgb) * 10) / 10,
      ok,
      page: label,
      rule,
      size: t.size,
      weight: t.weight,
      what: t.text,
    });
  }
  for (const g of graphic) {
    const f = toHex(g.fg),
      b = toHex(g.bg);
    if (!f || !b) continue;
    const fr = over(f.rgb, b.rgb, f.a * g.op),
      fh = hexOf(fr),
      bh = hexOf(b.rgb);
    if (fh === bh) continue;
    if (g.ring && view !== "light") continue;
    const v = lc(fr, b.rgb),
      isListed = listed.has(fh + bh);
    out.push({
      bg: bh,
      fg: fh,
      kind: "graphic",
      lc: Math.round(v * 10) / 10,
      ok: Math.abs(v) >= 45 && isListed,
      page: label,
      rule: isListed ? "Lc >= 45, listed" : "unlisted pair",
      what: g.what,
    });
  }
  return out;
};
const audit = [];
for (const [file, hash, view, ctx] of [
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
    "inuse.html",
    "dark",
    "brand",
    "brand",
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
    "data.html",
    "dark",
    "brand",
    "brand",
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
    "node.html",
    "dark",
    "brand",
    "brand",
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
  await open(file, hash, ctx ? "dark" : undefined, ctx);
  audit.push(
    ...(await auditPage(`${file}#${hash}${ctx ? " in " + ctx : ""}`, view)),
  );
}
writeFileSync(
  root + "out/render-audit.json",
  JSON.stringify(audit, null, 1) + "\n",
);
const fails = audit.filter((a) => !a.ok);
console.log(
  "render audit:",
  audit.filter((a) => a.kind === "text").length,
  "text runs,",
  audit.filter((a) => a.kind === "graphic").length,
  "graphic pairs,",
  fails.length,
  "failing",
);
for (const a of fails.slice(0, 25))
  console.log(
    "FAIL",
    a.page,
    a.kind,
    JSON.stringify(a.what),
    a.fg,
    a.bg,
    a.lc,
    a.rule,
  );
await open("audit-fixture.html");
const fixture = await auditPage("audit-fixture.html", "light");
writeFileSync(
  root + "out/render-audit-fixture.json",
  JSON.stringify(fixture, null, 1) + "\n",
);
console.log(
  "fixture:",
  fixture.filter((a) => !a.ok).length,
  "failing, expected 4:",
  fixture
    .filter((a) => !a.ok)
    .map((a) => a.rule)
    .join("; "),
);

for (const [file, hash, name, ctx, full, w, h] of [
  [
    "inuse.html",
    "light",
    "inuse-light",
  ],
  [
    "inuse.html",
    "dark",
    "inuse-dark",
  ],
  [
    "inuse.html",
    "dark",
    "inuse-brand",
    "brand",
  ],
  [
    "data.html",
    "light",
    "data-light",
  ],
  [
    "data.html",
    "dark",
    "data-dark",
  ],
  [
    "node.html",
    "light",
    "node-light",
  ],
  [
    "node.html",
    "dark",
    "node-dark",
  ],
  [
    "roles.html",
    "light",
    "roles-light",
    null,
    true,
  ],
  [
    "roles.html",
    "dark",
    "roles-dark",
    null,
    true,
  ],
  [
    "roles.html",
    "brand",
    "roles-brand",
    null,
    true,
  ],
  [
    "brand.html",
    "",
    "brand-context",
    null,
    false,
    1920,
    1080,
  ],
]) {
  if (w) await metrics(w, h);
  await open(file, hash, ctx ? "dark" : undefined, ctx);
  await shot(`${root}renders/${name}.png`, full);
  if (w) await metrics(1440, 900);
}
for (const scheme of [
  "light",
  "dark",
])
  for (const file of [
    "inuse",
    "node",
  ]) {
    await media(scheme, "active");
    await open(`${file}.html`, scheme);
    await shot(`${root}work/forced/${file}-${scheme}.png`);
  }
await media("light");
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
console.log("renders done");
