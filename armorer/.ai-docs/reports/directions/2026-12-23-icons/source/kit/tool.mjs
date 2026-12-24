// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { spawn } from "node:child_process";
import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { homedir } from "node:os";
import { resolve } from "node:path";
import {
  APCAcontrast,
  fontLookupAPCA,
  sRGBtoY,
} from "./apca/package/src/apca-w3.js";

const [cmd, pagePath, ...rest] = process.argv.slice(2);
const opt = {
  h: 900,
  scale: 1,
  w: 1440,
};
const pos = [];
for (let i = 0; i < rest.length; i++) {
  if (rest[i].startsWith("--")) {
    const k = rest[i].slice(2);
    opt[k] =
      rest[i + 1] === undefined || rest[i + 1].startsWith("--")
        ? true
        : rest[++i];
  } else pos.push(rest[i]);
}
const W = Number(opt.w),
  H = Number(opt.h);
const profile = mkdtempSync(homedir() + "/snap/chromium/common/icon-tool-");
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
const done = (c) => {
  chrome.kill();
  chrome.on("exit", () => {
    try {
      rmSync(profile, {
        force: true,
        maxRetries: 8,
        recursive: true,
        retryDelay: 100,
      });
    } catch {
      console.error("left " + profile);
    }
    process.exit(c);
  });
};
const port = await new Promise((r, j) => {
  let b = "";
  const t = setTimeout(() => j(new Error("chromium did not start")), 20000);
  chrome.stderr.on("data", (d) => {
    b += d;
    const m = b.match(/ws:\/\/127\.0\.0\.1:(\d+)/);
    if (m) {
      clearTimeout(t);
      r(m[1]);
    }
  });
});
const target = await (
  await fetch(`http://127.0.0.1:${port}/json/new?about:blank`, {
    method: "PUT",
  })
).json();
const ws = new WebSocket(target.webSocketDebuggerUrl);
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
const ev = async (x) => {
  const r = await send("Runtime.evaluate", {
    awaitPromise: true,
    expression: x,
    returnByValue: true,
  });
  if (r.exceptionDetails)
    throw new Error(JSON.stringify(r.exceptionDetails).slice(0, 500));
  return r.result.value;
};
const size = (w, h, s = Number(opt.scale)) =>
  send("Emulation.setDeviceMetricsOverride", {
    deviceScaleFactor: s,
    height: h,
    mobile: false,
    width: w,
  });
