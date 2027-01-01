// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package machine

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

const listing = `{"blockdevices": [
	{"name": "nvme0n1", "type": "disk", "tran": "nvme", "size": 1099511627776,
	 "model": "Fast ", "mountpoints": [null], "partn": null, "partlabel": null, "children": [
		{"name": "nvme0n1p1", "type": "part", "partn": 1, "partlabel": "disk-main-ESP"},
		{"name": "nvme0n1p2", "type": "part", "partn": 2, "partlabel": null}]},
	{"name": "sda", "type": "disk", "tran": "sata", "size": 2199023255552,
	 "model": "Slow", "mountpoints": [null]},
	{"name": "sdb", "type": "disk", "tran": "usb", "size": 8589934592,
	 "model": "Stick", "mountpoints": [null],
	 "children": [{"name": "sdb1", "type": "part", "partn": 7, "partlabel": "stick",
		"mountpoints": ["/iso"]}]},
	{"name": "sdc", "type": "disk", "tran": "usb", "size": 0,
	 "model": "Reader", "mountpoints": [null]},
	{"name": "sr0", "type": "rom", "tran": "sata", "size": 1024,
	 "model": "DVD", "mountpoints": [null]},
	{"name": "zram0", "type": "disk", "tran": null, "size": 1073741823,
	 "model": null, "mountpoints": ["[SWAP]"]}
]}`

const isoLabel = "nixos-monados-trial"

var errProgram = errors.New("the program failed")

type naming struct {
	disks   map[string]string
	named   []string
	serial  []bool
	unknown []string
	unnamed []string
}

type programs struct {
	links   map[string]string
	failing string
	listing string
	types   string
	volumes string
}

func (machine programs) Read(
	_ context.Context, _, name string, arguments ...string,
) ([]byte, error) {
	if name == machine.failing || !keepsWords(arguments) {
		return nil, errProgram
	}
	run := name + " " + strings.Join(arguments, " ")
	if run == "pvs --config devices/scan_lvs=1 --reportformat json"+
		" --options pv_uuid,vg_uuid,vg_name,pv_in_use" {
		return []byte(machine.volumes), nil
	}
	if run == "partx --show --noheadings --output TYPE /dev/sda" {
		return []byte(machine.types), nil
	}
	if run == "lsblk --json --bytes --tree"+
		" --output NAME,PATH,TYPE,TRAN,SIZE,LOG-SEC,VENDOR,MODEL,MOUNTPOINTS,PTTYPE,PARTTYPE,"+
		"PARTLABEL,FSTYPE,LABEL,UUID" {
		return []byte(machine.listing), nil
	}

	links, isKnown := machine.links[strings.TrimPrefix(
		run, "udevadm info --query=property --property=DEVLINKS,ID_PATH,ID_SERIAL_SHORT"+
			" --name=/dev/",
	)]
	if !isKnown {
		return nil, errProgram
	}

	return []byte(links), nil
}

func TestReadListsOnlyTheDisksToInstallOn(t *testing.T) {
	t.Parallel()

	facts := look(t, desktop())
	want := []string{
		"Fast, 1.0 TB, NVMe SSD /dev/disk/by-id/nvme-Fast_SERIAL_1",
		"Slow, 2.1 TB, hard disk /dev/disk/by-id/ata-Slow_SERIAL",
	}
	if found := show(facts.Disks); !slices.Equal(found, want) {
		t.Fatalf("Read() found %q, want %q", found, want)
	}
	if len(facts.Unnamed) != 0 {
		t.Fatalf("Read() left out %q, want none", show(facts.Unnamed))
	}
}

