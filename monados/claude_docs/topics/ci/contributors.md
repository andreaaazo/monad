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
- In the browser the message GitHub proposes stays, since a browser cannot amend it: the
  title is right or edited. GitHub signs that commit.
- `../.github/PULL_REQUEST_TEMPLATE.md` says how to write the title, in a comment that the
  pull request does not show.
- Each run of CI on a pull request from a fork waits for the owner's approval
  (`claude_docs/topics/ci/github.md`), and its token only reads.
- "Setup" lists what the repository does not pin: `libatomic.so.1` for Node.js, the
  libraries of Chrome. No binary of mise was tried on NixOS.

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

## The title and the messages

- A pull request is judged by its title alone (ADR 0184): the squash takes the title and
  no message.
- `task lint:commits` lints the message of each commit that `main` holds, with commitlint
  and the rules of `../tools/commits/config/commitlint.config.mjs`: a change of a rule
  must fit the history. Warnings fail, and a shallow clone is refused.
- `main` is that of `upstream`, or else of `origin`, which in a fork can be old or hold
  unsigned commits. For the others it says how many it did not judge. Before a push to
  `main` with no pull request, `task lint:commits -- --all` judges every message.
- No rule reads the length of a body: GitHub can add a `Co-authored-by` for each author, one
  of 86 characters on #492, and `main` cannot be amended.
- Then it names each of the others without a signature: a fork takes it, and GitHub refuses
  it only at the merge (`required-signed-commits.md`,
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
- That the token of `monad-settings` sees the text of the squash by GraphQL, as a user who
  only reads does, is not proved: the first run of Settings after 2027-01-04 says so.
- Who merges can still change the text in the box of GitHub: `main` is then red, for good.
- The types and scopes in "Names" of `../CONTRIBUTING.md` are a copy of commitlint's that
  no check compares.
- No check holds a form to the schema of GitHub. The five files are valid by the one of
  SchemaStore (trial, 2026-12-30); a broken form says so on its page on GitHub.
- A signature with a key or an address GitHub does not know passes here, and is refused at
  the merge.
