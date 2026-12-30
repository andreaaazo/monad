// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx,wrapcheck // Names and fixtures are the specification.
package installation

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func TestInstallErasesTheDisksOnlyAfterEverythingIsBuilt(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	installErr := installer(fake, human, paths).Install(t.Context(), "trial")
	if installErr != nil {
		t.Fatal(installErr)
	}

	order := []string{
		"nix eval", "nix build --no-link --print-out-paths /system.drv^out",
		"nix build --no-link --print-out-paths /format.drv^out",
		"nix path-info --closure-size --json --json-format 2 /system",
		"nix store verify --quiet --recursive --no-trust /system /format", "loadkeys /keymap",
		"mkpasswd", "/format",
		"age-keygen -pq --output " + paths.Target + "/persist/keys/age.txt",
		"age-keygen -y " + paths.Target + "/persist/keys/age.txt", "sbctl ", "git",
		"nixos-install --root " + paths.Target +
			" --system /system --no-root-password --no-channel-copy", "sysctl", "gpgv",
	}
	before := -1
	for _, name := range order {
		position := slices.IndexFunc(fake.ran, func(run string) bool {
			return strings.HasPrefix(run, name)
		})
		if position <= before {
			t.Fatalf("%q is out of order in %q", name, fake.ran)
		}
		before = position
	}
}

func TestInstallMakesTheKeysOfTheBootBeforeTheSystem(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	installErr := installer(fake, human, paths).Install(t.Context(), "trial")
	if installErr != nil {
		t.Fatal(installErr)
	}

	keys := paths.Target + "/persist/keys/sbctl"
	order := []string{
		"/format",
		"sbctl --config ",
		"gpg --homedir " + keys + "/gnupg --batch --passphrase  --quick-gen-key monadOS boot" +
			" rsa4096 sign never",
		"gpg --homedir " + keys + "/gnupg --batch --yes --export --output " + keys + "/grub.pub",
		"gpgconf --homedir " + keys + "/gnupg --kill gpg-agent",
		"nixos-install --root " + paths.Target,
	}
	before := -1
	for _, name := range order {
		position := slices.IndexFunc(fake.ran, func(run string) bool {
			return strings.HasPrefix(run, name)
		})
		if position <= before {
			t.Fatalf("%q is out of order in %q", name, fake.ran)
		}
		before = position
	}

	settings := "keydir: " + keys + "/keys\nguid: " + keys + "/GUID\nfiles_db: " + keys +
		"/files.json\nbundles_db: " + keys + "/bundles.json\n"
	if !slices.Equal(fake.configs, []string{settings}) {
		t.Errorf("sbctl read %q, want %q", fake.configs, settings)
	}
	for _, folder := range []string{keys, keys + "/gnupg"} {
		if mode := modeOf(t, folder); mode != 0o700 {
			t.Errorf("%s has the mode %o, want 700", folder, mode)
		}
	}
}

func TestInstallStopsWhenAKeyOfTheBootIsNotMade(t *testing.T) {
	t.Parallel()

	gnupg := "gpg --homedir TARGET/persist/keys/sbctl/gnupg --batch "
	for name, failing := range map[string]string{
		"sbctl fails":           "sbctl ",
		"GnuPG makes no key":    gnupg + "--passphrase  --quick-gen-key",
		"GnuPG exports nothing": gnupg + "--yes --export",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			fake, human, paths := trial(t)
			fake.failing = strings.Replace(failing, "TARGET", paths.Target, 1)
			if installer(fake, human, paths).Install(t.Context(), "trial") == nil {
				t.Fatal("Install() did not fail")
			}
			if slices.ContainsFunc(fake.ran, func(run string) bool {
				return strings.HasPrefix(run, "nixos-install")
			}) {
				t.Errorf(
					"Install() installed the system without the keys of the boot: %q",
					fake.ran,
				)
			}
		})
	}
}

func TestInstallMakesNoKeysForAHostWithoutTheBootSlice(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	withoutBoot(t, fake)

	installErr := installer(fake, human, paths).Install(t.Context(), "trial")
	if installErr != nil {
		t.Fatal(installErr)
	}

	for _, program := range []string{"sbctl ", "gpg ", "gpgconf ", "gpgv "} {
		if slices.ContainsFunc(fake.ran, func(run string) bool {
			return strings.HasPrefix(run, program)
		}) {
			t.Errorf("a host without the boot slice ran %q: %q", program, fake.ran)
		}
	}
}