func TestReadPlacesNamesEachDiskByItsPlaceAlone(t *testing.T) {
	t.Parallel()

	const place = "/dev/disk/by-path/pci-0000:00:0"
	server := programs{
		links: map[string]string{
			"vda": "DEVLINKS=/dev/disk/by-id/virtio-1 " + place + "5.0 " + place + "9.0\n",
			"vdb": "DEVLINKS=" + place + "6.0 " + place + "9.0\n",
			"vdc": "DEVLINKS=/dev/disk/by-id/ata-3 " + place + "9.0\n",
		},
		listing: `{"blockdevices": [
			{"name": "vda", "type": "disk", "size": 80026361856, "model": "A"},
			{"name": "vdb", "type": "disk", "size": 80026361856, "model": "B"},
			{"name": "vdc", "type": "disk", "size": 80026361856, "model": "C"},
			{"name": "sr0", "type": "rom", "size": 80026361856}]}`,
	}
	facts, readErr := ReadPlaces(t.Context(), server)
	if readErr != nil {
		t.Fatal(readErr)
	}
	want := []string{
		"A, 80 GB, SSD or hard disk " + place + "5.0",
		"B, 80 GB, SSD or hard disk " + place + "6.0",
	}
	if found := show(facts.Disks); !slices.Equal(found, want) {
		t.Errorf("ReadPlaces() found %q, want %q", found, want)
	}
	lost := []string{"C, 80 GB, SSD or hard disk /dev/vdc"}
	if found := show(facts.Unnamed); !slices.Equal(found, lost) {
		t.Errorf("ReadPlaces() left out %q, want %q", found, lost)
	}

	server.failing = "lsblk"
	if _, readErr = ReadPlaces(t.Context(), server); !errors.Is(readErr, errProgram) {
		t.Errorf("ReadPlaces() = %v, want %v", readErr, errProgram)
	}
}

func TestEachDiskSaysWhatItHolds(t *testing.T) {
	t.Parallel()

	label := func(name string) string { return `"children": [{"partlabel": ` + name + `}]` }
	for held, want := range map[string]string{
		`"fstype": "ext4", "label": "PHOTOS"`:                  `ext4 "PHOTOS"`,
		`"fstype": "crypto_LUKS"`:                              "locked files",
		`"fstype": "btrfs", "label": "FAMILY", "uuid": "B1"`:   `btrfs "FAMILY"`,
		`"fstype": "zfs_member", "label": "tank", "uuid": "7"`: `zfs_member "tank"`,
		`"fstype": null`: "nothing recognized",
		`"children": [{"fstype": "vfat", "label": "EFI"}, {"fstype": "ntfs"}]`: `vfat "EFI", ntfs`,
		label(`"disk-main-system"`): "a monadOS: ",
		label(`"disk-bulk-bulk"`):   "a monadOS: ",
		label(`"system-12"`):        "a monadOS: ",
		label(`"monad-part2"`):      "a monadOS: ",
		label(`"monad-part1"`):      "partitions of an unknown kind",
		label(`"system-a"`):         "partitions of an unknown kind",
		label(`"a disk-bulk-bulk"`): "partitions of an unknown kind",
		label(`"Windows"`):          "partitions of an unknown kind",
		label("null"):               "partitions of an unknown kind",
	} {
		disk := holding(t, "", held)[0]
		if found := disk.Holding("Used"); found != "Used\n     holds now: "+want {
			t.Errorf("of %s, Holding() = %q, want %q", held, found, want)
		}
		told := "  Used\n     serial number: SDA\n     holds now: " + want + "\n"
		if found := disk.Told("Used"); found != told {
			t.Errorf("of %s, Told() = %q, want %q", held, found, told)
		}
	}
}

func TestReadTellsAMonadOSThatSomethingHoldsOpen(t *testing.T) {
	t.Parallel()

	const layer = `, "children": [{"name": "dm-0", "type": "dm"}]`
	for part, want := range map[string]bool{
		`"system-0"` + layer:         true,
		`"disk-main-system"` + layer: true,
		`"disk-bulk-bulk"` + layer:   true,
		`"monad-part2"` + layer:      true,
		`"Windows"` + layer:          false,
		`"system-0"`:                 false,
	} {
		disk := look(t, programs{
			links: map[string]string{"sda": properties("A1", "ata-Used_A1")},
			listing: `{"blockdevices": [{"name": "sda", "type": "disk", "size": 1073741824,
				"children": [{"name": "sda1", "type": "part", "partn": 1},
				{"name": "sda2", "type": "part", "partn": 2, "partlabel": ` + part + `}]}]}`,
		}).Disks[0]
		if disk.Open != want {
			t.Errorf("with %s, Open = %t", part, disk.Open)
		}
	}
}

