// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";
import path from "node:path";

const flatten = (group, at = [], type, out = {}) => {
  const kind = group.$type ?? type;
  if ("$value" in group) {
    out[at.join(".")] = {
      type: kind,
      value: group.$value,
      words: group.$description,
    };
    return out;
  }
  for (const [name, inside] of Object.entries(group)) {
    if (name === "$root") flatten(inside, at, kind, out);
    else if (!name.startsWith("$"))
      flatten(
        inside,
        [
          ...at,
          name,
        ],
        kind,
        out,
      );
  }
  return out;
};
export const load = (folder) => {
  const document = JSON.parse(
    fs.readFileSync(path.join(folder, "armorer.resolver.json"), "utf8"),
  );
  const read = (sources) =>
    Object.assign(
      {},
      ...sources.map(({ $ref }) =>
        flatten(JSON.parse(fs.readFileSync(path.join(folder, $ref), "utf8"))),
      ),
    );
  const views = (input) => {
    let all = {};
    for (const { $ref } of document.resolutionOrder) {
      const [, kind, name] = $ref.split("/");
      if (kind === "sets") {
        const added = read(document.sets[name].sources);
        for (const each of Object.keys(added))
          if (each in all)
            throw new Error(`${each} is declared twice in the sets`);
        all = {
          ...all,
          ...added,
        };
        continue;
      }
      const { contexts, default: usual } = document.modifiers[name];
      const chosen = input[name] ?? usual;
      if (!(chosen in contexts)) throw new Error(`${name} has no ${chosen}`);
      all = {
        ...all,
        ...read(contexts[chosen]),
      };
    }
    for (const name of Object.keys(input))
      if (!(name in document.modifiers)) throw new Error(`no modifier ${name}`);
    const follow = (value, seen = []) => {
      if (typeof value === "string" && /^\{.+\}$/.test(value)) {
        const name = value.slice(1, -1);
        if (seen.includes(name)) throw new Error(`${name} names itself`);
        if (!(name in all)) throw new Error(`${name} does not exist`);
        return follow(all[name].value, [
          ...seen,
          name,
        ]);
      }
      if (Array.isArray(value)) return value.map((each) => follow(each, seen));
      if (value && typeof value === "object")
        return Object.fromEntries(
          Object.entries(value).map(([k, v]) => [
            k,
            follow(v, seen),
          ]),
        );
      return value;
    };
    return Object.fromEntries(
      Object.entries(all).map(([name, token]) => [
        name,
        {
          ...token,
          alias: typeof token.value === "string" ? token.value : undefined,
          value: follow(token.value),
        },
      ]),
    );
  };
  return {
    document,
    resolve: views,
  };
};
