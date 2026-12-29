// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx,wrapcheck // Names and fixtures are the specification.
package installation

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/andreaaazo/monad/monados/installer/program/internal/interview"
	"github.com/andreaaazo/monad/monados/installer/program/internal/schema"
)

const (
	hostKey  = "monados/hosts/trial/key.pub"
	hostNix  = "monados/hosts/trial/host.nix"
	aliceNix = "monados/people/alice/person.nix"
	readNix  = "nix-instantiate --eval --strict --expr "
	report   = `{"hardware": {"camera": [{"vendor": {"hex": "0bda"},
		"device": {"hex": "5689"}}], "usb": [{"vendor": {}}],
		"cpu": [{"model": 1, "model_name": "New"}],
		"disk": [{"model": "Fast", "serial": "` + serial + `"}], "system": {"model": "PC"}}}`
	serial = "S7KHNJ0X000000X"
)

var (
	errProgram = errors.New("the program failed")
	errTyped   = errors.New("nothing should be asked")
)

type person struct {
	chooses func(question string, options []string) int
	types   func(question string) string
	agrees  *bool
	picks   *int
	stop    *fault
	word    string
	offered []string
	said    []string
}

func (human *person) Choose(_ context.Context, question string, options []string) (int, error) {
	human.offered = options
	if human.chooses != nil {
		return human.chooses(question, options), human.stop.next(question)
	}
	if human.picks == nil {
		return 0, errTyped
	}

	return *human.picks, human.stop.next(question)
}

func (*person) ChooseSome(context.Context, string, []string, int) ([]int, error) {
	return nil, errTyped
}

func (human *person) Confirm(_ context.Context, question string) (bool, error) {
	human.said = append(human.said, question)
	if human.agrees == nil {
		return false, errTyped
	}

	return *human.agrees, human.stop.next(question)
}

func (human *person) Say(message string) error {
	human.said = append(human.said, message)

	return human.stop.next(message)
}

func (human *person) Secret(_ context.Context, question string) (string, error) {
	human.said = append(human.said, question)

	return "secret", human.stop.next(question)
}

func (human *person) Text(
	_ context.Context, question string, check func(answer string) error,
) (string, error) {
	human.said = append(human.said, question)
	if stopErr := human.stop.next(question); stopErr != nil {
		return "", stopErr
	}
	if human.types == nil {
		return human.word, check(human.word)
	}
	for {
		word := human.types(question)
		refusal := check(word)
		if refusal == nil {
			return word, nil
		}
		human.said = append(human.said, refusal.Error())
		if human.stop != nil && human.stop.at != "" {
			return "", errProgram
		}
	}
}

type programs struct {
	failure  error
	once     error
	format   func() error
	stop     *fault
	watch    func(run string)
	answers  map[string]string
	slots    slots
	key      string
	table    string
	failing  string
	hashed   string
	refusing string
	unknown  string
	ran      []string
	configs  []string
	keyless  bool
	loses    bool
}

func (fake *programs) Read(
	ctx context.Context, input, name string, arguments ...string,
) ([]byte, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	run := strings.Join(append([]string{name}, arguments...), " ")
	if failure := cmp.Or(fake.record(run), unsigned(name, arguments)); failure != nil {
		return nil, failure
	}
	if done, isSlot := fake.slots.act(name, arguments, input); isSlot {
		return done()
	}
	if failure := unlock(run, input); failure != nil {
		return nil, failure
	}

	fake.keep(name, run, input)

	switch {
	case strings.HasPrefix(run, writeKeyRun+"if="):
		return []byte(fake.key), nil
	case run == "ssh-keygen -l -f -":
		return []byte(regexp.MustCompile(`(?m)^ssh-ed25519 (\S+)$`).
			ReplaceAllString(input, "256 SHA256:$1 no comment (ED25519)")), nil
	case name == "nixfmt":
		return []byte(input), nil
	case strings.Contains(run, "--arg-from-stdin report"):
		public := strings.ReplaceAll(input, serial, "")

		return []byte(`{"public": ` + public + `, "unknown": [` + fake.unknown + `]}`), nil
	case strings.Contains(run, "--raw"):
		return []byte("{ written = true; }\n"), nil
	}

	return fake.tell(run)
}

