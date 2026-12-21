<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of design-secrets-with-sops-nix, 2026-12-20

- Skill: /revisiona
- Commit: a2a46b1ffd4af509d01af228ab2890716d2468ba

## Verdict

Not ready: finding 1 is blocking in the design as written; the user removed its cause by moving enrollment to the PC (ADR 0029), which the design must now say, with findings 2 to 5. Level: full.

## Findings

1. Blocking, reproduced, critics A and B, and Claude as minor. Design:55,67: a rerun of `install` in the same session reuses the key, so `--add-age K --rm-age K` panics sops (`cmd/sops/rotate.go:63`); without the add, `--rm-age K` removes the host; `--add-age` on a listed key duplicates it (3 recipients). Answer of the user: enrollment after the first boot, from the PC. `secrets:sync` keeps the lesson: Nix computes disjoint sets to add and remove, never a listed key; nix-unit tests them.
2. Important, inferred, Claude, from that answer. A host not enrolled, once a real secret exists, fails `sops-install-secrets` at its first boot (sops-nix `default.nix:56-79`), and `test:iso` checks no failed unit (`installer/vm-test/steps.py:50`). Fix: the design decides whether such a host declares its secrets and `test:iso` expects that unit, or declares none and only warns.
3. Important, inferred, critics A and B. The ISO's copy is older than `main`, and the installer asks for a pull request from it (`install.go:28-38`): rotated ciphertext there cannot be merged. Answered by ADR 0029: only the PC enrolls, against `main`.
4. Important, reproduced, critic B. Design:73: sops reopens `SOPS_AGE_KEY_FILE=/dev/stdin` for each recipient (`age/keysource.go:243-253,421-433`): with the owner listed last, exit 128; with `SOPS_AGE_KEY`, 0. Fix: `SOPS_AGE_KEY_FILE` names a file: the owner's, `age -p`, on the PC; `/persist/keys/age.txt` on a machine.
5. Important, verified, Claude. Design:74: the recovery runs `task secrets:sync` on a machine, which has no `task`: no slice installs it. Fix: the runbook is the sops command `test:slice` runs, with sops and age from `nix shell --inputs-from /persist/monad`.
6. Minor, critic B. Only twins are decrypted in tests: a unit test that a host with a real key reads the real files, and one with the fixture key the twins.
7. Minor, verified, critic A. ADR 0028 said a skip "fails the unit at boot"; with no secret there is no unit (`default.nix:56`). ADR 0029 replaces that line.
8. Minor, Claude. Design:52,57: the type of `monad.host.recipient`, a path or `null` with a warning, is not written.
9. Minor, Claude. Design:89: "no real file names the fixture key" needs the name or the place of a twin.
10. Minor, Claude. The fixture key and its twins are a test pattern: `claude_docs/code/tests.md` belongs in the plan.

Critic A measured sops and age at 12.6 MiB under `xz -9e`, inside the 80 MiB left (`release.md:223`); with ADR 0029 only `age` goes on the ISO.

## Doors

- Owner key: two copies and recovery, once the runbook of finding 5 runs on a machine.
- Machine key: a removal rotates the data key, by `secrets:sync`.
- The first real secret: in the keyboard design, with finding 2.

## Since the last review

The 15 findings of `2026-12-19-design-secrets-with-sops-nix.md` are each answered: 3, 4, 5, 6, 7, 9 to 15 in full; 1 but for finding 5 here; 2 by `rotate`, which brought finding 1; 8 but for finding 4.

## Checks

Not applicable: no code changed. `task lint` passed on the worktree with this report.

## Independent critique

- Level: full, because the design changes keys, secrets, the installer and the persistence, critical parts, and a key is a one-way door.
- Critic: `.claude/agents/critic.md`, two, A and B, by "The two halves" of the checklist.
- Count A: 3 findings: 3 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 74795 tokens, 5.0 minutes.
- Count B: 5 findings: 5 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 70972 tokens, 3.5 minutes.

