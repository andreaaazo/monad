// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

import { readFileSync } from "node:fs";

const root = "/usr/local/renovate/dist/";
const { resolveConfigPresets } = await import(root + "config/presets/index.js");
const { getConfig } = await import(root + "config/defaults.js");
const { mergeChildConfig } = await import(root + "config/utils.js");
const { applyPackageRules } = await import(
  root + "util/package-rules/index.js"
);
const names = [
  [
    "github.com/chromedp/chromedp",
    "gomod",
    "go",
    "armorer/go.mod",
  ],
  [
    "github.com/chromedp/cdproto",
    "gomod",
    "go",
    "armorer/go.mod",
  ],
  [
    "github.com/google/jsonschema-go",
    "gomod",
    "go",
    "armorer/go.mod",
  ],
  [
    "github.com/go-json-experiment/json",
    "gomod",
    "go",
    "armorer/go.mod",
  ],
  [
    "github.com/google/yamlfmt",
    "gomod",
    "go",
    "tools/monad-yamlfmt/go.mod",
  ],
  [
    "github.com/chromedpx/other",
    "gomod",
    "go",
    "armorer/go.mod",
  ],
  [
    "go",
    "mise",
    "github-tags",
    "armorer/mise.toml",
  ],
  [
    "chrome-headless-shell",
    "custom.regex",
    "custom.chrome-for-testing",
    "armorer/mise.toml",
  ],
  [
    "actions/checkout",
    "github-actions",
    "github-tags",
    ".github/workflows/ci.yml",
  ],
];
for (const file of [
  "old",
  "new",
]) {
  const raw = JSON.parse(readFileSync(`/w/${file}.json`, "utf8"));
  const { config } = await resolveConfigPresets(raw).then((c) =>
    c.config
      ? c
      : {
          config: c,
        },
  );
  const base = mergeChildConfig(getConfig(), config);
  console.log("==", file);
  for (const [name, manager, datasource, packageFile] of names) {
    for (const updateType of [
      "minor",
      "major",
    ]) {
      const out = await applyPackageRules(
        {
          ...base,
          currentValue: "v0.24.8",
          datasource,
          depName: name,
          manager,
          packageFile,
          packageName: name,
          updateType,
        },
        "test",
      );
      if (updateType === "minor" || out.groupSlug !== "dependencies")
        console.log(
          updateType,
          name.padEnd(36),
          out.groupSlug,
          "| age",
          out.minimumReleaseAge,
          "| automerge",
          out.automerge,
          "| ignoreTests",
          out.ignoreTests,
          "|",
          out.semanticCommitType,
          "| enabled",
          out.enabled,
        );
    }
  }
}
