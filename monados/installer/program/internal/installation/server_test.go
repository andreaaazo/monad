// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package installation

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/installer/program/internal/layout"
)

const (
	formatServer = "env MONAD_RECOVERY_KEPT=1 /format"
	writeKeyRun  = "dd bs=4096 count=1 status=none "
	stickNumber  = "5d4b1808-be76-774d-88af-03c4c3a41761"

	serverDisks = `{"blockdevices": [
		{"name": "nvme0n1", "type": "disk", "tran": "nvme", "size": 1000204886016,
			"model": "Fast", "children": [{"fstype": "ntfs", "label": "Windows"},
			{"fstype": "vfat", "label": "EFI"}]},
		{"name": "sda", "type": "disk", "tran": "sata", "size": 4000787030016,
			"model": "Wide", "children": [{"partlabel": "system-1", "fstype": "vfat"}]},
		{"name": "sdb", "type": "disk", "tran": "usb", "size": 32000000000, "vendor": "SanDisk",
			"model": "Ultra", "children": [{"fstype": "vfat", "label": "PHOTOS"}]},
		{"name": "sdc", "type": "disk", "tran": "sata", "size": 8001563222016,
			"model": "Films", "children": [{}]},
		{"name": "sdd", "type": "disk", "tran": "usb", "size": 16000000000, "model": "Plain"}
	]}`

	groupStart = "\nFrom your paper, group "

	askedErase = "\nType erase to go on"

	nextOfServer = `
Done. Take out the USB stick of this ISO, leave the one of the key in the server, and run:
reboot
The server then starts by itself each time, with nobody there. You enter from your own
computer, with your SSH key.
The log of this installation is kept at /persist/installer.log.
The files of this host are in /persist/monad.`

	leftKeyOnStick = `
The key was being written on the USB stick: what the stick held may be lost.
The disks of the server are whole. Once the cause is gone, run again: installer install trial`

	leftServerWhole = `
trial is installed, and starts from its disks.
Take out the USB stick of this ISO, leave the one of the key in the server, and run: reboot`
)

func TestInstallOfAServerWritesTheStickBeforeItErasesADisk(t *testing.T) {
	t.Parallel()

	tried := serve(t)
	stick, key := "/dev/disk/by-id/ata-SDB", tried.paths.Target+"/persist/keys/ssh_host_ed25519_key"
	wanted := []string{
		"sfdisk --wipe=always --wipe-partitions=always " + stick,
		"udevadm settle",
		"blkid --cache-file /dev/null --output=device --match-token PARTUUID=" + stickNumber,
		writeKeyRun + "of=" + stick + "-part1 iflag=fullblock conv=fsync",
		writeKeyRun + "if=/dev/disk/by-partuuid/" + stickNumber + " iflag=direct",
		formatServer,
		"age-keygen -pq --output " + tried.paths.Target + "/persist/keys/age.txt",
		"age-keygen -y " + tried.paths.Target + "/persist/keys/age.txt",
		"ssh-keygen -q -t ed25519 -N  -C  -f " + key,
	}
	from := slices.Index(tried.fake.ran, wanted[0])
	if tried.failure != nil || from < 0 ||
		!slices.Equal(tried.fake.ran[from:from+len(wanted)], wanted) {
		t.Fatalf("Install() = %v, after %q, want in it %q", tried.failure, tried.fake.ran, wanted)
	}

	table := "label: gpt\nsize=1MiB, uuid=" + stickNumber + ", name=monad-key\n"
	if tried.fake.table != table {
		t.Errorf("the table of the stick is %q, want %q", tried.fake.table, table)
	}
	if len(tried.fake.key) != 4096 || strings.Count(tried.fake.key, "\x00") > 100 {
		t.Errorf("the key has %d bytes, and is no random one", len(tried.fake.key))
	}
}

func TestInstallOfAServerAsksNothingAfterTheErase(t *testing.T) {
	t.Parallel()

	tried := serve(t)
	said := tried.human.said
	last := slices.IndexFunc(
		said,
		func(told string) bool { return strings.Contains(told, askedErase) },
	)
	asked := said[last+1:]
	if tried.failure != nil || !slices.Equal(
		asked, []string{formatText, enrolledText, nextOfServer},
	) {
		t.Errorf("Install() = %v, and says after the last question %q", tried.failure, asked)
	}
	for _, run := range tried.fake.ran {
		if strings.HasPrefix(run, "git ") || run == "loadkeys /keymap" {
			t.Errorf("on a server, Install() ran %q", run)
		}
	}
}

