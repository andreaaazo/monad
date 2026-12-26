// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package installation

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestInstallReadsEachStartBackFromTheDisk(t *testing.T) {
	t.Parallel()

	tried := install(t, func(tried *attempt) {
		tried.fake.answers["nix eval"] = strings.Replace(
			tried.fake.answers["nix eval"], `["/boot"]`, `["/boot","/other"]`, 1,
		)
		writeStart(t, tried.paths.Target+"/other")
		for _, lost := range []string{
			"grub/grub.cfg", "grub/grub.cfg.sig", "kernels/linux.sig", "monados/a/initrd.sig",
		} {
			remove(t, tried.paths.Target+"/other/"+lost)
		}
	})
	if tried.failure != nil {
		t.Fatal(tried.failure)
	}

	names := startNames()
	want := make([]string, 0, 1+2*len(names))
	want = append(want, "sysctl --write vm.drop_caches=3")
	for _, start := range []string{"/boot", "/other"} {
		for _, name := range names {
			want = append(want, tried.verifies(start, name))
		}
	}
	system := slices.IndexFunc(tried.fake.ran, func(run string) bool {
		return strings.HasPrefix(run, "nixos-install ")
	})
	ran := tried.fake.ran[system+1:]
	enrolling := slices.Index(ran, "sync --file-system "+tried.keys)
	if enrolling < 0 || !slices.Equal(ran[:enrolling], want) {
		t.Errorf("after the system, Install() ran %q, want %q", ran, want)
	}
}

func TestInstallAsksNoMenuOfAMachineThatHasNone(t *testing.T) {
	t.Parallel()

	tried := install(t, func(tried *attempt) {
		tried.fake.answers["nix eval"] = strings.Replace(
			tried.fake.answers["nix eval"], `"menu":true`, `"menu":false`, 1,
		)
		remove(t, tried.paths.Target+"/boot/grub/grub.cfg")
		remove(t, tried.paths.Target+"/boot/grub/grub.cfg.sig")
	})
	if tried.failure != nil {
		t.Fatal(tried.failure)
	}
	if slices.Contains(tried.fake.ran, tried.verifies("/boot", "grub/grub.cfg")) {
		t.Errorf("Install() ran %q, which asks for a menu", tried.fake.ran)
	}
}

func TestInstallIsNotDoneWhenAStartReadsWrong(t *testing.T) {
	t.Parallel()

	for told, change := range map[string]func(tried *attempt, start string){
		"GRUB is not the one that was signed, in EFI/BOOT/BOOTX64.EFI": func(
			_ *attempt, start string,
		) {
			write(t, start+"/EFI/BOOT/BOOTX64.EFI", "unsigned")
		},
		"GRUB is not the one that was signed, in EFI/monados/grubx64.efi": func(
			_ *attempt, start string,
		) {
			write(t, start+"/EFI/monados/grubx64.efi", "")
		},
		"read GRUB: open ": func(_ *attempt, start string) {
			remove(t, start+"/EFI/monados/grubx64.efi")
		},
		"read the hash of GRUB: open ": func(_ *attempt, start string) {
			remove(t, start+"/EFI/monados/inputs")
		},
		"verify monados/a/kernel: the program failed": func(tried *attempt, start string) {
			tried.fake.refusing = start + "/monados/a/kernel.sig"
		},
		"list it: walk: open ": func(_ *attempt, start string) {
			chmod(t, start+"/grub", 0)
			t.Cleanup(func() { chmod(t, start+"/grub", privateFolder) })
		},
	} {
		tried := install(t, func(tried *attempt) { change(tried, tried.paths.Target+"/boot") })
		failure := fmt.Sprint(tried.failure)
		told = "read the start back: the disk does not give back what was written on it," +
			" in /boot: " + told
		if !strings.HasPrefix(failure, told) ||
			!strings.HasSuffix(failure, tried.erased()) {
			t.Errorf("Install() = %q, want %q and %q", failure, told, tried.erased())
		}
	}
}

