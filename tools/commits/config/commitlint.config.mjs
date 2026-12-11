// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

import process from "node:process";

const endingPunctuation = /[.,;:!?](?: \(#[0-9]+\))?$/u;

export default {
  defaultIgnores: process.env.MONAD_LINT_PR_TITLE !== "1",
  extends: [
    "@commitlint/config-conventional",
  ],
  plugins: [
    {
      rules: {
        "subject-no-ending-punctuation": (parsed) => {
          const { subject } = parsed;
          if (!subject) {
            return [
              true,
            ];
          }

          return [
            !endingPunctuation.test(subject),
            `Subject "${subject}" must not end with punctuation`,
          ];
        },
      },
    },
  ],
  rules: {
    "scope-empty": [
      2,
      "never",
    ], // Scope () is required
    "scope-enum": [
      2,
      "always",
      [
        "checks",
        "commits",
        "deps",
        "mise",
        "monad-yamlfmt",
        "monados",
        "readme",
        "repo",
      ],
    ], // Scope must name a module of the repo
    "subject-case": [
      2,
      "always",
      "lower-case",
    ], // Subject must be lower-case
    "subject-full-stop": [
      0,
      "never",
      ".",
    ], // Subject must not have dots punctuation
    "subject-no-ending-punctuation": [
      2,
      "always",
    ], // Subject must not end with punctuation
  },
};