func TestInstallTouchesNoDiskWhenSomethingIsWrong(t *testing.T) {
	t.Parallel()

	for name, change := range map[string]func(fake *programs, human *person){
		"the person says no":   func(_ *programs, human *person) { human.word = "y" },
		"the host is wrong":    func(fake *programs, _ *person) { fake.failing = "nix eval" },
		"the build fails":      func(fake *programs, _ *person) { fake.failing = "nix build" },
		"the stick is damaged": func(fake *programs, _ *person) { fake.failing = "nix store" },
		"the disk is too small": func(fake *programs, _ *person) {
			fake.answers["nix eval"] = strings.Replace(
				fake.answers["nix eval"], "1048575", "1048576", 1,
			)
		},
		"the system has no size": func(fake *programs, _ *person) {
			fake.answers["nix path-info"] = `{"info": {}}`
		},
		"the layout is not there": func(fake *programs, _ *person) { fake.failing = "loadkeys" },
		"the password has no hash": func(fake *programs, _ *person) {
			fake.failing = "mkpasswd"
		},
		"the disk is not there": func(fake *programs, _ *person) {
			fake.answers["nix eval"] = strings.ReplaceAll(
				fake.answers["nix eval"], "nvme-Fast_1", "nvme-gone",
			)
		},
		"one of the disks is not there": func(fake *programs, _ *person) {
			fake.answers["nix eval"] = strings.Replace(
				fake.answers["nix eval"], `["/dev/disk/by-id/nvme-Fast_1"`,
				`["/dev/disk/by-id/nvme-Fast_1","/dev/disk/by-id/nvme-gone"`, 1,
			)
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			fake, human, paths := trial(t)
			change(fake, human)
			if installer(fake, human, paths).Install(t.Context(), "trial") == nil {
				t.Fatal("Install() did not fail")
			}
			if slices.Contains(fake.ran, "/format") {
				t.Fatal("Install() erased the disks")
			}
		})
	}
}

func TestInstallLeavesThePasswordAndTheRepository(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	installErr := installer(fake, human, paths).Install(t.Context(), "trial")
	if installErr != nil {
		t.Fatal(installErr)
	}

	password := paths.Target + "/persist/passwords/alice"
	if content := read(t, password); content != aHash(43) {
		t.Errorf("the password is %q", content)
	}
	if asked := "\nPassword of alice, for the login and for sudo"; !slices.Contains(
		human.said,
		asked,
	) {
		t.Errorf("Install() does not ask for the password of alice: %q", human.said)
	}
	if mode := modeOf(t, password); mode != 0o400 {
		t.Errorf("the password has mode %v", mode)
	}
	if mode := modeOf(t, filepath.Dir(password)); mode != 0o700 {
		t.Errorf("the folder of the password has mode %v", mode)
	}

	kept := paths.Target + "/persist/installer.log"
	if content := read(t, kept); content != "the log" {
		t.Errorf("the log is %q", content)
	}
	if mode := modeOf(t, kept); mode != 0o600 {
		t.Errorf("the log has mode %v", mode)
	}

	copied := paths.Target + "/persist/monad/" + hostNix
	if read(t, copied) != read(t, filepath.Join(paths.Working, hostNix)) {
		t.Error("the repository of the machine does not have the host file")
	}
	if !slices.Contains(
		fake.ran, "git -C "+paths.Target+"/persist/monad"+
			" config set monad.revision 1234",
	) {
		t.Errorf("the repository does not know its commit: %q", fake.ran)
	}
}

func TestInstallWritesEveryFileBeforeTheStart(t *testing.T) {
	t.Parallel()

	tried := install(t, func(tried *attempt) { tried.fake.failing = "nixos-install" })
	if told := tried.erased(); !strings.HasSuffix(fmt.Sprint(tried.failure), told) {
		t.Errorf("Install() = %v, want %q", tried.failure, told)
	}
	last := tried.fake.ran[len(tried.fake.ran)-1]
	if !strings.HasPrefix(last, "nixos-install ") {
		t.Errorf("after the system failed, Install() ran %q", last)
	}
	for name, want := range map[string]string{
		"/persist/passwords/alice":     aHash(43),
		"/persist/monad/" + hostKey:    "age1pq1trial\n",
		"/persist/monad/" + redactFile: "report: report",
	} {
		if content := read(t, tried.paths.Target+name); content != want {
			t.Errorf("before the start, %s is %q, want %q", name, content, want)
		}
	}
}