func (fake *programs) Run(ctx context.Context, name string, arguments ...string) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if configErr := fake.keepConfig(name, arguments); configErr != nil {
		return configErr
	}

	run := strings.Join(append([]string{name}, arguments...), " ")
	if failure := fake.record(run); failure != nil {
		return failure
	}
	if name != ageKeygen || fake.keyless {
		return nil
	}

	return writeTrialKey(arguments)
}

func (fake *programs) Talk(ctx context.Context, name string, arguments ...string) error {
	if runErr := fake.Run(ctx, name, arguments...); runErr != nil || fake.format == nil {
		return runErr
	}

	return fake.format()
}

func (fake *programs) keep(name, run, input string) {
	switch {
	case name == "mkpasswd":
		fake.hashed = input
	case name == "sfdisk":
		fake.table = input
	case strings.HasPrefix(run, writeKeyRun+"of=") && !fake.loses:
		fake.key = input
	default:
	}
}

func (fake *programs) keepConfig(name string, arguments []string) error {
	if name != "sbctl" || len(arguments) < 2 || arguments[0] != "--config" {
		return nil
	}
	settings, readErr := os.ReadFile(arguments[1])
	if readErr != nil {
		return readErr
	}
	fake.configs = append(fake.configs, string(settings))

	return nil
}

func (fake *programs) record(run string) error {
	fake.ran = append(fake.ran, run)
	if fake.watch != nil {
		fake.watch(run)
	}
	if fake.failing != "" && strings.HasPrefix(run, fake.failing) ||
		fake.refusing != "" && strings.Contains(run, fake.refusing) {
		return cmp.Or(fake.failure, errProgram)
	}
	if strings.HasPrefix(run, "/readable /dev/md") {
		refusal := fake.once
		fake.once = nil

		return refusal
	}

	return fake.stop.next(run)
}

func (fake *programs) tell(run string) ([]byte, error) {
	for prefix, answer := range fake.answers {
		if strings.HasPrefix(run, prefix) {
			return []byte(answer), nil
		}
	}

	return nil, errProgram
}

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

func TestPrepareWritesTheFilesAndStops(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	prepareErr := installer(fake, human, paths).Prepare(t.Context(), "trial")
	if prepareErr != nil {
		t.Fatal(prepareErr)
	}

	host := read(t, filepath.Join(paths.Working, hostNix))
	if host != header("")+"{ written = true; }\n" {
		t.Errorf("the host file is %q", host)
	}
	for _, run := range fake.ran {
		if strings.HasPrefix(run, "nix build") || strings.HasPrefix(run, "age-keygen") ||
			run == "/format" {
			t.Errorf("Prepare() ran %q", run)
		}
	}
	last := "trial is ready in " + paths.Working + ".\nTo install it: installer install trial"
	if human.said[len(human.said)-1] != last {
		t.Errorf("Prepare() ends with %q, want %q", human.said, last)
	}
}

func TestPrepareKeepsTheKeyOfTheHost(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	write(t, filepath.Join(paths.Working+".iso", hostKey), "age1pq1kept\n")
	prepareErr := installer(fake, human, paths).Prepare(t.Context(), "trial")
	if prepareErr != nil {
		t.Fatal(prepareErr)
	}
	if content := read(t, filepath.Join(paths.Working, hostKey)); content != "age1pq1kept\n" {
		t.Errorf("key.pub is now %q", content)
	}
	if said := strings.Join(human.said, "\n"); strings.Contains(said, "Left out") {
		t.Errorf("Prepare() left out nothing, and said %q", said)
	}
}

