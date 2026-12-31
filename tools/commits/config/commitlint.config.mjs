// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

import process from "node:process";

const endingPunctuation = /[.,;:!?](?: \(#[0-9]+\))?$/u;
const headerLimit = 92;
const isTitle = process.env.MONAD_LINT_PR_TITLE === "1";
const oldScope =
  "fix(monad-yamlfmt): accept a file that ends with a block scalar (#300)";
const pullRequestNumber = / \(#[0-9]+\)$/u;

export default {
  defaultIgnores: !isTitle,
  extends: [
    "@commitlint/config-conventional",
  ],
  helpUrl:
    "https://github.com/andreaaazo/monad/blob/main/CONTRIBUTING.md#names",
  ignores: [
    (message) => !isTitle && message.split("\n", 1)[0] === oldScope,
  ],
  plugins: [
    {
      rules: {
        "header-max-length-without-number": (parsed, _when, limit) => {
          const { length } = (parsed.header ?? "").replace(
            pullRequestNumber,
            "",
          );

          return [
            length <= limit,
            `Header must not be longer than ${limit} characters, to leave room for the number of the pull request, current length is ${length}`,
          ];
        },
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
    "body-max-line-length": [
      0,
    ], // GitHub adds a line with the name and address of each author
    "header-max-length-without-number": [
      2,
      "always",
      headerLimit,
    ], // GitHub adds " (#1234)" to the title
    "scope-empty": [
      2,
      "never",
    ], // Scope () is required
    "scope-enum": [
      2,
      "always",
      [
        "armorer",
        "checks",
        "commits",
        "deps",
        "maps",
        "mise",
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