func TestInstallOfAServerGoesNoFurtherThanAnError(t *testing.T) {
	t.Parallel()

	eachStop(t, func(stop *fault) error {
		tried := serve(t, func(tried *attempt) {
			tried.fake.stop, tried.human.stop = stop, stop
		})
		left, rest := tried.leftOfServer(stop.at)
		if stop.at != "" && !strings.HasSuffix(fmt.Sprint(tried.failure), left) {
			t.Errorf("%q failed, and Install() = %q, want %q", stop.at, tried.failure, left)
		}
		if strings.Contains(fmt.Sprint(tried.failure), "installer enroll") {
			t.Errorf("Install() sends a server to a command that cannot open it: %v", tried.failure)
		}
		if !slices.Equal(stop.after, rest) {
			t.Errorf("after %q failed, Install() went on with %q", stop.at, stop.after)
		}

		return tried.failure
	})
}

func TestInstallOfAServerErasesNothingWhenSomethingIsWrong(t *testing.T) {
	t.Parallel()

	for told, change := range map[string]func(tried *attempt){
		"ask before erasing: stopped. ": func(tried *attempt) {
			types := tried.human.types
			tried.human.types = func(question string) string {
				return strings.Replace(types(question), eraseWord, "Erase", 1)
			}
		},
		"check the room on the disk: the system is larger than its part of the disks:" +
			" 68 GB, and host.nix has 68 GB for it": func(tried *attempt) {
			tried.replace("nix path-info", "1048576", "68719476736")
		},
		"check the room on the disk: measure the system: ": func(tried *attempt) {
			tried.fake.answers["nix path-info"] = "{}"
		},
	} {
		tried := serve(t, change)
		if failure := fmt.Sprint(tried.failure); !strings.HasPrefix(failure, told) ||
			!strings.HasSuffix(failure, leftUntouched) {
			t.Errorf("Install() = %q, want %q", failure, told)
		}
		if tried.ranOne("sfdisk ") || tried.ranOne("env ") {
			t.Errorf("after %q, Install() erased: %q", told, tried.fake.ran)
		}
	}
}

func TestInstallErasesNoDiskWithoutOneKeyThatCanBeRead(t *testing.T) {
	t.Parallel()

	for told, change := range map[string]func(tried *attempt){
		"the USB stick does not give back the key written on it: use another stick": func(
			tried *attempt,
		) {
			tried.fake.loses = true
		},
		"an older key of this server is plugged in, and it could start with that one:" +
			" unplug it": func(tried *attempt) {
			tried.fake.answers["blkid"] = "/dev/sdb1\n/dev/sdd1\n"
		},
	} {
		tried := serve(t, change)
		told = "write the key on the USB stick: " + told + leftKeyOnStick
		if fmt.Sprint(tried.failure) != told || tried.ranOne("env ") {
			t.Errorf("Install() = %q, want %q", tried.failure, told)
		}
	}
}

func TestInstallOffersOnlyTheSticksThatCanBecomeTheKey(t *testing.T) {
	t.Parallel()

	tried := serve(t, func(tried *attempt) {
		picked := 0
		tried.human.chooses = func(_ string, options []string) int {
			picked++
			tried.human.said = append(tried.human.said, strings.Join(options, "\n"))
			if picked == 1 {
				tried.replace("lsblk", `"model": "Ultra"`, `"model": "New"`)

				return len(options) - 1
			}

			return 0
		}
		tried.replace("lsblk", `"name": "sda", "type": "disk", "tran": "sata"`,
			`"name": "sda", "type": "disk", "tran": "usb"`)
	})
	if tried.failure != nil {
		t.Fatal(tried.failure)
	}

	again := "\nPlain, 16 GB, on USB\nnone of these: I have plugged in another one now"
	for _, offered := range []string{
		"SanDisk Ultra, 32 GB, on USB, holds partitions" + again,
		"SanDisk New, 32 GB, on USB, holds partitions" + again,
	} {
		if !slices.Contains(tried.human.said, offered) {
			t.Errorf("Install() does not offer %q in %q", offered, tried.human.said)
		}
	}
}

func TestInstallGivesTheFormatThePassphraseThatItShowed(t *testing.T) {
	t.Parallel()

	tried := serve(t)
	shown := tried.passphrases()
	if tried.failure != nil || len(shown) != 1 {
		t.Fatalf("Install() = %v, and showed %q", tried.failure, shown)
	}

	kept := tried.paths.Target + ".recovery"
	if read(t, kept) != shown[0] || modeOf(t, kept) != 0o600 {
		t.Errorf("the format gets %q, %o, want %q", read(t, kept), modeOf(t, kept), shown[0])
	}
	if other := serve(t).passphrases(); other[0] == shown[0] {
		t.Errorf("two servers have the passphrase %q", other[0])
	}
	if ran := strings.Join(tried.fake.ran, "\n"); strings.Contains(ran, shown[0]) {
		t.Errorf("a program, and so the log, gets the passphrase: %q", ran)
	}

	said := tried.human.said
	cleared := slices.Index(said, clearScreen)
	if cleared < 1 || !strings.Contains(said[cleared-1], shown[0]) ||
		!strings.HasPrefix(said[cleared+1], groupStart) {
		t.Errorf("after the passphrase, Install() does not clear the screen: %q", said)
	}
}

