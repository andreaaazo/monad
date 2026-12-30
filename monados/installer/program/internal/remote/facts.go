// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Each fact is read by one explicit function.
package remote

import (
	"strconv"
	"strings"
	"time"
)

// readFacts prints one fact a line.
const readFacts = `echo "name=$(uname -n)"
echo "up=$(cut -d. -f1 /proc/uptime)"
sed -n '\|^/dev/loop|d; s|^\(/dev/[^ ]*\) \([^ ]*\) .*|mounted=\1 on \2|p' /proc/mounts
`

// facts is what a machine says of itself.
type facts map[string][]string

func parseFacts(printed string) facts {
	read := make(facts)
	for line := range strings.Lines(printed) {
		name, value, _ := strings.Cut(strings.TrimSpace(line), "=")
		read[name] = append(read[name], value)
	}

	return read
}

func (read facts) one(name string) string {
	if len(read[name]) != 1 {
		return ""
	}

	return read[name][0]
}

// told describes the machine to the person. What the machine wrote is quoted, so that it cannot
// write on their terminal.
func (read facts) told(address string) string {
	lines := []string{address + ", with the identity you gave:"}
	add := func(name, value string) {
		lines = append(lines, "  "+name+strings.Trim(strconv.Quote(value), `"`))
	}
	add("name     ", read.one("name"))
	up, readErr := strconv.ParseUint(read.one("up"), 10, 32)
	if readErr == nil {
		add("running  for ", (time.Duration(up) * time.Second).String())
	}
	for _, mounted := range read["mounted"] {
		add("mounted  ", mounted)
	}

	return strings.Join(lines, "\n")
}
