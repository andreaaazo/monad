// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

import commitlint from "./commitlint.config.mjs";

const [, , maxHeaderLength] =
  commitlint.rules["header-max-length-without-number"];
const [, , scopes] = commitlint.rules["scope-enum"];

export default {
  allowCustomScopes: false,
  allowEmptyScopes: false,
  maxHeaderLength,
  messages: {
    scope: "Denote the SCOPE of this change:",
  },
  scopes,
  skipQuestions: [
    "body",
    "breaking",
    "footerPrefix",
    "footer",
  ],
  upperCaseSubject: false,
};