const load = async (w, h) => {
  await size(w, h);
  await send("Page.enable");
  const u = "file://" + resolve(pagePath);
  await send("Page.navigate", {
    url: u,
  });
  for (let i = 0; i < 100; i++) {
    await new Promise((r) => setTimeout(r, 50));
    if ((await ev("location.href+document.readyState")) === u + "complete")
      break;
  }
  if (opt.theme)
    await ev(
      `document.documentElement.dataset.theme=${JSON.stringify(opt.theme)};1`,
    );
  await ev(
    "document.fonts.ready.then(()=>new Promise(r=>requestAnimationFrame(()=>requestAnimationFrame(()=>r(1)))))",
  );
};
const inPage = () => {
  const blockOf = (e) => {
    while (
      e &&
      getComputedStyle(e).display.startsWith("inline") &&
      e.parentElement
    )
      e = e.parentElement;
    return e;
  };
  const rgb = (c) => {
    const m = c.match(/[\d.]+/g).map(Number);
    return m;
  };
  const ground = (e) => {
    for (let n = e; n; n = n.parentElement) {
      if (n.dataset && n.dataset.ground) return n.dataset.ground;
      const c = rgb(getComputedStyle(n).backgroundColor);
      if (c.length < 4 || c[3] === 1) return `rgb(${c[0]}, ${c[1]}, ${c[2]})`;
      if (c[3] > 0) return "translucent";
    }
    return "rgb(255, 255, 255)";
  };
  const out = [],
    blocks = new Map();
  const w = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  while (w.nextNode()) {
    const n = w.currentNode;
    if (!n.textContent.trim()) continue;
    const e = n.parentElement;
    if (/^(SCRIPT|STYLE|TITLE)$/.test(e.tagName)) continue;
    const c = getComputedStyle(e);
    if (c.visibility === "hidden") continue;
    const range = document.createRange();
    range.selectNodeContents(n);
    const rs = [
      ...range.getClientRects(),
    ].filter((r) => r.width > 0.5);
    if (!rs.length) continue;
    const svg = e.closest("svg");
    const scale =
      svg && e.getScreenCTM
        ? Math.hypot(e.getScreenCTM().a, e.getScreenCTM().b)
        : 1;
    const one = e.closest("[data-one]");
    out.push({
      bg: ground(e),
      bottom: rs[rs.length - 1].bottom + scrollY,
      code: !!e.closest("code,pre,kbd,samp"),
      deco: c.textDecorationLine,
      fam: c.fontFamily.split(",")[0].replace(/["']/g, ""),
      fg: svg ? c.fill : c.color,
      hy: c.hyphens,
      link: !!e.closest("a"),
      ls: c.letterSpacing === "normal" ? 0 : parseFloat(c.letterSpacing),
      one: one
        ? "one:" +
          (one.dataset.one ||
            [
              ...document.querySelectorAll("[data-one]"),
            ].indexOf(one))
        : null,
      px: Math.round(parseFloat(c.fontSize) * scale * 100) / 100,
      sec: !!e.closest("[data-secondary]"),
      sh: c.textShadow,
      t: n.textContent.replace(/\s+/g, " ").trim().slice(0, 60),
      ta: c.textAlign,
      tag: e.tagName,
      top: rs[0].top + scrollY,
      tt: c.textTransform,
      ui: !!e.closest("[data-ui]"),
      voice: e.closest("[data-voice]")?.dataset.voice ?? null,
      wt: Number(c.fontWeight),
    });
    const b = blockOf(e);
    if (!blocks.has(b)) blocks.set(b, []);
    blocks.get(b).push(n);
  }
  const lines = [];
  for (const [b, nodes] of blocks) {
    if (b.closest("svg,pre")) continue;
    const map = new Map();
    let len = 0;
    for (const n of nodes) {
      const s = n.textContent;
      for (let i = 0; i < s.length; i++) {
        const r = document.createRange();
        r.setStart(n, i);
        r.setEnd(n, i + 1);
        const q = r.getClientRects()[0];
        if (!q || (q.width === 0 && /\s/.test(s[i]))) continue;
        let key = null;
        for (const k of map.keys())
          if (Math.abs(k - q.bottom) < 6) {
            key = k;
            break;
          }
        if (key === null) {
          key = q.bottom;
          map.set(key, 0);
        }
        map.set(key, map.get(key) + 1);
        len++;
      }
    }
    const c = getComputedStyle(b);
    lines.push({
      lh:
        c.lineHeight === "normal"
          ? 0
          : parseFloat(c.lineHeight) / parseFloat(c.fontSize),
      max: Math.max(0, ...map.values()),
      n: map.size,
      px: parseFloat(c.fontSize),
      t: b.textContent.replace(/\s+/g, " ").trim().slice(0, 50),
    });
  }
  const paras = [];
  for (const p of document.querySelectorAll("p + p")) {
    const a = p.previousElementSibling,
      c = getComputedStyle(p),
      g = p.getBoundingClientRect().top - a.getBoundingClientRect().bottom,
      l = parseFloat(c.lineHeight);
    if (
      g >= 0 &&
      p.getBoundingClientRect().left === a.getBoundingClientRect().left
    )
      paras.push({
        ratio: (g + l) / l,
        t: p.textContent.trim().slice(0, 40),
      });
  }
  return {
    cw: document.documentElement.clientWidth,
    fonts: [
      ...document.fonts,
    ]
      .filter((f) => f.status === "error")
      .map((f) => f.family),
    h: document.documentElement.scrollHeight,
    lines,
    out,
    paras,
    sw: document.documentElement.scrollWidth,
  };
};
const hex = (c) =>
  c.startsWith("#")
    ? [
        1,
        3,
        5,
      ].map((i) => parseInt(c.slice(i, i + 2), 16))
    : c
        .match(/[\d.]+/g)
        .slice(0, 3)
        .map(Number);
try {
  if (cmd === "shot") {
    await load(W, H);
    let clip;
    if (opt.full) {
      const h = await ev("Math.ceil(document.documentElement.scrollHeight)");
      await size(W, H);
      clip = {
        height: h,
        scale: 1,
        width: W,
        x: 0,
        y: 0,
      };
    }
    if (opt.y) {
      await ev(`scrollTo(0,${Number(opt.y)});1`);
      await new Promise((r) => setTimeout(r, 150));
    }
    if (opt.zoomtext) {
      await ev(`document.documentElement.style.fontSize="${opt.zoomtext}%";1`);
      await new Promise((r) => setTimeout(r, 200));
      if (opt.full)
        clip.height = await ev(
          "Math.ceil(document.documentElement.scrollHeight)",
        );
    }
    writeFileSync(
      resolve(pos[0]),
      Buffer.from(
        (
          await send("Page.captureScreenshot", {
            format: "png",
            ...(clip
              ? {
                  captureBeyondViewport: true,
                  clip,
                }
              : {}),
          })
        ).data,
        "base64",
      ),
    );
    console.log("wrote", pos[0], W, clip ? clip.height : H);
  } else if (cmd === "pdf") {
    await load(794, 1123);
    const r = await send("Page.printToPDF", {
      generateDocumentOutline: true,
      generateTaggedPDF: true,
      preferCSSPageSize: true,
      printBackground: true,
    });
    writeFileSync(resolve(pos[0]), Buffer.from(r.data, "base64"));
    console.log("wrote", pos[0]);
  } else if (cmd === "audit") {
    await load(W, H);
    const factor = Number(opt.factor ?? 1),
      floor = opt.a4 ? 16 : 18;
    const a = await ev(`(${inPage})()`);
    const bad = [];
    const f = (k, x) => bad.push(k + ": " + x);
    const sizes = {};
    let low = 999;
    const large = {};
    for (const o of a.out) {
      const px = Math.round(o.px * factor * 100) / 100,
        name = `"${o.t}" ${px}px ${o.fam} ${o.wt}`;
      sizes[px] = (sizes[px] ?? 0) + 1;
      if (o.sec) {
        if (px < 12) f("size", name + " secondary under 12");
      } else if (o.ui) {
        if (px < 16 || (px < 18 && o.wt < 500))
          f("size", name + " interface under 16 or under weight 500");
      } else if (px < floor) f("size", name + " under " + floor);
      if (
        ![
          "Barlow",
          "Inter",
          "Literata",
          "JetBrains Mono",
        ].includes(o.fam)
      )
        f("family", name);
      if (
        o.fam === "Literata" &&
        ![
          "quote",
          "thesis",
          "opening",
          "judgement",
        ].includes(o.voice)
      )
        f("voice", name + " Literata without data-voice");
      if (o.fam === "JetBrains Mono" && !o.code)
        f("voice", name + " mono outside code, pre, kbd, samp");
      if (o.code && o.fam !== "JetBrains Mono")
        f("voice", name + " code not in mono");
      if (px <= 24 && o.ls < -0.001)
        f("tracking", name + " tighter than the font at " + o.ls);
      if (o.tt !== "none") f("capitals", name);
      if (
        [
          "justify",
          "center",
        ].includes(o.ta) &&
        o.ta === "justify"
      )
        f("justified", name);
      if (o.hy === "auto") f("hyphens", name);
      if (o.deco.includes("underline") && !o.link) f("underline", name);
      if (o.sh !== "none") f("shadow", name);
      if (o.bg === "translucent") {
        f("contrast", name + " on a translucent ground: declare data-ground");
        continue;
      }
      const v = Number(APCAcontrast(sRGBtoY(hex(o.fg)), sRGBtoY(hex(o.bg)))),
        A = Math.abs(v),
        need = Number(
          fontLookupAPCA(Math.min(A, 124.9))[
            Math.max(1, Math.min(9, Math.round(o.wt / 100)))
          ],
        );
      low = Math.min(low, A);
      if (A < 45 || need > 400 || Math.max(px, 14) < need)
        f("contrast", `${name} Lc ${v.toFixed(1)} needs ${need}px`);
      if (px > 36 && A > 90.05)
        f("contrast", `${name} Lc ${v.toFixed(1)} over 90 above 36 px`);
      if (!large[px]) large[px] = [];
      large[px].push(o);
    }
    const order = Object.keys(sizes)
      .map(Number)
      .sort((x, y) => x - y);
    if (order.length > 6)
      f("scale", order.length + " sizes: " + order.join(" "));
    const top = large[order.at(-1)],
      groups = new Map();
    top.forEach((o, i) => {
      const k = o.one ?? "t" + i;
      const g = groups.get(k) ?? {
        bottom: o.bottom,
        t: o.t,
        top: o.top,
      };
      g.top = Math.min(g.top, o.top);
      g.bottom = Math.max(g.bottom, o.bottom);
      groups.set(k, g);
    });
    const gs = [
      ...groups.values(),
    ].sort((x, y) => x.top - y.top);
    for (let i = 1; i < gs.length; i++)
      if (gs[i].bottom - gs[i - 1].top <= H)
        f(
          "one rises",
          `"${gs[i - 1].t}" and "${gs[i].t}" at ${order.at(-1)}px in one view`,
        );
    for (const l of a.lines) {
      if (l.n >= 2 && l.max > 80) f("measure", `${l.max} characters "${l.t}"`);
      if (l.n >= 3 && l.lh < 1.495 && l.px * factor <= 36)
        f("line height", `${l.lh.toFixed(2)} in ${l.n} lines "${l.t}"`);
    }
    for (const p of a.paras)
      if (p.ratio < 1.495) f("paragraph gap", `${p.ratio.toFixed(2)} "${p.t}"`);
    if (a.sw > a.cw) f("overflow", `${a.sw} in ${a.cw}`);
    if (a.fonts.length) f("font", a.fonts.join());
    if (!opt.fixed) {
      for (const [lab, ww, js] of [
        [
          "320 px",
          320,
          "1",
        ],
        [
          "200% text",
          W,
          "document.documentElement.style.fontSize='200%';1",
        ],
        [
          "reader spacing",
          W,
          "(()=>{const s=document.createElement('style');s.textContent='*{line-height:1.5!important;letter-spacing:.12em!important;word-spacing:.16em!important}p{margin-bottom:2em!important}';document.head.append(s)})()",
        ],
      ]) {
        await load(ww, H);
        await ev(js);
        await new Promise((r) => setTimeout(r, 200));
        const q = await ev(
          "({s:document.documentElement.scrollWidth,c:document.documentElement.clientWidth,clip:[...document.querySelectorAll('body *')].filter(e=>{const c=getComputedStyle(e);return (c.overflowX==='hidden'||c.overflowY==='hidden')&&(e.scrollWidth>e.clientWidth+1||e.scrollHeight>e.clientHeight+1)&&e.textContent.trim()&&!e.closest('[data-art]')}).map(e=>e.textContent.trim().slice(0,30))})",
        );
        if (q.s > q.c) f("overflow", `${lab}: ${q.s} in ${q.c}`);
        if (q.clip.length) f("clipped", lab + ": " + q.clip.join(" | "));
      }
    }
    console.log(
      JSON.stringify({
        h: H,
        height: a.h,
        jump: Math.round((order.at(-1) / (opt.a4 ? 16 : 18)) * 100) / 100,
        longestLine: Math.max(
          ...a.lines.filter((l) => l.n > 1).map((l) => l.max),
          0,
        ),
        lowestLc: Math.round(low * 10) / 10,
        page: pagePath,
        problems: bad.length,
        sizes,
        texts: a.out.length,
        theme: opt.theme ?? "as authored",
        w: W,
      }),
    );
    for (const b of [
      ...new Set(bad),
    ])
      console.log("  FAIL " + b);
  } else if (cmd === "icons") {
    await load(W, H);
    const k = Number(opt.factor ?? 1);
    const a = await ev(`(() => {
      const CAPS = { Inter: 0.7273, Barlow: 0.7, Literata: 0.68, "JetBrains Mono": 0.73 };
      const ground = (e) => { for (let n = e; n; n = n.parentElement) { const c = getComputedStyle(n).backgroundColor.match(/[\\d.]+/g).map(Number); if (c.length < 4 || c[3] === 1) return "rgb(" + c.slice(0, 3).join(", ") + ")"; } return "rgb(255, 255, 255)"; };
      return [...document.querySelectorAll("svg.i")].map((v) => {
        const r = v.getBoundingClientRect(); if (r.width === 0 || getComputedStyle(v).visibility === "hidden") return null;
        const holder = v.closest(".state, .icon"), w = holder?.querySelector(".w"), box = v.closest("button, a");
        const shown = w && w.getClientRects().length > 0 && w.textContent.trim();
        const o = { name: v.dataset.i, where: holder?.dataset.where ?? null, width: r.width, height: r.height, hidden: v.getAttribute("aria-hidden") === "true", ink: getComputedStyle(v).color, ground: ground(v), alone: !shown, label: box?.getAttribute("aria-label") ?? null, target: box ? [box.getBoundingClientRect().width, box.getBoundingClientRect().height] : null };
        if (shown) {
          const c = getComputedStyle(w), f = c.fontFamily.split(",")[0].replace(/["']/g, "");
          const m = document.createElement("span"); m.style.cssText = "display:inline-block;width:0;height:0"; w.prepend(m); const base = m.getBoundingClientRect().bottom; m.remove();
          const g = v.getBBox(), t = v.getScreenCTM();
          const drawn = t.f + t.d * (g.y + g.height / 2);
          const words = [...w.getClientRects()][0];
          Object.assign(o, { px: parseFloat(c.fontSize), weight: Number(c.fontWeight), word: c.color, off: Math.min(Math.abs(r.top + r.height / 2 - (base - parseFloat(c.fontSize) * CAPS[f] / 2)), Math.abs(drawn - (base - parseFloat(c.fontSize) * CAPS[f] / 2))), gap: Math.max(words.left - r.right, r.left - words.right), text: w.textContent.trim().slice(0, 30) });
        }
        return o;
      }).filter(Boolean);
    })()`);
    const bad = [],
      STEM = {
        400: 1.56 / 18,
        500: 1.71 / 16,
      },
      times = {};
    let low = 999,
      off = 0;
    const sizes = new Set(),
      ratios = new Set();
    for (const o of a) {
      const f = (x) => bad.push(`${o.name} "${o.text ?? o.label ?? ""}": ${x}`),
        px = o.width * k;
      sizes.add(px.toFixed(1));
      times[o.name] = (times[o.name] ?? 0) + 1;
      if (!o.hidden) f("not hidden from assistive technology");
      const lc = Math.abs(
        Number(APCAcontrast(sRGBtoY(hex(o.ink)), sRGBtoY(hex(o.ground)))),
      );
      low = Math.min(low, lc);
      if (lc < 45) f(`Lc ${lc.toFixed(1)} under 45`);
      if ((px * 1.5) / 16 < 1.25)
        f(`stroke ${((px * 1.5) / 16).toFixed(2)} px under 1.25`);
      if (o.alone && o.where) {
        if (
          ![
            "search",
            "close",
          ].includes(o.name)
        )
          f("alone, and not on the closed list");
        if (!o.label) f("alone with no name in the markup");
        if (!o.target || Math.min(...o.target) < 44) f(`target ${o.target}`);
      } else if (!o.alone) {
        const ratio =
          (o.width * 1.5) / 16 / (STEM[o.weight >= 500 ? 500 : 400] * o.px);
        ratios.add(ratio.toFixed(2));
        off = Math.max(off, o.off * k);
        if (ratio < 0.875 || ratio > 1.125)
          f(`stroke over stem ${ratio.toFixed(2)}`);
        if (o.height > 1.15 * o.px)
          f(`box ${(o.height / o.px).toFixed(2)} times its text`);
        if (o.off * k > 0.5)
          f(`${(o.off * k).toFixed(2)} px off the middle of the capitals`);
        if (o.ink !== o.word) f(`ink ${o.ink}, word ${o.word}`);
        if (o.gap < 0) f("touches its word");
      }
    }
    for (const n of [
      "copy",
      "retry",
      "delete",
    ])
      if (times[n] === 1) bad.push(`${n}: there once`);
    console.log(
      JSON.stringify({
        icons: a.length,
        lowestLc: Math.round(low * 10) / 10,
        offTheLine: Math.round(off * 100) / 100,
        page: pagePath,
        problems: bad.length,
        sizes: [
          ...sizes,
        ],
        strokeOverStem: [
          ...ratios,
        ],
        theme: opt.theme ?? "as authored",
        w: W,
      }),
    );
    for (const b of new Set(bad)) console.log("  FAIL " + b);
  } else if (cmd === "eval") {
    await load(W, H);
    console.log(await ev(pos[0]));
  } else throw new Error("shot, pdf or audit");
  done(0);
} catch (e) {
  console.error(String(e));
  done(1);
}
