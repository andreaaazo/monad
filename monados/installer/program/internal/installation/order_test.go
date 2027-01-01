// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package installation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

const (
	longPassword = "fifteen letters"
	networkFile  = "/persist/etc/systemd/network/50-provider.network"
	oldNetwork   = "[Match]\nMACAddress=02:00:00:00:00:01\nAddress=192.0.2.7/24\n" +
		"Gateway=192.0.2.\x1b[2J\n"
	newNetwork = "[Match]\nMACAddress=02:00:00:00:00:01\nAddress=198.51.100.7/32\n"
)

const lastOfCloud = `
ERASED, with every file on it:
  Fast, 1.0 TB, NVMe SSD
     place: ` + serverPlace + `
     holds now: partitions of an unknown kind
It becomes the disk of trial: its start, then one part that only the passphrase on your paper
opens.
From here nothing goes back: what the disk holds now is lost, also when this stops halfway.
The installation asks nothing more: leave this PC on and connected until it says Done.
Type trial, the name of the server, to go on; anything else stops, and nothing has changed: `

func TestBeginFormatsTheDiskAndMakesTheSecretsThere(t *testing.T) {
	t.Parallel()

	tried := onCloud(t, (*Installation).Begin)
	if tried.failure != nil {
		t.Fatal(tried.failure)
	}

	target := tried.paths.Target
	ran := make([]string, 0, len(tried.fake.ran))
	for _, run := range tried.fake.ran {
		run = regexp.MustCompile(`/\S*/sbctl\.conf`).ReplaceAllString(run, "CONFIG")
		ran = append(ran, strings.ReplaceAll(run, target, "TARGET"))
	}
	gnupg := "--homedir TARGET/persist/keys/sbctl/gnupg "
	want := []string{
		ran[0], ran[1], "mkpasswd --method=yescrypt --stdin", ran[0], ran[1],
		"/readable " + serverPlace, "/format",
		"age-keygen -pq --output TARGET/persist/keys/age.txt",
		"age-keygen -y TARGET/persist/keys/age.txt",
		"ssh-keygen -q -t ed25519 -N  -C  -f TARGET/persist/keys/ssh_host_ed25519_key",
		"ssh-keygen -l -f TARGET/persist/keys/ssh_host_ed25519_key",
		"sbctl --config CONFIG create-keys",
		"gpg " + gnupg + "--batch --passphrase  --quick-gen-key monadOS boot rsa4096 sign never",
		"gpg " + gnupg + "--batch --yes --export --output TARGET/persist/keys/sbctl/grub.pub",
		"gpgconf " + gnupg + "--kill gpg-agent",
	}
	if !strings.HasPrefix(ran[0], "lsblk") || !strings.HasPrefix(ran[1], "udevadm") ||
		!slices.Equal(ran, want) {
		t.Errorf("Begin() ran\n%s\nwant\n%s", strings.Join(ran, "\n"), strings.Join(want, "\n"))
	}
	if public := read(t, filepath.Join(tried.paths.Working, hostKey)); public !=
		"age1pq1trial\n" {
		t.Errorf("the PC finds the public key %q", public)
	}
	if hash := read(t, target+"/persist/passwords/alice"); hash != aHash(43) {
		t.Errorf("the disk holds the password %q", hash)
	}
}

func TestBeginLeavesTheAddressesWhereTheServerReadsThem(t *testing.T) {
	t.Parallel()

	tried := onCloud(t, (*Installation).Begin)
	file := tried.paths.Target + networkFile
	if tried.failure != nil || read(t, file) != newNetwork || modeOf(t, file) != publicFile ||
		modeOf(t, filepath.Dir(file)) != publicFolder {
		t.Errorf("Begin() = %v, and the disk holds %q", tried.failure, read(t, file))
	}
}

