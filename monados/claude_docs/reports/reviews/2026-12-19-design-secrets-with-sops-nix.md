<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of design-secrets-with-sops-nix, 2026-12-19

- Skill: /revisiona
- Commit: a2a46b1ffd4af509d01af228ab2890716d2468ba

## Verdict

Not ready: finding 1 is blocking until the design writes the backup and the test the user chose, and eleven important findings stand. Level: full.

## Findings

1. Blocking, verified, critic A. Design:105 and ADR 0028: the owner key is a one-way door with no backup and no test (checklist, "Reversibility and blast radius"); any machine key can also re-key the files (sops `cmd/sops/subcommand/updatekeys/updatekeys.go:100-106`). Answer of the user: two passphrase-protected copies, and a recovery from a machine key, tested in `test:slice`.
2. Important, verified, Claude. Design:76: the installer's `--config` is not said, and `updatekeys` sets the file's recipients to the config's (`updatekeys.go:62,104`): a config of the owner and the new host removes every other reader. Fix: the recipients already in the file plus this host.
3. Important, reproduced, Claude and critic A. `updatekeys` re-wraps the same data key, so a removed machine reads every later value. Fix: `secrets:sync` runs `sops rotate` when it removes a recipient.
4. Important, inferred, Claude and critic B. Vader and the fixtures get keys thrown away, and `test:iso` checks `owner.pub`: at the first real secret, `test:host`, `task run` and `test:iso` go red (`core/vm-test/steps.py:35`, `installer/vm-test/steps.py:50`). Fix: the rule for their fixture keys and files, in the open points of the secrets doc.
5. Important, verified, critic B. The plan leaves out `installer/iso/reference.nix`, a workstation (line 9), and `installer/vm-test/hosts.nix`: without a recipient `flake:check` fails on the ISO. Fix: a `key.pub` for each.
6. Important, inferred, Claude. Design:76 enrolls "before the evaluation", but the files a host reads come from one. Fix: evaluate the list, enroll, then evaluate the plan.
7. Important, verified, critic A, and critic B as minor. Key and enrollment sit in `preparation()`, which `prepare` runs (`installation.go:117-128`), leaving a `key.pub` whose key dies; `test:iso` never runs `prepare` alone (`steps.py:104-105`). Fix: enrollment in `Install` only, `prepare` says its key is for the session, a Go test of `Prepare`.
8. Important, verified, critic B. The owner key travels in clear; sops reads a passphrase-protected one (`age/encrypted_keys.go:62`). Answer: passphrase.
9. Important, verified, Claude and both critics. `keyboard.md` put the list "in the workstation role" and cited ADR 0028 for it. Fixed in this run.
10. Important, reproduced, critic B. The MAC covers values only (`sops.go:520-548`): the recipients CI reads are what sops wrote, not a proof. Fix: the design says so; ADR 0028 fixed.
11. Important, verified, Claude. "Write the machine key" with `os.MkdirAll` (`install.go:268`) would write on `@root` when `/persist` is not mounted (`installer.md`, Open points). Fix: refuse a target whose persistence root is not a mount point.
12. Important, inferred, Claude. "A secret never goes in a key" has no check. Fix: unit test: a file's keys are its declared names and `sops`.
13. Important, inferred, Claude. `secrets:sync` needs sops and age on the PC, unpinned (principle 14). Fix: from the pinned nixpkgs, as the scripts take Nix.
14. Minor, Claude. The plan omits `contracts/host/default.nix`, `flake-modules/hosts.nix`, the installer's schema, `modules/default.nix`, `tests/default.nix`, the map of `CLAUDE.md`, `hosts.md` and the manual path of `installer.md`.
15. Minor, Claude. Surface omits `sops-install-secrets`, a root unit at boot.

Critic A prefers enrollment after the first boot, so the owner key never meets the ISO: the user's decision; the passphrase of finding 8 narrows that risk.

## Doors

- Owner key: one-way; now two copies and a tested recovery, to write in the design.
- Machine key: one-way; its removal lacks a rotation (finding 3).
- The first real secret, in the keyboard design: one-way, its ciphertext public forever.

## Since the last review

None: the first review of this design.

## Checks

Not applicable: no code changed. `task lint` passed on the worktree with this report.

