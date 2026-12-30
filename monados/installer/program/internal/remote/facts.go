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

// readFacts prints one fact a line. One that it cannot read is empty or left out, and is refused:
// a firmware with no Secure Boot, and a kernel with no lockdown, are said.
const readFacts = `echo "architecture=$(uname -m)"
echo "name=$(uname -n)"
echo "up=$(cut -d. -f1 /proc/uptime)"
echo "memory=$(sed -n 's/^MemTotal: *\([0-9]*\) kB$/\1/p' /proc/meminfo)"
for disk in /sys/block/*; do
  [ -e "$disk/device" ] && [ "$(cat "$disk/removable")" = 0 ] && echo "disk=$(cat "$disk/size")"
done
sed -n '\|^/dev/loop|d; s|^\(/dev/[^ ]*\) \([^ ]*\) .*|mounted=\1 on \2|p' /proc/mounts
if [ -d /sys/firmware/efi ]; then
  echo firmware=uefi
elif [ -d /sys/firmware ]; then
  echo firmware=bios
fi
sealed=/sys/firmware/efi/efivars/SecureBoot-8be4df61-93ca-11d2-aa0d-00e098032b8c
if [ -e "$sealed" ]; then
  echo "sealed=$(tail -c 1 "$sealed" | od -An -t u1 | tr -d ' ')"
elif [ -n "$(ls /sys/firmware/efi/efivars 2>/dev/null)" ]; then
  echo sealed=0
fi
echo "closed=$(cat /proc/sys/kernel/kexec_load_disabled)"
if [ -e /sys/kernel/security/lockdown ]; then
  echo "lockdown=$(cat /sys/kernel/security/lockdown)"
elif [ -e /sys/kernel/security/lsm ] || ! grep -q securityfs /proc/filesystems; then
  echo "lockdown=[none]"
fi
echo "addresses=$(ip -json address)"
echo "routes=$(ip -json route)"
echo "routes6=$(ip -6 -json route)"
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
	add("name     ", read.one(nameFact))
	up, readErr := strconv.ParseUint(read.one("up"), 10, 32)
	if readErr == nil {
		add("running  for ", (time.Duration(up) * time.Second).String())
	}
	add("starts   by ", strings.ToUpper(read.one(firmwareFact)))
	for _, mounted := range read["mounted"] {
		add("mounted  ", mounted)
	}
	if kept, unread := read.network(); unread == nil {
		for _, line := range kept.told() {
			add(line, "")
		}
	}

	return strings.Join(lines, "\n")
}