func TestInstallAsksEverythingBeforeTheErase(t *testing.T) {
	t.Parallel()

	tried := install(t)
	password := slices.Index(
		tried.human.said, "\nPassword of alice, for the login and for sudo",
	)
	erase := slices.IndexFunc(tried.human.said, func(said string) bool {
		return strings.HasSuffix(said, "Type erase to go on, anything else to stop: ")
	})
	if tried.failure != nil || password < 0 || erase < password {
		t.Errorf("Install() = %v, after %q", tried.failure, tried.human.said)
	}
}

func TestInstallTiesTheCopyToTheRepositoryOfTheHost(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	installErr := installer(fake, human, paths).Install(t.Context(), "trial")
	if installErr != nil {
		t.Fatal(installErr)
	}

	tied := "git -C " + paths.Target +
		"/persist/monad remote add origin https://github.com/alice/monad.git"
	if !slices.Contains(fake.ran, tied) {
		t.Errorf("%q is not in %q", tied, fake.ran)
	}
}

func TestInstallSaysWhatComesNext(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	installErr := installer(fake, human, paths).Install(t.Context(), "trial")
	if installErr != nil {
		t.Fatal(installErr)
	}

	told := `
Done. Remove the USB stick and run: reboot
The log of this installation is kept at /persist/installer.log.

After the first login, tie the repository to the one on GitHub:
  cd /persist/monad
  git fetch origin
  git reset --quiet "$(git config get monad.revision)" &&
    git ls-files --deleted -z ':(attr:export-ignore)' | git checkout-index -z --stdin
  git branch --set-upstream-to=origin/main
Then git status shows what the installer wrote, with the public key of the machine in
key.pub: send it with a pull request, and on its branch, on your PC, in monados/, run
task secrets:check: when this machine reads a secret, it says what to run next.
Once the branch stable there has it, nh os switch updates this machine.`
	if said := human.said[len(human.said)-1]; said != told {
		t.Errorf("the last message is %q, want %q", said, told)
	}
}

func TestInstallWritesTheKeyOfTheMachine(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	installErr := installer(fake, human, paths).Install(t.Context(), "trial")
	if installErr != nil {
		t.Fatal(installErr)
	}

	key := paths.Target + "/persist/keys/age.txt"
	if mode := modeOf(t, key); mode != 0o400 {
		t.Errorf("the key has mode %v", mode)
	}
	if mode := modeOf(t, filepath.Dir(key)); mode != 0o700 {
		t.Errorf("the folder of the key has mode %v", mode)
	}
	public := paths.Target + "/persist/monad/" + hostKey
	if content := read(t, public); content != "age1pq1trial\n" {
		t.Errorf("key.pub is %q", content)
	}
}

func TestInstallForgetsTheOldKeyBeforeItEvaluates(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	write(t, filepath.Join(paths.Working+".iso", hostKey), "age1pq1old\n")
	fake.failing = "nix eval"
	if installer(fake, human, paths).Install(t.Context(), "trial") == nil {
		t.Fatal("Install() did not fail")
	}
	_, statErr := os.Stat(filepath.Join(paths.Working, hostKey))
	if !errors.Is(statErr, fs.ErrNotExist) {
		t.Errorf("the old key.pub is still there: %v", statErr)
	}
}

func TestInstallKeepsTheSecretsAndTheirOwner(t *testing.T) {
	t.Parallel()

	kept := map[string]string{
		"monados/people/alice/owner.pub":      "age1pq1owner\n",
		"monados/people/alice/wifi.sops.json": "{}\n",
	}
	fake, human, paths := trial(t)
	write(t, filepath.Join(paths.Working+".iso", hostKey), "age1pq1old\n")
	for name, content := range kept {
		write(t, filepath.Join(paths.Working+".iso", name), content)
	}
	installErr := installer(fake, human, paths).Install(t.Context(), "trial")
	if installErr != nil {
		t.Fatal(installErr)
	}
	for name, want := range kept {
		if content := read(t, paths.Target+"/persist/monad/"+name); content != want {
			t.Errorf("%s is now %q", name, content)
		}
	}
}