func TestPrepareKeepsAHostThatIsRight(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	kept := "# kept\n\n{ stateVersion = \"26.11\"; }\n"
	write(t, filepath.Join(paths.Working, hostNix), kept)
	write(t, paths.Working+"/monados/hosts/trial/facter.json",
		`{"hardware": {"cpu": [{"model": 1, "model_name": "Slow"}], "disk": [{"model": "Old"}]}}`)
	write(t, filepath.Join(paths.Working, redactFile), "report: report")
	fake.answers["nix-instantiate"] = `{"stateVersion": "26.11"}`
	fake.unknown = `"owner", "wwid"`

	prepareErr := installer(fake, human, paths).Prepare(t.Context(), "trial")
	if prepareErr != nil {
		t.Fatal(prepareErr)
	}
	if host := read(t, filepath.Join(paths.Working, hostNix)); host != kept {
		t.Errorf("the host file is now %q", host)
	}
	wrote := read(t, paths.Working+"/monados/hosts/trial/facter.json")
	if strings.Contains(wrote, serial) {
		t.Errorf("Prepare() wrote what the filter drops: %s", wrote)
	}
	said := strings.Join(human.said, "\n")
	for _, change := range []string{
		"- cpu: Slow", "- disk: Old", "+ cpu: New", "+ disk: Fast",
		"Left out of facter.json, because monados/contracts/host/redact.nix does not know them: " +
			"owner, wwid. Judge each there.",
		"+ camera: its name is left out on purpose, as it can hold a serial number; " +
			"its ids are [0bda 5689]",
		"+ usb: its name is left out on purpose, as it can hold a serial number; its ids are []",
	} {
		if !strings.Contains(said, change) {
			t.Errorf("%q is not in %q", change, said)
		}
	}
}

func TestPrepareAsksForThePersonOfANewHost(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	people := filepath.Join(paths.Working+".iso", peopleFolder)
	write(t, filepath.Join(people, "vader", personFile), "the person")
	write(t, filepath.Join(people, "luke", personFile), "invented")
	write(t, filepath.Join(people, "nobody"), "")
	fake.answers[readNix+"the person"] = `{}`
	fake.answers[readNix+"invented"] = `{"placeholder": true}`
	first := 0
	human.picks, human.word = &first, "alice"
	prepareErr := workstations(fake, human, paths).Prepare(t.Context(), "trial")
	if prepareErr != nil {
		t.Fatal(prepareErr)
	}

	if want := []string{"someone new", "vader"}; !slices.Equal(human.offered, want) {
		t.Errorf("Prepare() offered %q, want %q", human.offered, want)
	}
	wrote := slices.DeleteFunc(slices.Clone(fake.ran), func(run string) bool {
		return !strings.Contains(run, "--raw") && !strings.HasPrefix(run, nixProgram+" eval")
	})
	if len(wrote) != 3 || !strings.HasPrefix(wrote[2], nixProgram) ||
		!strings.Contains(wrote[0], `--argstr host {"role":{"workstation":{"user":"alice"}}} `) ||
		!strings.Contains(wrote[1], `--argstr host {"git":{"author":"alice"},"keyboards":{}} `) {
		t.Errorf("Prepare() wrote and checked %q", wrote)
	}
	for _, name := range []string{hostNix, aliceNix} {
		if content := read(t, filepath.Join(paths.Working, name)); content !=
			header("")+"{ written = true; }\n" {
			t.Errorf("%s is %q", name, content)
		}
	}
}

func TestPrepareStopsAtSomeoneItCannotRead(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	first := 0
	human.picks = &first
	vader := path.Join(peopleFolder, "vader", personFile)
	write(t, filepath.Join(paths.Working+".iso", vader), "broken")
	prepareErr := workstations(fake, human, paths).Prepare(t.Context(), "trial")
	if !errors.Is(prepareErr, errProgram) || !strings.Contains(prepareErr.Error(), vader) {
		t.Errorf("Prepare() = %v, want it to name %s", prepareErr, vader)
	}
	if want := []string{"workstation"}; !slices.Equal(human.offered, want) {
		t.Errorf("Prepare() went on, and offered %q", human.offered)
	}
}

