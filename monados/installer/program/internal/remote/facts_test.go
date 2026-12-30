// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:godoclint,maintidx // Test names and fixtures are the executable specification.
package remote

import (
	"os"
	"os/exec"
	"strings"
	"testing"
	"testing/fstest"
)

const askedOfIP = "addresses=-json address\nroutes=-json route\nroutes6=-6 -json route\n"

func TestTheMachineIsReadAsItIs(t *testing.T) {
	t.Parallel()

	const efi, security, kinds = "sys/firmware/efi/", "sys/kernel/security/", "proc/filesystems"
	const noSecurity = "nodev\ttmpfs\n"
	large := []byte("99999999\n")
	for want, own := range map[string]map[string]string{
		"firmware=uefi\nsealed=1\nclosed=0\nlockdown=[none] integrity\n": {
			efi + "efivars/SecureBoot-8be4df61-93ca-11d2-aa0d-00e098032b8c": "\x06\x00\x00\x00\x01",
			security + "lockdown": "[none] integrity\n",
		},
		"firmware=uefi\nsealed=0\nclosed=0\nlockdown=[none]\n": {
			efi + "efivars/Boot0000": "", security + "lsm": "",
		},
		"firmware=uefi\nclosed=0\n": {efi + "runtime": ""},
		"firmware=bios\nclosed=0\nlockdown=[none]\n": {
			"sys/firmware/acpi/tables/DSDT": "", kinds: noSecurity,
		},
		"closed=0\nlockdown=[none]\n": {kinds: noSecurity},
	} {
		files := fstest.MapFS{
			kinds: {Data: []byte("nodev\tsecurityfs\n")},
			"proc/meminfo": {
				Data: []byte("MemTotal:  2015232 kB\nMemFree: 1 kB\n"),
			},
			"proc/mounts": {
				Data: []byte("/dev/loop1 /snap/a a\n/dev/vda1 / ext4 rw\ntmpfs /run a\n"),
			},
			"proc/sys/kernel/kexec_load_disabled": {Data: []byte("0\n")},
			"proc/uptime":                         {Data: []byte("93784.10 1.00\n")},
			"sys/block/loop0/removable":           {Data: []byte("0\n")},
			"sys/block/loop0/size":                {Data: large},
			"sys/block/sr0/device":                {},
			"sys/block/sr0/removable":             {Data: []byte("1\n")},
			"sys/block/sr0/size":                  {Data: large},
			"sys/block/vda/device":                {},
			"sys/block/vda/removable":             {Data: []byte("0\n")},
			"sys/block/vda/size":                  {Data: []byte("83886080\n")},
		}
		for name, content := range own {
			files[name] = &fstest.MapFile{Data: []byte(content)}
		}
		root := t.TempDir()
		if copyErr := os.CopyFS(root, files); copyErr != nil {
			t.Fatal(copyErr)
		}
		shell := exec.CommandContext(t.Context(), "sh")
		shell.Stdin = strings.NewReader("ip() { echo \"$@\"; }\n" +
			strings.NewReplacer("/proc/", root+"/proc/", "/sys/", root+"/sys/").Replace(readFacts),
		)
		var complaints strings.Builder
		shell.Stderr = &complaints
		printed, runErr := shell.Output()
		_, found, _ := strings.Cut(string(printed), "\nup=")
		common := good[strings.Index(good, "up=")+3 : strings.Index(good, unknown)]
		want += askedOfIP
		if found != common+want || runErr != nil || complaints.Len() != 0 {
			t.Errorf("it reads %q, %v, %q, want %q", found, runErr, &complaints, common+want)
		}
	}
}

func TestAMachineThatSaysNothingIsTold(t *testing.T) {
	t.Parallel()

	told := parseFacts("").told(address)
	if !strings.HasSuffix(told, "\n  name     \n  starts   by ") {
		t.Errorf("a machine that says nothing is told as %q", told)
	}
}