func TestInstallRefusesAPersistenceThatIsNotMounted(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	system, isMap := paths.System.(fstest.MapFS)
	if !isMap {
		t.Fatal("the system of the trial is not a map")
	}
	system["proc/self/mountinfo"] = &fstest.MapFile{
		Data: []byte("22 1 0:21 / " + paths.Target + " rw - btrfs /dev/mapper/main rw\n" +
			"24 22 0:22 /@data " + paths.Target + "/persist/bulk/data" +
			" rw - btrfs /dev/mapper/bulk rw\n"),
	}
	installErr := installer(fake, human, paths).Install(t.Context(), "trial")
	if !errors.Is(installErr, errNotMounted) ||
		!strings.HasPrefix(installErr.Error(), "check the persistence root is mounted: ") {
		t.Fatalf("Install() did not stop at the mount: %v", installErr)
	}
	if _, statErr := os.Stat(paths.Target + "/persist"); !errors.Is(statErr, fs.ErrNotExist) {
		t.Errorf("something was written under the persistence root: %v", statErr)
	}
}

func TestInstallNeverReplacesAKey(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	key := paths.Target + "/persist/keys/age.txt"
	write(t, key, "the first key")
	installErr := installer(fake, human, paths).Install(t.Context(), "trial")
	if !errors.Is(installErr, fs.ErrExist) ||
		!strings.HasPrefix(installErr.Error(), "write the machine key: ") {
		t.Fatalf("Install() did not stop at the key: %v", installErr)
	}
	for _, run := range fake.ran {
		if strings.HasPrefix(run, "age-keygen") {
			t.Errorf("Install() ran %q", run)
		}
	}
	if content := read(t, key); content != "the first key" {
		t.Errorf("the key is now %q", content)
	}
}

func TestInstallWritesTheKeyBesideTheKeyOfTheBulkDisk(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	folder := paths.Target + "/persist/keys"
	fake.format = func() error { return writeBulkKey(folder) }
	installErr := installer(fake, human, paths).Install(t.Context(), "trial")
	if installErr != nil {
		t.Fatal(installErr)
	}

	if content := read(t, folder+"/bulk.key"); content != "the bulk key" {
		t.Errorf("the key of the bulk disk is now %q", content)
	}
	for name, want := range map[string]fs.FileMode{
		folder: 0o700, folder + "/age.txt": 0o400, folder + "/bulk.key": 0o400,
	} {
		if mode := modeOf(t, name); mode != want {
			t.Errorf("%s has the mode %o, want %o", name, mode, want)
		}
	}
}

func TestInstallClosesTheFolderOfTheKeysBeforeItMakesOne(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	folder := paths.Target + "/persist/keys"
	fake.format = func() error { return writeBulkKey(folder) }
	fake.failing = "age-keygen -pq"
	installErr := installer(fake, human, paths).Install(t.Context(), "trial")
	if !errors.Is(installErr, errProgram) {
		t.Fatalf("Install() did not stop at the key: %v", installErr)
	}
	if mode := modeOf(t, folder); mode != 0o700 {
		t.Errorf("%s has the mode %o, want 700", folder, mode)
	}
}

func TestInstallCreatesNoFolderForTheLog(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	fake.answers["nix eval"] = strings.Replace(
		fake.answers["nix eval"], "/persist/installer.log", "/persist/gone/installer.log", 1,
	)
	installErr := installer(fake, human, paths).Install(t.Context(), "trial")
	if !errors.Is(installErr, fs.ErrNotExist) ||
		!strings.HasPrefix(installErr.Error(), "keep the log: ") {
		t.Fatalf("Install() did not stop at the log: %v", installErr)
	}
	if _, statErr := os.Stat(paths.Target + "/persist/gone"); !errors.Is(statErr, fs.ErrNotExist) {
		t.Errorf("the folder of the log was created: %v", statErr)
	}
}

func TestInstallRefusesANameThatCannotBe(t *testing.T) {
	t.Parallel()

	for _, name := range []string{
		"", "-trial", "Trial", "../trial", "a b", strings.Repeat("a", 64),
	} {
		fake, human, paths := trial(t)
		started := installer(fake, human, paths)
		for _, refusal := range []error{
			started.Install(t.Context(), name), started.Enroll(t.Context(), name),
		} {
			if !errors.Is(refusal, ErrHostName) || len(fake.ran) != 0 {
				t.Errorf("the name %q gives %v, want %v", name, refusal, ErrHostName)
			}
		}
	}
}

func writeBulkKey(folder string) error {
	if folderErr := os.MkdirAll(folder, 0o750); folderErr != nil {
		return folderErr
	}

	return os.WriteFile(folder+"/bulk.key", []byte("the bulk key"), 0o400)
}