func TestBeginErasesNothingWhenItCannotReadTheAddresses(t *testing.T) {
	t.Parallel()

	for _, loses := range []func(system fstest.MapFS){
		func(system fstest.MapFS) {
			system[credentials+NetworkCredential] = &fstest.MapFile{Mode: fs.ModeDir}
		},
		func(system fstest.MapFS) { delete(system, credentials+NetworkCredential) },
	} {
		tried := onCloud(t, (*Installation).Begin, func(tried *attempt) { loses(tried.system(t)) })
		if tried.failure == nil || errors.Is(tried.failure, ErrBegun) || tried.ranOne("/format") {
			t.Errorf("Begin() = %v, after %q", tried.failure, tried.fake.ran)
		}
	}
}

func TestAShortPasswordOfACloudServerIsAskedAgain(t *testing.T) {
	t.Parallel()

	shorter := []string{"quattordici èè", longPassword}
	types := func(tried *attempt) { tried.human.secrets = shorter }
	unlocked := onOwn(t, (*Installation).Unlock, func(server *owned) { types(server.attempt) })
	for name, tried := range map[string]*attempt{
		"Begin()": onCloud(t, (*Installation).Begin, types), "Unlock()": unlocked.attempt,
	} {
		if tried.failure != nil || tried.fake.hashed != longPassword {
			t.Errorf("%s takes %q, %v", name, tried.fake.hashed, tried.failure)
		}
		if said := tried.human.said; !slices.Contains(said, errShortPassword.Error()) ||
			!slices.Contains(said, "\nPassword of alice, for sudo and for the console of the"+
				" provider, 15 characters or more") {
			t.Errorf("%s says %q", name, said)
		}
	}
}

func TestBeginGivesTheFormatThePassphraseInOneWord(t *testing.T) {
	t.Parallel()

	tried := onCloud(t, (*Installation).Begin)
	kept := read(t, tried.paths.Target+".recovery")
	if !regexp.MustCompile(`^[cbdefghijklnrtuv]{64}$`).MatchString(kept) ||
		modeOf(t, tried.paths.Target+".recovery") != logFile {
		t.Fatalf("the format gets %q", kept)
	}
	groups := make([]string, 0, 8)
	for group := range slices.Chunk([]byte(kept), 8) {
		groups = append(groups, string(group))
	}
	said := tried.human.said
	shown := slices.Index(said, fmt.Sprintf(cloudPassphraseFormat, strings.Join(groups, " ")))
	if shown < 0 || said[shown+1] != clearScreen || said[len(said)-2] != lastOfCloud ||
		said[len(said)-1] != "\nFormatting the disk." {
		t.Errorf("Begin() says %s", strings.Join(said, "\n"))
	}
	tried.checkSecret(t, kept)
}

