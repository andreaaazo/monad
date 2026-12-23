// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package firmware

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/andreaaazo/monad/monados/installer/program/internal/firmware/firmwaretest"
)

const (
	kekVariable   = "KEK-8be4df61-93ca-11d2-aa0d-00e098032b8c"
	setupVariable = "SetupMode-8be4df61-93ca-11d2-aa0d-00e098032b8c"
	dbVariable    = "db-d719b2cb-3d3a-4596-a3bc-dad00e67656f"
	dbxVariable   = "dbx-d719b2cb-3d3a-4596-a3bc-dad00e67656f"
)

func TestReadSaysWhetherTheFirmwareTakesAKey(t *testing.T) {
	t.Parallel()

	for name, trial := range map[string]struct {
		change func(variables firmwaretest.Variables)
		want   State
	}{
		"a PC as shipped, with its PK deleted": {func(firmwaretest.Variables) {}, Ready},
		"no Secure Boot": {
			func(variables firmwaretest.Variables) { clear(variables) }, Absent,
		},
		"not in Setup Mode": {
			func(variables firmwaretest.Variables) { variables[setupVariable] = "\x00" }, Locked,
		},
		"no db": {
			func(variables firmwaretest.Variables) { delete(variables, dbVariable) }, Emptied,
		},
		"an empty db": {
			func(variables firmwaretest.Variables) { variables[dbVariable] = "" }, Emptied,
		},
		"a db whose list is empty": {
			func(variables firmwaretest.Variables) {
				variables[dbVariable] = variables[dbVariable][:16] + "\x1c" +
					strings.Repeat("\x00", 11)
			}, Emptied,
		},
		"no dbx": {
			func(variables firmwaretest.Variables) { delete(variables, dbxVariable) }, Emptied,
		},
		"no KEK": {
			func(variables firmwaretest.Variables) { delete(variables, kekVariable) }, Ready,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			variables := firmwaretest.Shipped(t)
			trial.change(variables)
			keys := keysOf(t, variables)
			if keys.State != trial.want {
				t.Errorf("Read() says %d, want %d", keys.State, trial.want)
			}
		})
	}
}

func TestReadPutsTheKeysOfThisMachineBeforeAListSbctlRefuses(t *testing.T) {
	t.Parallel()

	allowed := firmwaretest.Certificate(t, "Database Key")
	exchange := firmwaretest.Certificate(t, "Key Exchange Key")
	first := firmwaretest.List(firmwaretest.Maker, allowed)
	second := firmwaretest.List(firmwaretest.Maker, exchange)
	foreign := firmwaretest.Kind(strings.Repeat("k", 16), "a key")
	for name, trial := range map[string]struct {
		mode, db, kek string
		want          State
	}{
		"both":                            {"\x00", first, second, Enrolled},
		"both, beside that list":          {"\x00", first + foreign, second, Enrolled},
		"both, in Setup Mode":             {"\x01", first + foreign, second, Foreign},
		"the first one":                   {"\x00", first, "", Locked},
		"the second one":                  {"\x00", "", second, Locked},
		"the first one, beside that list": {"\x00", first + foreign, "", Foreign},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			variables := firmwaretest.Shipped(t)
			variables[setupVariable] = trial.mode
			variables[dbVariable] += trial.db
			variables[kekVariable] += trial.kek
			keys, readErr := Read(files(variables), map[string][]byte{
				Allowed: []byte(allowed), KEK: []byte(exchange),
			})
			if readErr != nil {
				t.Fatal(readErr)
			}
			if keys.State != trial.want {
				t.Errorf("Read() says %d, want %d", keys.State, trial.want)
			}
		})
	}
}

func TestReadPutsAListSbctlRefusesBeforeTheKeysOfTheMakerThatAreLost(t *testing.T) {
	t.Parallel()

	foreign := firmwaretest.Kind(strings.Repeat("k", 16), "a key")
	variables := firmwaretest.Shipped(t)
	variables[dbVariable] += foreign
	delete(variables, dbxVariable)
	if keys := keysOf(t, variables); keys.State != Foreign {
		t.Errorf("Read() says %d, want %d", keys.State, Foreign)
	}
}

