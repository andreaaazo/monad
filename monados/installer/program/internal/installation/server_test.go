// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package installation

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/andreaaazo/monad/monados/installer/program/internal/layout"
)

const (
	formatServer = "env MONAD_RECOVERY_KEPT=1 /format"
	writeKeyRun  = "dd bs=4096 count=1 status=none "
	stickNumber  = "5d4b1808-be76-774d-88af-03c4c3a41761"

	serverDisks = `{"blockdevices": [
		{"name": "nvme0n1", "type": "disk", "tran": "nvme", "size": 1000204886016,
			"model": "Fast", "children": [
				{"path": "/dev/nvme0n1p1", "fstype": "ntfs", "label": "Windows"},
				{"path": "/dev/nvme0n1p2", "fstype": "vfat", "label": "EFI"}]},
		{"name": "sda", "type": "disk", "tran": "sata", "size": 4000787030016,
			"model": "Wide", "children": [
				{"path": "/dev/sda1", "partlabel": "system-1", "fstype": "vfat"}]},
		{"name": "sdb", "type": "disk", "tran": "usb", "size": 32000000000, "vendor": "SanDisk",
			"model": "Ultra", "children": [
				{"path": "/dev/sdb1", "fstype": "vfat", "label": "PHOTOS"}]},
		{"name": "sdc", "type": "disk", "tran": "sata", "size": 8001563222016,
			"model": "Films", "children": [{"path": "/dev/sdc1"}]},
		{"name": "sdd", "type": "disk", "tran": "usb", "size": 16000000000, "model": "Plain"}
	]}`

	noDisk = "check what the disks share: no disk of this machine has, for itself alone, the name "

	lockedAway = `
Locked files cannot be read from here, and hide whether a disk to erase worked together with
these, which are not touched. If it did, as in a server, these can lose every file too:
`

	askedErase = "\nType erase to go on"

	nextOfServer = `
Done. The log of this installation is kept at /persist/installer.log.
` + reached + takeOut + `reboot
The server then starts by itself each time, with nobody there.`

	identity = "SHA256:abcdefghijklmnopqrstuvwxyz+/0123456789ABCDE"
	takeOut  = "Take out the USB stick of this ISO, " +
		"leave the one of the key in the server, and run: "
	reached = `
Before you turn it off, take a photo of this. Your own computer needs it, once the server is on:
  identity of trial: ` + identity + `
  network card eno1: MAC 52:54:00:12:34:56
  network card eno2: MAC 52:54:00:12:34:57
1. Find the address of trial: its screen shows it, and so does your router, beside that MAC.
2. Run: ssh alice@ADDRESS
   Answer yes only if it shows the identity above. If it warns that the identification has
   changed, run ssh-keygen -R ADDRESS, then ssh again: it asks, and you compare.
3. In your folder, the one with flake.nix, run:
     ssh alice@ADDRESS monad-files | tar -x devices/trial.json hosts/trial
   Every update of trial is made from these files: never update it before.
4. Then do "Copy Your Folder to a Stick" of installer/README.md: once your computer is lost, the
   next one starts from that copy.

`

	leftServerWhole = `
trial is installed, and starts from its disks.
` + reached + takeOut + `reboot`
)