func TestReadIsSureOnlyOfADiskThatAnswersForItself(t *testing.T) {
	t.Parallel()

	const solid, spinning = "\x00\xb1\x00\x3c\x00\x01", "\x00\xb1\x00\x3c\x15\x18"
	for transport, trials := range map[string]map[string]string{
		`"nvme"`:   {"": "nvme/"},
		`"virtio"`: {"": "ssd/", spinning: "ssd/hdd"},
		`"mmc"`:    {"": "ssd/"},
		`"sata"`: {
			solid: "ssd/ssd", spinning: "hdd/hdd", "": "/", solid[:5]: "/",
			"\x00\xb1\x00\x3c\x00\x00": "/", "\x00\xb1\x00\x3c\xff\xff": "/",
			"\x00\xb1\x00\x3c\x04\x00": "/", "\x00\xb1\x00\x3c\x04\x01": "hdd/hdd",
		},
		`"ata"`: {spinning: "hdd/hdd"},
		`"usb"`: {solid: "/ssd", spinning: "/hdd", "": "/"},
		`"sas"`: {solid: "/ssd"},
		"null":  {spinning: "/hdd"},
	} {
		for page, want := range trials {
			if disk := behind(t, transport, page); disk.Type+"/"+disk.Claim != want {
				t.Errorf("by %s with %q, Read() = %+v, want %q", transport, page, disk, want)
			}
		}
	}
}

func TestReadTellsTheBrandAndThePlaceOfADisk(t *testing.T) {
	t.Parallel()

	for place, want := range map[string]string{
		"pci-0000:00:17.0-ata-3.0":                     ", SATA port 3 of controller 00:17.0",
		"pci-10000:e1:00.0-ata-1.2.0":                  ", SATA port 1 of controller 10000:e1:00.0",
		"pci-0000:03:00.0-sas-phy12-lun-0":             ", SAS port 12 of controller 03:00.0",
		"pci-0000:03:00.0-sas-exp0x500a0b8-phy7-lun-0": ", SAS port 7 of controller 03:00.0",
		"pci-0000:03:00.0-sas-0x5000c5009a-lun-0":      "",
		"pci-0000:00:14.0-usb-0:2:1.0-scsi-0:0:0:0":    ", on USB",
		"pci-0000:00:14.0-usb-0:2:1.0-ata-1.0":         ", on USB",
		"pci-0000:01:00.0-nvme-1":                      "",
	} {
		found := look(t, programs{
			links: map[string]string{
				"sda": properties("A1", "ata-A1") + "ID_PATH=" + place + "\n",
			},
			listing: `{"blockdevices": [{"name": "sda", "type": "disk", "size": 1999999999999,
				"vendor": "SanDisk ", "model": "Ultra "}]}`,
		}).Disks[0].String()
		if want = "SanDisk Ultra, 1.9 TB, SSD or hard disk" + want; found != want {
			t.Errorf("of a disk at %s, String() = %q, want %q", place, found, want)
		}
	}

	const size = ", 999 GB, SSD or hard disk"
	for written, want := range map[string]string{
		`"vendor": "ATA     ", "model": "WDC WD40"`:  "WDC WD40" + size,
		`"vendor": "QEMU    ", "model": "QEMU DISK"`: "QEMU DISK" + size,
		`"vendor": "0x1af4", "model": null`:          "disk without a model" + size,
		`"vendor": null, "model": "Fast "`:           "Fast" + size,
	} {
		found := look(t, programs{
			links: map[string]string{"sda": properties("A1", "ata-A1")},
			listing: `{"blockdevices": [{"name": "sda", "type": "disk", "size": 999999999999, ` +
				written + `}]}`,
		}).Disks[0].String()
		if found != want {
			t.Errorf("of %s, String() = %q, want %q", written, found, want)
		}
	}
}

func TestReadNamesEqualDisksApart(t *testing.T) {
	t.Parallel()

	checkNames(t, map[string]naming{
		"with one number of the maker": {
			disks: map[string]string{
				"sda": properties("A1", "ata-Twin_A1", "wwn-0x5"),
				"sdb": properties("B2", "ata-Twin_B2", "wwn-0x5"),
			},
			serial:  []bool{true, true},
			named:   []string{"ata-Twin_A1", "ata-Twin_B2"},
			unknown: []string{"wwn-0x5"},
		},
		"with one of them unplugged": {
			disks: map[string]string{
				"sdb": properties(
					"B2", "ata-Twin_B2", "nvme-eui.1", "nvme-nvme.1", "nvme-uuid.1", "wwn-0x5",
				),
			},
			serial:  []bool{true},
			named:   []string{"ata-Twin_B2"},
			unknown: []string{"ata-Twin_A1", "nvme-eui.1", "nvme-nvme.1", "nvme-uuid.1", "wwn-0x5"},
		},
		"with one serial number": {
			disks: map[string]string{
				"sda": properties("A1", "ata-Twin_A1"), "sdb": properties("A1", "ata-Twin_A1"),
			},
			unnamed: []string{"/dev/sda", "/dev/sdb"},
			unknown: []string{"ata-Twin_A1"},
		},
		"with one name for both, and one each": {
			disks: map[string]string{
				"nvme0n1": properties("A1", "nvme-Two_A1", "nvme-Two_A1_1"),
				"nvme0n2": properties("A1", "nvme-Two_A1", "nvme-Two_A1_2"),
			},
			serial:  []bool{true, true},
			named:   []string{"nvme-Two_A1_1", "nvme-Two_A1_2"},
			unknown: []string{"nvme-Two_A1"},
		},
	})
}

