// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

import { execFileSync } from "node:child_process";
import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import {
  APCAcontrast,
  fontLookupAPCA,
  sRGBtoY,
} from "../kit/apca/package/src/apca-w3.js";

const root = new URL("..", import.meta.url).pathname;
const page = (
  await (await fetch("http://127.0.0.1:9337/json/list")).json()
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
const evaluate = async (expr) => {
  const r = await send("Runtime.evaluate", {
    awaitPromise: true,
    expression: expr,
    returnByValue: true,
  });
  if (r.exceptionDetails)
    throw new Error(JSON.stringify(r.exceptionDetails).slice(0, 400));
  return r.result.value;
};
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
const png = async () =>
  Buffer.from(
    (
      await send("Page.captureScreenshot", {
        format: "png",
      })
    ).data,
    "base64",
  );
const fitHeight = async (w = 1440) => {
  const h = await evaluate(
    "Math.max(900, Math.ceil(document.documentElement.scrollHeight))",
  );
  await metrics(w, h);
  await sleep(300);
  return h;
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
const hexCss = (s) => {
  const m = s.match(/rgba?\(([\d.]+),\s*([\d.]+),\s*([\d.]+)/);
  return m
    ? "#" +
        [
          m[1],
          m[2],
          m[3],
        ]
          .map((v) => Math.round(+v).toString(16).padStart(2, "0"))
          .join("")
          .toUpperCase()
    : s;
};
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
      writeFileSync(
        `${root}work/combos/${setting}-${scheme}-${context}.png`,
        await png(),
      );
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
    `(() => { const s = document.createElement('section'); s.id = 'nest'; ${attrs.context ? `s.dataset.context = '${attrs.context}';` : ""} ${attrs.theme ? `s.dataset.theme = '${attrs.theme}';` : ""} s.innerHTML = '<p id="nest-text">Text inside a nested section.</p>'; document.body.appendChild(s); return true; })()`,
  );
  const got = await readVars("#nest"),
    exp = perms[expected],
    diff = roles.filter((k, i) => got[i] !== exp[k].hex);
  const drawn = await evaluate(
    `(() => { const t = getComputedStyle(document.getElementById('nest-text')), s = getComputedStyle(document.getElementById('nest')); return [t.color, s.backgroundColor]; })()`,
  );
  const drawnOk =
    hexCss(drawn[0]) === exp["color.text.primary"].hex &&
    hexCss(drawn[1]) === exp["color.surface.page"].hex;
  combos.push({
    diff,
    drawn: drawn.map(hexCss),
    expected,
    kind: "nested",
    ok: !diff.length && drawnOk,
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
  "match the Resolver, drawn colours included (root",
  combos.filter((c) => c.kind === "root" && c.ok).length + ", nested",
  combos.filter((c) => c.kind === "nested" && c.ok).length + ")",
);
await media("light");

const collect = `(() => {
  const transparent = c => /rgba\\(0, 0, 0, 0\\)|transparent/.test(c);
  const opacity = el => { let o = 1; for (let e = el; e && e.nodeType === 1; e = e.parentElement) o *= +getComputedStyle(e).opacity; return o; };
  const shapes = ['rect', 'circle', 'path', 'ellipse', 'polygon'];
  const groundAt = (x, y, self, inclusive) => {
    const vw = document.documentElement.clientWidth, vh = Math.max(document.documentElement.clientHeight, document.documentElement.scrollHeight);
    if (x < 0 || y < 0 || x >= vw || y >= vh) return getComputedStyle(document.documentElement).backgroundColor;
    const list = document.elementsFromPoint(x, y), i = self ? list.indexOf(self) : -1;
    for (const e of list.slice(i < 0 ? 0 : inclusive ? i : i + 1)) {
      const cs = getComputedStyle(e);
      if (e instanceof SVGElement) { if (shapes.includes(e.tagName) && cs.fill !== 'none' && !transparent(cs.fill)) return cs.fill; continue; }
      if (!transparent(cs.backgroundColor)) return cs.backgroundColor;
    }
    return getComputedStyle(document.documentElement).backgroundColor;
  };
  const skip = el => el.closest('[data-audit="counter-example"]') || el.closest('script,style,head,defs,symbol');
  const text = [], graphic = [], lines = [];
  const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  for (let n = walker.nextNode(); n; n = walker.nextNode()) {
    if (!n.textContent.trim()) continue; const el = n.parentElement; if (skip(el)) continue;
    const cs = getComputedStyle(el), range = document.createRange(); range.selectNodeContents(n); const r = range.getBoundingClientRect(); if (!r.width || cs.visibility === 'hidden') continue;
    text.push({ text: n.textContent.trim().slice(0, 40), color: el instanceof SVGElement ? cs.fill : cs.color, bg: groundAt(r.left + r.width / 2, r.top + r.height / 2, el, true), op: opacity(el), size: parseFloat(cs.fontSize), weight: +cs.fontWeight, declared: el.closest('[data-use]')?.dataset.use ?? null });
  }
  const surfaces = new Set(window.SURFACES ?? []);
  for (const el of document.body.querySelectorAll('*')) {
    if (skip(el)) continue; const cs = getComputedStyle(el), r = el.getBoundingClientRect(); if (!r.width && !r.height) continue;
    const name = el.tagName.toLowerCase() + (typeof el.className === 'string' && el.className ? '.' + el.className.replaceAll(' ', '.') : '');
    const outside = r.height <= 2 ? groundAt(r.left + r.width / 2, r.top - 3, el) : r.width <= 2 ? groundAt(r.left - 3, r.top + r.height / 2, el) : groundAt(r.left - 2, r.top + r.height / 2, el), op = opacity(el), core = el.dataset?.graphic === 'core', specimen = el.closest('[data-audit="specimen"]');
    if (!(el instanceof SVGElement)) {
      if (parseFloat(cs.borderTopWidth) > 0 && cs.borderTopStyle !== 'none' && !transparent(cs.borderTopColor)) graphic.push({ what: name + ' border', fg: cs.borderTopColor, bg: core && cs.boxShadow !== 'none' ? (cs.boxShadow.match(/rgba?\\([^)]*\\)/) ?? [outside])[0] : outside, op, ring: core });
      if (cs.outlineStyle !== 'none' && parseFloat(cs.outlineWidth) > 0) graphic.push({ what: name + ' outline', fg: cs.outlineColor, bg: parseFloat(cs.outlineOffset) < 0 ? groundAt(r.left + 6, r.top + r.height / 2, null) : outside, op });
      if (!specimen && !transparent(cs.backgroundColor) && !surfaces.has(cs.backgroundColor.replace(/\\s/g, '')) && el !== document.body) graphic.push({ what: name + ' fill', fg: cs.backgroundColor, bg: core ? cs.borderTopColor : outside, op });
      if (!transparent(cs.backgroundColor) && (r.height <= 2 || r.width <= 2)) lines.push({ what: name, ground: outside, points: [[r.left + r.width / 2, r.top + r.height / 2]] });
    } else if (['line', 'polyline', 'rect', 'circle', 'path', 'svg'].includes(el.tagName) && !el.hasAttribute('data-gap')) {
      const bb = r, mid = groundAt(bb.left + bb.width / 2, bb.top + bb.height / 2, el, false), page = window.SURFACES?.[0];
      const hasStroke = cs.stroke !== 'none' && parseFloat(cs.strokeWidth) > 0 && cs.stroke.replace(/\\s/g, '') !== page && (el.tagName !== 'svg' || el.classList.contains('ico') || el.classList.contains('chk'));
      const hasFill = shapes.includes(el.tagName) && cs.fill !== 'none' && !transparent(cs.fill);
      if (hasFill) graphic.push({ what: 'svg ' + el.tagName + ' fill', fg: cs.fill, bg: hasStroke ? cs.stroke : mid, op: op * +cs.fillOpacity });
      if (hasStroke) graphic.push({ what: 'svg ' + el.tagName + ' stroke', fg: cs.stroke, bg: mid, op: op * +cs.strokeOpacity });
      if (hasStroke && ['line', 'polyline'].includes(el.tagName) && parseFloat(cs.strokeWidth) <= 2) {
        const len = el.getTotalLength(), m = el.getScreenCTM(), pts = [];
        for (const f of [0.2, 0.5, 0.8]) { const p = el.getPointAtLength(len * f), q = new DOMPoint(p.x, p.y).matrixTransform(m); pts.push([q.x, q.y]); }
        lines.push({ what: 'svg ' + el.tagName, ground: mid, points: pts });
      }
    }
  }
  return { text, graphic, lines }; })()`;
const parse = (s) => {
  const m =
    s &&
    s.match(/^rgba?\(([\d.]+),\s*([\d.]+),\s*([\d.]+)(?:,\s*([\d.]+))?\)$/);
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
const auditPage = async (label, view) => {
  const V = views[view] ?? views.light;
  const surf = [
    "color.surface.page",
    "color.surface.raised",
    "color.surface.pressed",
  ].map((k) => {
    const h = V[k].hex;
    return `rgb(${parseInt(h.slice(1, 3), 16)},${parseInt(h.slice(3, 5), 16)},${parseInt(h.slice(5, 7), 16)})`;
  });
  await evaluate(`window.SURFACES = ${JSON.stringify(surf)}; true`);
  const height = await fitHeight();
  const { text, graphic, lines } = await evaluate(collect),
    out = [];
  const raw = execFileSync(
    "magick",
    [
      "png:-",
      "-depth",
      "8",
      "rgb:-",
    ],
    {
      input: await png(),
      maxBuffer: 1 << 28,
    },
  );
  await metrics(1440, 900);
  const at = (x, y) => {
    const i = (Math.round(y) * 1440 + Math.round(x)) * 3;
    return [
      raw[i],
      raw[i + 1],
      raw[i + 2],
    ];
  };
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
    const f = parse(t.color),
      b = parse(t.bg);
    if (!f || !b) {
      out.push({
        kind: "text",
        ok: false,
        page: label,
        rule: `unparsed colour: ${t.color} on ${t.bg}`,
        what: t.text,
      });
      continue;
    }
    const fr = over(f.rgb, b.rgb, f.a * t.op),
      a = Math.abs(lc(fr, b.rgb)),
      fh = hexOf(fr);
    let rule, ok;
    if (t.declared === "non-fluent") {
      rule = spots.has(fh)
        ? "non-fluent"
        : "declared non-fluent in another colour";
      ok = spots.has(fh) && a >= 30 && px(a + 20, t.weight) <= t.size;
    } else if (t.declared === "body") {
      rule = "body";
      ok = a >= 75 && px(a, t.weight) <= t.size;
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
    const f = parse(g.fg),
      b = parse(g.bg);
    if (!f || !b) {
      out.push({
        kind: "graphic",
        ok: false,
        page: label,
        rule: `unparsed colour: ${g.fg} on ${g.bg}`,
        what: g.what,
      });
      continue;
    }
    const fr = over(f.rgb, b.rgb, f.a * g.op),
      fh = hexOf(fr),
      bh = hexOf(b.rgb);
    if (g.ring && view !== "light" && fh === bh) continue;
    if (fh === bh) {
      out.push({
        bg: bh,
        fg: fh,
        kind: "graphic",
        lc: 0,
        ok: false,
        page: label,
        rule: "an edge or a mark equal to its ground",
        what: g.what,
      });
      continue;
    }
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
  for (const l of lines) {
    const b = parse(l.ground);
    if (!b) {
      out.push({
        kind: "line",
        ok: false,
        page: label,
        rule: "unparsed ground",
        what: l.what,
      });
      continue;
    }
    let worst = Infinity;
    for (const [x, y] of l.points) {
      let best = 0;
      for (let dy = -3; dy <= 3; dy++)
        for (let dx = -3; dx <= 3; dx++) {
          const yy = y + dy,
            xx = x + dx;
          if (xx < 0 || yy < 0 || xx >= 1440 || yy >= height) continue;
          best = Math.max(best, Math.abs(lc(at(xx, yy), b.rgb)));
        }
      worst = Math.min(worst, best);
    }
    out.push({
      bg: hexOf(b.rgb),
      kind: "line",
      lc: Math.round(worst * 10) / 10,
      ok: worst >= 45,
      page: label,
      rule: "the rendered pixels of a line: Lc >= 45",
      what: l.what,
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
]) {
  await open(file, hash, ctx ? "dark" : undefined, ctx);
  audit.push(
    ...(await auditPage(`${file}#${hash}${ctx ? " in " + ctx : ""}`, view)),
  );
}
await metrics(1920, 1080);
await open("brand.html");
audit.push(...(await auditPage("brand.html", "brand")));
await metrics(1440, 900);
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
  audit.filter((a) => a.kind === "line").length,
  "lines,",
  fails.length,
  "failing",
);
for (const a of fails.slice(0, 25))
  console.log(
    "FAIL",
    a.page,
    a.kind,
    JSON.stringify(a.what),
    a.fg ?? "",
    a.bg ?? "",
    a.lc ?? "",
    a.rule,
  );
await open("audit-fixture.html");
const fixture = await auditPage("audit-fixture.html", "light");
writeFileSync(
  root + "out/render-audit-fixture.json",
  JSON.stringify(fixture, null, 1) + "\n",
);
console.log("fixture:", fixture.filter((a) => !a.ok).length, "failing entries");
for (const a of fixture.filter((a) => !a.ok))
  console.log("  ", a.kind, JSON.stringify(a.what), a.lc ?? "", a.rule);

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
  if (full) await fitHeight();
  writeFileSync(`${root}renders/${name}.png`, await png());
  await metrics(1440, 900);
}
for (const scheme of [
  "light",
  "dark",
])
  for (const [file, w, h] of [
    [
      "inuse",
      1440,
      900,
    ],
    [
      "node",
      1440,
      900,
    ],
    [
      "data",
      1440,
      900,
    ],
    [
      "brand",
      1920,
      1080,
    ],
  ]) {
    await metrics(w, h);
    await media(scheme, "active");
    await open(`${file}.html`, file === "brand" ? "" : scheme);
    writeFileSync(`${root}work/forced/${file}-${scheme}.png`, await png());
    await metrics(1440, 900);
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
    writeFileSync(
      `${root}work/cvd/${file.replace(".html", "")}-${view}-${type}.png`,
      await png(),
    );
  }
  await send("Emulation.setEmulatedVisionDeficiency", {
    type: "none",
  });
}
ws.close();
console.log("renders done");
