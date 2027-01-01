// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package machine reads what the installer must know of the machine.
//
//nolint:maintidx,wrapcheck // Each fact is read by one explicit function, which names what failed.
package machine

import (
	"cmp"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Links is the folder with the names of a disk that never change.
const Links = "/dev/disk/by-id"

// Places is the folder with the names of a disk by its place in the machine.
const Places = "/dev/disk/by-path"

// Medium is where the ISO mounts the USB stick it started from.
const Medium = "/iso"

const (
	ataPrefix   = "ata-"
	cloudLabel  = `monad-part2`
	devices     = "/dev/"
	columnsFlag = "--output"
	disksFormat = "look for the disks: %w"
	gibibyte    = 1 << 30
	gigabyte    = 1_000_000_000
	homeLabels  = `disk-bulk-bulk|disk-main-system|system-\d+`
	megabyte    = 1_000_000
	mmcPrefix   = "mmc-"
	nvme        = "nvme"
	tenths      = 10
	terabyte    = 1_000_000_000_000
	wholeDisk   = "disk"
)

const (
	whyNameless = "another disk here has the same name: unplug that one, or use one of another" +
		" brand or model"
	whySmall = "it is too small: use one of 2 GB or more"
	whyTwin  = "the stick of this ISO has the same name: use one of another brand or model"
)

// Disk is a disk of the machine. Its links are the names that no other disk here has,
// or the one of the kernel, which a restart can change, when it has none. Its claim is the
// type it states, which an adapter or a card in front of it can state in its place. It
// holds file systems and parts of sets, whose data other disks with the same set hold too. It is
// open while something in this machine holds a part of the monadOS on it. Cloud says that this
// monadOS is a server in the cloud.
type Disk struct {
	*Details

	Claim   string
	Model   string
	Place   string
	Type    string
	Links   []string
	Sector  uint64
	Size    uint64
	Cloud   bool
	Monados bool
	Open    bool
	Parted  bool
	Serial  bool
	USB     bool
}

// Details says what the owner checks before a disk is erased, why the installer does not offer it,
// the devices that Linux built on it, and the parts of a server on it.
type Details struct {
	Number  string
	Why     string
	Built   []string
	Holds   []string
	Members []Member
	Parts   []Part
}

// Partition is a partition that has a label, which other disks may repeat.
type Partition struct {
	Label string
	Path  string
	Disk  Disk
}

// Part is a part of the disk of a server: its device, its format, its role in the server and the
// number of its disk there, from zero.
type Part struct {
	Device string
	Format string
	Role   string
	Index  int
}

// Facts is what the installer knows of the machine: the disks it can install on, those it
// cannot because no name is theirs alone, the USB disks that are too small, the partitions
// with a label, the PCI ids of the cards that Linux has no driver for, the bytes of memory it
// finds, the network cards for a cable that it drives, and whether BIOS started it, and not UEFI.
type Facts struct {
	Processor  Processor
	Disks      []Disk
	Unnamed    []Disk
	Small      []Disk
	Partitions []Partition
	DiskCards  []string
	WiredCards []string
	Wired      []string
	Memory     uint64
	Battery    bool
	BIOS       bool
}

// Reader runs a program and returns what it prints.
type Reader interface {
	Read(ctx context.Context, input, name string, arguments ...string) ([]byte, error)
}

type device struct {
	Format      *string   `json:"fstype"`
	Kind        *string   `json:"parttype"`
	Label       *string   `json:"partlabel"`
	Model       *string   `json:"model"`
	Set         *string   `json:"uuid"`
	Table       *string   `json:"pttype"`
	Title       *string   `json:"label"`
	Transport   *string   `json:"tran"`
	Vendor      *string   `json:"vendor"`
	Name        string    `json:"name"`
	Path        string    `json:"path"`
	Type        string    `json:"type"`
	Children    []*device `json:"children"`
	Mountpoints []*string `json:"mountpoints"`
	Sector      uint64    `json:"log-sec"` //nolint:tagliatelle // lsblk calls it so.
	Size        uint64    `json:"size"`
}

// search says where the files of the machine are, the label of the medium it started from, the
// names of that medium, and which names of a disk count.
type search struct {
	root   fs.FS
	names  func(link string) bool
	medium string
	own    []string
}

type identity struct {
	number string
	place  string
	links  []string
	serial bool
}

// Read reads the machine whose files are under root, started from the medium of this label.
func Read(
	ctx context.Context, programs Reader, root fs.FS, medium string,
) (*Facts, error) {
	battery, batteryErr := hasBattery(root)
	if batteryErr != nil {
		return nil, fmt.Errorf("look for a battery: %w", batteryErr)
	}

	facts := &Facts{Battery: battery}
	if partsErr := facts.readParts(root); partsErr != nil {
		return nil, partsErr //nolint:wrapcheck // The part that failed is already named.
	}
	found := search{medium: medium, names: isLasting, root: root}
	if disksErr := readDisks(ctx, programs, facts, found); disksErr != nil {
		return nil, fmt.Errorf(disksFormat, disksErr)
	}

	return facts, nil
}

// ReadPlaces reads the disks of the virtual machine where the programs run, each by the names of
// its place.
func ReadPlaces(ctx context.Context, programs Reader) (*Facts, error) {
	facts := &Facts{}
	found := search{names: isPlace, root: embed.FS{}}
	if disksErr := readDisks(ctx, programs, facts, found); disksErr != nil {
		return nil, fmt.Errorf(disksFormat, disksErr)
	}

	return facts, nil
}

// Amount writes a size as the label of a disk does, never larger than it is.
func Amount(size uint64) string {
	switch {
	case size >= terabyte:
		return fmt.Sprintf("%d.%d TB", size/terabyte, size%terabyte*tenths/terabyte)
	case size >= gigabyte:
		return fmt.Sprintf("%d GB", size/gigabyte)
	default:
		return fmt.Sprintf("%d MB", size/megabyte)
	}
}

// Find returns the disk with this name.
func (facts *Facts) Find(link string) (Disk, bool) {
	position := slices.IndexFunc(facts.Disks, func(disk Disk) bool {
		return slices.Contains(disk.Links, link)
	})
	if position < 0 {
		return Disk{}, false
	}

	return facts.Disks[position], true
}

// Holding says, on the line under this name of the disk, what the disk holds now. Every list to
// choose from says it, and every screen before an erase.
//
//nolint:gocritic // A disk is a value, as its String needs.
func (disk Disk) Holding(name string) string {
	holds := strings.Join(disk.Holds, ", ")
	switch {
	case disk.Monados:
		holds = "a monadOS: " + holds
	case holds == "" && disk.Parted:
		holds = "partitions of an unknown kind"
	case holds == "":
		holds = "nothing recognized"
	default:
	}

	return name + "\n     holds now: " + holds
}

// Link is the name to write in a host file: one with the serial number of the disk,
// which no equal disk has, when there is one.
func (disk Disk) Link() string { //nolint:gocritic // A disk is a value, as its String needs.
	return disk.Links[0]
}

// Numbered says, on the line under this name of the disk, its serial number.
//
//nolint:gocritic // A disk is a value, as its String needs.
func (disk Disk) Numbered(name string) string {
	if disk.Number == "" {
		return "  " + name
	}

	return "  " + name + "\n     serial number: " + disk.Number
}

// Locks says that the disk holds what cannot be read without its key, a part of a set maybe.
func (details *Details) Locks() bool {
	return slices.ContainsFunc(details.Holds, func(held string) bool {
		return strings.HasPrefix(held, lockedFiles)
	})
}

// MayShare says that locked files of either disk may hide that both are part of one set.
func (details *Details) MayShare(other *Details) bool {
	return details.Locks() && (other.Locks() || len(other.Members) > 0) ||
		other.Locks() && len(details.Members) > 0
}

// Shares says that both disks are part of one set, or that one device is built on both: erasing
// either of them breaks it.
func (details *Details) Shares(other *Details) bool {
	return slices.ContainsFunc(details.Built, func(built string) bool {
		return slices.Contains(other.Built, built)
	}) || slices.ContainsFunc(details.Members, func(member Member) bool {
		return slices.ContainsFunc(other.Members, func(joined Member) bool {
			return joined.Set == member.Set
		})
	})
}

// String describes the disk to the person, with its place in the machine when it is known.
func (disk Disk) String() string {
	told := disk.Model + ", " + Amount(disk.Size) + ", " + Kind(disk.Type)
	if disk.Place == "" {
		return told
	}

	return told + ", " + disk.Place
}

// Told says under this name of the disk all that a person checks before an erase.
//
//nolint:gocritic // A disk is a value, as its String needs.
func (disk Disk) Told(name string) string {
	return disk.Holding(disk.Numbered(name)) + "\n"
}

func (facts *Facts) add(
	found search, candidate *device, identities map[string]identity, members []Member,
) {
	links := ownLinks(candidate.Name, identities)
	isNamed := len(links) > 0
	if !isNamed {
		links = []string{devices + candidate.Name}
	}
	claim := claimOf(found.root, candidate.Name)
	disk := Disk{
		Details: &Details{
			Number:  identities[candidate.Name].number,
			Built:   builtOn(candidate),
			Holds:   slices.Compact(heldBy(candidate)),
			Members: members,
			Parts:   serverParts(candidate),
		},
		Claim:  claim,
		Links:  links,
		Model:  modelOf(candidate),
		Parted: len(candidate.Children) > 0,
		Place:  identities[candidate.Name].place,
		Serial: tellsSerial(links[0], identities[candidate.Name].serial),
		Sector: candidate.Sector,
		Size:   candidate.Size,
		Type:   kindOf(candidate, claim),
		USB:    textOf(candidate.Transport) == "usb",
	}
	disk.Cloud = slices.ContainsFunc(candidate.Children, isCloud)
	disk.Monados = slices.ContainsFunc(candidate.Children, isOurs)
	disk.Open = slices.ContainsFunc(candidate.Children, isHeld)
	for _, child := range candidate.Children {
		if child.Label != nil {
			facts.Partitions = append(facts.Partitions, Partition{
				Disk: disk, Label: *child.Label, Path: devices + child.Name,
			})
		}
	}

	switch {
	case candidate.Size < gibibyte:
		if disk.USB && disk.Size > 0 {
			disk.Why = whySmall
			facts.Small = append(facts.Small, disk)
		}
	case isNamed:
		facts.Disks = append(facts.Disks, disk)
	case slices.ContainsFunc(identities[candidate.Name].links, found.isOwn):
		disk.Why = whyTwin
		facts.Unnamed = append(facts.Unnamed, disk)
	default:
		disk.Why = whyNameless
		facts.Unnamed = append(facts.Unnamed, disk)
	}
}

func (found search) isOwn(link string) bool { return slices.Contains(found.own, link) }

func hasBattery(root fs.FS) (bool, error) {
	supplies, globErr := fs.Glob(root, "sys/class/power_supply/*/type")
	if globErr != nil {
		return false, fmt.Errorf("list the power supplies: %w", globErr)
	}

	for _, supply := range supplies {
		kind, kindErr := fs.ReadFile(root, supply)
		if kindErr != nil {
			return false, fmt.Errorf("read a power supply: %w", kindErr)
		}

		scope, scopeErr := fs.ReadFile(root, path.Join(path.Dir(supply), "scope"))
		if scopeErr != nil && !errors.Is(scopeErr, fs.ErrNotExist) {
			return false, fmt.Errorf("read the scope of a power supply: %w", scopeErr)
		}

		if strings.TrimSpace(string(kind)) == "Battery" &&
			strings.TrimSpace(string(scope)) != "Device" {
			return true, nil
		}
	}

	return false, nil
}

func identify(
	ctx context.Context,
	programs Reader,
	listed []*device,
	names func(link string) bool,
) (map[string]identity, error) {
	identities := make(map[string]identity, len(listed))
	for _, candidate := range listed {
		if candidate.Type != wholeDisk {
			continue
		}

		printed, runErr := programs.Read(
			ctx, "", "udevadm", "info", "--query=property",
			"--property=DEVLINKS,ID_PATH,ID_SERIAL_SHORT", "--name="+devices+candidate.Name,
		)
		if runErr != nil {
			return nil, fmt.Errorf("ask for the names of %s: %w", candidate.Name, runErr)
		}

		var found identity
		for line := range strings.Lines(string(printed)) {
			property, value, _ := strings.Cut(strings.TrimSpace(line), "=")
			switch property {
			case "DEVLINKS":
				found.links = slices.DeleteFunc(strings.Fields(value), func(link string) bool {
					return !names(link)
				})
			case "ID_PATH":
				found.place = placeOf(value)
			case "ID_SERIAL_SHORT":
				found.serial, found.number = true, value
			default:
			}
		}
		identities[candidate.Name] = found
	}

	return identities, nil
}

func isCloud(child *device) bool { return textOf(child.Label) == cloudLabel }

func isLasting(link string) bool {
	name, isName := strings.CutPrefix(link, Links+"/")

	return isName && !slices.ContainsFunc(
		[]string{"lvm-pv-uuid-", "nvme-eui.", "nvme-nvme.", "nvme-uuid.", "wwn-"},
		func(prefix string) bool { return strings.HasPrefix(name, prefix) },
	)
}

func isLabelled(candidate *device, label string) bool {
	return candidate.Title != nil && *candidate.Title == label ||
		slices.ContainsFunc(candidate.Children, func(child *device) bool {
			return isLabelled(child, label)
		})
}

func isMedium(candidate *device) bool {
	return slices.ContainsFunc(candidate.Mountpoints, func(mountpoint *string) bool {
		return textOf(mountpoint) == Medium
	}) || slices.ContainsFunc(candidate.Children, isMedium)
}

// mediumOf tells the disk the ISO started from. The label alone tells it when nothing is mounted at
// its place, as once the ISO runs from memory: another stick may have the same one.
func (found search) mediumOf(listed []*device) func(candidate *device) bool {
	if slices.ContainsFunc(listed, isMedium) {
		return isMedium
	}

	return func(candidate *device) bool { return isLabelled(candidate, found.medium) }
}

func isPlace(link string) bool { return strings.HasPrefix(link, Places+"/") }

func isHeld(child *device) bool { return isOurs(child) && len(child.Children) > 0 }

func isOurs(child *device) bool {
	return isCloud(child) ||
		regexp.MustCompile("^("+homeLabels+")$").MatchString(textOf(child.Label))
}

func modelOf(candidate *device) string {
	if candidate.Model == nil {
		return "disk without a model"
	}
	model := strings.TrimSpace(*candidate.Model)
	if candidate.Vendor == nil {
		return model
	}
	brand := strings.TrimSpace(*candidate.Vendor)
	if brand == "ATA" || strings.HasPrefix(model, brand) {
		return model
	}

	return brand + " " + model
}

func namesOf(
	listed []*device, identities map[string]identity, isOwn func(candidate *device) bool,
) []string {
	var names []string
	for _, candidate := range listed {
		if isOwn(candidate) {
			names = append(names, identities[candidate.Name].links...)
		}
	}

	return names
}

func ownLinks(disk string, identities map[string]identity) []string {
	own := slices.DeleteFunc(slices.Clone(identities[disk].links), func(link string) bool {
		for other, claimed := range identities {
			if other != disk && slices.Contains(claimed.links, link) {
				return true
			}
		}

		return false
	})
	slices.SortFunc(own, func(left, right string) int {
		return cmp.Or(
			cmp.Compare(rank(left), rank(right)),
			cmp.Compare(len(right), len(left)),
		)
	})

	return own
}

func placeOf(way string) string {
	port := regexp.MustCompile(
		`^pci-(?:0000:)?([0-9a-f:.]+)-(ata-|sas-(?:exp0x[0-9a-f]+-)?phy)(\d+)`,
	).FindStringSubmatch(way)
	switch {
	case strings.Contains(way, "-usb-"):
		return "on USB"
	case port == nil:
		return ""
	case port[2] == ataPrefix:
		return "SATA port " + port[3] + " of controller " + port[1]
	default:
		return "SAS port " + port[3] + " of controller " + port[1]
	}
}

func rank(link string) int {
	prefixes := serialPrefixes()
	position := slices.IndexFunc(prefixes, func(prefix string) bool {
		return strings.HasPrefix(path.Base(link), prefix)
	})
	if position < 0 {
		return len(prefixes)
	}

	return position
}

// listDevices lists what Linux sees, each partition with the type that its table gives it.
func listDevices(ctx context.Context, programs Reader) ([]*device, error) {
	printed, runErr := programs.Read(
		ctx, "", "lsblk", "--json", "--bytes", "--tree", columnsFlag,
		"NAME,PATH,TYPE,TRAN,SIZE,LOG-SEC,VENDOR,MODEL,MOUNTPOINTS,PTTYPE,PARTTYPE,PARTLABEL,"+
			"FSTYPE,LABEL,UUID",
	)
	if runErr != nil {
		return nil, fmt.Errorf("list the disks: %w", runErr)
	}

	var listed struct {
		Devices []*device `json:"blockdevices"`
	}
	if decodeErr := json.Unmarshal(printed, &listed); decodeErr != nil {
		return nil, fmt.Errorf("read the list of the disks: %w", decodeErr)
	}

	askTypes(ctx, programs, listed.Devices)

	return listed.Devices, nil
}

func readDisks(
	ctx context.Context, programs Reader, facts *Facts, found search,
) error {
	listed, listErr := listDevices(ctx, programs)
	if listErr != nil {
		return listErr
	}
	groups, groupsErr := groupsOf(ctx, programs, listed)
	if groupsErr != nil {
		return fmt.Errorf("list the groups of LVM: %w", groupsErr)
	}
	identities, identifyErr := identify(ctx, programs, listed, found.names)
	if identifyErr != nil {
		return fmt.Errorf("name the disks: %w", identifyErr)
	}

	isOwn := found.mediumOf(listed)
	found.own = namesOf(listed, identities, isOwn)
	for _, candidate := range listed {
		if candidate.Type != wholeDisk || isOwn(candidate) {
			continue
		}
		members, membersErr := membersOf(candidate, groups)
		if membersErr != nil {
			return fmt.Errorf("tell what the disks share: %w", membersErr)
		}
		facts.add(found, candidate, identities, members)
	}

	return nil
}

func serverParts(candidate *device) []Part {
	var parts []Part
	for _, child := range candidate.Children {
		role := regexp.MustCompile(`^(system|data|partner)-(\d{1,4})$`).
			FindStringSubmatch(textOf(child.Label))
		if role == nil {
			continue
		}
		if index, numberErr := strconv.Atoi(role[2]); numberErr == nil {
			parts = append(parts, Part{
				Device: devices + child.Name, Format: textOf(child.Format), Role: role[1],
				Index: index,
			})
		}
	}

	return parts
}

func serialPrefixes() []string { return []string{ataPrefix, "nvme-"} }

func tellsSerial(link string, hasSerial bool) bool {
	return strings.HasPrefix(path.Base(link), mmcPrefix) ||
		hasSerial && rank(link) < len(serialPrefixes())
}
