<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0033. After a reinstall, a machine skips the secrets of its old key with a warning until the release carries its new key

- Status: Accepted
- Date: 2026-12-20
- Area: `modules/secrets`
- Decided by: user

## Context

A reinstall gives a machine a new key. Until a release carries its new `key.pub`, an
update from `stable` declares the secrets of the old key, and `sops-install-secrets`
cannot open them. The review
`claude_docs/reports/reviews/2026-12-20-design-secrets-with-sops-nix-3.md` found this
against ADR 0029, which keeps a machine not enrolled free of failed units.

## Drivers

1. Verifiable, principle 11: every other failure to decrypt stays a failure.
2. Reversible, principle 17: the machine returns to normal by itself.
3. Secure, principle 16: no service starts without the secret it needs.

## Options

| Option | Verifiable | Reversible | Secure |
| --- | --- | --- | --- |
| Status quo, the unit fails | loud at every boot | normal after the release | services may start without their secret |
| The unit skipped while the machine's key differs from the declared one, with a warning at `nh os switch` and in the journal | every other error fails | normal once the release carries the new key | services needing a missing secret do not start |

## Decision

- Chosen: while the public half of `/persist/keys/age.txt` differs from the host's
  declared recipient, the secrets are skipped, not failed, and a warning says how to
  resolve it, at `nh os switch` and in the journal. Once a release carries the new key,
  the machine reads its secrets again with no step of the owner.
- Any other error of decryption fails explicitly. A service that needs a secret that is
  missing does not start.
- Details: the design that answers the review, and `claude_docs/code/modules/secrets.md`,
  once written.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| The unit fails until the release | ADR 0029 | a failed unit after every reinstall | a failed unit were wanted |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A damaged key is taken for a reinstall | the skip holds only when the key reads and its public half differs | `test:slice`, a damaged key |

## Confirmation

- `test:slice`: a matching, a different, a missing and a damaged key, and a consumer
  that stays inactive; unit tests of the condition and of `system.preSwitchChecks`.
- Written in `modules/secrets/vm-test/`, which CI runs after the merge, and, before it, in
  `modules/secrets/check-test.nix` and `tests.nix`.

## Critique

- `claude_docs/reports/reviews/2026-12-22-changes-2.md`, on its code: for a lost key the
  message sent the owner to a reinstall, which erases the disks, where a new key made in
  place is enough.

## Consequences

- The consumers of a secret depend on it, so they wait or stay down while it is skipped.

## Revisit when

- A machine must read its secrets before its new key reaches a release.
