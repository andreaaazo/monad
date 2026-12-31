<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The steps of a cloud server, what blocker 3 changes

For `installer/README.md` and `README.md`, after the work of the owner's folder has rewritten the commands. The words here are a
draft; nothing was tried at a provider.

## The role

- `installer/program/schema.nix`: `cloud` leaves `notYet`. With it `tests.nix`, `installer/vm-test/cloud.nix`,
  `with-server.nix`, `cmd/cloud/main_test.go` and `internal/schema/testdata/questions.json`, which state it.
- "Not yet: `cloud` refuses" goes; the list under it stays, less the public key, and gains the last five rows of "What the owner
  accepts" of the review.

## What is false or missing

1. What to rent. Add: a rescue system on the page of the provider. A cut installation, a lost key and a start that fails all begin
   there. Add: take 4 GB of memory; 2 GB are the least, and no test compiled a whole new NixOS on them.
2. Step 2 moves the second key off the PC too soon: it stays there until point 6 below.
3. Step 5, the identity, here and in `internal/remote/identity.go` (`askIdentity`): "log in there" cannot be done on a server made
   by step 3, with a key and no password. Say: when the line is gone, start the rescue system, log in on its console with the
   password that the page or that console shows, and run the same command; where the console shows a menu, its shell. From there
   `cloud reach` works on the rescue system.
4. Step 6, before the name of the server is typed, one more **No way back**: the disk stays divided as this writes it, to start by
   BIOS and by UEFI; to divide it in another way means to install again. Made larger, it never shrinks.
5. Step 8. `ssh` and `nh` find a key with a name of its own only by `~/.ssh/config`: the block of step 1 of "After, before Any File
   of Yours". The `ssh-add` of step 4 ends with its session.
6. After step 9, a section "After, before Any File of Yours", in this order:
   - enter with the second key alone, by the command of the home; only then move it off the PC;
   - `systemctl --failed` says `0 loaded units listed.`, `chronyc tracking` says `Leap status     : Normal`; whatever the greeting
     says by then is left out;
   - start the rescue system, run `cloud reach`, which writes no disk, turn the rescue system off on the page, restart, and type
     the letters: so the way back is tried once;
   - make one update to its end.
7. A section "From Then On":
   - once a week, enter. When it does not answer, open its console: if it asks for the passphrase, first read "A Server in the
     Cloud Restarted, and Not by You". Nothing else tells you;
   - the day a release comes, update;
   - once a month, `df -h`: no disk near 100%;
   - when it hangs, restart it from the page, and write down the day.
8. "Give a Server in the Cloud a New SSH Key", between steps 2 and 3. A rescue system may know only the keys given when the server
   was created, the lost one too: DigitalOcean's does, and takes no other from its page. Whoever has the lost key could then enter
   it before `cloud reach`, and change what starts. `cloud reach` uses no password, so the PC writes the new key there in place of
   every other, with the password of 3:

   ```bash
   ssh-keygen -R <address>
   ```

   ```bash
   ssh -o PubkeyAuthentication=no root@<address> 'cat >/root/.ssh/authorized_keys' <<new key>.pub
   ```

   Answer `yes` only if it shows the identity of that console. The word in `<>` is the file: the first `<` stays.
9. "A Server in the Cloud Shows Not Even a Menu": say first that nobody has followed it, until 5 of the review tries it, and that
   with no file there alone a new server is quicker.
10. `README.md`, "When Something Goes Wrong", "The server restarts by itself": true at home. In the cloud a running server goes back
    with no restart, so the row sends the owner to type the letters where the other page says to distrust. Say: in the cloud, type
    nothing, and read that page.
11. `README.md`, "Update a Server": the wait for the passphrase is said after step 8. Say it in step 7, before the restart.

## Its tests

- nix-unit: `cloud` is installed; `server` as the home stands then.
- `cloud-uefi` types the new commands of 5, 6 and 8. Its rescue system gets the new key by hand today (`cloud.py`,
  `lose_the_key`): it starts with the lost key, takes the new one by the command of 8, with a password, and then refuses the lost
  one.
