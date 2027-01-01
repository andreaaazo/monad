// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package remote

import (
	"errors"
	"testing"
)

func TestWhatADiskSaysIsTextAloneWhereItIsReadToo(t *testing.T) {
	t.Parallel()

	disks := PlainDisks{Programs: &pc{}}
	for program, test := range map[string]struct{ says, want string }{
		listProgram:  {`"\u001b\na"`, "\"\ufffd a\""},
		setsProgram:  {`"\u001b\na"`, "\"\ufffd a\""},
		linksProgram: {"\x1b\na", "\ufffd\na"},
		typesProgram: {"\x1b\na", "\ufffd\na"},
		"mkpasswd":   {"\x1b\na", "\x1b\na"},
	} {
		printed, readErr := disks.Read(t.Context(), test.says, program)
		if readErr != nil || string(printed) != test.want {
			t.Errorf("%s: Read() = %q, %v, want %q", program, printed, readErr, test.want)
		}
	}
	disks.Programs = &pc{fails: errSudo}
	if _, readErr := disks.Read(t.Context(), "", listProgram); !errors.Is(readErr, errSudo) {
		t.Errorf("Read() = %v", readErr)
	}
}
