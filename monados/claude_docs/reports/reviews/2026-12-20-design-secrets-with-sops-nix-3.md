<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of design-secrets-with-sops-nix, 2026-12-20

- Skill: /revisiona
- Commit: a2a46b1ffd4af509d01af228ab2890716d2468ba

## Verdict

Not ready: finding 1 loses the owner key, and findings 2 to 8 are important and not in the design; ADR 0033 settles what finding 2 must do. Level: full.

## Findings

1. Blocking, reproduced, critic A. Design:76: `noclobber` guards `>` only; `age -p -o` overwrites (age 1.4.0 `cmd/age/age.go:600`; rerun: exit 0, the file replaced), so a second `secrets:owner` destroys the owner key and rewrites `owner.pub`. Fix: write through `>` under `noclobber`, refused on an existing file (rerun); the Python test runs it twice.
2. Important, blocking from the first secret, inferred, critic A. Design:53: after a reinstall, an update from `stable` before the release that carries the new `key.pub` declares the old key's secrets: a failed unit, guarded only by a message. Answer of the user, ADR 0033: skip with a warning, at `nh os switch` and in the journal, while the machine's key differs from the declared one; normal again by itself; any other error fails; a service needing a missing secret does not start.
3. Important, reproduced, critic A. Design:60,145: `recipient = null` in the data of `tests/host.nix` reaches each `host.nix` of `test:iso` (`installer/vm-test/machines.nix:20-22`), where `flake-modules/hosts.nix` also sets the path: `uniq` refuses it (rerun: "defined multiple times"). Fix: the `null` goes in the module of `tests/default.nix`, beside `facter`.
4. Important, verified, critics A and B, Claude as minor. The plan does not touch `installer/program/internal/installation/nix/plan.nix`, which gives the installer its paths (`:15,18`): the Go code would copy `keyFile`, against principle 9. Fix: `plan.nix` exports `config.monad.secrets.keyFile`; a Go test reads it.
5. Important, verified, critic B. `test:slice` imports the slices without `core/`, so userborn is off unless set, as the persistence test does (`modules/persistence/vm-test/machines.nix:27`), and sops-nix would use its activation script, not the unit. Fix: the VM test sets userborn; a unit test reads `sops.useSystemdActivation`.
6. Important, verified, critic B. The design no longer says what a removed machine still opens: every version in the public history, and each value a rotation leaves unchanged (checklist, "Security"). The design of 2026-12-20 said it.
7. Important, inferred, critic B. Nor that a file no surviving machine reads is lost with the owner key; the design before said it.
8. Important, verified, critic B. The assertion that no real file lists the fixture key was dropped, and the keeper of the twins is not named in the rule. Fix: restore it; `secrets:sync` keeps the twins.
9. Important, verified, critic A. ADRs 0028 and 0029 named a nix-unit test and `test:slice` where the design uses `secrets:check` and the Python test. Fixed in this run.
10. Minor, critic B. sops-install-secrets is built from Go source, with no cache, by `test:slice` and by each update of a machine: the design names no cost.
11. Minor, Claude. `values.<name>.owner` reads as the owner key: `user`.
12. Minor, Claude. `REUSE.toml` belongs in increments 3 and 4 too.
13. Minor, Claude. A host committed from `prepare`, before its install, fails `secrets:check`: the doc says to commit after the install.

Critic B adds that the `compgen -e` loop stops under `errexit` on a readonly exported variable.

## Doors

- Owner key: two copies and a tested runbook, once finding 1 is fixed.
- Machine key: a reinstall, by ADR 0033.
- The first real secret: in the keyboard design.

## Since the last review

The 10 findings of `2026-12-20-design-secrets-with-sops-nix-2.md` are answered, but for the dropped facts of findings 6 to 8 here.

## Checks

Not applicable: no code changed. `task lint` passed on the worktree with this report.

## Independent critique

- Level: full, because the design changes keys, secrets, the installer and the persistence, critical parts, and a key is a one-way door.
- Critic: `.claude/agents/critic.md`, two, A and B, by "The two halves" of the checklist.
- Count A: 5 findings: 5 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 90525 tokens, 4.1 minutes.
- Count B: 6 findings: 6 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 84526 tokens, 3.7 minutes.

### Brief

The brief of A, word for word; that of B differs only where noted after it.