func TestReadKnowsWhichNameHoldsASerialNumber(t *testing.T) {
	t.Parallel()

	checkNames(t, map[string]naming{
		"no serial number": {
			disks: map[string]string{
				"sda": properties("", "ata-Plain"), "vda": properties(""),
			},
			serial:  []bool{false},
			named:   []string{"ata-Plain"},
			unnamed: []string{"/dev/vda"},
		},
		"another kind of name": {
			disks: map[string]string{
				"sda": properties("35", "wwn-0x5", "scsi-35"),
				"vda": properties("", "virtio-main"),
			},
			serial: []bool{false, false},
			named:  []string{"scsi-35", "virtio-main"},
		},
		"a card, the disk of an enclosure, and one that LVM fills": {
			disks: map[string]string{
				"mmcblk0": properties("", "mmc-Card_0x1"),
				"sda":     properties("A1", "usb-Box_of_a_maker_9-0:0", "ata-Disk_A1"),
				"sdb":     properties("", "lvm-pv-uuid-1"),
				"sdc":     properties("B2", "usb-Key_B2-0:0"),
			},
			serial:  []bool{true, true, false},
			named:   []string{"mmc-Card_0x1", "ata-Disk_A1", "usb-Key_B2-0:0"},
			unnamed: []string{"/dev/sdb"},
			unknown: []string{"lvm-pv-uuid-1"},
		},
	})
}

func TestFindKnowsEachNameOfADisk(t *testing.T) {
	t.Parallel()

	facts := look(t, desktop())
	disk, found := facts.Find("/dev/disk/by-id/nvme-Fast_SERIAL")
	if !found || disk.Model != "Fast" {
		t.Fatal("Find() does not know the other names of a disk")
	}
}

func TestReadFindsTheBatteryOfTheMachine(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		supplies map[string]string
		want     bool
	}{
		"desktop":          {supplies: nil, want: false},
		"laptop":           {supplies: map[string]string{"BAT0/type": "Battery\n"}, want: true},
		"only the charger": {supplies: map[string]string{"AC/type": "Mains\n"}, want: false},
		"mouse on a desktop": {
			supplies: map[string]string{"hid/type": "Battery\n", "hid/scope": "Device\n"},
			want:     false,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			facts, readErr := Read(t.Context(), desktop(), files(test.supplies), isoLabel)
			if readErr != nil {
				t.Fatal(readErr)
			}
			if facts.Battery != test.want {
				t.Fatalf("Read() found a battery: %t, want %t", facts.Battery, test.want)
			}
		})
	}
}

func TestReadFailsWithoutTheListOrTheNamesOfTheDisks(t *testing.T) {
	t.Parallel()

	for _, program := range []string{"lsblk", "udevadm"} {
		machine := desktop()
		machine.failing = program
		_, readErr := Read(t.Context(), machine, files(nil), isoLabel)
		if !errors.Is(readErr, errProgram) {
			t.Errorf("without %s, Read() = %v, want %v", program, readErr, errProgram)
		}
	}
}

func TestReadFailsOnAListItCannotRead(t *testing.T) {
	t.Parallel()

	_, readErr := Read(t.Context(), programs{listing: "["}, files(nil), isoLabel)
	if readErr == nil {
		t.Error("Read() takes a list that is cut for a machine without disks")
	}
}

