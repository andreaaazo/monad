// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each part has one explicit function; readParts names the part.
package machine

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"
)

const (
	cardFormat = "read a card: %w"
	diskClass  = "0x01"
	ethernet   = "1"
	kibibyte   = 1 << 10
	openFormat = "open it: %w"
	wiredClass = "0x0200"
)

// Processor is the processor of the machine: who makes it, as Linux writes it, its name and
// how many programs it runs at once.
type Processor struct {
	Maker   string
	Name    string
	Threads int
}

func (facts *Facts) readParts(root fs.FS) error {
	if processorErr := facts.readProcessor(root); processorErr != nil {
		return fmt.Errorf("read the processor: %w", processorErr)
	}
	if memoryErr := facts.readMemory(root); memoryErr != nil {
		return fmt.Errorf("read the memory: %w", memoryErr)
	}
	if wiredErr := facts.findWired(root); wiredErr != nil {
		return fmt.Errorf("look for the network cards: %w", wiredErr)
	}
	if undrivenErr := facts.findUndriven(root); undrivenErr != nil {
		return fmt.Errorf("look for the cards with no driver: %w", undrivenErr)
	}
	if startErr := facts.findStart(root); startErr != nil {
		return fmt.Errorf("tell UEFI from BIOS: %w", startErr)
	}

	return nil
}

func (facts *Facts) addCard(root fs.FS, folder string) error {
	var read [3]string
	for position, name := range []string{"class", "vendor", "device"} {
		content, readErr := fs.ReadFile(root, folder+"/"+name)
		if readErr != nil {
			return fmt.Errorf(cardFormat, readErr)
		}
		read[position] = strings.TrimSpace(string(content))
	}

	name := strings.TrimPrefix(read[1], "0x") + ":" + strings.TrimPrefix(read[2], "0x")
	switch {
	case strings.HasPrefix(read[0], diskClass):
		facts.DiskCards = append(facts.DiskCards, name)
	case strings.HasPrefix(read[0], wiredClass):
		facts.WiredCards = append(facts.WiredCards, name)
	default:
	}

	return nil
}

func (facts *Facts) findWired(root fs.FS) error {
	cards, globErr := fs.Glob(root, "sys/class/net/*/device")
	if globErr != nil {
		return fmt.Errorf("list them: %w", globErr)
	}

	for _, card := range cards {
		folder := path.Dir(card)
		isRadio, radioErr := exists(root, folder+"/phy80211")
		if radioErr != nil {
			return radioErr
		}
		kind, kindErr := fs.ReadFile(root, folder+"/type")
		address, addressErr := fs.ReadFile(root, folder+"/address")
		if readErr := errors.Join(kindErr, addressErr); readErr != nil {
			return fmt.Errorf(cardFormat, readErr)
		}
		if strings.TrimSpace(string(kind)) == ethernet && !isRadio {
			facts.Wired = append(
				facts.Wired, path.Base(folder)+": MAC "+strings.TrimSpace(string(address)),
			)
		}
	}

	return nil
}

func (facts *Facts) findUndriven(root fs.FS) error {
	cards, globErr := fs.Glob(root, "sys/bus/pci/devices/*/class")
	if globErr != nil {
		return fmt.Errorf("list the cards: %w", globErr)
	}

	for _, card := range cards {
		folder := path.Dir(card)
		isDriven, driverErr := exists(root, folder+"/driver")
		if driverErr != nil {
			return driverErr
		}
		if isDriven {
			continue
		}
		if cardErr := facts.addCard(root, folder); cardErr != nil {
			return cardErr
		}
	}

	return nil
}

func (facts *Facts) readMemory(root fs.FS) error {
	content, readErr := fs.ReadFile(root, "proc/meminfo")
	if readErr != nil {
		return fmt.Errorf(openFormat, readErr)
	}

	var seen uint64
	if _, scanErr := fmt.Sscanf(string(content), "MemTotal: %d kB", &seen); scanErr != nil {
		return fmt.Errorf("decode it: %w", scanErr)
	}
	facts.Memory = seen * kibibyte

	return nil
}

func (facts *Facts) readProcessor(root fs.FS) error {
	content, readErr := fs.ReadFile(root, "proc/cpuinfo")
	if readErr != nil {
		return fmt.Errorf(openFormat, readErr)
	}

	for line := range strings.Lines(string(content)) {
		field, value, _ := strings.Cut(line, ":")
		switch strings.TrimSpace(field) {
		case "model name":
			facts.Processor.Name = strings.TrimSpace(value)
		case "processor":
			facts.Processor.Threads++
		case "vendor_id":
			facts.Processor.Maker = strings.TrimSpace(value)
		default:
		}
	}

	return nil
}

func exists(root fs.FS, name string) (bool, error) {
	_, statErr := fs.Stat(root, name)
	if statErr != nil && !errors.Is(statErr, fs.ErrNotExist) {
		return false, fmt.Errorf("look for %s: %w", name, statErr)
	}

	return statErr == nil, nil
}