func TestRealPeopleHaveTheirKeysAndNobodyInvented(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	for name, answered := range map[string]string{
		"alice": `{"sshKeys": {"laptop": "ssh-ed25519 AAAA", "phone": "ssh-ed25519 BBBB"}}`,
		"bob":   `{}`,
		"luke":  `{"placeholder": true, "sshKeys": {"laptop": "ssh-ed25519 AAAA"}}`,
	} {
		write(t, filepath.Join(paths.Working, peopleFolder, name, personFile), "of "+name)
		fake.answers[readNix+"of "+name] = answered
	}
	repository, openErr := os.OpenRoot(paths.Working)
	if openErr != nil {
		t.Fatal(openErr)
	}
	t.Cleanup(func() {
		if closeErr := repository.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	})

	todo := &job{Installation: installer(fake, human, paths), repository: repository}
	people, readErr := todo.realPeople(t.Context(), []string{"alice", "bob", "luke", "new"})
	want := []interview.Person{
		{Name: "alice", Keys: map[string]string{
			"laptop": "ssh-ed25519 AAAA", "phone": "ssh-ed25519 BBBB",
		}},
		{Name: "bob", Keys: make(map[string]string)},
		{Name: "new", Keys: make(map[string]string)},
	}
	if readErr != nil || !reflect.DeepEqual(people, want) {
		t.Errorf("realPeople() = %v, %v, want %v", people, readErr, want)
	}
}

func TestPrepareOffersTheRepositoriesOfTheOtherHostsOfThePerson(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	for name, answered := range map[string]string{
		"attic":  `{"role": {"workstation": {"repository": "bob/monad", "user": "bob"}}}`,
		"closet": `{"role": {"server": {"repository": "alice/server", "user": "alice"}}}`,
		"desk":   `{"role": {"workstation": {"repository": "alice/monad", "user": "alice"}}}`,
		"lab":    `{"role": {"workstation": {"repository": "alice/older", "user": "alice"}}}`,
		"trial":  `{"role": {"workstation": {"user": "alice"}}}`,
	} {
		write(t, filepath.Join(paths.Working+".iso", hostsFolder, name, hostFile), "of "+name)
		fake.answers[readNix+"of "+name] = answered
	}
	write(t, filepath.Join(paths.Working+".iso", hostsFolder, "empty", "facter.json"), "{}")
	write(t, filepath.Join(paths.Working+".iso", aliceNix), "the person")
	fake.answers[readNix+"the person"] = `{"git": {"author": "Alice Rossi"}, "keyboards": {}}`
	last := 3
	human.picks = &last
	prepareErr := tied(fake, human, paths).Prepare(t.Context(), "trial")
	if prepareErr != nil {
		t.Fatal(prepareErr)
	}

	want := []string{
		"another one", "alice/server, used by closet", "alice/monad, used by desk",
		"alice/older, used by lab",
	}
	if !slices.Equal(human.offered, want) {
		t.Errorf("Prepare() offered %q, want %q", human.offered, want)
	}
	if !slices.ContainsFunc(fake.ran, func(run string) bool {
		return strings.Contains(run, `--argstr host `+
			`{"role":{"workstation":{"repository":"alice/older","user":"alice"}}} `)
	}) {
		t.Errorf("Prepare() did not write the repository that was chosen: %q", fake.ran)
	}
}

func TestPrepareStopsAtAnotherHostItCannotRead(t *testing.T) {
	t.Parallel()

	other := path.Join(hostsFolder, "desk", hostFile)
	for name, unreadable := range map[string]string{
		"it is not Nix":  other,
		"it is a folder": path.Join(other, "folder"),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			fake, human, paths := trial(t)
			write(t, filepath.Join(paths.Working+".iso", hostNix), "the host")
			write(t, filepath.Join(paths.Working+".iso", unreadable), "broken")
			fake.answers[readNix+"the host"] = `{"role": {"workstation": {"user": "alice"}}}`
			prepareErr := tied(fake, human, paths).Prepare(t.Context(), "trial")
			if prepareErr == nil || !strings.Contains(prepareErr.Error(), other) {
				t.Errorf("Prepare() = %v, want it to name %s", prepareErr, other)
			}
			if said := strings.Join(human.said, "\n"); strings.Contains(said, "Answer: ") {
				t.Errorf("Prepare() asked something: %q", said)
			}
		})
	}
}

