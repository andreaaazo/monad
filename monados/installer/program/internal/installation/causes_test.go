// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package installation

import (
	"fmt"
	"maps"
	"path"
	"strings"
	"testing"
	"testing/fstest"
)

const (
	stoppedDisk = `This one stopped answering: it was unplugged, or it broke. Check its cable:
  `

	stoppedFast = stoppedDisk + "Fast, 1.0 TB, NVMe SSD\n     serial number: NVME0N1\n"
	stoppedWide = stoppedDisk + "Wide, 4.0 TB, hard disk, SATA port 2 of controller 00:17.0\n" +
		"     serial number: SDA\n"

	noKey = stoppedDisk + "SanDisk Ultra, 32 GB, on USB\n     serial number: SDB\n"

	noMedium = `The USB stick of this ISO is not plugged in any more, and nothing runs without
it. Plug it in, turn the machine off and on, and start from it again.
`

	leftOut = `The USB stick of this ISO is not plugged in any more. Leave it out: if the
command below does not answer, turn the machine off with its button.
`

	noMemory = `The memory of this machine ran out. Turn the machine off and on, and start from
this USB stick again: if the memory runs out again, the machine needs more.
`
)

//nolint:funlen // Each cause is one case.
func TestInstallNamesWhatStoppedIt(t *testing.T) {
	t.Parallel()

	fromStick := map[string]string{"proc/self/mountinfo": "30 1 8:16 / /iso ro - iso9660 any ro\n"}
	for name, test := range map[string]struct {
		before map[string]string
		during map[string]string
		told   string
		gone   []string
	}{
		"nothing that shows": {},
		"the stick of the ISO is there": {
			before: map[string]string{"sys/dev/block/8:16": ""}, during: fromStick,
		},
		"memory that ran out before": {before: map[string]string{"proc/vmstat": "oom_kill 9\n"}},
		"memory that runs out": {
			during: map[string]string{"proc/vmstat": "pgfault 9\noom_kill 4\n"}, told: noMemory,
		},
		"the stick of the ISO is unplugged": {
			during: fromStick,
			told:   noMedium,
		},
		"the stick of the key is unplugged": {
			gone: []string{"ata-SDB"},
			told: noKey,
		},
		"the stick of the key is unplugged, and udev still names it": {
			gone: []string{"../../ata-SDB"},
			told: noKey,
		},
		"the twelfth disk of a server stops": {during: map[string]string{
			"sys/block/md9/md/dev-dm-9/state": "faulty\n",
			"sys/block/dm-9/dm/name":          "integrity-any-11\n",
		}},
		"a disk is unplugged": {
			gone: []string{"ata-SDA"},
			told: stoppedWide,
		},
		"a disk is unplugged, and udev still names it": {
			gone: []string{"../../ata-SDA"},
			told: stoppedWide,
		},
		"two disks are unplugged": {
			gone: []string{"nvme-Fast_1_1", "ata-SDA"},
			told: stoppedFast + stoppedWide,
		},
		"both sticks are unplugged": {
			during: fromStick, gone: []string{"ata-SDB"}, told: noKey + noMedium,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			tried := serve(t, func(tried *attempt) {
				system := tried.system(t)
				maps.Copy(system, filesOf(test.before))
				tried.fake.format = func() error {
					maps.Copy(system, filesOf(test.during))
					for _, link := range test.gone {
						delete(system, path.Join("dev/disk/by-id", link))
					}

					return errProgram
				}
			})
			tried.checkCause(t, test.told)
		})
	}
}

func TestInstallNamesTheDiskOfAWorkstationThatStopped(t *testing.T) {
	t.Parallel()

	tried := install(t, func(tried *attempt) {
		tried.fake.format = func() error {
			member := map[string]string{"sys/block/md0/md/dev-dm-0/state": "faulty\n"}
			maps.Copy(tried.system(t), filesOf(member))
			delete(tried.system(t), "dev/disk/by-id/nvme-Fast_1_1")

			return errProgram
		}
	})
	tried.checkCause(t, stoppedDisk+"Fast, 1.0 TB, NVMe SSD\n     serial number: 1\n")
}

