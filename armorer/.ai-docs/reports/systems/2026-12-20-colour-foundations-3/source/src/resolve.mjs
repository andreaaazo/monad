// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { existsSync, readFileSync } from "node:fs";
import { dirname, resolve as resolvePath } from "node:path";

const fail = (msg) => {
  throw new Error(msg);
};
const own = (o, k) =>
  o !== null && typeof o === "object" && Object.hasOwn(o, k);
const readJson = (path) =>
  existsSync(path)
    ? JSON.parse(readFileSync(path, "utf8"))
    : fail(`missing file: ${path}`);
const isToken = (node) => own(node, "$value");
const tokenKeys = new Set([
  "$value",
  "$type",
  "$description",
  "$deprecated",
  "$extensions",
]);
const groupKeys = new Set([
  "$type",
  "$description",
  "$deprecated",
  "$extensions",
  "$schema",
  "$root",
]);
const isObject = (v) =>
  v !== null && typeof v === "object" && !Array.isArray(v);
const merge = (base, over) => {
  const out = {
    ...base,
  };
  for (const [k, v] of Object.entries(over))
    out[k] = isObject(v) && isObject(out[k]) ? merge(out[k], v) : v;
  return out;
};

function flatten(node, path, type, out) {
  if (own(node, "$extends"))
    fail(
      `unsupported: $extends at ${path || "the root"}; Armorer's resolver refuses it rather than ignore it`,
    );
  const groupType = node.$type ?? type;
  for (const [key, child] of Object.entries(node)) {
    if (key.startsWith("$") && key !== "$root") {
      if (!groupKeys.has(key))
        fail(`unknown property ${key} at ${path || "the root"}`);
      continue;
    }
    if (/[{}.]/.test(key)) fail(`invalid name "${key}" at ${path}`);
    const childPath = path ? `${path}.${key}` : key;
    if (isToken(child)) {
      for (const k of Object.keys(child))
        if (!tokenKeys.has(k))
          fail(`unknown property ${k} of token ${childPath}`);
      if (isObject(child.$value) && own(child.$value, "$ref"))
        fail(
          `unsupported: a $ref value at ${childPath}; Armorer's files write aliases in curly braces`,
        );
      out.set(childPath, {
        $deprecated: child.$deprecated,
        $description: child.$description,
        $type: child.$type ?? groupType ?? fail(`no $type for ${childPath}`),
        $value: child.$value,
      });
    } else if (isObject(child)) flatten(child, childPath, groupType, out);
    else fail(`not a token or a group: ${childPath}`);
  }
  return out;
}

function pointer(doc, ref) {
  return ref
    .slice(2)
    .split("/")
    .map((s) => s.replaceAll("~1", "/").replaceAll("~0", "~"))
    .reduce(
      (o, k) => (own(o, k) ? o[k] : fail(`invalid reference ${ref}`)),
      doc,
    );
}

function loadSource(source, base, doc) {
  if (!isObject(source)) fail("a source must be an object");
  if (own(source, "$ref")) {
    const { $ref: ref, ...overrides } = source;
    if (ref.startsWith("#/")) {
      const kind = ref.startsWith("#/sets/")
        ? "set"
        : ref.startsWith("#/modifiers/")
          ? "modifier"
          : fail(`reference to neither a set nor a modifier: ${ref}`);
      return {
        kind,
        name: ref.split("/")[2],
        node: merge(pointer(doc, ref), overrides),
      };
    }
    return {
      kind: "tokens",
      node: merge(readJson(resolvePath(base, ref)), overrides),
    };
  }
  return {
    kind: "tokens",
    node: source,
  };
}

