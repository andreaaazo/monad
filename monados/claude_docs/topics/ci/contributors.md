<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The contributors

What a person with no access meets, from a fork to the merge, and the messages of the
commits. A part of `claude_docs/topics/ci.md`.

## The path

- `../CONTRIBUTING.md` has one path for all: `origin` is the fork, `upstream` this
  repository. The owner, who cannot fork it, clones it and adds the same `upstream`.
  Rejected: a second page for forks, whose copy drifts.
- In the browser the message is written before the commit, with no description: a browser
  cannot amend it, and a line over 100 characters is refused. GitHub signs that commit.
- `../.github/PULL_REQUEST_TEMPLATE.md` says how to write the title, in a comment that the
  pull request does not show.
- Each run of CI on a pull request from a fork waits for the owner's approval
  (`claude_docs/topics/ci/github.md`), and its token only reads.
- "Setup" lists what the repository does not pin: `libatomic.so.1` for Node.js, the
  libraries of Chrome, a C compiler for deadnix and statix, which cargo builds,
  `libmagic.so.1` for REUSE, and curl 8.16.0 for `../scripts/ci/test_install_mise.py`.

## The issues

- Four forms in `../.github/ISSUE_TEMPLATE/`: a fault of monadOS, of Armorer, of working on
  the code, and an idea. Each asks only the version, the steps, and what was expected.
  `config.yml` shuts out a blank issue, but for who can write, and links the private report.
- A form sets the labels, with no script: `fix` or `feat`, `monados` or `armorer`, and
  `needs-triage`, which the owner takes off once decided. The product of an idea is a
  question of its form, since a form cannot set a label by an answer.
- Rejected: the native types Bug and Feature, a second word for `fix` and `feat` (the
  manager session, for the user); a job that labels, for a new event and a token.
- GitHub drops, in silence, a label it does not have, so `task check` fails on one that
  `../.github/settings.json` lacks (`claude_docs/topics/ci/checks.md`, "The maps").
- The formatter sorts the keys of a form, `body` first: so are those of mochajs/mocha,
  whose forms work and label the issue of a stranger (read 2026-12-30).

## Commit messages

- `task lint:commits` lints every commit of the history with commitlint and the rules of
  `../tools/commits/config/commitlint.config.mjs`. Warnings fail, and a shallow clone is
  refused.
- Then it names each commit without a signature that is not in the `main` of `upstream`, or
  else of `origin`, which in a fork can hold unsigned ones: a fork takes it, and GitHub refuses it only at the merge (`required-signed-commits.md`,
  github/docs `4810584f`). It reads the header `gpgsig`: `%G?` of git says `N` of a signed
  commit too when `gpg.ssh.allowedSignersFile` is not set (trial).
- The commit that GitHub makes to test a merge is signed (`git/commits` of a
  `refs/pull/N/merge`), so CI needs no exception.
- Its errors link `../CONTRIBUTING.md`, and `../tools/commits/scripts/test_lint.py` fails
  when the section they name is gone.
- A header holds 92 characters without the ` (#N)` of a squash commit; its scope is
  required and names a module.
- `task lint:title` lints the title of a pull request as the header of its squash commit,
  with `PR_NUMBER` also `TITLE (#NUMBER)`, then reads its type with
  `../tools/commits/scripts/type`, the parse Labels runs after the merge.
- That parse takes the lower-case word before `(`, as commitlint does on every title it
  accepts (pinned source, `conventional-changelog-conventionalcommits`).
- The title passes through `PR_TITLE`: Task runs the templates in
  `CLI_ARGS`, so after `--` it would be linted with its `{{…}}` already run (trial).

## Open points

- No pull request ever came from a fork: the whole path is proved only when an account
  with no access merges a typo, GitGuardian's check included.
- Commits lints each message, though the squash may keep only the title: from 2027-01-04
  the squash takes the title and no body, and CI lints the title alone.
- The types and scopes in "Names" of `../CONTRIBUTING.md` are a copy of commitlint's that
  no check compares.
- No check holds a form to the schema of GitHub. The five files are valid by the one of
  SchemaStore (trial, 2026-12-30); a broken form says so on its page on GitHub.
- A signature with a key or an address GitHub does not know passes here, and is refused at
  the merge.