func TestReadSaysWhenSbctlCannotKeepAList(t *testing.T) {
	t.Parallel()

	certificates := "\xa1\x59\xc0\xa5\xe4\x94\xa7\x4a\x87\xb5\xab\x15\x5c\x2b\xf0\x72"
	hashes := "\x26\x16\xc4\xc1\x4c\x50\x92\x40\xac\xa9\x41\xf9\x36\x93\x43\x28"
	external := "\xed\x8c\x2e\x45\xff\xdf\x8c\x4b\xae\x01\x51\x18\x86\x2e\x68\x2c"
	longer := "\x07\x53\x3e\xff\xd0\x9f\xc9\x48\x85\xf1\x8a\xd5\x6c\x70\x1e\x01"
	certificate := firmwaretest.Kind(certificates, "a certificate")
	for name, trial := range map[string]struct {
		list string
		want State
	}{
		"a certificate":           {certificate, Ready},
		"a hash":                  {firmwaretest.Kind(hashes, strings.Repeat("h", 32)), Ready},
		"a hash one byte short":   {firmwaretest.Kind(hashes, strings.Repeat("h", 31)), Foreign},
		"a hash one byte long":    {firmwaretest.Kind(hashes, strings.Repeat("h", 33)), Foreign},
		"a longer hash":           {firmwaretest.Kind(longer, strings.Repeat("h", 48)), Foreign},
		"a key the maker manages": {firmwaretest.Kind(external, "\x00"), Foreign},
		"a certificate with a header": {
			certificate[:20] + "\x04" + certificate[21:24] + "\x19" + certificate[25:], Foreign,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			shipped := firmwaretest.Shipped(t)
			for variable, want := range map[string]State{
				kekVariable: trial.want, dbVariable: trial.want, dbxVariable: Ready,
			} {
				checkState(t, variable, shipped[variable]+trial.list, want)
				checkState(t, variable, trial.list+shipped[variable], want)
			}
		})
	}
}

func TestReadTellsTheKeysOfThisMachine(t *testing.T) {
	t.Parallel()

	allowed := firmwaretest.Certificate(t, "Database Key")
	exchange := firmwaretest.Certificate(t, "Key Exchange Key")
	own := map[string][]byte{Allowed: []byte(allowed), KEK: []byte(exchange)}
	for name, trial := range map[string]struct {
		change func(variables firmwaretest.Variables)
		held   []string
		state  State
		former bool
	}{
		"none": {func(firmwaretest.Variables) {}, nil, Ready, false},
		"the first one": {func(variables firmwaretest.Variables) {
			variables[dbVariable] += firmwaretest.List(firmwaretest.Maker, allowed)
		}, []string{Allowed}, Ready, false},
		"both": {func(variables firmwaretest.Variables) {
			variables[dbVariable] += firmwaretest.List(firmwaretest.Maker, allowed)
			variables[kekVariable] += firmwaretest.List(firmwaretest.Maker, exchange)
		}, []string{Allowed, KEK}, Ready, false},
		"one, and one of another monadOS": {func(variables firmwaretest.Variables) {
			variables[dbVariable] += firmwaretest.List(firmwaretest.Maker, allowed) +
				one(t, "Database Key")
		}, []string{Allowed}, Ready, true},
		"one in the list of the other": {func(variables firmwaretest.Variables) {
			variables[dbVariable] += firmwaretest.List(firmwaretest.Maker, exchange)
		}, nil, Ready, true},
		"no other key": {func(variables firmwaretest.Variables) {
			variables[dbVariable] = firmwaretest.List(firmwaretest.Maker, allowed)
		}, []string{Allowed}, Emptied, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			variables := firmwaretest.Shipped(t)
			trial.change(variables)
			keys, readErr := Read(files(variables), own)
			if readErr != nil {
				t.Fatal(readErr)
			}
			held := slices.DeleteFunc(
				[]string{Allowed, KEK, PK, Forbidden},
				func(list string) bool {
					return !keys.Held[list]
				},
			)
			got := fmt.Sprintf("%q %d %t", held, keys.State, keys.Former)
			want := fmt.Sprintf("%q %d %t", trial.held, trial.state, trial.former)
			if got != want {
				t.Errorf("Read() says %s, want %s", got, want)
			}
		})
	}
}

func TestReadSaysWhoseKeysTheFirmwareHolds(t *testing.T) {
	t.Parallel()

	latest := one(t, "Microsoft Corporation KEK 2K CA 2023")
	first := one(t, "Microsoft Corporation KEK CA 2011")
	added := firmwaretest.List(
		firmwaretest.Custom, firmwaretest.Certificate(t, "Microsoft Corporation KEK 2K CA 2023"),
	)
	for name, trial := range map[string]struct {
		variable  string
		list      string
		former    bool
		microsoft bool
	}{
		"Microsoft's key of 2011":    {kekVariable, first, false, true},
		"no key of Microsoft":        {kekVariable, one(t, "The maker"), false, false},
		"both keys of Microsoft":     {kekVariable, first + latest, false, false},
		"the KEK of another monadOS": {kekVariable, one(t, "Key Exchange Key"), true, false},
		"the db of another monadOS":  {dbVariable, one(t, "Database Key"), true, true},
		"the KEK 2023 it added":      {kekVariable, first + added, false, false},
		"its name in dbx":            {dbxVariable, one(t, "Database Key"), false, true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			variables := firmwaretest.Shipped(t)
			variables[trial.variable] = trial.list
			for _, mode := range []string{"\x00", "\x01"} {
				variables[setupVariable] = mode
				keys := keysOf(t, variables)
				if keys.Former != trial.former || keys.Microsoft != trial.microsoft {
					t.Errorf("Read() = %+v in the mode %q, want %+v", keys, mode, trial)
				}
			}
		})
	}
}