> You review a design of monadOS (a NixOS flake with a Go installer). Everything is in the git worktree W=/home/andreaaazo/Dev/monad/.claude/worktrees/design-secrets-sops-nix, at commit a2a46b1; the project is W/monados and paths below start there.
>
> The work, read whole:
> - the design: `claude_docs/reports/designs/2026-12-20-secrets-with-sops-nix-3.md`;
> - its ADRs: `claude_docs/decisions/0028-secrets-are-encrypted-in-the-repo-with-sops-nix-and-a-post-quantum-key-per-machine-made-by-the-installer.md` and `claude_docs/decisions/0029-a-new-machine-is-enrolled-after-its-first-boot-from-the-owners-pc.md` (0029 wins on the enrollment line of 0028);
> - the review it answers: `claude_docs/reports/reviews/2026-12-20-design-secrets-with-sops-nix-2.md` (10 findings): check that each is answered.
> Also read the code and the docs (`claude_docs/code/…`) of every path its plan touches.
>
> The request, as the owner gave it (Italian): "sops-nix nel flake: una chiave per macchina, che sopravvive al riavvio, messa dall'installer". The owner's decisions, which are not defects (say when one breaks something): every key post-quantum; the installer makes the machine key and its `key.pub` only; a new machine is enrolled after its first boot from the owner's PC against `main`; the owner's key is an offline post-quantum age key, passphrase-protected, in two copies, recoverable from any machine key, tested; a machine installed and not enrolled declares no secret of a file that does not list it, warns, and CI is red, with no failed unit; the report may hold 2050 words; no consumer yet (Bluetooth keyboards come next).
>
> The bar, read first and whole: `CLAUDE.md`, `claude_docs/principles.md`, and in `.claude/skills/revisiona/checklist.md` the "Scale of gravity" and these sections only: "Reversibility and blast radius", "Configuration and composition", "State and data", "Start and storage", "Deployment and update". Then `claude_docs/sources.md`, for how to read a source.
>
> Pinned sources in the store: sops-nix c60841d /nix/store/c1f2ynwlxjhq6ql2dvr9pgw1hjarnchf-source (the design adds it to flake.lock); sops 3.13.3 /nix/store/isk1m3750xa61fcarq0wb7v3i7wi946d-source; age 1.4.0 /nix/store/w7bdlrnznrds6bw7w3aaq2yyl9z0wd23-source; the nixpkgs of flake.lock /nix/store/5q9z4gxizaxcifgzyvg7nzccqi2chxm5-source; disko of flake.lock /nix/store/y5hl3ck4w4slkh1r9bcy3rkazs79m5kb-source; binaries /nix/store/my9r7yhnbb3gs9sfqncgga42zavs9c17-sops-3.13.3/bin, /nix/store/3anqy5cfa9fqmnv93m5sqlvixrbis9m8-age-1.4.0/bin.
>
> The question: find what is wrong in this design. Does it do what was asked, no less and no more? Each finding with its file and line, its gravity by the Scale of gravity, how sure it is (verified, reproduced, inferred), and evidence anyone can rerun.
>
> By words: no WebFetch; no long test (no VM test, no ISO build); write nothing in W or in /home/andreaaazo/Dev/monad: any trial goes under /home/andreaaazo/.claude/jobs/f04e20d0/tmp/critic-a4/. Reply in at most 400 words, dropping minor findings first.

B: its sections were "Services", "Security", "Dependencies and cost", "Tests", and its scratch folder `/home/andreaaazo/.claude/jobs/f04e20d0/tmp/critic-b4/`.

### Reply A