## Independent critique

- Level: full, because the design changes keys, secrets, the installer and the persistence, critical parts, and a key is a one-way door.
- Critic: `.claude/agents/critic.md`, two, A and B, by "The two halves" of the checklist.
- Count A: 4 findings: 4 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 73380 tokens, 3.6 minutes.
- Count B: 6 findings: 6 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 68272 tokens, 3.4 minutes.

### Brief

The brief of A, word for word; that of B differs only where noted after it.

> You review a design of monadOS (a NixOS flake with a Go installer). Everything is in the git worktree W=/home/andreaaazo/Dev/monad/.claude/worktrees/design-secrets-sops-nix, at commit a2a46b1; the project is W/monados and paths below start there.
>
> The work, read whole:
> - the design: `claude_docs/reports/designs/2026-12-19-secrets-with-sops-nix.md`;
> - its ADR: `claude_docs/decisions/0024-secrets-are-encrypted-in-the-repo-with-sops-nix-and-a-post-quantum-key-per-machine-enrolled-by-the-installer.md`, and its line at the end of `claude_docs/decisions/README.md`;
> - the change it made to `claude_docs/code/modules/keyboard.md` (`git -C W diff`).
> Also read the code and the docs (`claude_docs/code/…`) of every path its plan touches.
>
> The request, as the owner gave it (Italian): "sops-nix nel flake: una chiave per macchina, che sopravvive al riavvio, messa dall'installer". The owner then decided, when asked: the owner's key is an offline age key on the owner's PC (a YubiKey was chosen first, then dropped); a new machine is enrolled during its installation; every key is post-quantum; the installer may skip enrollment, with a warning at each evaluation and CI red for that host; the report may hold 1400 words. These are the owner's decisions: do not count them as defects, but say when one breaks something.
>
> The bar, read first and whole: `CLAUDE.md`, `claude_docs/principles.md`, and in `.claude/skills/revisiona/checklist.md` the "Scale of gravity" and these sections only: "Reversibility and blast radius", "Configuration and composition", "State and data", "Start and storage", "Deployment and update". Then `claude_docs/sources.md`, for how to read a source.
>
> Pinned sources already in the store: sops-nix c60841d at /nix/store/c1f2ynwlxjhq6ql2dvr9pgw1hjarnchf-source (not yet in flake.lock: the design adds it); sops 3.13.3 at /nix/store/isk1m3750xa61fcarq0wb7v3i7wi946d-source; age 1.4.0 at /nix/store/w7bdlrnznrds6bw7w3aaq2yyl9z0wd23-source; the nixpkgs of flake.lock at /nix/store/5q9z4gxizaxcifgzyvg7nzccqi2chxm5-source; binaries: /nix/store/my9r7yhnbb3gs9sfqncgga42zavs9c17-sops-3.13.3/bin, /nix/store/3anqy5cfa9fqmnv93m5sqlvixrbis9m8-age-1.4.0/bin.
>
> The question: find what is wrong in this design. Does it do what was asked, no less and no more? Each finding with its file and line, its gravity by the Scale of gravity, how sure it is (verified, reproduced, inferred), and evidence anyone can rerun.
>
> By words: no WebFetch; no long test (no VM test, no ISO build); write nothing in W or in /home/andreaaazo/Dev/monad: any trial goes under /home/andreaaazo/.claude/jobs/f04e20d0/tmp/critic-a/. Reply in at most 400 words, dropping minor findings first.

B: its sections were "Services", "Security", "Dependencies and cost", "Tests", and its scratch folder `/home/andreaaazo/.claude/jobs/f04e20d0/tmp/critic-b/`.

### Reply A