func TestReadFindsAnEntryAfterAnotherOfTheSameList(t *testing.T) {
	t.Parallel()

	first := firmwaretest.Certificate(t, "Another Key ")
	second := firmwaretest.Certificate(t, "Database Key")
	if len(first) != len(second) {
		t.Fatalf("the certificates have %d and %d bytes", len(first), len(second))
	}
	list := []byte(firmwaretest.List(firmwaretest.Maker, first))
	entry := firmwaretest.Maker + second
	binary.LittleEndian.PutUint32(list[16:], binary.LittleEndian.Uint32(list[16:])+
		binary.LittleEndian.Uint32(list[24:]))
	variables := firmwaretest.Shipped(t)
	variables[dbVariable] = string(list) + entry

	keys := keysOf(t, variables)
	if !keys.Former {
		t.Error("Read() did not find the second entry of the list")
	}
}

func TestReadAcceptsACertificateGoCannotRead(t *testing.T) {
	t.Parallel()

	variables := firmwaretest.Shipped(t)
	variables[dbVariable] = firmwaretest.List(firmwaretest.Maker, "not a certificate") +
		firmwaretest.List(firmwaretest.Maker, firmwaretest.Certificate(t, "Database Key"))
	keys := keysOf(t, variables)
	if keys.State != Ready || !keys.Former {
		t.Errorf("Read() = %+v, want the entry after the unreadable one", keys)
	}
}

func TestReadKeepsTheListsWithoutTheirAttributes(t *testing.T) {
	t.Parallel()

	variables := firmwaretest.Shipped(t)
	delete(variables, kekVariable)
	keys := keysOf(t, variables)
	for name, want := range map[string]string{
		KEK: "", Allowed: variables[dbVariable], Forbidden: variables[dbxVariable],
	} {
		if got, found := keys.Lists[name]; !found || string(got) != want {
			t.Errorf("the list %s is %q, want %q", name, got, want)
		}
	}
	if len(keys.Lists) != 3 {
		t.Errorf("Read() kept %d lists, want 3", len(keys.Lists))
	}
}

func TestReadRefusesAListItCannotRead(t *testing.T) {
	t.Parallel()

	whole := firmwaretest.Hashes()
	for name, list := range map[string]string{
		"a cut header":          whole[:20],
		"a cut entry":           whole[:len(whole)-1],
		"a size below a header": whole[:16] + "\x1b\x00\x00\x00" + whole[20:],
		"an entry of no size":   whole[:24] + "\x00\x00\x00\x00" + whole[28:],
		"an entry out of step":  whole[:24] + "\x2f\x00\x00\x00" + whole[28:],
		"a header past the end": whole[:20] + "\xff\xff\xff\xff" + whole[24:],
		"a size past the end":   whole[:16] + "\xff\xff\xff\xff" + whole[20:],
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			variables := firmwaretest.Shipped(t)
			variables[dbVariable] = list
			if _, readErr := Read(files(variables), nil); !errors.Is(readErr, errList) ||
				!strings.Contains(readErr.Error(), Allowed) {
				t.Errorf("Read() = %v, want %v", readErr, errList)
			}

			variables[setupVariable] = "\x00"
			keys, readErr := Read(files(variables), nil)
			if readErr != nil || keys.State != Locked {
				t.Errorf("Read() of a locked firmware = %+v, %v", keys, readErr)
			}
		})
	}
}

func TestReadRefusesAVariableItCannotRead(t *testing.T) {
	t.Parallel()

	for name, variable := range map[string]string{
		"SetupMode": setupVariable, "KEK": kekVariable, "db": dbVariable, "dbx": dbxVariable,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			system := files(firmwaretest.Shipped(t))
			system["sys/firmware/efi/efivars/"+variable] = &fstest.MapFile{Data: []byte("\x27")}
			if _, readErr := Read(system, nil); !errors.Is(readErr, errVariable) {
				t.Errorf("Read() = %v, want %v", readErr, errVariable)
			}
			system["sys/firmware/efi/efivars/"+variable] = &fstest.MapFile{Mode: fs.ModeDir}
			if _, readErr := Read(system, nil); !errors.Is(readErr, fs.ErrInvalid) {
				t.Errorf("Read() of a folder = %v, want %v", readErr, fs.ErrInvalid)
			}
		})
	}
}

func checkState(t *testing.T, variable, lists string, want State) {
	t.Helper()

	variables := firmwaretest.Shipped(t)
	variables[variable] = lists
	if keys := keysOf(t, variables); keys.State != want {
		t.Errorf("Read() says %d for %s, want %d", keys.State, variable, want)
	}
	variables[setupVariable] = "\x00"
	if keys := keysOf(t, variables); keys.State != min(want, Locked) {
		t.Errorf("Read() says %d for a locked %s, want %d", keys.State, variable, want)
	}
}

func files(variables firmwaretest.Variables) fstest.MapFS {
	system := fstest.MapFS{}
	variables.Write(system)

	return system
}

func keysOf(t *testing.T, variables firmwaretest.Variables) *Keys {
	t.Helper()

	keys, readErr := Read(files(variables), nil)
	if readErr != nil {
		t.Fatal(readErr)
	}

	return keys
}

func one(t *testing.T, name string) string {
	t.Helper()

	return firmwaretest.List(firmwaretest.Maker, firmwaretest.Certificate(t, name))
}
