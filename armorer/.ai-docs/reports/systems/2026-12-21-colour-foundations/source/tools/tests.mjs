// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

import { execFileSync } from "node:child_process";
import {
  cpSync,
  mkdirSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import { loadResolver, resolveTokens } from "../src/resolve.mjs";

const root = new URL("..", import.meta.url).pathname,
  results = [];
const test = (name, fn) => {
  try {
    fn();
    results.push([
      "PASS",
      name,
    ]);
  } catch (e) {
    results.push([
      "FAIL",
      name + ": " + e.message,
    ]);
  }
};
const eq = (a, b, tol, m) => {
  if (Math.abs(a - b) > tol) throw new Error(`${m}: ${a} != ${b}`);
};
const prim = JSON.parse(
  readFileSync(root + "tokens/primitive.tokens.json", "utf8"),
).primitive;
test("the five brand colours equal the Figma cards", () => {
  const cards = {
    accent: [
      0.664587963,
      0.094639557,
      58.81,
    ],
    paper: [
      0.9934,
      0.00448,
      314.81,
    ],
    primary: [
      0.709587963,
      0.176901996,
      298.81,
    ],
    secondary: [
      0.619587963,
      0.072021312,
      273.81,
    ],
    void: [
      0.1015,
      0.0087,
      273.81,
    ],
  };
  for (const [k, v] of Object.entries(cards))
    prim.brand[k].$value.components.forEach((c, i) => {
      if (c !== v[i]) throw new Error(`brand.${k}[${i}] ${c} != ${v[i]}`);
    });
});
test("each neutral lies on the rule (parameters as literals)", () => {
  for (const [s, t] of Object.entries(prim.neutral)) {
    const [L, C, H] = t.$value.components;
    if (L !== Number(s) / 100) throw new Error(`neutral.${s} has L ${L}`);
    const h = 273.81 + (41 * (L - 0.1015)) / 0.8919;
    const c =
      L <= 0.4
        ? 0.0087 + ((0.019 - 0.0087) * (L - 0.1015)) / (0.4 - 0.1015)
        : 0.019 + ((0.00448 - 0.019) * (L - 0.4)) / (0.9934 - 0.4);
    eq(H, h, 0.005, `H of neutral.${s}`);
    eq(C, c, 0.00005, `C of neutral.${s}`);
  }
});
test("each name follows the grammar", () => {
  const views = JSON.parse(readFileSync(root + "out/views.json", "utf8"));
  const role =
    /^color\.(surface|text|border|mark|focus|action|state|data)\.[a-z]+(\.[1-9])?(\.(hover|pressed))?$/;
  for (const bad of [
    "color.state.error.pressed.hover",
    "color.surface.raised.selected",
    "color.data.series.one",
    "color.hue.violet",
  ])
    if (role.test(bad)) throw new Error(`grammar accepts ${bad}`);
  for (const k of Object.keys(views.light))
    if (!role.test(k)) throw new Error(`role ${k}`);
  const p =
    /^primitive\.(brand\.(primary|secondary|accent|void|paper)|neutral\.\d{1,2}|chromatic\.\d{1,3}\.\d{1,2})$/;
  const walk = (n, path) =>
    n.$value
      ? p.test(path) ||
        (() => {
          throw new Error(`primitive ${path}`);
        })()
      : Object.entries(n)
          .filter(([k]) => !k.startsWith("$"))
          .forEach(([k, v]) => walk(v, path + "." + k));
  walk(prim, "primitive");
});
test("the CSS exposes roles only, never a primitive", () => {
  const css = readFileSync(root + "out/armorer.css", "utf8");
  if (/--primitive/.test(css) || !/--color-surface-page/.test(css))
    throw new Error("primitive exposed or role missing");
});
test("generation is byte for byte the same on a second run", () => {
  const before = [
    "armorer.css",
    "views.json",
    "permutations.json",
  ].map((f) => readFileSync(root + "out/" + f, "utf8"));
  execFileSync(process.execPath, [
    root + "src/generate.mjs",
  ]);
  [
    "armorer.css",
    "views.json",
    "permutations.json",
  ].forEach((f, i) => {
    if (readFileSync(root + "out/" + f, "utf8") !== before[i])
      throw new Error(f);
  });
});
const neg = (name, mutate, expect) =>
  test(`the resolver refuses ${name}`, () => {
    const dir = root + "work/neg/";
    rmSync(dir, {
      force: true,
      recursive: true,
    });
    mkdirSync(dir, {
      recursive: true,
    });
    cpSync(root + "tokens", dir, {
      recursive: true,
    });
    mutate(dir);
    try {
      const r = loadResolver(dir + "armorer.resolver.json");
      for (const theme of [
        "light",
        "dark",
      ])
        for (const context of [
          "evidence",
          "product",
          "brand",
        ])
          resolveTokens(r, {
            context,
            theme,
          });
    } catch (e) {
      if (!e.message.includes(expect))
        throw new Error(`threw "${e.message}", expected "${expect}"`);
      return;
    }
    throw new Error("did not throw");
  });
const edit = (dir, file, fn) => {
  const p = dir + file,
    o = JSON.parse(readFileSync(p, "utf8"));
  fn(o);
  writeFileSync(p, JSON.stringify(o));
};
neg(
  "an alias to a missing token",
  (d) =>
    edit(d, "theme/light.tokens.json", (o) => {
      o.color.surface.page.$value = "{primitive.neutral.97}";
    }),
  "alias to a missing token",
);
neg(
  "a default outside its contexts",
  (d) =>
    edit(d, "armorer.resolver.json", (o) => {
      o.modifiers.theme.default = "sepia";
    }),
  "is not one of its contexts",
);
neg(
  "a reference to a missing modifier",
  (d) =>
    edit(d, "armorer.resolver.json", (o) => {
      o.resolutionOrder[1].$ref = "#/modifiers/nope";
    }),
  "invalid reference",
);
neg(
  "a missing file",
  (d) =>
    edit(d, "armorer.resolver.json", (o) => {
      o.modifiers.theme.contexts.dark[0].$ref = "theme/dusk.tokens.json";
    }),
  "missing file",
);
neg(
  "a circular alias",
  (d) =>
    edit(d, "theme/light.tokens.json", (o) => {
      o.color.surface.page.$value = "{color.surface.raised}";
      o.color.surface.raised.$value = "{color.surface.page}";
    }),
  "circular alias",
);
neg(
  "another version",
  (d) =>
    edit(d, "armorer.resolver.json", (o) => {
      o.version = "2026.01";
    }),
  "version must be 2025.10",
);
neg(
  "a $ref value in a token",
  (d) =>
    edit(d, "theme/light.tokens.json", (o) => {
      o.color.surface.page.$value = {
        $ref: "#/primitive/neutral/96/$value",
      };
    }),
  "unsupported: a $ref value",
);
neg(
  "$extends",
  (d) =>
    edit(d, "theme/light.tokens.json", (o) => {
      o.color.text.$extends = "{color.surface}";
    }),
  "unsupported: $extends",
);
neg(
  "an unknown $ name",
  (d) =>
    edit(d, "theme/light.tokens.json", (o) => {
      o.color.surface.$x = {
        $value: "{primitive.neutral.96}",
      };
    }),
  "unknown property $x",
);
neg(
  "an inline object without name and type",
  (d) =>
    edit(d, "armorer.resolver.json", (o) => {
      o.resolutionOrder.push({
        sources: [],
      });
    }),
  "needs a name and a type",
);
neg(
  "a circular set",
  (d) =>
    edit(d, "armorer.resolver.json", (o) => {
      o.sets.loop = {
        sources: [
          {
            $ref: "#/sets/loop",
          },
        ],
      };
      o.resolutionOrder.unshift({
        $ref: "#/sets/loop",
      });
    }),
  "circular reference",
);
test("the resolver refuses an input for no modifier, even a name of Object", () => {
  const r = loadResolver(root + "tokens/armorer.resolver.json");
  for (const inp of [
    {
      constructor: "x",
    },
    {
      theme: "toString",
    },
  ]) {
    try {
      resolveTokens(r, inp);
    } catch (e) {
      if (!/input/.test(e.message)) throw new Error(`threw "${e.message}"`);
      continue;
    }
    throw new Error(`accepted ${JSON.stringify(inp)}`);
  }
});
test("an override beside $ref replaces its key shallowly, as Example 12 of the Resolver", () => {
  const dir = root + "work/neg/";
  rmSync(dir, {
    force: true,
    recursive: true,
  });
  cpSync(root + "tokens", dir, {
    recursive: true,
  });
  edit(dir, "armorer.resolver.json", (o) => {
    o.modifiers.theme.contexts.light = [
      {
        $ref: "theme/light.tokens.json",
        color: {
          $type: "color",
          surface: {
            page: {
              $value: "{primitive.neutral.93}",
            },
          },
        },
      },
    ];
    o.sets.primitive.description = "base";
    o.resolutionOrder[0] = {
      $ref: "#/sets/primitive",
      description: "local",
    };
  });
  const t = resolveTokens(loadResolver(dir + "armorer.resolver.json"), {
    context: "evidence",
    theme: "light",
  });
  const roles = [
    ...t.keys(),
  ].filter((k) => k.startsWith("color."));
  if (
    roles.length !== 1 ||
    roles[0] !== "color.surface.page" ||
    t.get("color.surface.page").source !== "primitive.neutral.93"
  )
    throw new Error(`expected only the overriding role, found ${roles.length}`);
});
test("the resolver refuses an input that is not a string", () => {
  const r = loadResolver(root + "tokens/armorer.resolver.json");
  for (const inp of [
    {
      theme: [
        "dark",
      ],
    },
    {
      theme: {},
    },
    {
      theme: 1,
    },
  ]) {
    try {
      resolveTokens(r, inp);
    } catch (e) {
      if (!/not a string/.test(e.message))
        throw new Error(`threw "${e.message}"`);
      continue;
    }
    throw new Error(`accepted ${JSON.stringify(inp)}`);
  }
});
test("every permutation holds the same set of roles", () => {
  const r = loadResolver(root + "tokens/armorer.resolver.json");
  let first;
  for (const theme of [
    "light",
    "dark",
  ])
    for (const context of [
      "evidence",
      "product",
      "brand",
    ]) {
      const keys = [
        ...resolveTokens(r, {
          context,
          theme,
        }).keys(),
      ]
        .sort()
        .join();
      if (first === undefined) first = keys;
      else if (keys !== first) throw new Error(`${theme}/${context} differs`);
    }
});
neg(
  "a modifier with one context",
  (d) =>
    edit(d, "armorer.resolver.json", (o) => {
      delete o.modifiers.theme.contexts.dark;
      o.modifiers.theme.default = "light";
    }),
  "two or more contexts",
);
test("a change of resolution order is seen", () => {
  const dir = root + "work/neg/";
  rmSync(dir, {
    force: true,
    recursive: true,
  });
  cpSync(root + "tokens", dir, {
    recursive: true,
  });
  edit(dir, "armorer.resolver.json", (o) => {
    o.resolutionOrder = [
      o.resolutionOrder[0],
      o.resolutionOrder[2],
      o.resolutionOrder[1],
    ];
  });
  const a = resolveTokens(loadResolver(root + "tokens/armorer.resolver.json"), {
    context: "brand",
    theme: "light",
  });
  const b = resolveTokens(loadResolver(dir + "armorer.resolver.json"), {
    context: "brand",
    theme: "light",
  });
  const diff = [
    ...a.keys(),
  ].filter(
    (k) => JSON.stringify(a.get(k).$value) !== JSON.stringify(b.get(k).$value),
  );
  if (diff.length === 0) throw new Error("no difference seen");
});
for (const [s, n] of results) console.log(s, n);
console.log(
  results.filter((r) => r[0] === "PASS").length,
  "of",
  results.length,
  "pass",
);
process.exit(results.some((r) => r[0] === "FAIL") ? 1 : 0);