func behind(t *testing.T, transport, page string) *Disk {
	t.Helper()

	system := files(nil)
	delete(system, "sys/block/sda/device/vpd_pgb1")
	if page != "" {
		system["sys/block/sda/device/vpd_pgb1"] = &fstest.MapFile{Data: []byte(page)}
	}
	facts, readErr := Read(t.Context(), programs{
		links: map[string]string{"sda": properties("A1", "ata-A1")},
		listing: `{"blockdevices": [{"name": "sda", "type": "disk", "size": 1073741824,
			"tran": ` + transport + `}]}`,
	}, system, isoLabel)
	if readErr != nil {
		t.Fatal(readErr)
	}

	return &facts.Disks[0]
}

func bases(disks []Disk) []string {
	if len(disks) == 0 {
		return nil
	}

	names := make([]string, 0, len(disks))
	for _, disk := range disks {
		names = append(names, strings.TrimPrefix(disk.Link(), Links+"/"))
	}

	return names
}

func checkNames(t *testing.T, trials map[string]naming) {
	t.Helper()

	for name, trial := range trials {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			facts := look(t, programs{links: trial.disks, listing: list(t, trial.disks)})
			checkUnknown(t, facts, trial.unknown)

			found := naming{
				disks: trial.disks, unknown: trial.unknown,
				named: bases(facts.Disks), unnamed: bases(facts.Unnamed),
			}
			for _, disk := range facts.Disks {
				found.serial = append(found.serial, disk.Serial)
			}
			if !reflect.DeepEqual(found, trial) {
				t.Errorf("Read() found %+v, want %+v", found, trial)
			}
		})
	}
}

func checkUnknown(t *testing.T, facts *Facts, unknown []string) {
	t.Helper()

	for _, link := range unknown {
		if disk, found := facts.Find(Links + "/" + link); found {
			t.Errorf("Find() takes %s for %s", disk.Link(), link)
		}
	}
}

func desktop() programs {
	return programs{
		links: map[string]string{
			"nvme0n1": properties("SERIAL", "nvme-Fast_SERIAL", "nvme-Fast_SERIAL_1", "nvme-eui.1"),
			"sda":     properties("SERIAL", "ata-Slow_SERIAL"),
			"sdb":     properties("", "usb-Stick"),
			"sdc":     properties("", "usb-Reader"),
			"zram0":   "",
		},
		listing: listing,
	}
}

func files(supplies map[string]string) fstest.MapFS {
	system := fstest.MapFS{
		"proc/cpuinfo": &fstest.MapFile{},
		"proc/meminfo": &fstest.MapFile{Data: []byte("MemTotal: 1 kB\n")},

		"sys/block/sda/device/vpd_pgb1": &fstest.MapFile{Data: []byte("\x00\xb1\x00\x3c\x1c\x20")},
	}
	for name, content := range supplies {
		system["sys/class/power_supply/"+name] = &fstest.MapFile{Data: []byte(content)}
	}

	return system
}

func list(t *testing.T, disks map[string]string) string {
	t.Helper()

	devices := make([]map[string]any, 0, len(disks))
	for _, name := range slices.Sorted(maps.Keys(disks)) {
		devices = append(devices, map[string]any{
			"name": name, "type": "disk", "size": gibibyte,
		})
	}
	printed, encodeErr := json.Marshal(map[string]any{"blockdevices": devices})
	if encodeErr != nil {
		t.Fatal(encodeErr)
	}

	return string(printed)
}

func look(t *testing.T, machine programs) *Facts {
	t.Helper()

	facts, readErr := Read(t.Context(), machine, files(nil), isoLabel)
	if readErr != nil {
		t.Fatal(readErr)
	}

	return facts
}

func properties(serial string, names ...string) string {
	links := make([]string, 0, len(names))
	for _, name := range names {
		links = append(links, " "+Links+"/"+name)
	}
	printed := "DEVLINKS=/dev/disk/by-path/slot" + strings.Join(links, "") + "\n"
	if serial == "" {
		return printed
	}

	return printed + "ID_SERIAL_SHORT=" + serial + "\n"
}

func show(disks []Disk) []string {
	shown := make([]string, 0, len(disks))
	for _, disk := range disks {
		shown = append(shown, disk.String()+" "+disk.Link())
	}

	return shown
}

// keepsWords says that a shell takes each word as it is, as the one between the PC and a server.
func keepsWords(words []string) bool {
	return !slices.ContainsFunc(words, func(word string) bool {
		return !regexp.MustCompile(`^[A-Za-z0-9_./:,=+-]+$`).MatchString(word)
	})
}