func TestTheOtherHostsAreNotOfferedWhenTheirFolderCannotBeRead(t *testing.T) {
	t.Parallel()

	folder := t.TempDir()
	write(t, filepath.Join(folder, hostsFolder), "not a folder")
	repository, openErr := os.OpenRoot(folder)
	if openErr != nil {
		t.Fatal(openErr)
	}
	t.Cleanup(func() {
		if closeErr := repository.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	})

	hosts, listErr := (&job{repository: repository}).hostsOf(t.Context(), "alice")
	if listErr == nil {
		t.Errorf("hostsOf() = %v, want it to stop at %s", hosts, hostsFolder)
	}
}

func TestPrepareReadsNoOtherHostWhenNothingIsMissing(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	write(t, filepath.Join(paths.Working+".iso", hostNix), "the host")
	write(t, filepath.Join(paths.Working+".iso", hostsFolder, "desk", hostFile), "broken")
	write(t, filepath.Join(paths.Working+".iso", aliceNix), "the person")
	fake.answers[readNix+"the host"] = `{"role": {"workstation": ` +
		`{"repository": "alice/monad", "user": "alice"}}}`
	fake.answers[readNix+"the person"] = `{"git": {"author": "Alice Rossi"}, "keyboards": {}}`
	prepareErr := tied(fake, human, paths).Prepare(t.Context(), "trial")
	if prepareErr != nil {
		t.Errorf("Prepare() = %v, want it to leave the other host alone", prepareErr)
	}
}

func TestPrepareRefusesANameThatItsFolderLacks(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	first := 0
	human.picks, human.word = &first, "alice"
	started := workstations(fake, human, paths)
	started.image.Folders = map[string]string{"user": t.TempDir()}
	prepareErr := started.Prepare(t.Context(), "trial")
	if prepareErr == nil || !strings.Contains(prepareErr.Error(), "nothing with this name") {
		t.Errorf("Prepare() = %v, want it to refuse alice", prepareErr)
	}
}

func TestPrepareAsksOnlyForThePersonThatAStoppedRunLeftOut(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	write(t, filepath.Join(paths.Working+".iso", hostNix), "the host")
	fake.answers[readNix+"the host"] = `{"role": {"workstation": {"user": "alice"}}}`
	human.word = "Alice Rossi"
	prepareErr := workstations(fake, human, paths).Prepare(t.Context(), "trial")
	if prepareErr != nil {
		t.Fatal(prepareErr)
	}

	if host := read(t, filepath.Join(paths.Working, hostNix)); host != "the host" {
		t.Errorf("the host file is now %q", host)
	}
	if content := read(t, filepath.Join(paths.Working, aliceNix)); content !=
		header("")+"{ written = true; }\n" {
		t.Errorf("the file of the person is %q", content)
	}
	if !slices.Contains(human.said, "\n"+aliceNix+" is new.") {
		t.Errorf("Prepare() does not say that the person is new: %q", human.said)
	}
}

func TestPrepareKeepsAPersonWhoIsThere(t *testing.T) {
	t.Parallel()

	for name, answered := range map[string]struct{ host, person string }{
		"on a workstation, who is complete": {
			host:   `{"role": {"workstation": {"user": "alice"}}}`,
			person: `{"git": {"author": "Alice Rossi"}, "keyboards": {"k3": "de"}}`,
		},
		"on a server, who states nothing": {
			host: `{"role": {"server": {"user": "alice"}}}`, person: `{}`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			fake, human, paths := trial(t)
			write(t, filepath.Join(paths.Working+".iso", hostNix), "the host")
			write(t, filepath.Join(paths.Working+".iso", aliceNix), "the person")
			fake.answers[readNix+"the host"] = answered.host
			fake.answers[readNix+"the person"] = answered.person
			prepareErr := workstations(fake, human, paths).Prepare(t.Context(), "trial")
			if prepareErr != nil {
				t.Fatal(prepareErr)
			}

			if content := read(t, filepath.Join(paths.Working, aliceNix)); content != "the person" {
				t.Errorf("the file of the person is now %q", content)
			}
			if said := strings.Join(human.said, "\n"); strings.Contains(said, "Answer: ") {
				t.Errorf("Prepare() asked something: %q", said)
			}
		})
	}
}