> - I was given design `-3`, ADRs 0028 and 0029, review `-2`, the owner's decisions and the bar. I was not given the author's verdict. Trials ran in `/home/andreaaazo/.claude/jobs/f04e20d0/tmp/critic-a4/`.
> - Tools: Read, Bash, WebSearch, SubagentHandback. I used only Bash.
>
> | # | Finding | Gravity | Evidence | Sure | Refuted by |
> | --- | --- | --- | --- | --- | --- |
> | 1 | The script `secrets:owner` pipes into `age -p -o <path>` "with noclobber". Noclobber guards only `>`, and `-o` overwrites. A second run destroys the owner key and rewrites `owner.pub`. | blocking (loses the owner key) | design:76; age 1.4.0 `cmd/age/age.go:600` `os.Create`; with noclobber set, `age -r R -o owner.age` exits 0 and overwrites, while `> o2` refuses | reproduced | the script writes through `>`, and a test shows a second run refuses |
> | 2 | The design puts `recipient = null` in `tests/host.nix`, a data file. `installer/vm-test/machines.nix:20-22` writes it into each `host.nix` of `test:iso`, and `flake-modules/hosts.nix` also gives the path. `uniq` then fails "check the host" for every host of `test:iso`. | important (CI red after the merge) | design:60,145; `installer/vm-test/hosts.nix:7,53`; `evalModules` on the pinned lib, with null plus a path under `uniq`: "defined multiple times" | reproduced | the null goes in the module of `tests/default.nix:58`, beside `facter` |
> | 3 | A reinstalled machine is "installed and not enrolled". Until the release with its new `key.pub`, a `stable` still declares the old key's secrets, so it boots with a failed unit. Only a printed message guards this, and no test covers it, against the owner's "no failed unit". | important (blocking from the first secret) | design:53; ADR 0029:56-57; `modules/nix/updates.nix:7` | inferred | a mechanism or a test that keeps the old `stable` from declaring |
> | 4 | The plan does not touch `internal/installation/nix/plan.nix`, which feeds the installer its paths (`log`, `password`). So the Go code must hard-code `/persist/keys/age.txt`, a second copy of the read-only `keyFile`. That breaks principle 9 and ignores `monad.persistence.root`. | important | design:124,145; `plan.nix:15,18`; `modules/persistence/options.nix:20` | inferred | `plan.nix` exports `config.monad.secrets.keyFile` |
> | 5 | ADR 0029 (Risks:56, Confirmation:61) proves the recipients with a nix-unit test, which design:85 rejects in favour of `secrets:check`. ADR 0028:61 proves the owner key's recovery by `test:slice`, while design:77,134 does it in the Python test. | important (a doc out of line) | the ADR lines cited | verified | – |
>
> I dropped 1 minor finding: the design counts 2073 words against a budget of 2050.
>
> - Runner-up: the key made in the RAM of the ISO before "check the host". The step that removes `key.pub` goes, the build sees the true recipient, and `prepare` could show it. Its cost is the key in root-only RAM until the format.
> - Right as it is:
>   - Findings 1, 2, 3, 5, 7, 8 and 10 of review `-2` are answered. Finding 4 is fixed in the ADR's body, apart from #5 above. Finding 6 is answered, but no test covers a second run of `owner` (#1).
>   - `age-keygen -o` refuses an existing file and makes post-quantum keys by default (`keygen.go:46,88`).
>   - sops-nix creates no unit when nothing is declared (`modules/sops/default.nix:56-59`), and the unit carries `RequiresMountsFor` (`:87-92`).
>   - sops-install-secrets copies the key to `SecretsMountPoint/age-keys.txt` (`main.go:1409-1410`).
>   - The design keeps the owner key out of the arguments of `env -i`, a sound reason: `/proc/<pid>/cmdline` is world-readable, `environ` is not.
>   - The installer builds before it formats (`installation.go:101-109`), as the design says.
>   - Skipping `*.sops.json` in `json/{fmt,lint}` follows the existing skip of `facter.json`.

### Reply B

