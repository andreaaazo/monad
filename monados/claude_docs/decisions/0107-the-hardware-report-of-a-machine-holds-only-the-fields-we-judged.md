<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0107. The hardware report of a machine holds only the fields we judged

- Status: Accepted
- Date: 2026-12-25
- Area: `contracts/host`, `installer`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- `facter.json` is public. `redact.nix` dropped the fields it knew: a new one that
  identifies a machine would pass, all green.
- nixos-facter adds fields with no new `ReportVersion`, and Renovate merges on green. Some
  webcams write a serial-like code as their maker.
- Analysis: `claude_docs/reports/security/2026-12-25-redact.md`.

## Drivers

1. Secure (principle 16): what is published stays public.
2. Loud (principle 11): a field left out is named.
3. Essential (principle 10).

## Options

| Option | Secure | Loud | Essential |
| --- | --- | --- | --- |
| Status quo, drop what is known | `uuid` and `wwid` pass (reproduced) | no | best |
| Pass only what is judged, with a test on the source | an unknown one is dropped (tested) | yes | 276 names |
| Pass only what NixOS reads | the most | no: what a later NixOS reads is missing | few names |
| A test of the version | only if a person looks | at each release | best |

## Decision

- Chosen: two lists in `redact.nix`, `public` and `private`. A field in neither is dropped
  and named, by the installer or a warning. A unit test reads the pinned source, by ADR
  0017, and its red says where to add the field.
- Only a device on IDE, NVMe, PCI or Virtio, and not behind USB, keeps its names. Every
  other one writes its own, as a webcam or a monitor: it loses them and keeps its ids.
- Why it wins: drivers 1 and 2. It loses on 3: the test keeps the lists right.
- Details: `claude_docs/code/contracts.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | trial | nixos-facter had its own filter |
| Only what NixOS reads | driver 2 | its modules read a missing field as a default | they failed on it |
| A test of the version | driver 1 | a person judges by the notes | most releases added a field |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A field judged `public` changes meaning | the owner reads the diff of `facter.json` before its commit | a hope |
| A field has no tag in the source, as `Colors` | the filter drops and names it | unit test |
| A disk on IDE or NVMe writes its serial in its model | none: 0 of 97 public reports | a hope |
| A report is pushed unchecked, public before CI | `task check` | accepted by the session, the user to confirm |

## Confirmation

- The three unit tests of the filter; the assertion of the contract on every host.

## Critique

- Strongest objection: a device with no bus, as a monitor, kept names that can hold a
  serial. Accepted: the rule names who keeps them.

## Consequences

- An update that adds a field is red until someone judges it.
- The report names no USB, Bluetooth, PS/2 or SCSI device and no monitor: nothing reads it.

## Revisit when

- nixos-facter gets a filter of its own (nix-community/nixos-facter#642).