func TestInstallDrawsWhatNobodyGuesses(t *testing.T) {
	t.Parallel()

	tried := serve(t)
	used := slices.Compact(slices.Sorted(strings.SplitSeq(tried.passphrases()[0], "")))
	if key := tried.fake.key; len(used) < 9 || len(key) != 4096 ||
		strings.Count(key, key[:16]) != 1 {
		t.Errorf("a passphrase of the letters %q, a key that starts with %x", used, key[:32])
	}
}

func TestInstallShowsThePassphraseAgainAfterAWrongGroup(t *testing.T) {
	t.Parallel()

	for wrong := 1; wrong <= 2; wrong++ {
		tried := serve(t, func(tried *attempt) { tried.wrong = wrong })
		shown := tried.passphrases()
		asked := strings.Count(strings.Join(tried.human.said, ""), groupStart)
		if tried.failure != nil || len(shown) != 2 || shown[0] != shown[1] || asked != wrong+2 {
			t.Errorf("Install() = %v, after %d groups and %q", tried.failure, asked, shown)
		}
	}
}

func TestInstallAsksTwoGroupsOfEachPassphrase(t *testing.T) {
	t.Parallel()

	asked := make(map[string]int)
	for range 100 {
		var groups []string
		for _, said := range serve(t).human.said {
			if strings.HasPrefix(said, groupStart) {
				groups = append(groups, said)
				asked[said]++
			}
		}
		if len(groups) != 2 || groups[0] == groups[1] {
			t.Fatalf("Install() asks %q", groups)
		}
	}
	if len(asked) != 8 {
		t.Errorf("in 100 installations, Install() asks only %v", slices.Sorted(maps.Keys(asked)))
	}
}

func TestInstallLoadsTheKeyboardOfTheOwner(t *testing.T) {
	t.Parallel()

	tries := []string{"", "../secret", "-c", "i t", "xx", "it"}
	tried := serve(t, func(tried *attempt) {
		types := tried.human.types
		tried.fake.refusing = "loadkeys xx"
		tried.human.types = func(question string) string {
			if question != keyboardQuestion {
				return types(question)
			}
			next := tries[0]
			tries = tries[1:]

			return next
		}
	})
	loaded := slices.DeleteFunc(slices.Clone(tried.fake.ran), func(run string) bool {
		return !strings.HasPrefix(run, "loadkeys")
	})
	if tried.failure != nil || !slices.Equal(loaded, []string{"loadkeys xx", "loadkeys it"}) {
		t.Errorf("Install() = %v, after %q", tried.failure, loaded)
	}
}

func TestInstallLeavesOnAServerTheFilesOfItsHostAlone(t *testing.T) {
	t.Parallel()

	tried := serve(t, func(tried *attempt) {
		for _, name := range []string{aliceNix, "monados/hosts/other/host.nix", "README.md"} {
			write(t, filepath.Join(tried.paths.Working+".iso", name), "private")
		}
	})
	if tried.failure != nil {
		t.Fatal(tried.failure)
	}

	var kept []string
	walkErr := fs.WalkDir(
		os.DirFS(tried.paths.Target+"/persist/monad"), ".",
		func(name string, entry fs.DirEntry, walkErr error) error {
			if !entry.IsDir() {
				kept = append(kept, name)
			}

			return walkErr
		},
	)
	want := []string{"monados/hosts/trial/facter.json", hostNix, hostKey}
	if walkErr != nil || !slices.Equal(kept, want) {
		t.Errorf("the server holds %q, %v, want %q", kept, walkErr, want)
	}
}

func TestInstallStopsWhenAServerDoesNotGetTheFilesOfItsHost(t *testing.T) {
	t.Parallel()

	for told, change := range map[string]func(tried *attempt){
		"not a directory": func(tried *attempt) {
			write(t, tried.paths.Target+"/persist/monad/monados", "a file")
		},
		"give it to alice: ": func(tried *attempt) {
			tried.replace("nix eval", `"user":`+strconv.Itoa(os.Getuid()), `"user":0`)
		},
	} {
		tried := serve(t, change)
		if !strings.Contains(fmt.Sprint(tried.failure), told) ||
			slices.ContainsFunc(tried.fake.ran, func(run string) bool {
				return strings.HasPrefix(run, "nixos-install")
			}) {
			t.Errorf("Install() = %v, want %q and no system", tried.failure, told)
		}
	}
}