> - Given: the design, ADR 0024, its line in the register and the diff to `keyboard.md`, plus the owner's decisions. Not given: the author's verdict, and no critique of the design. Trials ran under `/home/andreaaazo/.claude/jobs/f04e20d0/tmp/critic-a/`. W means `/home/andreaaazo/Dev/monad/.claude/worktrees/design-secrets-sops-nix/monados`. The reply runs a little past 400 words because finding 1 is blocking.
> - Tools: Read, Bash, WebSearch, SubagentHandback. Only Bash was used.
>
> | # | Finding | Gravity | Evidence | Sure | Refuted by |
> | --- | --- | --- | --- | --- | --- |
> | 1 | The owner key is a one-way door with no backup and no test, which the checklist calls blocking. The design also misses that any machine key can recover the data. | blocking | ADR 0024:63 says "none: a hope"; checklist:38-40; sops `updatekeys.go:101` | verified | a backup step and a recovery test written into the plan |
> | 2 | Re-enrolling does not revoke a key. `updatekeys` keeps the same data key, so a lost machine key still reads values added later. The answer "reinstall and enroll again" fails without anyone seeing it. | important | `updatekeys.go:101-107`; in the trial, an old stanza from history plus the removed key decrypted the new value `"b"` | reproduced | `secrets:sync` runs `sops rotate`, with a test |
> | 3 | The `keyboard.md` diff records a decision nobody designed. It puts encrypted addresses in a role, but sops values exist only at runtime and Hyprland matches devices by name. It contradicts §4 and the non-goals, and ADR 0024 does not record this choice. | important | `git diff`, keyboard.md:51-54; design:35,85; sops-nix `default.nix:56` | verified | the keyboard design, once written |
> | 4 | Key creation and enrollment sit in `preparation()`, which `installer prepare` also runs. `prepare` would write a `key.pub` whose private key dies when the ISO's RAM is cleared. The test's `prepare` step actually runs `install`, so the real `prepare` path is never tested. | important | installation.go:117-128,161-167; vm-test/steps.py:104-105; design:75,131 | verified | enrollment kept out of `Prepare`, with a Go test |
>
> One minor finding is dropped for space.
>
> - Runner-up: enrol after the first boot. The owner key, which opens every secret, is then never plugged into a machine being installed from an ISO whose root has no password. The only cost is that the first boot has no keyboard layouts, and keyboards come next anyway.
> - Right as it is:
>   - sops reads post-quantum keys (`age/keysource.go:491,566`), and sops-nix pins sops v3.13.3 with age v1.3.1 (`go.mod:8,28`).
>   - Because userborn is on, sops-nix runs as a systemd unit with `RequiresMountsFor` on the key file (`default.nix:34-40,87-92`).
>   - `age-keygen -o` never overwrites a file (`keygen.go:112`, `O_EXCL`).
>   - A recipient is 1959 characters (reproduced).
>   - `abort-on-warn` makes the warning fatal (`scripts/flake/check:130`, `lib/trivial.nix:869`).
>   - The installer evaluates with `path:`, so an untracked `key.pub` is seen (`prepare.go:97`).

### Reply B

