// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

import commitlint from "./commitlint.config.mjs";

const [, , scopes] = commitlint.rules["scope-enum"];

export default {
  allowCustomScopes: false,
  allowEmptyScopes: false,
  maxHeaderLength: 92,
  scopes,
  skipQuestions: [
    "body",
    "breaking",
    "footerPrefix",
    "footer",
  ],
  upperCaseSubject: false,
};