func TestBeginTouchesNothingUntilAllIsRight(t *testing.T) {
	t.Parallel()

	for told, change := range map[string]func(tried *attempt){
		lookStep + ": look for the disks": func(tried *attempt) { tried.fake.failing = "lsblk" },
		lookStep + ": no disk of this machine has, for itself alone, the name " + serverPlace: func(
			tried *attempt,
		) {
			tried.fake.answers[udevadm+"/dev/nvme0n1"] = "DEVLINKS=" + serverPlace + ".1\n"
		},
		"the disk is too small for monadOS: Fast, 39 GB, NVMe SSD, and it takes 40 GB": func(
			tried *attempt,
		) {
			tried.replace("lsblk", "1099511627776", "39999999999")
		},
		"monadOS starts only from a disk with sectors of 512 bytes: Fast, 1.0 TB, NVMe SSD": func(
			tried *attempt,
		) {
			tried.replace("lsblk", `"log-sec": 512`, `"log-sec": 4096`)
		},
		"monadOS starts only from a disk with sectors of 512 bytes: Fast, 1.0 TB, NVMe" +
			" SSD\x00": func(tried *attempt) {
			tried.replace("lsblk", `"log-sec": 512, `, "")
		},
		lookStep + ": " + broken + "  Fast, 1.0 TB, NVMe SSD\n     place: " + serverPlace +
			"\n     holds now: btrfs\n" + loseAll + "  disk without a model, 50 GB, SSD or hard" +
			" disk\n     place: /dev/disk/by-path/pci-0000:00:06.0\n     holds now: btrfs\n" +
			"RAID, LVM, btrfs, ZFS or the like joined them, or one is a whole copy of" +
			" another. Copy\nelsewhere first what you need of those that stay, then take them" +
			" off the server, on the page\nof the provider.": func(
			tried *attempt,
		) {
			tried.replace("lsblk", `"partlabel": "disk-main-ESP"`, `"fstype": "btrfs", "uuid": "1"`)
			tried.replace("lsblk", `{"blockdevices": [`, `{"blockdevices": [{"name": "vdb",
				"type": "disk", "size": 50000000000, "mountpoints": [null], "fstype": "btrfs",
				"uuid": "1"},`)
			tried.fake.answers[udevadm+"/dev/vdb"] = "DEVLINKS=/dev/disk/by-path/pci-0000:00:06.0\n"
		},
		"read both ends of the disk": func(tried *attempt) {
			tried.fake.failing = "/readable"
		},
		askPasswordStep + ": hash it":     func(tried *attempt) { tried.fake.failing = "mkpasswd" },
		confirmStep + ": stopped":         answersLast("trial "),
		confirmStep + ": stopped\x00":     answersLast(""),
		confirmStep + ": stopped\x00\x00": answersLast(eraseWord),
	} {
		tried := onCloud(t, (*Installation).Begin, change)
		failure := fmt.Sprint(tried.failure)
		if !strings.Contains(failure, strings.TrimRight(told, "\x00")) ||
			errors.Is(tried.failure, ErrBegun) || tried.ranOne("/format") {
			t.Errorf("for %q, Begin() = %v, after %q", told, tried.failure, tried.fake.ran)
		}
	}
}

func TestBeginShowsTheDiskThatIsThereNow(t *testing.T) {
	t.Parallel()

	tried := onCloud(t, (*Installation).Begin, func(tried *attempt) {
		tried.fake.watch = func(run string) {
			if strings.HasPrefix(run, "mkpasswd") {
				tried.replace("lsblk", `"model": "Fast"`, `"model": "Other"`)
			}
		}
	})
	want := strings.Replace(lastOfCloud, "Fast", "Other", 1)
	if !tried.says(want) || tried.says(lastOfCloud) || tried.failure != nil {
		t.Errorf("Begin() = %v, and says %s", tried.failure, strings.Join(tried.human.said, "\n"))
	}
}

func TestBeginSaysWhatItLeavesAlone(t *testing.T) {
	t.Parallel()

	tried := onCloud(t, (*Installation).Begin, func(tried *attempt) {
		tried.replace("lsblk", `{"blockdevices": [`, `{"blockdevices": [{"name": "vdb",
			"type": "disk", "size": 1099511627776, "mountpoints": [null]},`)
		tried.fake.answers[udevadm+"/dev/vdb"] = "DEVLINKS=/dev/disk/by-path/pci-0000:00:06.0\n"
	})
	if tried.failure != nil || !tried.says("part that only the passphrase on your paper\nopens.\n"+
		"NOT TOUCHED:\n  disk without a model, 1.0 TB, SSD or hard disk\n     place: "+
		"/dev/disk/by-path/pci-0000:00:06.0\n     holds now: nothing recognized\n"+
		"From here nothing goes back") {
		t.Errorf("Begin() = %v, and says %s", tried.failure, strings.Join(tried.human.said, "\n"))
	}
}

func TestBeginSaysThatTheDiskToEraseHoldsAMonadOS(t *testing.T) {
	t.Parallel()

	tried := onCloud(t, (*Installation).Begin, func(tried *attempt) {
		tried.replace("lsblk", `"partlabel": "disk-main-ESP"`,
			`"partlabel": "monad-part2", "fstype": "crypto_LUKS"`)
	})
	if tried.failure != nil || !tried.says("ERASED, with every file on it:\n  Fast, 1.0 TB, NVMe"+
		" SSD\n     place: "+serverPlace+"\n     holds now: a monadOS: locked files\n") {
		t.Errorf("Begin() = %v, and says %s", tried.failure, strings.Join(tried.human.said, "\n"))
	}
}

