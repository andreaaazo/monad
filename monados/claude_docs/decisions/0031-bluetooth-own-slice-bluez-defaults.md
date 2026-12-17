<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0031. Bluetooth is a slice of its own, with BlueZ on its defaults

- Status: Accepted
- Date: 2026-12-13
- Area: `modules/bluetooth`
- Decided by: Claude, approved by user

## Context

facter turns BlueZ on when the report lists an adapter, and the pairings must survive a
reboot.

## Decision

- `modules/bluetooth/`, apart from `network/`. Only `FastConnectable` follows `mode`;
  every other setting keeps the default of BlueZ, which is already strict.
- No test in a virtual machine: a unit test covers the mode, and the persistence slice
  keeps the directory of the pairings.
- Details: `claude_docs/code/modules/bluetooth.md`.

## Rejected

| Option | Why not |
| --- | --- |
| A VM test for Bluetooth | it tested BlueZ, compiled again at every run of CI. Ours are the mode, which a unit test covers, and the directory of the pairings, kept by the persistence slice, which has its own VM test |
| One slice for Wi-Fi and Bluetooth | they share the radio and nothing else; a server may want one without the other |
| `PairableTimeout` in BlueZ | once it expires the adapter is not bondable, and the kernel then pairs a Low Energy device without saving its keys (`smp.c`): the device is lost when it disconnects |
| `General.Name` in BlueZ, to hide the host name | the `hostname` plugin overwrites it, and the adapter is not discoverable |
| `UserspaceHID = "persist"` in BlueZ | its own commit (`1782bfd791`) says it "appears to create more problems than it solves" |
| `disabledPlugins` in BlueZ | the plugins not used stay idle; each one named here is a name to keep in line with BlueZ |