func (tried *attempt) leftOfServer(stopped string) (left string, rest []string) {
	switch {
	case !tried.ranOne("sfdisk "):
		return leftUntouched, nil
	case stopped == formatText || !tried.ranOne("env "):
		return leftKeyOnStick, nil
	case stopped == enrolledText || enrolls(stopped) || strings.HasPrefix(stopped, "sync "):
		return "\nthe log is kept on the disk", []string{nextOfServer}
	case strings.HasSuffix(tried.left(stopped), leftWhole):
		return leftServerWhole, nil
	default:
		return strings.Replace(
			tried.erased(),
			"Of the recovery keys, only those that the last run shows open its disks.",
			"The next run shows another recovery passphrase: only the last one opens them.",
			1,
		), nil
	}
}

func (tried *attempt) passphrases() []string {
	return regexp.MustCompile(`(?:[cbdefghijklnrtuv]{8}-){7}[cbdefghijklnrtuv]{8}`).
		FindAllString(strings.Join(tried.human.said, "\n"), -1)
}

func (tried *attempt) ranOne(program string) bool {
	return slices.ContainsFunc(tried.fake.ran, func(run string) bool {
		return strings.HasPrefix(run, program)
	})
}

func (tried *attempt) replace(program, before, after string) {
	tried.fake.answers[program] = strings.Replace(tried.fake.answers[program], before, after, 1)
}

func (tried *attempt) typed(question string) string {
	var group int
	if _, scanErr := fmt.Sscanf(question, groupFormat, &group); scanErr == nil {
		shown := tried.passphrases()
		tried.wrong--
		if tried.wrong == 0 {
			return "cccccccc"
		}

		return strings.ToUpper(strings.Split(shown[len(shown)-1], "-")[group-1])
	}

	switch {
	case question == keyboardQuestion:
		return "it"
	case strings.Contains(question, askedErase):
		return eraseWord
	default:
		return ""
	}
}

func serve(t *testing.T, changes ...func(tried *attempt)) *attempt {
	t.Helper()

	return install(t, append([]func(tried *attempt){func(tried *attempt) {
		tried.becomeServer(t)
	}}, changes...)...)
}

func (tried *attempt) becomeServer(t *testing.T) {
	t.Helper()

	var decided plan
	decodeErr := json.Unmarshal([]byte(tried.fake.answers["nix eval"]), &decided)
	if decodeErr != nil {
		t.Fatal(decodeErr)
	}
	partner, copied := "/dev/disk/by-id/ata-SDA", uint64(884172)
	decided.Disks = []string{"/dev/disk/by-id/nvme-Fast_1", partner}
	decided.MainDisk, decided.Reserved = "", 0
	decided.Server = &server{
		Arrays:   []string{"/dev/md/fast", "/dev/md/system"},
		Identity: "/persist/keys/ssh_host_ed25519_key",
		Layout: &layout.Layout{
			Disks: []layout.Disk{
				{Device: "/dev/disk/by-id/nvme-Fast_1", Set: "fast", Type: "nvme"},
				{Device: partner, Set: "none", Type: "hdd"},
			},
			FastStack: "md", Partner: &partner, PartnerSize: &copied,
			Stick: stickNumber, SystemSize: 65536,
		},
		Readable: "/readable",
		Recovery: tried.paths.Target + ".recovery",
	}
	//nolint:gosec // It is the name of a file, and not a password.
	encoded, encodeErr := json.Marshal(decided)
	if encodeErr != nil {
		t.Fatal(encodeErr)
	}

	tried.fake.answers["nix eval"], tried.fake.answers["lsblk"] = string(encoded), serverDisks
	for name, told := range map[string]string{
		"nvme0n1": "/dev/disk/by-id/nvme-Fast_1 /dev/disk/by-id/nvme-Fast_1_1",
		"sda":     partner + "\nID_PATH=pci-0000:00:17.0-ata-2.0",
		"sdb":     "/dev/disk/by-id/ata-SDB", "sdc": "/dev/disk/by-id/ata-SDC",
		"sdd": "/dev/disk/by-id/usb-Plain-0:0\nID_PATH=pci-0000:00:14.0-usb-0:1:1.0-scsi-0:0:0:0",
	} {
		number := "\nID_SERIAL_SHORT=" + strings.ToUpper(name)
		if name == "sdd" {
			number = ""
		}
		tried.fake.answers["udevadm info --query=property --property=DEVLINKS,ID_PATH,"+
			"ID_SERIAL_SHORT --name=/dev/"+name] = "DEVLINKS=" + told + number + "\n"
	}
	for _, program := range []string{"loadkeys", "sfdisk", writeKeyRun} {
		tried.fake.answers[program] = ""
	}
	tried.fake.answers["blkid"] = "/dev/sdb1\n"
	tried.human.types = tried.typed
	tried.human.chooses = func(question string, options []string) int {
		tried.human.said = append(tried.human.said, question+strings.Join(options, "\n"))

		return 0
	}
}