func TestBeginTakesTheSmallestDisk(t *testing.T) {
	t.Parallel()

	tried := onCloud(t, (*Installation).Begin, func(tried *attempt) {
		tried.replace("lsblk", "1099511627776", "40000000000")
	})
	if tried.failure != nil || !tried.says("\n  Fast, 40 GB, NVMe SSD\n") {
		t.Errorf("of a disk of 40 GB, Begin() = %v", tried.failure)
	}
}

func TestBeginAndFinishGoNoFurtherThanAnError(t *testing.T) {
	t.Parallel()

	for name, act := range map[string]act{
		"Begin": (*Installation).Begin, "Finish": (*Installation).Finish,
	} {
		eachStop(t, func(stop *fault) error {
			isErased := false
			tried := onCloud(t, act, func(tried *attempt) {
				tried.fake.stop, tried.human.stop = stop, stop
				tried.fake.watch = func(run string) { isErased = isErased || run == "/format" }
			})
			if stop.at != "" && (tried.failure == nil || len(stop.onwards()) != 0) ||
				tried.failure != nil && errors.Is(tried.failure, ErrBegun) != isErased {
				t.Errorf(
					"after %q failed, %s() = %v, and went on with %q",
					stop.at, name, tried.failure, stop.onwards(),
				)
			}

			return tried.failure
		})
	}
}

func TestBeginEndsTheAgentOfAKeyThatIsCutShort(t *testing.T) {
	t.Parallel()

	var cut context.CancelFunc
	tried := onCloud(t, func(started *Installation, ctx context.Context, order *Order) error {
		ctx, cut = context.WithCancel(ctx)
		defer cut()

		return started.Begin(ctx, order)
	}, func(tried *attempt) {
		tried.fake.watch = func(run string) {
			if strings.HasPrefix(run, "gpg ") {
				cut()
			}
		}
	})
	if !errors.Is(tried.failure, context.Canceled) || !tried.ranOne("gpgconf ") {
		t.Errorf("cut while gpg works, Begin() = %v, after %q", tried.failure, tried.fake.ran)
	}
}

func TestBeginStopsWhenTheFormatMountedNothing(t *testing.T) {
	t.Parallel()

	tried := onCloud(t, (*Installation).Begin, func(tried *attempt) {
		tried.system(t)[mountTable] = &fstest.MapFile{}
	})
	_, statErr := os.Stat(tried.paths.Target + "/persist/passwords/alice")
	if !errors.Is(tried.failure, ErrBegun) || !errors.Is(tried.failure, errNotMounted) ||
		tried.ranOne(ageKeygen) || !errors.Is(statErr, fs.ErrNotExist) {
		t.Errorf("Begin() = %v, after %q", tried.failure, tried.fake.ran)
	}
}

func TestBeginSaysThatTheMemoryRanOut(t *testing.T) {
	t.Parallel()

	for killed, isTold := range map[string]bool{"oom_kill 3\n": false, "oom_kill 4\n": true} {
		tried := onCloud(t, (*Installation).Begin, func(tried *attempt) {
			tried.fake.failing = "/format"
			tried.fake.watch = func(run string) {
				if run == "/format" {
					tried.system(t)["proc/vmstat"] = &fstest.MapFile{Data: []byte(killed)}
				}
			}
		})
		if errors.Is(tried.failure, errOutOfMemory) != isTold {
			t.Errorf("after %q, Begin() = %v", killed, tried.failure)
		}
	}
}

