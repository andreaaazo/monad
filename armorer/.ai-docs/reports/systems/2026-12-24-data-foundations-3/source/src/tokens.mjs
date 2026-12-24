// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";

const at = (p) => new URL(`tokens/${p}`, import.meta.url);
const load = (p) => JSON.parse(fs.readFileSync(at(p), "utf8"));
const KEY = "io.github.andreaaazo.armorer";
const resolver = load("data.resolver.json"),
  MEDIA = Object.keys(resolver.modifiers.medium.contexts);
export const flat = (node, path = []) => {
  if (!("$value" in node))
    return Object.entries(node)
      .filter(([k]) => !k.startsWith("$"))
      .flatMap(([k, child]) =>
        flat(child, [
          ...path,
          k,
        ]),
      );
  const name = path.join("."),
    media = node.$extensions?.[KEY]?.media;
  for (const m of media ?? [])
    if (!MEDIA.includes(m))
      throw new Error(`${name} names a medium, ${m}, that is not one`);
  return [
    [
      name,
      {
        ...node.$value,
        media,
      },
    ],
  ];
};
export const files = (name) =>
  [
    ...resolver.sets.data.sources,
    ...resolver.modifiers.medium.contexts[name],
  ].map((s) => s.$ref);
export const resolved = (name, nodes) => {
  const found = {};
  for (const [k, v] of nodes.flatMap((n) => flat(n))) {
    if (found[k] && String(found[k].media) !== String(v.media))
      throw new Error(`${k} names two lists of media`);
    found[k] = v;
  }
  const here = Object.fromEntries(
    Object.entries(found).filter(([, v]) => !v.media || v.media.includes(name)),
  );
  return new Proxy(here, {
    get: (all, key) => {
      if (typeof key === "string" && key.includes(".") && !(key in all))
        throw new Error(`${key} has no value on a ${name}`);
      return all[key];
    },
  });
};
export const medium = (name) => resolved(name, files(name).map(load));
export const WIDTHS = [
  17.75,
  22,
  30,
  44,
  65,
];
const wide = medium("wide");
export const rem = Object.fromEntries(
  Object.entries(wide)
    .filter(([, v]) => v.unit === "rem")
    .map(([k, v]) => [
      k,
      v.value,
    ]),
);
const sheet = (name, key) => {
  const found = fs
    .readFileSync(new URL(name, import.meta.url), "utf8")
    .match(new RegExp(`--${key}: ([^;]+);`));
  if (!found) throw new Error(`${name} has no ${key}`);
  return found[1];
};
const px = (text) => Number.parseFloat(text) * 16;
const [size, line] = sheet("type.css", "data").split(" ")[1].split("/");
export const TEXT = px(size);
export const LINE = px(line);
export const FIELD = px(sheet("space.css", "page-names"));
export const MEASURE = px(sheet("space.css", "page-measure"));
export const CLAIMS = Object.fromEntries(
  [
    2,
    3,
    4,
  ].map((n) => [
    n,
    {
      size: px(sheet("type.css", `claim-${n}-size`)),
      track: Number.parseFloat(sheet("type.css", `claim-${n}-track`)),
    },
  ]),
);
const css = (tokens) =>
  Object.entries(tokens)
    .map(([k, v]) => `--${k.replaceAll(".", "-")}: ${v.value}${v.unit};`)
    .join(" ");

if (import.meta.filename === process.argv[1]) {
  const hide =
      "position: absolute; width: 1px; height: 1px; overflow: clip; clip-path: inset(50%);",
    ends = (n) =>
      `  ${n} .d-value:not(.mid) { ${hide} }\n  ${n} .d-ends { display: block; }\n  ${n} .d-name { margin-top: 0; }`,
    lift = (n) =>
      `  ${n}.mid { left: calc(-1 * var(--back) * 100%); right: auto; min-width: 0; --v: var(--lift); }`,
    far = (n) => `  ${n}.mid { --v: var(--far); }`,
    tag = "SPDX";
  fs.writeFileSync(
    new URL("measures.css", import.meta.url),
    `${[
      `/* ${tag}-FileCopyrightText: 2026 Andrea Zorzi */`,
      `/* ${tag}-License-Identifier: AGPL-3.0-or-later */`,
      `.page { ${css(wide)} }`,
      `@media print { .page { ${css(medium("sheet"))} } }`,
      ends(".never").replaceAll("  .", "."),
      lift(".lift").trim(),
      ...WIDTHS.flatMap((w, i) => [
        `@container plot (min-width: ${w}rem) { .unit-${i} .d-unit { display: inline; } }`,
        `@container plot (max-width: ${w - 0.05}rem) {\n${ends(`.all-${i}`)}\n${lift(`.lift-${i}`)}\n  .d-small-${i} { --thick: var(--slim); --cut: var(--data-run-small-gap); }\n}`,
      ]),
      `@container plot (min-width: ${WIDTHS[1]}rem) {\n${far(".lift")}\n}`,
      ...WIDTHS.flatMap((w, i) =>
        w > WIDTHS[1]
          ? [
              `@container plot (${WIDTHS[1]}rem <= width < ${w}rem) {\n${far(`.lift-${i}`)}\n}`,
            ]
          : [],
      ),
    ].join("\n")}\n`,
  );
}
