// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,maintidx,wrapcheck // Names and fixtures are the specification.
package installation

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/andreaaazo/monad/monados/installer/program/internal/firmware/firmwaretest"
	"github.com/andreaaazo/monad/monados/installer/program/internal/schema"
)

const (
	hostKey  = "hosts/trial/key.pub"
	hostNix  = "hosts/trial/host.nix"
	aliceNix = "people/alice/person.nix"
	readNix  = "nix-instantiate --eval --strict --expr "

	writtenText = "{ written = true; }\n"

	machineFolder = "/persist/monad/"

	theCode = "path:/code?dir=monados&rev=1234"

	report = `{"hardware": {"camera": [{"vendor": {"hex": "0bda"},
		"device": {"hex": "5689"}}], "usb": [{"vendor": {}}],
		"cpu": [{"model": 1, "model_name": "New"}],
		"disk": [{"model": "Fast", "serial": "` + serial + `"}], "system": {"model": "PC"}}}`
	serial   = "S7KHNJ0X000000X"
	uefiFile = "sys/firmware/efi/fw_platform_size"

	mostSecrets = 9
)

var (
	errProgram = errors.New("the program failed")
	errTyped   = errors.New("nothing should be asked")
)

type person struct {
	chooses func(question string, options []string) int
	types   func(question string) string
	hides   func(question string) string
	agrees  *bool
	picks   *int
	stop    *fault
	word    string
	secrets []string
	offered []string
	said    []string
	hid     int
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
	human.hid++
	if human.hid > mostSecrets {
		return "", errTyped
	}

	if human.secrets == nil {
		return human.hide(question), human.stop.next(question)
	}
	if len(human.secrets) == 0 {
		return "", errTyped
	}
	secret := human.secrets[0]
	human.secrets = human.secrets[1:]

	return secret, human.stop.next(question)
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

func (human *person) hide(question string) string {
	switch {
	case !strings.HasPrefix(question, "\nThe passphrase of "):
		return "secret"
	case human.hides == nil:
		return ownPassphrase
	default:
		return human.hides(question)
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
	encoded  string
	rereads  string
	failing  string
	hashed   string
	refusing string
	inMemory string
	unknown  string
	ran      []string
	uncut    []string
	configs  []string
	keyless  bool
	loses    bool
	isOut    bool
	wears    bool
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

	fake.keep(ctx, name, run, input)

	switch {
	case strings.HasPrefix(run, writeKeyRun):
		return fake.copies(run, input)
	case run == "ssh-keygen -l -f -":
		return []byte(regexp.MustCompile(`(?m)^(?:restrict )?ssh-ed25519 (\S+)$`).
			ReplaceAllString(input, "256 SHA256:$1 no comment (ED25519)")), nil
	case strings.Contains(run, "--arg-from-stdin report"):
		public := strings.ReplaceAll(input, serial, "")

		return []byte(`{"public": ` + public + `, "unknown": [` + fake.unknown + `]}`), nil
	case strings.Contains(run, "--raw"):
		fake.encoded = arguments[slices.Index(arguments, "host")+1]

		return []byte(writtenText), nil
	case run == readNix+writtenText+" --json --option pure-eval true":
		return fake.reread()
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

// copies is dd on the stick of the key, or on the file that it makes in memory once the stick
// is out.
func (fake *programs) copies(run, input string) ([]byte, error) {
	held, reads := &fake.key, strings.HasPrefix(run, writeKeyRun+"if=")
	if fake.isOut {
		held = &fake.inMemory
	}
	switch {
	case fake.isOut && *held == "" && (reads || strings.Contains(run, "nocreat")):
		return nil, errProgram
	case reads:
		return []byte(*held), nil
	case fake.wears:
		*held = strings.Repeat("x", len(input))
	case !fake.loses:
		*held = input
	default:
	}

	return nil, nil
}

func (fake *programs) keep(ctx context.Context, name, run, input string) {
	if ctx.Done() == nil {
		fake.uncut = append(fake.uncut, run)
	}
	switch name {
	case "mkpasswd":
		fake.hashed = input
	case "sfdisk":
		fake.table = input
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

func (fake *programs) reread() ([]byte, error) {
	var read any
	decodeErr := json.Unmarshal([]byte(cmp.Or(fake.rereads, fake.encoded)), &read)
	if decodeErr != nil {
		return nil, decodeErr
	}

	return json.Marshal(read)
}

func (fake *programs) tell(run string) ([]byte, error) {
	for prefix, answer := range fake.answers {
		if strings.HasPrefix(run, prefix) {
			return []byte(answer), nil
		}
	}

	return nil, errProgram
}

type attempt struct {
	failure   error
	fake      *programs
	human     *person
	variables firmwaretest.Variables
	paths     Paths
	plan      *plan
	keys      string
	named     string
	handed    string
	wrong     int
}

func (tried *attempt) ranOne(program string) bool {
	return slices.ContainsFunc(tried.fake.ran, func(run string) bool {
		return strings.HasPrefix(run, program)
	})
}

func (tried *attempt) replace(program, before, after string) {
	tried.fake.answers[program] = strings.Replace(tried.fake.answers[program], before, after, 1)
}

func (tried *attempt) says(words string) bool {
	return strings.Contains(strings.Join(tried.human.said, "\n"), words)
}

func (tried *attempt) system(t *testing.T) fstest.MapFS {
	t.Helper()

	system, isMap := tried.paths.System.(fstest.MapFS)
	if !isMap {
		t.Fatal("the system of the trial is not a map")
	}

	return system
}

func install(t *testing.T, changes ...func(tried *attempt)) *attempt {
	t.Helper()

	tried := prepared(t, changes)
	tried.failure = installer(tried.fake, tried.human, tried.paths).Install(t.Context(), "trial")

	return tried
}

func prepared(t *testing.T, changes []func(tried *attempt)) *attempt {
	t.Helper()

	fake, human, paths := trial(t)
	write(t, paths.Target+".der", microsoft)

	tried := &attempt{
		fake: fake, human: human, keys: paths.Target + "/persist/keys/sbctl", paths: paths,
		variables: firmwaretest.Shipped(t),
	}
	for _, change := range changes {
		change(tried)
	}
	tried.variables.Write(tried.system(t))

	return tried
}

func installer(fake *programs, human *person, paths Paths) *Installation {
	return New(&Image{
		Arrays: "/monad-arrays",
		Code:   theCode,
		Data:   carried(paths),
		Installed: &Installed{
			Key: "/persist/keys/age.txt", Keys: "/persist/keys/sbctl", Label: "system",
			Name: "opened",
			Mounts: []Mount{
				{Device: "/dev/opened", Options: "subvol=@nix", Path: "/nix"},
				{Device: "/dev/opened", Options: "subvol=@persist", Path: "/persist"},
			},
		},
		KeyMap:       "layout of the stick",
		MicrosoftKEK: paths.Target + ".der",
		Release:      "27.05",
		Redact:       "report: report",
		Revision:     "1234",
		Volume:       "the ISO",
		Schema: &schema.Field{Kind: schema.Group, Fields: map[string]*schema.Field{
			"stateVersion": {Kind: schema.Text},
		}},
	}, paths, human, fake, slog.New(slog.DiscardHandler))
}

func workstations(fake *programs, human *person, paths Paths) *Installation {
	started := installer(fake, human, paths)
	started.image.Schema = &schema.Field{Kind: schema.Group, Fields: map[string]*schema.Field{
		"role": {Kind: schema.Variant, Fields: map[string]*schema.Field{
			"workstation": {Kind: schema.Group},
		}},
		"user": {Kind: schema.Text},
	}}
	started.image.Person = &schema.Field{Kind: schema.Group, Fields: map[string]*schema.Field{
		"git": {Kind: schema.Group, Fields: map[string]*schema.Field{
			"author": {Kind: schema.Text},
		}},
		"keyboards": {Kind: schema.Table},
	}}

	return started
}

// carried is the folder of the owner on the ISO.
func carried(paths Paths) string { return paths.Working + ".iso" }

func filesIn(t *testing.T, folder string) []string {
	t.Helper()

	var files []string
	walkErr := fs.WalkDir(
		os.DirFS(folder), ".", func(name string, entry fs.DirEntry, walkErr error) error {
			if walkErr == nil && !entry.IsDir() {
				files = append(files, name)
			}

			return walkErr
		},
	)
	if walkErr != nil {
		t.Fatal(walkErr)
	}

	return files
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
	write(t, filepath.Join(carried(paths), flakeFile), "the flake")
	write(t, paths.Log, "the log")
	writeStart(t, target+"/boot")

	keys := "/persist/keys/sbctl"
	//nolint:gosec // It is the name of a file, and not a password.
	decided, encodeErr := json.Marshal(plan{
		Disks:       []string{"/dev/disk/by-id/nvme-Fast_1"},
		Format:      "/format.drv",
		Group:       os.Getgid(),
		Identity:    "/persist/keys/ssh_host_ed25519_key",
		Key:         "/persist/keys/age.txt",
		KeyMap:      "/keymap",
		Keys:        &keys,
		Log:         "/persist/installer.log",
		MainDisk:    "/dev/disk/by-id/nvme-Fast_1",
		Name:        "alice",
		Password:    "/persist/passwords/alice",
		Persistence: "/persist", Recovery: target + ".recovery",
		Repository: "/persist/monad",
		Reserved:   1048575, Menu: true, Starts: []string{"/boot"},
		System: "/system.drv",
		User:   os.Getuid(),
	})
	if encodeErr != nil {
		t.Fatal(encodeErr)
	}

	return &programs{answers: map[string]string{
		"lsblk": `{"blockdevices": [{"name": "nvme0n1", "type": "disk", "tran": "nvme",
			"size": 1099511627776, "log-sec": 512, "model": "Fast", "mountpoints": [null],
			"children": [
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
		"blockdev --setrw": "", "cryptsetup close": "", "dmsetup remove": "", "gpgconf": "",
		"integritysetup close": "", "losetup --detach": "", "mdadm --stop": "", "rm": "",
		"umount": "",
		"udevadm info --query=property --property=DEVLINKS,ID_PATH,ID_SERIAL_SHORT" +
			" --name=/dev/nvme0n1": "DEVLINKS=/dev/disk/by-id/nvme-Fast_1" +
			" /dev/disk/by-id/nvme-Fast_1_1\nID_SERIAL_SHORT=1\n",
	}}, &person{word: eraseWord}, paths
}

func mounted(target string) fstest.MapFS {
	system := make(fstest.MapFS)
	for name, content := range map[string]string{
		"proc/cpuinfo": "processor : 0\nvendor_id : GenuineIntel\nprocessor : 1\n",
		"proc/meminfo": "MemTotal: 4000000 kB\n",
		"proc/self/mountinfo": "22 1 0:21 / " + target + " rw - btrfs /dev/mapper/main rw\n" +
			"23 22 0:21 /@persist " + filepath.Join(target, "persist") +
			" rw - btrfs /dev/mapper/main rw\n",
		"proc/vmstat": "oom_kill 3\n",
		uefiFile:      "64\n",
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

func write(t *testing.T, name, content string) {
	t.Helper()

	if folderErr := os.MkdirAll(filepath.Dir(name), privateFolder); folderErr != nil {
		t.Fatal(folderErr)
	}
	if writeErr := os.WriteFile(name, []byte(content), 0o600); writeErr != nil {
		t.Fatal(writeErr)
	}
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