func TestInstallNamesNoDiskWhoseBadBlocksAreBeingNoted(t *testing.T) {
	t.Parallel()

	for state, names := range map[string]bool{
		"faulty\n": true, "faulty,blocked\n": true,
		"faulty,in_sync,blocked\n": false, "faulty,blocked,spare\n": false,
	} {
		tried := serve(t, func(tried *attempt) {
			tried.fake.format = func() error {
				maps.Copy(tried.system(t), filesOf(map[string]string{
					"sys/block/md0/md/dev-dm-0/state": state,
					"sys/block/dm-0/dm/name":          "integrity-any-0\n",
				}))

				return errProgram
			}
		})
		failure := fmt.Sprint(tried.failure)
		if strings.Contains(failure, stoppedDisk) != names {
			t.Errorf("Install() = %q with a disk that is %q, want it named: %t", failure, state,
				names)
		}
	}
}

func TestInstallNamesWhatStoppedInAnEarlierStep(t *testing.T) {
	t.Parallel()

	tried := install(t, func(tried *attempt) {
		tried.fake.format = func() error {
			delete(tried.system(t), "dev/disk/by-id/nvme-Fast_1_1")
			maps.Copy(tried.system(t), filesOf(map[string]string{"proc/vmstat": "oom_kill 4\n"}))
			remove(t, tried.paths.Target+"/boot/EFI/monados/inputs")

			return nil
		}
	})
	left := stoppedDisk + "Fast, 1.0 TB, NVMe SSD\n     serial number: 1\n" +
		strings.TrimSuffix(noMemory, "\n") + tried.erased()
	if failure := fmt.Sprint(tried.failure); !strings.HasPrefix(failure, "read the start back: ") ||
		!strings.HasSuffix(failure, left) {
		t.Errorf("Install() = %q, want last %q", failure, left)
	}
}

func TestInstallJudgesNoArrayBeforeItErases(t *testing.T) {
	t.Parallel()

	tried := serve(t, func(tried *attempt) {
		maps.Copy(tried.system(t), filesOf(map[string]string{
			"sys/block/md0/md/dev-dm-0/state": "faulty\n",
			"sys/block/dm-0/dm/name":          "integrity-any-0\n",
		}))
		tried.fake.failing = "/readable"
	})
	if failure := fmt.Sprint(tried.failure); tried.failure == nil ||
		strings.Contains(failure, stoppedDisk) {
		t.Errorf("Install() = %q, and names a disk of what was there before", failure)
	}
}

func TestInstallNamesTheMemoryOnlyWhileItWritesThere(t *testing.T) {
	t.Parallel()

	for failing, told := range map[string]string{"nix build": noMemory, "nixos-install": ""} {
		tried := install(t, func(tried *attempt) {
			tried.fake.failing = failing
			tried.fake.failure = fmt.Errorf("%w: No space left on device", errProgram)
		})
		failure := fmt.Sprint(tried.failure)
		if strings.Contains(failure, noMemory) != (told != "") {
			t.Errorf("Install() = %q when %s finds no space, want %q", failure, failing, told)
		}
	}
}

func (tried *attempt) checkCause(t *testing.T, cause string) {
	t.Helper()

	told := "format the disks: the program failed\n" + cause + "The erase of the disks had started"
	if failure := fmt.Sprint(tried.failure); !strings.HasPrefix(failure, told) {
		t.Errorf("Install() = %q, want first %q", failure, told)
	}
}

func filesOf(contents map[string]string) fstest.MapFS {
	files := make(fstest.MapFS, len(contents))
	for name, content := range contents {
		files[name] = &fstest.MapFile{Data: []byte(content)}
	}

	return files
}
