// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

import process from "node:process";

export default {
  // Git-generated messages can be ignored in history. PR titles must follow the rules.
  defaultIgnores: process.env.MONAD_LINT_PR_TITLE !== "1",
  // Custom plugin to enforce that the subject does not end with punctuation
  plugins: [
    {
      rules: {
        "subject-no-ending-punctuation": (parsed) => {
          const { subject } = parsed;
          if (!subject) return [true];

          // GitHub appends the PR number to squash commit headers.
          const endsWithPunctuation = /[.,;:!?](?: \(#[0-9]+\))?$/u.test(
            subject,
          );

          return [
            !endsWithPunctuation,
            `Subject "${subject}" must not end with punctuation`,
          ];
        },
      },
    },
  ],

  extends: ["@commitlint/config-conventional"],
  rules: {
    "scope-empty": [2, "never"], // Scope () is required
    "subject-case": [2, "always", "lower-case"], // Subject must be lower-case
    "subject-full-stop": [0, "never", "."], // Subject must not have dots punctuation
    "subject-no-ending-punctuation": [2, "always"], // Subject must not end with punctuation
  },
};