export function loadResolver(path) {
  const doc = readJson(path),
    base = dirname(path);
  if (doc.version !== "2025.10")
    fail(`resolver version must be 2025.10, found ${doc.version}`);
  if (!Array.isArray(doc.resolutionOrder)) fail("resolutionOrder is required");
  for (const [name, mod] of Object.entries(doc.modifiers ?? {})) {
    const contexts = Object.keys(mod.contexts ?? {});
    if (contexts.length < 2)
      fail(`modifier ${name} needs two or more contexts`);
    if (mod.default !== undefined && !own(mod.contexts, mod.default))
      fail(
        `default "${mod.default}" of modifier ${name} is not one of its contexts`,
      );
  }
  for (const item of doc.resolutionOrder)
    if (
      !own(item, "$ref") &&
      (!own(item, "name") ||
        ![
          "set",
          "modifier",
        ].includes(item.type))
    )
      fail(
        'an inline object in resolutionOrder needs a name and a type of "set" or "modifier"',
      );
  return {
    base,
    doc,
  };
}

export function resolveTokens({ doc, base }, inputs) {
  const modifiers = doc.modifiers ?? {};
  for (const [key, value] of Object.entries(inputs)) {
    if (!own(modifiers, key)) fail(`input for no modifier: ${key}`);
    if (!own(modifiers[key].contexts, value))
      fail(`input "${value}" is not a context of modifier ${key}`);
  }
  for (const [name, mod] of Object.entries(modifiers))
    if (!own(inputs, name) && mod.default === undefined)
      fail(`no input and no default for modifier ${name}`);
  const merged = new Map();
  const addTokens = (node) =>
    flatten(node, "", undefined, new Map()).forEach((v, k) => merged.set(k, v));
  const addSources = (sources, from, stack) => {
    for (const s of sources) {
      const src = loadSource(s, base, doc);
      if (src.kind === "tokens") addTokens(src.node);
      else if (src.kind === "set") {
        if (stack.includes(src.name))
          fail(
            `circular reference: set ${[
              ...stack,
              src.name,
            ].join(" -> ")}`,
          );
        addSources(
          src.node.sources ?? fail(`set ${src.name} has no sources`),
          from,
          [
            ...stack,
            src.name,
          ],
        );
      } else fail(`${from} references a modifier, which the resolver forbids`);
    }
  };
  for (const item of doc.resolutionOrder) {
    const src = own(item, "$ref")
      ? loadSource(item, base, doc)
      : {
          kind: item.type,
          name: item.name,
          node: item,
        };
    if (src.kind === "set")
      addSources(
        src.node.sources ?? fail(`set ${src.name} has no sources`),
        `set ${src.name}`,
        [
          src.name,
        ],
      );
    else if (src.kind === "modifier") {
      const chosen = own(inputs, src.name)
        ? inputs[src.name]
        : src.node.default;
      addSources(
        src.node.contexts[chosen] ??
          fail(`context "${chosen}" is not one of modifier ${src.name}`),
        `modifier ${src.name}`,
        [],
      );
    } else addTokens(src.node);
  }
  const resolved = new Map();
  const valueOf = (path, seen = []) => {
    if (seen.includes(path))
      fail(
        `circular alias: ${[
          ...seen,
          path,
        ].join(" -> ")}`,
      );
    const token =
      merged.get(path) ??
      fail(
        `alias to a missing token: ${path}${seen.length ? ` (from ${seen[0]})` : ""}`,
      );
    const m =
      typeof token.$value === "string" && token.$value.match(/^\{([^{}]+)\}$/);
    if (!m)
      return {
        ...token,
        chain: [
          ...seen,
          path,
        ],
      };
    const target = valueOf(m[1], [
      ...seen,
      path,
    ]);
    if (target.$type !== token.$type)
      fail(`type of ${path} differs from its alias ${m[1]}`);
    return target;
  };
  for (const path of merged.keys()) {
    const r = valueOf(path);
    resolved.set(path, {
      $description: merged.get(path).$description,
      $type: r.$type,
      $value: r.$value,
      alias: r.chain.length > 1 ? r.chain[1] : null,
      source: r.chain.at(-1),
    });
  }
  return resolved;
}
