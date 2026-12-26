// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Each way to know the kind stays explicit.
package machine

import "io/fs"

const (
	hdd = "hdd"
	ssd = "ssd"

	byteBits     = 8
	ratePlace    = 4
	rateEnd      = 6
	rateOfNone   = 1
	rateSlowest  = 0x401
	rateReserved = 0xffff
)

// Kind writes the type of a disk as a shop does. A disk has no type when what it says of
// itself can be false: the owner knows it.
func Kind(diskType string) string {
	switch diskType {
	case nvme:
		return "NVMe SSD"
	case ssd:
		return "SSD"
	case hdd:
		return "hard disk"
	default:
		return "SSD or hard disk"
	}
}

func claimOf(root fs.FS, name string) string {
	page, readErr := fs.ReadFile(root, "sys/block/"+name+"/device/vpd_pgb1")
	if readErr != nil || len(page) < rateEnd {
		return ""
	}

	rate := int(page[ratePlace])<<byteBits | int(page[ratePlace+1])
	switch {
	case rate == rateOfNone:
		return ssd
	case rate >= rateSlowest && rate < rateReserved:
		return hdd
	default:
		return ""
	}
}

func kindOf(candidate *device, claim string) string {
	if candidate.Transport == nil {
		return ""
	}

	switch *candidate.Transport {
	case nvme:
		return nvme
	case "mmc", "virtio":
		return ssd
	case "ata", "sata":
		return claim
	default:
		return ""
	}
}