### Brief

The brief of A, word for word; that of B differs only where noted after it.

> You review a design of monadOS (a NixOS flake with a Go installer). Everything is in the git worktree W=/home/andreaaazo/Dev/monad/.claude/worktrees/design-secrets-sops-nix, at commit a2a46b1; the project is W/monados and paths below start there.
>
> The work, read whole:
> - the design: `claude_docs/reports/designs/2026-12-20-secrets-with-sops-nix.md`;
> - its ADR: `claude_docs/decisions/0024-secrets-are-encrypted-in-the-repo-with-sops-nix-and-a-post-quantum-key-per-machine-enrolled-by-the-installer.md`;
> - the review it answers: `claude_docs/reports/reviews/2026-12-19-design-secrets-with-sops-nix.md` (15 findings): check that each is answered.
> Also read the code and the docs (`claude_docs/code/…`) of every path its plan touches.
>
> The request, as the owner gave it (Italian): "sops-nix nel flake: una chiave per macchina, che sopravvive al riavvio, messa dall'installer". The owner's decisions, which are not defects (say when one breaks something): the owner's key is an offline post-quantum age key, passphrase-protected (`age -p`), in two copies, one on the PC, recoverable from any machine key, tested; a new machine is enrolled during its installation; every key is post-quantum; the installer may skip enrollment, with a warning and CI red for that host; the report may hold 1800 words; no consumer yet (the Bluetooth keyboards come next).
>
> The bar, read first and whole: `CLAUDE.md`, `claude_docs/principles.md`, and in `.claude/skills/revisiona/checklist.md` the "Scale of gravity" and these sections only: "Reversibility and blast radius", "Configuration and composition", "State and data", "Start and storage", "Deployment and update". Then `claude_docs/sources.md`, for how to read a source.
>
> Pinned sources in the store: sops-nix c60841d /nix/store/c1f2ynwlxjhq6ql2dvr9pgw1hjarnchf-source (the design adds it to flake.lock); sops 3.13.3 /nix/store/isk1m3750xa61fcarq0wb7v3i7wi946d-source; age 1.4.0 /nix/store/w7bdlrnznrds6bw7w3aaq2yyl9z0wd23-source; the nixpkgs of flake.lock /nix/store/5q9z4gxizaxcifgzyvg7nzccqi2chxm5-source; disko of flake.lock /nix/store/y5hl3ck4w4slkh1r9bcy3rkazs79m5kb-source; binaries /nix/store/my9r7yhnbb3gs9sfqncgga42zavs9c17-sops-3.13.3/bin, /nix/store/3anqy5cfa9fqmnv93m5sqlvixrbis9m8-age-1.4.0/bin.
>
> The question: find what is wrong in this design. Does it do what was asked, no less and no more? Each finding with its file and line, its gravity by the Scale of gravity, how sure it is (verified, reproduced, inferred), and evidence anyone can rerun.
>
> By words: no WebFetch; no long test (no VM test, no ISO build); write nothing in W or in /home/andreaaazo/Dev/monad: any trial goes under /home/andreaaazo/.claude/jobs/f04e20d0/tmp/critic-a2/. Reply in at most 400 words, dropping minor findings first.

B: its sections were "Services", "Security", "Dependencies and cost", "Tests", and its scratch folder `/home/andreaaazo/.claude/jobs/f04e20d0/tmp/critic-b2/`.

### Reply A

