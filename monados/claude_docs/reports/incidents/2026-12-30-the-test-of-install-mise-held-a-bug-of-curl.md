<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Incident the test of install-mise held a bug of curl, 2026-12-30

- Skill: /sre-indaga
- Commit: `d772c9ad`.
- Severity: SEV 3: `task verify` red on one PC of the owner, with curl 8.24.0; CI and `main` stay green.

## Summary

- `test_a_refusal_with_a_long_wait_is_no_file` wanted curl to exit 0 after a refusal. That was a bug of curl, cured in
  8.24.0.
- `../scripts/ci/install-mise` is right with both: it takes only exit 0 with status 200.
- The test now holds what the installer promises, not the code of curl. Shipped with this report.

## Root cause

1. The server answers 429 with `Retry-After: 3600`, past `--retry-max-time 120`: curl gives up at once, and the test
   wanted `exit 0, status 429` (`test_install_mise.py:174`, verified).
2. Up to 8.23.0, `retrycheck()` of `src/tool_operate.c` lost the error there. curl/curl `72a60452` returns it: exit 22.
   It is in the tag `curl-8_24_0`, not in `curl-8_23_0` (verified).
3. The docs of curl already promised 22 with `--fail` (`docs/cmdline-opts/fail.md`, `curl-8_18_0`).
4. Root: #393 wrote into the test what a trial had shown, not what curl promises.

- Trigger: a PC with curl 8.24.0. curl comes from the machine, so its version moves alone.
- The skill: `/devops-implementa` (#393), a row in "Escapes". Proposed for its `SKILL.md`, after "A rule that a script
  decides by": "A test holds of a tool of the machine only what its documentation promises: what a trial shows beyond
  it is the script's to survive, never the test's to assert." Waits for the user.

## Fix

Drivers: 1, green with every curl; 2, each promise of the installer is held; 3, essential.

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| Status quo | no, red with 8.24.0 | the requests are not counted | yes |
| Take 0 or 22 | yes, until a third | the same | a list of versions |
| Pin curl | yes | the same | a tool more, for one line |
| **No code of curl** | yes (trial) | yes: exit 69, one request, no file, status and retries said | a line more |

- **It loses** nothing the script promises: a person still reads the code in the message, and the test of the refusal
  that lasts holds 22, which curl documents.
- **Runner-up**: a pinned curl, if more than one test falls with a new version. **Door**: two-way.
- **Risk**: another test holds the code of a tool of the machine. In the whole repository curl is called here alone; the
  others are 1 of `diff`, 124 of `timeout`, 126 and 137 of the shell, all documented, or of pinned tools. The
  270 tests of the scripts pass with git 2.56.1, bash 5.3p20, GNU coreutils 9.12 and curl 8.24.0 too.
- **Replayed**: the failing run ends green, since its message holds `status 429` and `retries: 0`.
- **Confirmation**: the test itself.

Actions, both decided by the manager session, for the user:

1. The test drops the code of curl and counts one request. Done.
2. No other test changes. Done.

## Regression test

Unit, the same test. With curl 8.24.0 it is red before and green after; with 8.18.0 and 8.23.0, green both times.

## Independent critique

- Level: light, because it is a SEV 3 whose fix touches no critical part of `claude_docs/overview.md`.

## Sources

- `gh`: curl/curl `72a60452` (2026-11-09), the comparisons with its two tags, `fail.md`; 2026-12-30.
- curl 8.18.0 of the machine, 8.23.0 and 8.24.0 of the Nix store.
- Not verified: the run on the other PC, known by its message; its system.