> - I was given the design, ADR 0024 with its register line, the `keyboard.md` diff, the owner's decisions and the bar. I was not given the author's verdict. My report runs past 400 words because it has five important findings.
> - Tools: Read, Bash, WebSearch, SubagentHandback. I used no WebSearch. My trials are under `/home/andreaaazo/.claude/jobs/f04e20d0/tmp/critic-b/`.
>
> | # | Finding | Gravity | Evidence | Sure | Refuted by |
> | --- | --- | --- | --- | --- | --- |
> | 1 | CI cannot decrypt real secrets. Once one exists, the "no failed unit" checks of `test:iso` and of the host VM tests go red. A fixture owner key also fails the `owner.pub` check, so `test:iso` cannot enroll. | important | design:76,131; `installer/vm-test/steps.py:50,176`; `claude_docs/code/tests.md:106` | inferred | a part of the design that gives the VM tests fixture secrets |
> | 2 | The plan leaves out `installer/iso/reference.nix` (a workstation) and `installer/vm-test/hosts.nix`. Without a recipient, or with the warning, `flake:check` fails when it evaluates the ISO. | important | `grep -n reference` on the design finds nothing; `scripts/flake/check:130` | inferred | a plan step for these hosts |
> | 3 | The check that beat agenix ("Verifiable") reads recipient labels that the MAC does not cover. A label can name a key that cannot decrypt, and CI stays green. | important | `sops.go:527-544` hashes values only; trial: relabeled file, the named key fails "none were", the real key decrypts | reproduced | sops authenticating its metadata |
> | 4 | `keyboard.md` now says Hyprland reads no Bluetooth address, then that the list is kept by address. ADR 0024 records no such decision. sops-nix secrets exist only at runtime, so the first consumer is unproven and the slice risks breaking principle 10. | important | `git diff`, `keyboard.md:50-54` | verified (text) | a working path from the address to `hl.device` |
> | 5 | The owner key, which opens every secret, travels in clear on a stick. sops accepts a passphrase-protected key, but `age-keygen -y` (design:76) could not check one. The option is never weighed. | important | sops `age/encrypted_keys.go:62`; design:72 | inferred | a trial of `-y` on a protected key |
> | 6 | `prepare` makes a key in the ISO's RAM and writes a `key.pub` whose private key dies at shutdown. `secrets:sync` would then enroll a dead key and turn CI green. | minor | design:75,131 | inferred | `prepare` making no key |
>
> I dropped one minor finding.
>
> - Runner-up: agenix. It needs only `age` on the ISO, not the 49.2 MiB of `sops`. Its `secrets.nix` is a recipient list Nix can read, as strong as finding 3 shows sops-nix to be. The owner's README choosing sops-nix decides it.
> - Right as it is:
>   - sops 3.13.3 parses ML-KEM recipients and identities (`age/keysource.go:491,567`), and sops-nix c60841d pins `filippo.io/age` v1.3.1 and sops v3.13.3.
>   - perlless turns on userborn, so `sops-install-secrets` runs as a unit with `RequiresMountsFor` on `keyFile` (`modules/sops/default.nix:34-92`).
>   - `age-keygen -o` opens with `O_EXCL` and makes a post-quantum key by default (`keygen.go:70,112`). A recipient is 1959 characters (reproduced).
>   - The installer evaluates through `path:` (`prepare.go:97`), so it sees a new, untracked `key.pub`.
>   - `flake:check` runs with `abort-on-warn`, so the warning makes CI red as intended.
>   - `generateKey` was rightly rejected. sops `updatekeys` has `--config` and `--yes` (`cmd/sops/main.go:725-742`).

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted, finding 1; the user chose the fix | `updatekeys.go:100-106` reads the data key with any recipient | held: `.claude/skills/progetta/SKILL.md`, "A one-way door gets its migration plan, its backup and its test" |
| A2 | Accepted, finding 3, found by the author too | `updatekeys.go:100-106` reread | bar: the line added to "Security" of the checklist (the user's yes) |
| A3 | Accepted, finding 9, found by the author and by B | `keyboard.md:50-54` against design:85 | held: `.claude/skills/revisiona/checklist.md`, "a doc … out of line" |
| A4 | Accepted, finding 7 | `installation.go:117-128` reread | work: where `prepare` stops |
| B1 | Accepted, finding 4, found by the author too | `core/vm-test/steps.py:35` reread | held: `.claude/skills/revisiona/checklist.md`, "A rule the change sets for later work", a second time after `2026-12-19-changes-5.md`: a case of `claude_docs/evals/` (the user's yes) |
| B2 | Accepted, finding 5 | `reference.nix:9` is a workstation | held: `.claude/skills/progetta/SKILL.md`, "each other writer" |
| B3 | Accepted, finding 10 | `sops.go:520-548` walks the values only | work: the scope of the MAC of sops |
| B4 | Accepted, finding 9 | as A3 | held: as A3 |
| B5 | Accepted, finding 8; the user chose the fix | `age/encrypted_keys.go:61-75` decrypts a scrypt identity | held: `.claude/skills/progetta/SKILL.md`, "Every option, now" |
| B6 | Accepted, finding 7 | as A4 | – |

### Rebuttal

None: no finding was rejected.

## Sources

Read on 2026-12-19 with `grep`, `sed` and `nix` of the machine: sops 3.13.3 (`cmd/sops/subcommand/updatekeys/updatekeys.go`, `sops.go`, `age/encrypted_keys.go`); sops-nix c60841d; the installer (`internal/installation/installation.go`, `install.go`), `core/vm-test/steps.py`, `installer/vm-test/steps.py`, `installer/iso/reference.nix`, `installer.md`, and the earlier reviews for their lessons.

Not verified: how `test:iso` would put fixture files into the copy of the repo; `flake:check` on its dummy store with sops files.
