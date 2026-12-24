// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";
import Module, { createRequire } from "node:module";
import path from "node:path";

const [, , SRC, OUT, GEIST] = process.argv;
const read = (p) => fs.readFileSync(path.join(SRC, p), "utf8");
const json = (p) => JSON.parse(read(p));
const px = (v, base = 16) => {
  if (typeof v === "number") return v;
  const m = String(v)
    .trim()
    .match(/^(-?[\d.]+)(px|rem|em|pt)?$/);
  if (!m) return null;
  return +m[1] * (m[2] === "rem" || m[2] === "em" ? base : 1);
};
const WN = {
  black: 900,
  bold: 700,
  "extra-bold": 800,
  light: 300,
  medium: 500,
  regular: 400,
  semibold: 600,
  thin: 100,
};
const rows = [];
const add = (system, set, style, size, lh, weight, trackEm, source) =>
  rows.push({
    line: lh == null ? null : +(+lh).toFixed(3),
    ratio: lh == null ? null : +(lh / size).toFixed(4),
    set,
    size: +(+size).toFixed(3),
    source,
    style,
    system,
    tracking: trackEm == null ? null : +(+trackEm).toFixed(5),
    weight: weight == null ? null : +weight,
  });
{
  const f = "raw/m3-typescale.scss",
    s = read(f);
  const g = (k, p) => {
    const m = s.match(
      new RegExp(
        `'${k}-${p}': if\\(\\$exclude-hardcoded-values, null, ([-\\d.]+)rem\\)`,
      ),
    );
    return m ? +m[1] * 16 : null;
  };
  for (const r of [
    "display",
    "headline",
    "title",
    "body",
    "label",
  ])
    for (const z of [
      "large",
      "medium",
      "small",
    ]) {
      const k = `${r}-${z}`;
      const w = s.match(
        new RegExp(
          `'${k}-weight':\\s*map.get\\(\\$deps, 'md-ref-typeface', 'weight-(\\w+)'`,
        ),
      )?.[1];
      const size = g(k, "size");
      add(
        "Material 3",
        "web",
        k,
        size,
        g(k, "line-height"),
        WN[w],
        g(k, "tracking") / size,
        f,
      );
    }
}
{
  const f = "npm/carbon/package/lib/index.js";
  const orig = Module._load;
  Module._load = function (r, ...a) {
    if (r === "@carbon/layout")
      return {
        baseFontSize: 16,
        breakpoint: () => "",
        breakpoints: {},
        em: (x) => `${x / 16}em`,
        px: (x) => `${x}px`,
        rem: (x) => `${x / 16}rem`,
      };
    return orig.call(this, r, ...a);
  };
  const c = createRequire(import.meta.url)(path.resolve(SRC, f));
  Module._load = orig;
  for (const [k, v] of Object.entries(c.styles)) {
    if (!v || !v.fontSize) continue;
    if (/^(expressive|productive|body(Long|Short))/.test(k)) continue;
    const size = px(v.fontSize);
    const t = px(v.letterSpacing ?? 0);
    add(
      "Carbon",
      v.breakpoints ? "fluid, smallest" : "fixed",
      k,
      size,
      size * v.lineHeight,
      v.fontWeight,
      t / size,
      f,
    );
    if (v.breakpoints) {
      let cur = {
        lh: v.lineHeight,
        size,
        t,
        w: v.fontWeight,
      };
      for (const [b, o] of Object.entries(v.breakpoints)) {
        cur = {
          lh: o.lineHeight ?? cur.lh,
          size: o.fontSize ? px(o.fontSize) : cur.size,
          t: o.letterSpacing != null ? px(o.letterSpacing) : cur.t,
          w: o.fontWeight ?? cur.w,
        };
      }
      add(
        "Carbon",
        "fluid, largest",
        k,
        cur.size,
        cur.size * cur.lh,
        cur.w,
        cur.t / cur.size,
        f,
      );
    }
  }
}
{
  const f =
      "npm/atlassian/package/dist/esm/artifacts/themes/atlassian-typography.js",
    s = read(f);
  for (const m of s.matchAll(
    /--ds-font-((?:heading|body|metric)[\w-]*): normal (\d+) ([\d.]+)rem\/([\d.]+)rem/g,
  ))
    add("Atlassian", "web", m[1], m[3] * 16, m[4] * 16, m[2], 0, f);
}
{
  const f = "npm/fluent/package/lib/global/typographyStyles.js",
    s = read(f),
    v = {};
  for (const m of read("npm/fluent/package/lib/global/fonts.js").matchAll(
    /(\w+): '?([\d.]+)(?:px)?'?/g,
  ))
    v[m[1]] = +m[2];
  for (const m of s.matchAll(
    /(\w+): \{\s*fontFamily: tokens\.\w+,\s*fontSize: tokens\.(\w+),\s*fontWeight: tokens\.(\w+),\s*lineHeight: tokens\.(\w+)/g,
  ))
    add("Fluent 2", "web", m[1], v[m[2]], v[m[4]], v[m[3]], null, f);
}
{
  const f =
      "npm/primer/package/dist/docs/functional/typography/typography.json",
    t = json(f);
  for (const [k, o] of Object.entries(t)) {
    const m = k.match(/^text-(\w+)-shorthand(?:-(\w+))?$/);
    if (!m || m[1] === "codeInline") continue;
    const q = String(o.value).match(/^(\d+) ([\d.]+)rem\/([\d.]+)/);
    if (q)
      add(
        "Primer",
        "web",
        [
          m[1],
          m[2],
        ]
          .filter(Boolean)
          .join("-"),
        q[2] * 16,
        q[2] * 16 * q[3],
        q[1],
        null,
        f,
      );
  }
}
{
  const f = "web/apple-typography.json";
  const tabs = read("web/apple.txt").split("\n");
  for (const [name, set] of [
    [
      "#### Large (default)",
      "iOS, default",
    ],
    [
      "#### AX5",
      "iOS, AX5",
    ],
  ]) {
    const i = tabs.findIndex((l) => l.trim() === name);
    for (let j = i + 2; j < i + 14; j++) {
      const c = tabs[j]?.split("|").map((x) => x.trim());
      if (!c || c.length < 5) break;
      add("Apple HIG", set, c[0], c[2], c[3], WN[c[1].toLowerCase()], null, f);
    }
  }
}
{
  const f = "npm/spectrum/package/src/typography.json";
  const all = Object.assign(
    {},
    ...[
      "typography",
      "heading",
      "title",
      "body",
      "detail",
      "code",
    ].map((n) => json(`npm/spectrum/package/src/${n}.json`)),
  );
  const res = (k, set) => {
    let v = all[k];
    if (!v) return null;
    v = v.sets ? v.sets[set] : v;
    v = v.value ?? v;
    const m = typeof v === "string" && v.match(/^\{(.+)\}$/);
    return m ? res(m[1], set) : v;
  };
  for (const set of [
    "desktop",
    "mobile",
  ])
    for (const k of Object.keys(all)) {
      const m = k.match(/^(heading|title|body|detail|code)-size-(\w+)$/);
      if (!m) continue;
      const size = px(res(k, set));
      const lh = [
        "body",
        "code",
      ].includes(m[1])
        ? size * 1.5
        : px(
            res(
              `line-height-font-size-${Object.keys(all)
                .find(
                  (x) =>
                    /^font-size-\d+$/.test(x) &&
                    px(res(x, "desktop")) === px(res(k, "desktop")),
                )
                ?.slice(10)}`,
              set,
            ),
          );
      const w =
        res(`${m[1]}-sans-serif-font-weight`, set) ??
        res(`${m[1]}-font-weight`, set);
      add(
        "Spectrum 2",
        set,
        `${m[1]}-${m[2]}`,
        size,
        lh,
        WN[w] ?? null,
        0,
        `npm/spectrum/package/src/${m[1]}.json`,
      );
    }
}
{
  const f = "npm/polaris/package/dist/esm/src/themes/base/text.mjs";
  const parse = (p) => {
    const o = {};
    for (const m of read(p)
      .replace(/\s+/g, " ")
      .matchAll(/'([\w-]+)': \{ value: createVar\('([\w-]+)'\)/g))
      o[m[1]] = m[2];
    return o;
  };
  const sizes = {};
  for (const m of read("npm/polaris/package/dist/esm/src/size.mjs").matchAll(
    /'?(\d+)'?: '([\d.]+)(px|rem)?'/g,
  ))
    sizes[m[1]] = px(m[2] + (m[3] ?? ""));
  const font = read(
    "npm/polaris/package/dist/esm/src/themes/base/font.mjs",
  ).replace(/\s+/g, " ");
  const val = (k) => {
    const a = font.match(
      new RegExp(`'${k}': \\{ value: (?:size\\[(\\d+)\\]|'([^']+)')`),
    );
    return a ? (a[1] ? sizes[a[1]] : px(a[2])) : null;
  };
  const base = parse(f),
    mob = {
      ...base,
      ...parse("npm/polaris/package/dist/esm/src/themes/light-mobile.mjs"),
    };
  for (const [set, t] of [
    [
      "desktop",
      base,
    ],
    [
      "mobile",
      mob,
    ],
  ])
    for (const k of Object.keys(base).filter((k) => k.endsWith("-font-size"))) {
      const n = k.slice(5, -10);
      const size = val(t[k]);
      add(
        "Polaris",
        set,
        n,
        size,
        val(t[`text-${n}-font-line-height`]),
        val(t[`text-${n}-font-weight`]),
        val(t[`text-${n}-font-letter-spacing`]) / size,
        f,
      );
    }
}
{
  const f = "npm/cloudscape-tokens/package/index-visual-refresh.json",
    t = json(f).tokens;
  const v = (k) => {
    const o = t[k];
    return o ? (o.$value ?? o.value) : null;
  };
  for (const k of Object.keys(t)) {
    const m = k.match(/^font-size-((?:body|heading|display)-\w+)$/);
    if (!m) continue;
    const size = px(v(k));
    const ls = v(`letter-spacing-${m[1]}`);
    add(
      "Cloudscape",
      "web",
      m[1],
      size,
      px(v(`line-height-${m[1]}`)),
      v(`font-weight-${m[1]}`) ?? 400,
      ls === "normal" ? 0 : parseFloat(ls),
      f,
    );
  }
}
{
  const f = "raw/eui-typography.ts",
    s = read(f);
  const block = s.match(/fontScale[^{]*\{([^}]*)\}/)[1];
  for (const m of block.matchAll(/(\w+): ([\d.]+)/g)) {
    const size = 16 * m[2];
    const mult = size <= 16 ? 1.5 : 1.5 * 0.833;
    add(
      "EUI",
      "web",
      m[1],
      size,
      Math.floor(Math.round(size * mult) / 4) * 4,
      null,
      null,
      f,
    );
  }
}
{
  const f = "npm/radix/package/tokens/base.css",
    s = read(f);
  const g = (k) => s.match(new RegExp(`--${k}: (?:calc\\()?(-?[\\d.]+)`))?.[1];
  for (let i = 1; i < 10; i++) {
    add(
      "Radix Themes",
      "text",
      `text-${i}`,
      g(`font-size-${i}`),
      g(`line-height-${i}`),
      400,
      g(`letter-spacing-${i}`),
      f,
    );
    add(
      "Radix Themes",
      "heading",
      `heading-${i}`,
      g(`font-size-${i}`),
      g(`heading-line-height-${i}`),
      700,
      g(`letter-spacing-${i}`),
      f,
    );
  }
}
{
  const f = "npm/tailwind/package/theme.css",
    s = read(f);
  for (const m of s.matchAll(
    /--text-([\w]+): ([\d.]+)rem;\s*--text-\1--line-height: ([^;]+);/g,
  )) {
    const e = m[3].match(/calc\(([\d.]+) \/ ([\d.]+)\)/);
    add(
      "Tailwind",
      "web",
      m[1],
      m[2] * 16,
      m[2] * 16 * (e ? e[1] / e[2] : +m[3]),
      null,
      null,
      f,
    );
  }
}
{
  const f = "https://vercel.com/geist/typography";
  for (const r of JSON.parse(fs.readFileSync(GEIST, "utf8"))) {
    const n = r.match(/^\.text-([\w-]+) \{/)?.[1];
    const z = r.match(/font-size: ([\d.]+)px/)?.[1],
      l = r.match(/[^-]line-height: ([\d.]+)px/)?.[1],
      t = r.match(/[^-]letter-spacing: (-?[\d.]+)px/)?.[1],
      w = r.match(/--font-weight-(\w+)/)?.[1];
    if (n && z) add("Geist", "web", n, z, l, WN[w] ?? 400, (t ?? 0) / z, f);
  }
}
{
  const f = "npm/govuk/package/dist/govuk/settings/_typography-responsive.scss",
    s = read(f).split("$govuk-typography-scale")[1];
  for (const m of s.matchAll(/\n  (\d+): \(([\s\S]*?)\n  \)/g))
    for (const [b, set] of [
      [
        "null",
        "small screen",
      ],
      [
        "tablet",
        "desktop",
      ],
      [
        "print",
        "print, pt",
      ],
    ]) {
      const q = m[2].match(
        new RegExp(
          `${b === "tablet" && !m[2].includes("tablet: (") ? "null" : b}: \\(\\s*font-size: ([\\d.]+)(?:px|pt),\\s*line-height: ([\\d.]+)(px|pt)?`,
        ),
      );
      if (q)
        add(
          "GOV.UK",
          set,
          m[1],
          q[1],
          q[3] ? q[2] : q[1] * q[2],
          null,
          null,
          f,
        );
    }
}
{
  const d = "npm/uswds/package/packages/uswds-core/src/styles/",
    S = {},
    L = {};
  for (const m of read(d + "tokens/font/type-scale.scss").matchAll(
    /"?(\w+)"?: (\d+)px/g,
  ))
    S[m[1]] = +m[2];
  for (const m of read(d + "tokens/font/line-height.scss").matchAll(
    /(\d): ([\d.]+)/g,
  ))
    L[m[1]] = +m[2];
  const s = read(d + "settings/_settings-typography.scss");
  for (const m of s.matchAll(/\$theme-type-scale-(\w+): "?(\w+)"? !default/g)) {
    const size = S[m[2]];
    add(
      "USWDS",
      "theme default",
      m[1],
      size,
      m[1] === "sm"
        ? size * L[s.match(/\$theme-body-line-height: (\d)/)[1]]
        : null,
      null,
      null,
      d + "settings/_settings-typography.scss",
    );
  }
}
{
  const f = "npm/guardian/package/dist/foundations/__generated__/typography.js",
    s = read(f).replace(/\s+/g, " ");
  for (const m of s.matchAll(
    /const (\w+)Object = \{ fontFamily: '[^']*', fontSize: "([\d.]+)rem", lineHeight: ([\d.]+), fontWeight: (\d+), fontStyle: "(\w+)"/g,
  ))
    if (m[5] === "normal")
      add(
        "Guardian Source",
        "web",
        m[1],
        m[2] * 16,
        m[2] * 16 * m[3],
        m[4],
        null,
        f,
      );
}
fs.writeFileSync(OUT, JSON.stringify(rows, null, 1));
const by = {};
for (const r of rows) (by[r.system + " / " + r.set] ??= []).push(r);
for (const [k, v] of Object.entries(by))
  console.log(
    `${k} (${v.length}): ` +
      v
        .map(
          (r) =>
            `${r.style} ${r.size}/${r.line ?? "?"} w${r.weight ?? "-"} t${r.tracking ?? "-"}`,
        )
        .join("; ")
        .slice(0, 1500),
  );