func TestPrepareCompletesAPersonWhoLacksSomething(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	write(t, filepath.Join(paths.Working+".iso", hostNix), "the host")
	write(t, filepath.Join(paths.Working+".iso", aliceNix), "# kept\n\nthe person")
	fake.answers[readNix+"the host"] = `{"role": {"workstation": {"user": "alice"}}}`
	fake.answers[readNix+"# kept"] = `{"keyboards": {"k3": "de"}}`
	human.word = "Alice Rossi"
	prepareErr := workstations(fake, human, paths).Prepare(t.Context(), "trial")
	if prepareErr != nil {
		t.Fatal(prepareErr)
	}

	if !slices.ContainsFunc(fake.ran, func(run string) bool {
		return strings.Contains(
			run, `--argstr host {"git":{"author":"Alice Rossi"},"keyboards":{"k3":"de"}} `,
		)
	}) {
		t.Errorf("Prepare() did not write what the person had: %q", fake.ran)
	}
	if content := read(t, filepath.Join(paths.Working, aliceNix)); content !=
		"# kept\n\n{ written = true; }\n" {
		t.Errorf("the file of the person is %q", content)
	}
}

func TestPrepareStopsAtAPersonItCannotRead(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	write(t, filepath.Join(paths.Working+".iso", hostNix), "the host")
	write(t, filepath.Join(paths.Working+".iso", aliceNix), "broken")
	fake.answers[readNix+"the host"] = `{"role": {"workstation": {"user": "alice"}}}`
	human.word = "Alice Rossi"
	prepareErr := workstations(fake, human, paths).Prepare(t.Context(), "trial")
	if !errors.Is(prepareErr, errProgram) || !strings.Contains(prepareErr.Error(), aliceNix) {
		t.Fatalf("Prepare() = %v, want it to name %s", prepareErr, aliceNix)
	}
	if content := read(t, filepath.Join(paths.Working, aliceNix)); content != "broken" {
		t.Errorf("the file of the person is now %q", content)
	}
}

func TestPrepareStopsWhenItCannotReadTheFolderOrTheFileOfAPerson(t *testing.T) {
	t.Parallel()

	for unreadable, host := range map[string]string{
		peopleFolder:         `{"role": {"server": {}}}`,
		aliceNix + "/folder": `{"role": {"workstation": {"user": "alice"}}}`,
	} {
		t.Run(unreadable, func(t *testing.T) {
			t.Parallel()

			fake, human, paths := trial(t)
			write(t, filepath.Join(paths.Working+".iso", hostNix), "the host")
			write(t, filepath.Join(paths.Working+".iso", unreadable), "")
			fake.answers[readNix+"the host"] = host
			prepareErr := workstations(fake, human, paths).Prepare(t.Context(), "trial")
			var pathErr *fs.PathError
			if !errors.As(prepareErr, &pathErr) || strings.HasPrefix(pathErr.Op, "mkdir") {
				t.Errorf("Prepare() = %v, want it to stop at %s", prepareErr, unreadable)
			}
		})
	}
}

func TestThePlanReadsTheNamesThatNixGives(t *testing.T) {
	t.Parallel()

	_, body, found := strings.Cut(planExpression, "\nin\n")
	if !found {
		t.Fatal("nix/plan.nix has no body")
	}
	matches := regexp.MustCompile(`(?m)^ {2}(\w+) =`).FindAllStringSubmatch(body, -1)
	given := make([]string, 0, len(matches))
	for _, match := range matches {
		given = append(given, match[1])
	}

	fields := reflect.TypeFor[plan]()
	read := make([]string, 0, fields.NumField())
	for field := range fields.Fields() {
		read = append(read, field.Tag.Get("json"))
	}

	slices.Sort(given)
	slices.Sort(read)
	if !slices.Equal(given, read) {
		t.Errorf("nix/plan.nix gives %q, the plan reads %q", given, read)
	}
}

