<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Sources

How Claude reads the documentation of today: at its origin, at the version the repo
pins, and only the lines it needs (principle 15). Every skill reads its sources this
way (the user decided, ADR 0100).

## Rules

- At the origin, never a copy or a summary: the pinned nixpkgs for NixOS, the source of
  a program at the version nixpkgs packages, the repo of an action or a tool at the
  commit or version the repo pins. The latest release only tells what changed since.
- Only the lines needed enter the context: find the file, then print its lines with
  `grep -n` or `sed -n`. Never a whole file.
- Read only: nothing here writes, on the PC or on a forge.
- No `WebFetch`, and no subagent that reads the web for you: every skill removes
  `WebFetch` (`disallowed-tools`), and the subagents a skill may launch (ADR 0100) read
  as this file says. On 2026-12-16 two web reads through subagents cost 60,082 and
  96,252 tokens and returned a summary, while the rule on pinning actions, read with
  `gh`, entered the context as 233 bytes out of the 37,280 of its page.
- `WebSearch` finds where a source lives, and never stands for it. A skill names the
  few sources that are nowhere but on the web.
- Every claim names its source: the path and line, the version, tag or commit read, and
  its date.

## The pinned nixpkgs

From `monados/`. Nothing here writes, `flake.lock` included; verified on 2026-12-16.

- Its path:
  `nix --extra-experimental-features 'nix-command flakes' eval --raw --inputs-from path:. nixpkgs#path`.
- An option, at its declaration: `grep -rn 'NAME' "$NIXPKGS/nixos/modules/AREA/"`, then
  `sed -n 'A,Bp'` for its type, default and description.
- A package, with the same `nix ... eval --raw --inputs-from path:.`:
  - `nixpkgs#PKG.version`, the version it packages;
  - `nixpkgs#PKG.meta.position`, the file and line of its expression, after `-source/`;
  - `nixpkgs#PKG.src.url`, the forge and the tag of its source, which say where to read
    its documentation.

## Two revisions of an input

For a change to `flake.lock`, such as a pull request of Renovate. From `monados/`;
verified on 2026-12-16 on two revisions of nixpkgs that the repo pinned. Only the store
is written, by the fetch.

- The revision of an input: `jq -r '.nodes[.nodes.root.inputs.nixpkgs].locked.rev' flake.lock`,
  on the file before and after (`git show BASE:monados/flake.lock`, or the branch of
  the pull request).
- The source of a revision:
  `nix --extra-experimental-features 'nix-command flakes' eval --raw "github:NixOS/nixpkgs/REV#path"`.
- The modules that changed:
  `diff --recursive --brief -- "$OLD/nixos/modules" "$NEW/nixos/modules"`. Keep those
  that declare an option monados sets (`grep` its name in `modules/`, `core/` and
  `roles/`), then read each with `diff --unified`.
- The release notes that changed: `diff --unified` on
  `nixos/doc/manual/release-notes/rl-<release>.section.md` of both.
- A package of the hosts at each revision: `"github:NixOS/nixpkgs/REV#PKG.version"`, with
  the same `nix ... eval --raw`.

## GitHub, through `gh`

- First `gh auth status`. When `gh` is not logged in, stop, and tell the user to run
  `! gh auth login`.
- Every `gh api` call is a GET: no `--method` other than `GET`, and `-f` or `-F` only
  with `--method GET`, or `gh` sends a POST.
- Find a file:
  `gh api "repos/OWNER/REPO/git/trees/REF?recursive=1" --jq '.tree[].path | select(test("PATTERN"))'`.
  When the tree of a large repo comes back truncated, list one folder:
  `gh api "repos/OWNER/REPO/contents/DIR?ref=REF" --jq '.[].name'`.
- Read its lines:
  `gh api -H 'Accept: application/vnd.github.raw' "repos/OWNER/REPO/contents/PATH?ref=REF" | grep -n -i -C 3 'TERM'`,
  then `sed -n 'A,Bp'` for one section.
- The date of a source:
  `gh api "repos/OWNER/REPO/commits?path=PATH&per_page=1" --jq '.[0].commit.committer.date'`.
- A release: `gh api repos/OWNER/REPO/releases/latest --jq '.tag_name, .published_at'`;
  its notes,
  `gh release view TAG -R OWNER/REPO --json body --jq .body | grep -n -i 'TERM'`; its
  full commit, `gh api repos/OWNER/REPO/commits/TAG --jq .sha`.
- Announcements:
  `gh issue list -R OWNER/REPO --label LABEL --limit 10 --json title,createdAt`.

## Other forges

- GitLab, such as `gitlab.freedesktop.org` for PipeWire: a file at a tag,
  `curl -fsSL "https://HOST/OWNER/REPO/-/raw/TAG/PATH" | grep -n -i -C 3 'TERM'`; a
  folder,
  `curl -fsSL "https://HOST/api/v4/projects/OWNER%2FREPO/repository/tree?ref=TAG&path=DIR" | jq -r '.[].name'`.
  Verified on PipeWire 1.6.11 on 2026-12-16.
- Any other forge: the raw file of the tag that `src.url` names, read the same way.
  When none can be read raw, `WebSearch` finds the page, and the claim is marked "not
  verified".
