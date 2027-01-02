# Server at rest benchmark

Measured on 2027-01-02, at `263a64bba95a`, on `Intel(R) Xeon(R) 6975P-C`.

Written by `task bench:server`. A server of eight disks, installed and started
as the first one will be, with no service, beside a NixOS of the same version
with SSH alone, on one disk with no encryption and no copy. Both are virtual
machines of 4 processors and 2 GiB; the server alone starts by UEFI, which
keeps some of them, and has the cards of a real one. They rest for 180
seconds after the server has started whole, then for 4 windows of
30 seconds, one sample each. The memory in use is what a program could
not have: the free pages that each processor keeps for itself are not in it,
though the kernel does not call them available. The journals of the disks, in
it, have the size of a real server. Both read the time from the
processor, as a real machine does: the clock of the other tests is slow to
read, and counts as work.

Then a third machine enters both by SSH, with the same key: 20 times in
turn for a command that does nothing, once the first 2 are left out,
and after each of 3 restarts, trying until it is in. The server opens its
disks by the key on its stick, so nobody is waited for, and asks for its
address, which the plain one has fixed. What its firmware and its menu take is
not counted: the plain one has neither. No limit holds these, nor how often a
task ran: they are kept until their spread is known.

## At rest

| Measure | Plain NixOS | monados |
| --- | --- | --- |
| Processor, of one core | 0.21 % | 0.27 % |
| Memory in use | 226 MiB | 383 MiB |
| Times a task ran | 2578 a minute | 3305 a minute |

## By SSH

| Measure | Plain NixOS | monados |
| --- | --- | --- |
| A first command, from the start of the kernel | 9.94 s | 11 s |
| A command, once warm | 134 ms | 233 ms |

Versions: Linux 6.18.71, NixOS 27.05.20261231.11059ad, machines 91f3ce30763c, measures 32a93408afc2.

## History

An entry is added when a setting, the list of the measures or the ruler changes,
or when a result that does not depend on the speed of the machine moves by at
least 10%. The ruler is the code that measures, the machines it runs on with the
NixOS beside monados, and the programs it writes: when it changes, no result is
called better or worse.
The other results are compared only with those of the same processor, through
their difference from the default of the same run, shown in brackets.

A run out of a limit gets an entry too, when the one before is within them or
when it differs, and no run is ever compared with it: each stands against the
last one within the limits. A loss of speed within them is told to nobody:
monadOS Compare measures one that is suspected.

### 2027-01-02, `263a64bba95a`

Ruler:

- machines from `5e2f341dac6a` to `91f3ce30763c`

The ruler changed: nothing here is called better or worse.

### 2027-01-02, `1edff82c552a`

Measured on `Intel(R) Xeon(R) 6975P-C` and not on `AMD EPYC 7763 64-Core Processor`: the speeds are not compared.

Ruler:

- measures from `d3f26e472cdc` to `32a93408afc2`
- machines set to `5e2f341dac6a`

Settings:

- `zramSwap.memoryMax` from `34359738368` to `17179869184`

Versions:

- NixOS from `27.05.20261228.c4761e9` to `27.05.20261231.11059ad`

New measures:

- At rest: Times a task ran
- By SSH: A first command, from the start of the kernel
- By SSH: A command, once warm

The ruler changed: nothing here is called better or worse.

### 2026-12-30, `d3f26e472cdc`

Measured on `AMD EPYC 7763 64-Core Processor` and not on `AMD EPYC 9V74 80-Core Processor`: the speeds are not compared.

Ruler:

- measures from `7a33665615d3` to `d3f26e472cdc`

The ruler changed: nothing here is called better or worse.

### 2026-12-30, `7a33665615d3`

The first result kept.