func TestInstallOfAServerWritesTheStickBeforeItErasesADisk(t *testing.T) {
	t.Parallel()

	tried := serve(t)
	stick, key := "/dev/disk/by-id/ata-SDB", tried.paths.Target+"/persist/keys/ssh_host_ed25519_key"
	wanted := []string{
		"/readable /dev/disk/by-id/nvme-Fast_1 /dev/disk/by-id/ata-SDA " + stick,
		"sfdisk --wipe=always --wipe-partitions=always " + stick,
		"udevadm settle",
		"blkid --cache-file /dev/null --output=device --match-token PARTUUID=" + stickNumber,
		writeKeyRun + "of=" + stick + "-part1 iflag=fullblock conv=nocreat,fsync",
		writeKeyRun + "if=/dev/disk/by-partuuid/" + stickNumber + " iflag=direct",
		formatServer,
		"age-keygen -pq --output " + tried.paths.Target + "/persist/keys/age.txt",
		"age-keygen -y " + tried.paths.Target + "/persist/keys/age.txt",
		"ssh-keygen -q -t ed25519 -N  -C  -f " + key,
		"ssh-keygen -l -f " + key,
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

func TestInstallOfAServerStopsWithoutAnIdentityToCompare(t *testing.T) {
	t.Parallel()

	for _, shown := range []string{
		"", "256 MD5:00:11 no comment (ED25519)\n", "256 " + identity[:49] + " (ED25519)\n",
	} {
		tried := serve(t, func(tried *attempt) {
			tried.fake.answers["ssh-keygen -l"] = shown
		})
		failure := fmt.Sprint(tried.failure)
		if !strings.Contains(failure, "ssh-keygen shows no identity of it") ||
			!strings.HasSuffix(failure, tried.erasedServer()) {
			t.Errorf("Install() = %q when ssh-keygen shows %q", failure, shown)
		}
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
		if told := fmt.Sprint(tried.failure); strings.Contains(told, "Secure Boot off:") !=
			strings.Contains(told, "run: installer enroll trial") {
			t.Errorf("Install() = %v, and does not say how to add the keys", tried.failure)
		}
		if stop.at != "" && !slices.Equal(stop.onwards(), rest) {
			t.Errorf("after %q failed, Install() went on with %q", stop.at, stop.onwards())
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
		noDisk: func(
			tried *attempt,
		) {
			tried.replace("lsblk", `"name": "sda"`, `"name": "sdd"`)
		},
		"check the room on the disk: the system is larger than its part of the disks:" +
			" 68 GB, and host.nix has 68 GB for it": func(tried *attempt) {
			tried.replace("nix path-info", "1048576", "68719476736")
		},
		"check the room on the disk: measure the system: ": func(tried *attempt) {
			tried.fake.answers["nix path-info"] = "{}"
		},
		"read both ends of each disk: ": func(tried *attempt) { tried.fake.failing = "/readable" },
		"check what the disks share: " + broken + "  Wide, 4.0 TB, hard disk, SATA port 2 of" +
			" controller 00:17.0\n     serial number: SDA\n     holds now: btrfs\n" + loseAll +
			"  Films, 8.0 TB, hard disk\n     serial number: SDC\n     holds now: btrfs\n" +
			"RAID, LVM, btrfs, ZFS or the like joined them, or one is a whole copy of" +
			" another. Copy\nelsewhere first what you need of those that stay, then unplug" +
			" them, or choose them too. To choose other disks, remove this file:\n  ": func(
			tried *attempt,
		) {
			tried.replace("lsblk", `"model": "Films", "children": [{"path": "/dev/sdc1"}]`,
				`"model": "Films", "fstype": "btrfs", "uuid": "1"`)
			tried.replace("lsblk", `"partlabel": "system-1", "fstype": "vfat"`,
				`"fstype": "btrfs", "uuid": "1"`)
		},
		"check what the disks share: " + broken + "  SanDisk Ultra, ": func(tried *attempt) {
			tried.replace("lsblk", `"model": "Films", "children": [{"path": "/dev/sdc1"}]`,
				`"model": "Films", "fstype": "btrfs", "uuid": "1"`)
			tried.replace("lsblk", `"fstype": "vfat", "label": "PHOTOS"`,
				`"fstype": "btrfs", "uuid": "1"`)
		},
		"check what the disks share: " + broken + "  Fast, ": func(tried *attempt) {
			tried.replace("lsblk", `"model": "Films", "children": [{"path": "/dev/sdc1"}]`,
				`"model": "Films", "fstype": "btrfs", "uuid": "1"`)
			tried.replace("lsblk", `"fstype": "ntfs", "label": "Windows"`,
				`"fstype": "btrfs", "uuid": "1"`)
			tried.fake.answers["udevadm info --query=property --property=DEVLINKS,ID_PATH,"+
				"ID_SERIAL_SHORT --name=/dev/sdc"] = "DEVLINKS=\n"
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

func TestInstallOfAServerTakesDisksThatShareOnlyWithEachOther(t *testing.T) {
	t.Parallel()

	tried := serve(t, func(tried *attempt) {
		tried.replace("lsblk", `"partlabel": "system-1", "fstype": "vfat"`,
			`"fstype": "btrfs", "uuid": "1"`)
		tried.replace("lsblk", `"fstype": "ntfs", "label": "Windows"`,
			`"fstype": "btrfs", "uuid": "1"`)
		tried.partsOf("", 1)
	})
	if tried.failure != nil {
		t.Errorf("Install() = %v", tried.failure)
	}
}

func TestInstallSaysThatLockedFilesMayBelongTogether(t *testing.T) {
	t.Parallel()

	const (
		erased    = `"fstype": "ntfs", "label": "Windows"`
		key       = `"fstype": "vfat", "label": "PHOTOS"`
		untouched = `"model": "Films", "children": [{"path": "/dev/sdc1"}]`
	)
	locked := map[string]string{
		erased:    `"fstype": "DM_integrity"`,
		key:       `"fstype": "crypto_LUKS"`,
		untouched: `"model": "Films", "fstype": "crypto_LUKS"`,
	}
	for _, test := range []struct {
		held []string
		told bool
	}{
		{held: []string{erased, key}},
		{held: []string{untouched}},
		{held: []string{erased, untouched}, told: true},
		{held: []string{key, untouched}, told: true},
	} {
		tried := serve(t, func(tried *attempt) {
			for _, before := range test.held {
				tried.replace("lsblk", before, locked[before])
			}
		})
		told := tried.says(lockedAway + "  Films, 8.0 TB, hard disk\n     serial number: SDC\n" +
			"     holds now: locked files\n")
		if told != test.told || tried.says("Locked files") != test.told ||
			tried.failure != nil || !tried.says("holds now: locked files") {
			t.Errorf(
				"with %q locked, Install() = %v, and warns: %t",
				test.held,
				tried.failure,
				told,
			)
		}
	}
}

func TestInstallTalksToTheOwnerOfAServerInTheseWords(t *testing.T) {
	t.Parallel()

	tried := serve(t)
	said := strings.Join(tried.human.said, "\n")
	for before, after := range map[string]string{
		tried.passphrases()[0]: "PASSPHRASE", tried.paths.Working: "WORKING", "\x1b": "ESC",
	} {
		said = strings.ReplaceAll(said, before, after)
	}
	said = regexp.MustCompile(`group \d`).ReplaceAllString(said, "group N")
	said = regexp.MustCompile(` +\n`).ReplaceAllString(said, "\n")
	if want := read(t, "testdata/server.txt"); said+"\n" != want {
		t.Errorf("Install() says\n%s\nwant\n%s", said, want)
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
		for _, name := range []string{aliceNix, "hosts/other/host.nix", "README.md"} {
			write(t, filepath.Join(carried(tried.paths), name), "private")
		}
	})
	if tried.failure != nil {
		t.Fatal(tried.failure)
	}

	want := []string{"hosts/trial/facter.json", hostNix, hostKey}
	if kept := filesIn(t, tried.paths.Target+"/persist/monad"); !slices.Equal(kept, want) {
		t.Errorf("the server holds %q, want %q", kept, want)
	}
}

func TestInstallStopsWhenAServerDoesNotGetTheFilesOfItsHost(t *testing.T) {
	t.Parallel()

	for told, change := range map[string]func(tried *attempt){
		"not a directory": func(tried *attempt) {
			write(t, tried.paths.Target+"/persist/monad/hosts", "a file")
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

func wiredCards() fstest.MapFS {
	return filesOf(map[string]string{
		"sys/class/net/eno1/address": "52:54:00:12:34:56\n", "sys/class/net/eno1/type": "1\n",
		"sys/class/net/eno2/address": "52:54:00:12:34:57\n", "sys/class/net/eno2/type": "1\n",
		"sys/class/net/eno1/device/any": "", "sys/class/net/eno2/device/any": "",
	})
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
		return leftServerWhole, tried.readsBack("/boot")
	default:
		return tried.erasedServer(), nil
	}
}

func (tried *attempt) erasedServer() string {
	return strings.Replace(
		tried.erased(),
		"Of the recovery keys, only those that the last run shows open its disks.",
		"The next run shows another recovery passphrase: only the last one opens them.",
		1,
	)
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
		Arrays: []string{"/dev/md/fast", "/dev/md/system"},
		Layout: &layout.Layout{
			Disks: []layout.Disk{
				{Device: "/dev/disk/by-id/nvme-Fast_1", Set: "fast", Type: "nvme"},
				{Device: partner, Set: "none", Type: "hdd"},
			},
			FastStack: "md", Partner: &partner, PartnerSize: &copied,
			Stick: stickNumber, SystemSize: 65536,
		},
	}
	decided.Readable, decided.Recovery = "/readable", tried.paths.Target+".recovery"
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
		tried.fake.answers[udevadm+"/dev/"+name] = "DEVLINKS=" + told + number + "\n"
	}
	for _, program := range []string{"/readable", "loadkeys", "sfdisk", writeKeyRun} {
		tried.fake.answers[program] = ""
	}
	tried.fake.answers["blkid"] = "/dev/sdb1\n"
	tried.fake.answers["ssh-keygen -l"] = "256 " + identity + " no comment (ED25519)\n"
	maps.Copy(tried.system(t), wiredCards())
	tried.human.types = tried.typed
	tried.human.chooses = func(question string, options []string) int {
		tried.human.said = append(tried.human.said, question+strings.Join(options, "\n"))

		return 0
	}

	tried.addArrays(t, "0 idle none", "0 idle none")
}

func (tried *attempt) addArrays(t *testing.T, system, fast string) {
	t.Helper()

	files := tried.system(t)
	plugIn(files, "ata-SDA", "ata-SDB")
	arrays := copies{since: time.Now(), states: [][2]string{{system, fast}}}
	maps.Copy(files, arrays.files())
	tried.fake.refusing = unreadArray(arrays.states)
	for name, page := range map[string]string{
		"sda": "\x00\xb1\x00\x3c\x15\x18", "sdc": "\x00\xb1\x00\x3c\x15\x18",
	} {
		files["sys/block/"+name+"/device/vpd_pgb1"] = &fstest.MapFile{Data: []byte(page)}
	}
}