> - Given: design `-3`, ADRs 0028 and 0029, review `-2`, the owner's decisions and the bar (Services, Security, Dependencies and cost, Tests). Not given: the author's verdict. No trial needed, so nothing was written to scratch.
> - Tools: Read, Bash, WebSearch, SubagentHandback. I used Read and Bash.
>
> | # | Finding | Gravity | Evidence | Sure | Refuted by |
> | --- | --- | --- | --- | --- | --- |
> | 1 | The key path lives in two places: the slice fixes `keyFile`, and the installer's `plan.nix`, the place that exports paths, is not in the plan. If the two drift, nothing catches it until the first secret fails at boot, because `test:iso` declares no secret. | important | design:124,144-145; `installer/program/internal/installation/nix/plan.nix:18` (password path from config); `modules/users/options.nix:14` (password path under `monad.persistence.root`) | verified | the plan exports `keyFile` to Go, and a test compares the two |
> | 2 | When a machine is removed, the design never says what it can still read: public Git history, and values that rotation does not change (keyboard addresses cannot change). | important | design:109; ADR 0028, Risks; checklist "Security", second line; a grep for "history" finds nothing | verified | a line saying what a removed reader keeps |
> | 3 | "Recoverable from any machine key" only recovers the files that machine reads. If the owner key is lost, a file no surviving machine reads is lost too, and the design does not say so. | important | design:93 ("each file that lists the machine") | inferred | a runbook step covering files no machine reads |
> | 4 | Unit tests evaluate `../modules` without `core`, so userborn is off and sops-nix uses its activation script, not the unit. The Tests section does not name this gate, and the slice asserts nothing about it. | important | `tests/slices.nix:10-14`; sops-nix `modules/sops/default.nix:36-38,59,96`; `core/profiles.nix:8`; `modules/persistence/vm-test/machines.nix:27` | verified | a unit test on `useSystemdActivation` with userborn both on and off |
> | 5 | The fixture key's threat, "a real file opened by it", is tested by "assertions", but the listed assertions check only prefixes and names. Who makes the twin files (review finding 9) is still unanswered. | important | design:30,91-92,119 | verified | a check that refuses the fixture recipient in a real file, and the twin files' owner named |
> | 6 | The cost of `sops-install-secrets` goes unnamed: nixpkgs lacks it, so `test:slice` and every update of a machine build it from Go source, with no cache. | minor | sops-nix `default.nix:1-8`; nixpkgs `pkgs/by-name/so/` has only `sops` | verified | a measure of the build time in CI |
>
> One minor finding dropped: `inputs.nixpkgs.follows` for sops-nix is not stated.
>
> - Runner-up: the design does not weigh this option. `env -i` with `SOPS_AGE_KEY_FILE=/dev/fd/3`, fed by a here-string, keeps the key out of every environment and argument list, without the `compgen -e` loop, which an exported readonly variable breaks under `errexit`.
> - Right as it is:
>   - With no secret declared, sops-nix adds no unit and no package (`default.nix:56`), so not-enrolled hosts and the ISO build offline.
>   - `age-keygen` makes post-quantum keys by default and refuses to overwrite (`keygen.go:70,112`).
>   - Removing `key.pub` before "check the host" fixes the reinstall (`installation.go:101-109,160-166`).
>   - Review findings 1, 2, 3, 5, 6, 7, 8 and 10 are answered; finding 4 was fixed in ADR 0028.
>   - `abort-on-warn` plus `secrets:check` turn CI red for a host that is not enrolled.
>   - Updates are manual through `nh` (`modules/nix/updates.nix:7`), so "update only from the release" is something the owner can follow.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted, finding 1 | rerun: `-o` overwrote, `>` refused | held: `.claude/skills/progetta/SKILL.md`, "A command the design will run is run once, with its flags" |
| A2 | Accepted, finding 3 | rerun: "defined multiple times" | held: `.claude/skills/progetta/SKILL.md`, "each other writer" |
| A3 | Accepted, finding 2; the user decided, ADR 0033 | design:53 reread | held: `.claude/skills/revisiona/checklist.md`, "what runs while the old and the new version coexist" |
| A4 | Accepted, finding 4, found by B and the author too | `plan.nix:15,18` reread | held: `claude_docs/principles.md`, principle 9 |
| A5 | Accepted, finding 9 | the ADR lines reread | held: `.claude/skills/revisiona/checklist.md`, "a doc … out of line" |
| B1 | Accepted, finding 4 | as A4 | held: as A4 |
| B2 | Accepted, finding 6 | design reread: no history | bar: the line added to `/progetta` (the user's yes) |
| B3 | Accepted, finding 7 | design reread | bar: as B2 |
| B4 | Accepted, finding 5 | `machines.nix:27` reread | held: `.claude/skills/revisiona/checklist.md`, "sees only the conditions its fixture meets" |
| B5 | Accepted, finding 8 | design reread | bar: as B2 |
| B6 | Accepted, finding 10 | `default.nix:1-8` | – |

### Rebuttal

None: no finding was rejected.

## Sources

Read on 2026-12-20 with `grep`, `sed`, the age 1.4.0 of the pinned nixpkgs and its `lib`: `modules/persistence/vm-test/machines.nix`, `tests/default.nix`, `installer/program/internal/installation/nix/plan.nix`, the progetta skill of the checkout. Trials rerun: `age -o` and `>` under `noclobber`; `uniq` with `null` and a path.

Not verified: the time sops-install-secrets takes to build in CI.