> - I was given the design, ADR 0024, the earlier review with its 15 findings, the owner's decisions and the bar. I was not given the author's verdict. My trials are under `/home/andreaaazo/.claude/jobs/f04e20d0/tmp/critic-a2/t`.
> - Tools: Read, Bash, WebSearch, SubagentHandback. I used no WebSearch.
>
> | # | Finding | Gravity | Evidence | Sure | Refuted by |
> | --- | --- | --- | --- | --- | --- |
> | 1 | The design says "a key already listed is not added twice" (design:67), but `sops rotate` appends without checking. A rerun of `install` in the same session therefore runs `--add-age K --rm-age K` with the same `key.pub`, and sops panics. If the installer instead skips the add, `--rm-age K` removes the host itself. The rerun is a documented path, and `test:iso` takes it. | blocking | sops 3.13.3 `cmd/sops/rotate.go:55-65`. Running `rotate --add-age K --rm-age K` on a file encrypted to [O,K] gives "panic: slice bounds out of range [3:2]". `--rm-age K` alone leaves 1 recipient. The rerun is documented at `installer.md:89,156` and run at `steps.py:130` | reproduced | a design step that skips both the add and the remove when the key is already listed, and a Go test of a rerun |
> | 2 | Enrollment rotates the ISO's copy of every file, which can be weeks older than main. The pull request that `sayNext` asks for then conflicts on ciphertext whenever main changed a file since that release, and ciphertext cannot be merged by hand. The design does not say that the owner then runs `secrets:sync` on the PC against main. | important | `install.go:28-38` (the reset, then a pull request); design:55,67 | inferred | a trial: change a file on main, enroll on the ISO's revision, `git merge` |
> | 3 | ADR:43 says a skip "fails the unit at boot". With no consumer, sops-nix makes no unit, so a skipped host boots green and nothing at boot shows it. | minor | sops-nix `modules/sops/default.nix:56,59` (`mkIf (cfg.secrets != { })`) | verified | – |
>
> The other 14 findings of the earlier review are each answered in the design (design:30, choices 2–6, plan, surface). The answer to finding 2, `rotate`, brings in finding 1 above.
>
> One minor finding was dropped for space: the ADR points to `secrets.md`, which does not exist yet.
>
> - Runner-up: enrol after the first boot. The machine puts `key.pub` in its pull request, and the owner runs `secrets:sync` on the PC against main. The owner key then never meets the ISO, there is no rerun panic and no stale-copy conflict. The only cost is a first boot without secrets, which is no cost today because there is no consumer. The owner decided enrollment at installation; findings 1 and 2 are what that choice costs.
> - Right as it is:
>   - `rotate` keeps the other readers and makes a new data key (`rotate.go:59-68`).
>   - A post-quantum recipient is 1959 characters, and `--config /dev/null` with `SOPS_AGE_KEY_FILE=/dev/stdin` works (reproduced).
>   - sops and age together compress to 12.6 MiB with `xz -9e`, inside the roughly 80 MiB left on the ISO (`release.md:223`; reproduced).
>   - `Read` does not log stdout (`command.go:70-90`), and age asks the passphrase on `/dev/tty` (`internal/term/term.go:73`).
>   - The unit has `RequiresMountsFor` on the key file, and `/persist` is `neededForBoot` (sops-nix `default.nix:87-92`; `persistence.md:30`).

### Reply B