func TestFinishInstallsTheSystemAndReadsItsStart(t *testing.T) {
	t.Parallel()

	tried := onCloud(t, (*Installation).Finish)
	target := tried.paths.Target
	if tried.failure != nil || !slices.Equal(tried.fake.ran[:2], []string{
		"nixos-install --root " + target + " --system /system --no-root-password --no-channel-copy",
		"sysctl --write vm.drop_caches=3",
	}) || len(tried.fake.ran) != 7 || tried.human.said != nil {
		t.Errorf("Finish() = %v, after %q", tried.failure, tried.fake.ran)
	}
	if kept := read(t, target+"/persist/installer.log"); kept != "the log" {
		t.Errorf("the disk keeps the log %q", kept)
	}

	tried = onCloud(t, (*Installation).Finish, func(tried *attempt) {
		write(t, tried.paths.Target+"/boot/EFI/BOOT/BOOTX64.EFI", "cut short")
	})
	if !errors.Is(tried.failure, errNotKept) {
		t.Errorf("of a start cut short, Finish() = %v", tried.failure)
	}
}

type act func(installation *Installation, ctx context.Context, order *Order) error

func answersLast(word string) func(tried *attempt) {
	return func(tried *attempt) {
		types := tried.human.types
		tried.human.types = func(question string) string {
			if strings.Contains(question, "ERASED") {
				return word
			}

			return types(question)
		}
	}
}

// onCloud has a cloud server follow an order of its PC.
func onCloud(t *testing.T, follow act, changes ...func(tried *attempt)) *attempt {
	t.Helper()

	fake, human, paths := trial(t)
	paths.Working += ".sent"
	var decided plan
	if decodeErr := json.Unmarshal([]byte(fake.answers["nix eval"]), &decided); decodeErr != nil {
		t.Fatal(decodeErr)
	}
	decided.Disks, decided.MainDisk, decided.Menu = []string{serverPlace}, "", false
	decided.Readable, decided.Recovery = "/readable", paths.Target+".recovery"
	decided.Enter = map[string]string{"laptop": keyOf("N"), "desk": keyOf("K")}
	decided.Locked = &locked{Name: "system", Start: "monad-part1", System: "monad-part2"}
	decided.Network = networkFile
	decided.Mounts = []Mount{
		{Device: "/dev/mapper/system", Options: "subvol=@root", Path: "/"},
		{Device: "/dev/disk/by-partlabel/monad-part1", Options: "umask=0077", Path: "/boot"},
	}
	fake.answers["/readable"] = ""
	fake.answers["ssh-keygen -l"] = "256 " + identity + " no comment (ED25519)\n"
	fake.answers[udevadm+"/dev/nvme0n1"] = "DEVLINKS=" + serverPlace + "\n"
	write(t, paths.Target+"/persist/passwords/luke", "")
	tried := &attempt{fake: fake, human: human, paths: paths, plan: &decided}
	human.types = tried.answersOnCloud
	human.secrets = []string{longPassword}
	tried.reached(t, newNetwork)
	for _, change := range changes {
		change(tried)
	}

	sent, encodeErr := json.Marshal(&Order{
		Plan: &decided, Format: "/format", Host: "trial", Named: tried.named, System: "/system",
	})
	var order Order
	if readErr := errors.Join(encodeErr, json.Unmarshal(sent, &order)); readErr != nil {
		t.Fatal(readErr)
	}
	started := installer(fake, human, tried.paths)
	started.image = &Image{}
	tried.failure = follow(started, t.Context(), &order)

	return tried
}

func (tried *attempt) answersOnCloud(question string) string {
	var group int
	if _, scanErr := fmt.Sscanf(question, groupFormat, &group); scanErr == nil {
		shown := regexp.MustCompile(`(?:[cbdefghijklnrtuv]{8} ){7}[cbdefghijklnrtuv]{8}`).
			FindString(strings.Join(tried.human.said, "\n"))

		return strings.Fields(shown)[group-1]
	}
	if strings.Contains(question, "ERASED") {
		return "trial"
	}

	return ""
}

// reached gives the system in memory the network that cloud reach found.
func (tried *attempt) reached(t *testing.T, network string) {
	t.Helper()

	tried.system(t)[credentials+NetworkCredential] = &fstest.MapFile{Data: []byte(network)}
}
