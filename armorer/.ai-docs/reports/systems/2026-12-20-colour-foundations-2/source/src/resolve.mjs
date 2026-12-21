// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { existsSync, readFileSync } from "node:fs";
import { dirname, resolve as resolvePath } from "node:path";

const fail = (msg) => {
  throw new Error(msg);
};
const readJson = (path) =>
  existsSync(path)
    ? JSON.parse(readFileSync(path, "utf8"))
    : fail(`missing file: ${path}`);
const isToken = (node) =>
  node !== null && typeof node === "object" && "$value" in node;

function flatten(node, path, type, out) {
  const groupType = node.$type ?? type;
  for (const [key, child] of Object.entries(node)) {
    if (key.startsWith("$") && key !== "$root") continue;
    if (/[{}.]/.test(key)) fail(`invalid name "${key}" at ${path}`);
    const childPath = path ? `${path}.${key}` : key;
    if (isToken(child))
      out.set(childPath, {
        $deprecated: child.$deprecated,
        $description: child.$description,
        $type: child.$type ?? groupType ?? fail(`no $type for ${childPath}`),
        $value: child.$value,
      });
    else if (child && typeof child === "object")
      flatten(child, childPath, groupType, out);
    else fail(`not a token or a group: ${childPath}`);
  }
  return out;
}

function loadSource(source, base, doc) {
  if (source && typeof source === "object" && "$ref" in source) {
    const ref = source.$ref;
    if (ref.startsWith("#/")) {
      const target = ref
        .slice(2)
        .split("/")
        .reduce(
          (o, k) => (o && k in o ? o[k] : fail(`invalid reference ${ref}`)),
          doc,
        );
      return {
        kind: ref.startsWith("#/sets/")
          ? "set"
          : ref.startsWith("#/modifiers/")
            ? "modifier"
            : fail(`reference to neither a set nor a modifier: ${ref}`),
        name: ref.split("/")[2],
        node: target,
      };
    }
    return {
      kind: "tokens",
      node: readJson(resolvePath(base, ref)),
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
    if (mod.default !== undefined && !contexts.includes(mod.default))
      fail(
        `default "${mod.default}" of modifier ${name} is not one of its contexts`,
      );
  }
  return {
    base,
    doc,
  };
}

export function resolveTokens({ doc, base }, inputs) {
  for (const key of Object.keys(inputs))
    if (!(doc.modifiers ?? {})[key]) fail(`input for no modifier: ${key}`);
  const merged = new Map();
  const addTokens = (node) =>
    flatten(node, "", undefined, new Map()).forEach((v, k) => merged.set(k, v));
  const addSources = (sources, from) => {
    for (const s of sources) {
      const src = loadSource(s, base, doc);
      if (src.kind === "tokens") addTokens(src.node);
      else if (src.kind === "set")
        addSources(
          src.node.sources ?? fail(`set ${src.name} has no sources`),
          from,
        );
      else fail(`${from} references a modifier, which the resolver forbids`);
    }
  };
  for (const item of doc.resolutionOrder) {
    const src = loadSource(item, base, doc);
    if (src.kind === "set")
      addSources(
        src.node.sources ?? fail(`set ${src.name} has no sources`),
        `set ${src.name}`,
      );
    else if (src.kind === "modifier") {
      const mod = src.node,
        chosen =
          inputs[src.name] ??
          mod.default ??
          fail(`no input and no default for modifier ${src.name}`);
      const sources =
        mod.contexts[chosen] ??
        fail(`context "${chosen}" is not one of modifier ${src.name}`);
      addSources(sources, `modifier ${src.name}`);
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