func TestInstallOfAServerLeavesOutOnlyTheStartOfADiskThatStopped(t *testing.T) {
	t.Parallel()

	const (
		half    = "wait for the copy of the disks: "
		partner = "ata-SDA"
		first   = "nvme-Fast_1_1"
		whole   = "0 idle none"
	)
	for name, test := range map[string]struct {
		fast  string
		third string
		told  string
		gone  []string
		blank []string
	}{
		"its disk stopped": {
			fast: "1 idle none, faulty", blank: []string{"/other"}, told: half,
		},
		"its disk is unplugged": {
			fast: whole, gone: []string{partner}, blank: []string{"/other"}, told: half,
		},
		"its disk answers":       {fast: whole, blank: []string{"/other"}},
		"the other disk stopped": {fast: whole, gone: []string{first}, blank: []string{"/other"}},
		"two disks of three are unplugged": {
			fast: whole, gone: []string{first, partner}, blank: []string{"/boot", "/other"},
			third: "/third", told: half,
		},
		"no disk has a start": {
			fast: whole, gone: []string{first, partner}, blank: []string{"/boot", "/other"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			tried := serveStarts(t, test.third, test.fast, test.blank, test.gone)
			told, left := cmp.Or(test.told, "read the start back: "), leftHalf
			if test.told == "" {
				left = tried.erasedServer()
			}
			if failure := fmt.Sprint(tried.failure); !strings.HasPrefix(failure, told) ||
				!strings.HasSuffix(failure, left) {
				t.Errorf("Install() = %q, want %q and %q", failure, told, left)
			}
		})
	}
}

func (tried *attempt) verifies(start, name string) string {
	file := tried.paths.Target + start + "/" + name

	return "gpgv --keyring " + tried.keys + "/grub.pub " + file + ".sig " + file
}

func chmod(t *testing.T, name string, mode os.FileMode) {
	t.Helper()

	if modeErr := os.Chmod(name, mode); modeErr != nil {
		t.Error(modeErr)
	}
}

func remove(t *testing.T, name string) {
	t.Helper()

	if removeErr := os.Remove(name); removeErr != nil {
		t.Error(removeErr)
	}
}

func serveStarts(t *testing.T, third, fast string, blank, gone []string) *attempt {
	t.Helper()

	return serve(t, func(tried *attempt) {
		starts := `["/boot","/other"`
		writeStart(t, tried.paths.Target+"/other")
		if third != "" {
			starts += `,"` + third + `"`
			writeStart(t, tried.paths.Target+third)
		}
		tried.replace("nix eval", `["/boot"]`, starts+"]")
		tried.addArrays(t, "0 idle none", fast)
		for _, start := range blank {
			remove(t, tried.paths.Target+start+"/EFI/monados/inputs")
		}
		for _, link := range gone {
			delete(tried.system(t), "dev/disk/by-id/"+link)
		}
	})
}

func startNames() []string {
	return []string{
		"monados/boot.cfg", "monados/a/grub.cfg", "monados/a/initrd", "monados/a/kernel",
		"monados/a/parameters", "grub/grub.cfg", "kernels/linux",
	}
}

func writeStart(t *testing.T, folder string) {
	t.Helper()

	for _, name := range startNames() {
		write(t, filepath.Join(folder, name), name)
		write(t, filepath.Join(folder, name+".sig"), "signed")
	}
	for _, name := range []string{"EFI/BOOT/BOOTX64.EFI", "EFI/monados/grubx64.efi"} {
		write(t, filepath.Join(folder, name), "GRUB")
	}
	unsigned, signed := sha256.Sum256([]byte("unsigned")), sha256.Sum256([]byte("GRUB"))
	write(t, folder+"/EFI/monados/inputs",
		hex.EncodeToString(unsigned[:])+"\nkeys\n"+hex.EncodeToString(signed[:]))
}