func TestHeaderGivesALicenseToANewFile(t *testing.T) {
	t.Parallel()

	lines := strings.Split(header(""), "\n")
	if len(lines) != 5 || lines[1] != "#" || lines[3] != "" {
		t.Fatalf("header() = %q", lines)
	}
	for _, position := range []int{0, 2} {
		if !strings.HasPrefix(lines[position], "# SPDX-") {
			t.Errorf("header() = %q", lines)
		}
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

func installer(fake *programs, human *person, paths Paths) *Installation {
	return New(&Image{
		Installed: &Installed{
			Label: "system", Keys: "/persist/keys/sbctl", Name: "opened",
			Repository: "/persist/monad",
			Mounts: []Mount{
				{Device: "/dev/opened", Options: "subvol=@nix", Path: "/nix"},
				{Device: "/dev/opened", Options: "subvol=@persist", Path: "/persist"},
			},
		},
		KeyMap:       "layout of the stick",
		MicrosoftKEK: paths.Working + ".der",
		Release:      "27.05",
		Repository:   paths.Working + ".iso",
		Revision:     "1234",
		Schema: &schema.Field{Kind: schema.Group, Fields: map[string]*schema.Field{
			"stateVersion": {Kind: schema.Text},
		}},
	}, paths, human, fake, slog.New(slog.DiscardHandler))
}

func workstations(fake *programs, human *person, paths Paths) *Installation {
	started := installer(fake, human, paths)
	started.image.Schema = &schema.Field{Kind: schema.Group, Fields: map[string]*schema.Field{
		"role": {Kind: schema.Variant, Fields: map[string]*schema.Field{
			"workstation": {Kind: schema.Group, Fields: map[string]*schema.Field{
				"user": {Kind: schema.Text},
			}},
		}},
	}}
	started.image.Person = &schema.Field{Kind: schema.Group, Fields: map[string]*schema.Field{
		"git": {Kind: schema.Group, Fields: map[string]*schema.Field{
			"author": {Kind: schema.Text},
		}},
		"keyboards": {Kind: schema.Table},
	}}

	return started
}

func modeOf(t *testing.T, name string) fs.FileMode {
	t.Helper()

	found, statErr := os.Stat(name)
	if statErr != nil {
		t.Fatal(statErr)
	}

	return found.Mode().Perm()
}

func read(t *testing.T, name string) string {
	t.Helper()

	content, readErr := fs.ReadFile(os.DirFS(filepath.Dir(name)), filepath.Base(name))
	if readErr != nil {
		t.Fatal(readErr)
	}

	return string(content)
}

func aHash(length int) string {
	return "$y$j9T$" + strings.Repeat("s", 22) + "$" + strings.Repeat("h", length) + "\n"
}

func tied(fake *programs, human *person, paths Paths) *Installation {
	started := workstations(fake, human, paths)
	asked := started.image.Schema.Fields["role"].Fields["workstation"]
	asked.Fields["repository"] = &schema.Field{Kind: schema.Text}

	return started
}

func trial(t *testing.T) (*programs, *person, Paths) {
	t.Helper()

	folder := t.TempDir()
	target := filepath.Join(folder, "mnt")
	paths := Paths{
		System:  mounted(target),
		Log:     filepath.Join(folder, "installer.log"),
		Target:  target,
		Working: filepath.Join(folder, "monad"),
	}
	write(t, filepath.Join(paths.Working+".iso", redactFile), "report: report")
	write(t, paths.Log, "the log")
	writeStart(t, target+"/boot")

	keys := "/persist/keys/sbctl"
	//nolint:gosec // It is the name of a file, and not a password.
	decided, encodeErr := json.Marshal(plan{
		Disks:       []string{"/dev/disk/by-id/nvme-Fast_1"},
		Format:      "/format.drv",
		Group:       os.Getgid(),
		Key:         "/persist/keys/age.txt",
		KeyMap:      "/keymap",
		Keys:        &keys,
		Log:         "/persist/installer.log",
		MainDisk:    "/dev/disk/by-id/nvme-Fast_1",
		Name:        "alice",
		Origin:      "https://github.com/alice/monad.git",
		Password:    "/persist/passwords/alice",
		Persistence: "/persist",
		Repository:  "/persist/monad",
		Reserved:    1048575, Menu: true, Starts: []string{"/boot"},
		System: "/system.drv",
		User:   os.Getuid(),
	})
	if encodeErr != nil {
		t.Fatal(encodeErr)
	}

	return &programs{answers: map[string]string{
		"lsblk": `{"blockdevices": [{"name": "nvme0n1", "type": "disk", "tran": "nvme",
			"size": 1099511627776, "model": "Fast", "mountpoints": [null], "children": [
				{"name": "nvme0n1p1", "type": "part", "partn": 1, "partlabel": "disk-main-ESP"}
			]}]}`,
		"age-keygen -y": "age1pq1trial\n",
		"mkpasswd":      aHash(43),
		"nix build --no-link --print-out-paths /format.drv^out": "/format\n",
		"nix build --no-link --print-out-paths /system.drv^out": "/system\n",
		"nix eval":      string(decided),
		"nix path-info": `{"info": {"system": {"closureSize": 1048576}}}`,
		"nixos-facter":  report,
		"gpgv":          "", "mount": "", "nix store": "", "sysctl": "",
		"udevadm info --query=property --property=DEVLINKS,ID_PATH,ID_SERIAL_SHORT" +
			" --name=/dev/nvme0n1": "DEVLINKS=/dev/disk/by-id/nvme-Fast_1" +
			" /dev/disk/by-id/nvme-Fast_1_1\nID_SERIAL_SHORT=1\n",
	}}, &person{word: eraseWord}, paths
}

func mounted(target string) fstest.MapFS {
	system := make(fstest.MapFS)
	for name, content := range map[string]string{
		"proc/cpuinfo": "processor : 0\n",
		"proc/meminfo": "MemTotal: 1 kB\n",
		"proc/self/mountinfo": "22 1 0:21 / " + target + " rw - btrfs /dev/mapper/main rw\n" +
			"23 22 0:21 /@persist " + filepath.Join(target, "persist") +
			" rw - btrfs /dev/mapper/main rw\n",
		"proc/vmstat": "oom_kill 3\n",
	} {
		system[name] = &fstest.MapFile{Data: []byte(content)}
	}
	plugIn(system, "nvme-Fast_1", "nvme-Fast_1_1")

	return system
}

func plugIn(system fstest.MapFS, names ...string) {
	for _, name := range names {
		system["dev/disk/by-id/"+name] = &fstest.MapFile{
			Data: []byte("../../" + name), Mode: fs.ModeSymlink,
		}
		system["dev/"+name] = new(fstest.MapFile)
	}
}

func withADisk() *schema.Field {
	field := &schema.Field{Kind: schema.Text}
	for _, name := range []string{"device", "main", "disks"} {
		field = &schema.Field{Kind: schema.Group, Fields: map[string]*schema.Field{name: field}}
	}

	return &schema.Field{
		Kind: schema.Variant, Fields: map[string]*schema.Field{"workstation": field},
	}
}

func write(t *testing.T, name, content string) {
	t.Helper()

	if folderErr := os.MkdirAll(filepath.Dir(name), privateFolder); folderErr != nil {
		t.Fatal(folderErr)
	}
	if writeErr := os.WriteFile(name, []byte(content), 0o600); writeErr != nil {
		t.Fatal(writeErr)
	}
}

func writeBulkKey(folder string) error {
	if folderErr := os.MkdirAll(folder, 0o750); folderErr != nil {
		return folderErr
	}

	return os.WriteFile(folder+"/bulk.key", []byte("the bulk key"), 0o400)
}

func writeTrialKey(arguments []string) error {
	output := slices.Index(arguments, outputFlag)
	if output < 0 || output+1 >= len(arguments) {
		return errProgram
	}
	key, openErr := os.OpenFile(arguments[output+1], os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if openErr != nil {
		return openErr
	}
	if _, writeErr := key.WriteString("AGE-SECRET-KEY-PQ-1TRIAL\n"); writeErr != nil {
		return errors.Join(writeErr, key.Close())
	}

	return key.Close()
}