> - What I was given: the design of 2026-12-20, ADR 0024, the review of 2026-12-19 and the bar. The brief did not include the author's verdict. My trials are in `/home/andreaaazo/.claude/jobs/f04e20d0/tmp/critic-b2/w`, using sops 3.13.3 and age 1.4.0 from the store. W/monados is `/home/andreaaazo/Dev/monad/.claude/worktrees/design-secrets-sops-nix/monados`.
> - Tools: Read, Bash, WebSearch, SubagentHandback. I used only Bash.
>
> | # | Finding | Gravity | Evidence | Sure | Refuted by |
> | --- | --- | --- | --- | --- | --- |
> | 1 | Enrollment fails once the owner key is not the file's first recipient. sops reopens `SOPS_AGE_KEY_FILE=/dev/stdin` for each recipient, and the first try drains the pipe. After the recovery the design tests, the new owner key is listed last, so every later install and `secrets:sync` fails. | important | sops `age/keysource.go:243-253,421-433`. Trial: recover with `m1.txt`, then pipe `owner2.txt` into `rotate --add-age M2`: exit 128. The same call with `SOPS_AGE_KEY=` set gives exit 0. | reproduced | a run over stdin that passes when the owner is listed last |
> | 2 | Design:67 says "a key already listed is not added twice". In fact `rotate --add-age K` on a file that already lists K writes a duplicate, and the installer adds the key again on its second run of `install` in the same session, which `test:iso` runs. | important | Trial: the recipient count went from 2 to 3. `steps.py:104,124` runs `install` twice. | reproduced | sops dropping duplicate recipients |
> | 3 | The step `--add-age <new> --rm-age <old>` crashes sops when the old `key.pub` equals the new one, which happens when the key is reused in the same session (design:55,67). | important | Trial: `panic: slice bounds out of range [3:2]` at `cmd/sops/rotate.go:63`, exit 2. | reproduced | no panic with the same key in both flags |
> | 4 | Enrollment rotates files in the ISO's copy of the repo, and nothing says how that ciphertext gets back to GitHub. The installer's last step tells the person to `git reset` to `monad.revision`. A secret changed after the release, or two machines installed from one ISO, rotate different data keys, and those versions cannot be merged. | important | design:55,67,144; `installer.md` "What it does", step 10 | inferred | a step that commits or syncs the enrolled files, with its test |
> | 5 | Every test of decryption uses the twins and the fixture key, so a real host first decrypts a real file on its first boot. The bar forbids a fixture that gives what the fault would give. | minor | design:85,131; Tests section of the checklist | inferred | a test that decrypts a real file |
>
> - Runner-up: `updatekeys` driven by a config generated from Nix. The recipients would be declared data, written whole, so no duplicate can appear and no add and remove of the same key can crash (findings 2 and 3). It loses only because it does not rotate the data key, and a `rotate` with no flags after it fixes that.
> - Right as it is:
>   - The review's 15 findings are each answered.
>   - `--config /dev/null` works with `rotate`.
>   - Recovery from a machine key works when the key is read from a file.
>   - No host enables openssh, so the default of `sops.gnupg.sshKeyPaths` stays empty (sops-nix `default.nix:16-26,54`).
>   - With userborn, the `RequiresMountsFor` of the key file applies.
>   - sops parses `AGE-SECRET-KEY-PQ-1` keys (`keysource.go:566`).
>   - `test:iso` types into the serial console, so the passphrase prompt on the terminal can be tested (`steps.py:96-100`).

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted, finding 1, found by B and the author too; the user chose the fix | rerun: `panic: runtime error` | held: `.claude/skills/progetta/SKILL.md`, "Each claim says how sure it is" |
| A2 | Accepted, finding 3, found by B too; the user chose the fix | `install.go:28-38` reread | held: `.claude/skills/revisiona/checklist.md`, "An update that writes where data already exists says whether it overwrites, fails or merges" |
| A3 | Accepted, finding 7 | `default.nix:56` reread | – |
| B1 | Accepted, finding 4 | rerun: exit 128 against 0 | work: sops reopens its key file for each recipient |
| B2 | Accepted, finding 1 | rerun: 3 recipients | held: as A1 |
| B3 | Accepted, finding 1 | rerun: the panic | held: as A1 |
| B4 | Accepted, finding 3 | as A2 | held: as A2 |
| B5 | Accepted, finding 6 | design:85,131 | – |

### Rebuttal

None: no finding was rejected.

## Sources

Read on 2026-12-20 with `grep`, `sed` and the sops 3.13.3 and age 1.4.0 of the pinned nixpkgs: sops (`cmd/sops/rotate.go`, `age/keysource.go`); sops-nix c60841d (`modules/sops/default.nix`); the installer (`install.go`), `installer/vm-test/steps.py`, the slices of `modules/`. Trials rerun: the key on `/dev/stdin` with the owner last, the same key added and removed, a listed key added again.

Not verified: the compressed size of the ISO, measured by critic A only.
