// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:cyclop,funlen,gocognit,goconst,gosec,maintidx // Names and fixtures are the specification.
package main

import (
	"context"
	"errors"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/tunnel"
)

const (
	lap   = "bGFwIGxhcCBsYXAgbGFwIGxhcCBsYXAgbGFwIGxhcCA="
	meets = "ZGVzayBkZXNrIGRlc2sgZGVzayBkZXNrIGRlc2sgZGU="
)

// TestALookAsksForAVisit is the first look of a device whose folder holds another, one that
// fails too, and the two units before a visit.
func TestALookAsksForAVisit(t *testing.T) {
	if !apart(t) {
		return
	}

	one, folder := trial.New(t), t.TempDir()
	trial.Fill(t, one.Folder, map[string]string{
		"devices/lap.json": `{ "meets": "` + lap + `", "person": "alice", "signs": "` + one.Key +
			`", "version": 1 }`,
		"devices/new.json": `{ "version": 2 }`, "people/alice/person.nix": "{ }\n",
	})
	trial.Fill(t, folder, map[string]string{
		"key": "private\n", "meets": meets + "\n", "opens": opening + "\n",
	})
	log, asked := filepath.Join(folder, "log"), filepath.Join(folder, "meeting.json")
	for _, name := range []string{"ip", nix, "wg"} {
		stand := trial.Stand(t, name, "../../internal/trial/testdata/stand",
			"echo \"${0##*/} $*\" >>"+log+"\n"+
				"[ \"${0##*/} $1\" != 'wg pubkey' ] || echo "+meets+"\n")
		t.Setenv("PATH", filepath.Dir(stand)+":"+os.Getenv("PATH"))
	}
	t.Setenv("CREDENTIALS_DIRECTORY", folder)

	given := settings{
		Agent: one.Agent, Folder: one.Folder, Host: "desk", Kept: folder,
		Meet: &meeting{Called: filepath.Join(folder, "called"), Wire: tunnel.Wire{
			Interface: "wire", Network: netip.MustParsePrefix("fd6d:6f6e:6164::/64"), Port: 7,
		}},
		Opens: filepath.Join(folder, "opens"), Person: "alice", Run: folder, State: one.State,
	}
	for _, file := range []string{"meets", "none"} {
		given.Meets = filepath.Join(folder, file)
		err := run(t.Context(), []string{write(t, &given), "look"})
		if (err != nil) != (file == "none") {
			t.Fatal(err)
		}
		said, readErr := os.ReadFile(asked)
		if string(said) != `{"guest":"`+lap+`","peers":["`+lap+`"],"back":false}` {
			t.Fatalf("it asks %s: %v", said, readErr)
		}
		told, readErr := notice.Read(filepath.Join(one.State, "notices.json"))
		if readErr != nil || slices.ContainsFunc(told, ofNew) != (file == "meets") {
			t.Fatalf("the owner reads %+v: %v", told, readErr)
		}
		if err = errors.Join(os.Remove(asked), os.RemoveAll(log)); err != nil {
			t.Fatal(err)
		}
	}
	for guest, key := range map[string]string{"": "/key", lap: "/guest"} {
		trial.Fill(t, folder, map[string]string{
			"meeting.json": `{ "guest": "` + guest + `", "peers": [] }`,
		})
		if err := run(t.Context(), []string{write(t, &given), "call"}); err != nil {
			t.Fatal(err)
		}
		said, err := os.ReadFile(log)
		if err != nil ||
			!strings.HasPrefix(string(said), "wg pubkey\nip link add name wire type ") ||
			!strings.Contains(string(said), "private-key "+folder+key+"\n") ||
			!strings.HasSuffix(string(said), "wg show wire dump\n") {
			t.Fatalf("the kernel is told %s: %v", said, err)
		}
		if err = os.Remove(log); err != nil {
			t.Fatal(err)
		}
	}
	if private, err := os.ReadFile(filepath.Join(folder, "guest")); err != nil ||
		string(private) != "ksNcYJqmTbWKfcIZi10HCX0s3TS08QhuCv3Iq7YGzbA=\n" {
		t.Fatalf("the key of the guest is %s: %v", private, err)
	}
	trial.Fill(t, folder, map[string]string{"meeting.json": `{ "guest": "none", "peers": [] }`})
	err := run(t.Context(), []string{write(t, &given), "call"})
	if !errors.Is(err, device.ErrMeets) {
		t.Fatalf("a guest of nobody: %v", err)
	}
	if _, statErr := os.Stat(given.Meet.Called); statErr != nil {
		t.Fatal(statErr)
	}
}

// TestAGuestCallsNobody is a card with a network, and a device that is not there: one that is
// in looks for it.
func TestAGuestCallsNobody(t *testing.T) {
	if !apart(t) {
		return
	}

	folder := t.TempDir()
	log := filepath.Join(folder, "log")
	trial.Fill(t, folder, map[string]string{
		"key": "private\n", "root/proc/net/if_inet6": "fe80 02 40 20 80 eth0\n",
		"root/sys/class/net/eth0/carrier": "1\n", "root/sys/class/net/eth0/device/vendor": "",
		"root/sys/class/net/eth0/type": "1\n",
	})
	for _, name := range []string{"ip", "wg"} {
		stand := trial.Stand(t, name, "../../internal/trial/testdata/stand",
			"echo \"${0##*/} $*\" >>"+log+"\n")
		t.Setenv("PATH", filepath.Dir(stand)+":"+os.Getenv("PATH"))
	}
	t.Setenv("CREDENTIALS_DIRECTORY", folder)
	given := &settings{
		Meet: &meeting{Called: filepath.Join(folder, "called"), Wire: tunnel.Wire{
			Interface: "wire", Network: netip.MustParsePrefix("fd6d:6f6e:6164::/64"), Port: 7,
		}},
		Run: folder, root: filepath.Join(folder, "root"),
	}
	for guest, calls := range map[string]bool{"": true, lap: false} {
		trial.Fill(t, folder, map[string]string{
			"log": "", "meeting.json": `{ "guest": "` + guest + `", "peers": ["` + lap + `"] }`,
		})
		ctx, stop := context.WithTimeout(t.Context(), time.Second)
		err := call(ctx, given)
		stop()
		said, readErr := os.ReadFile(log)
		if readErr != nil || calls != errors.Is(err, context.DeadlineExceeded) ||
			strings.Contains(string(said), "endpoint [ff02::1%eth0]:7") != calls {
			t.Errorf("as a guest of %q it tells\n%s: %v", guest, said, errors.Join(err, readErr))
		}
	}
}

// TestAVisitThatFailsStartsNoOther is one with no agent: what asked for it is gone.
func TestAVisitThatFailsStartsNoOther(t *testing.T) {
	t.Parallel()

	folder := t.TempDir()
	trial.Fill(t, folder, map[string]string{"meeting.json": `{ "peers": [] }`})
	given := &settings{Agent: filepath.Join(folder, "none"), Meet: &meeting{}, Run: folder}
	if err := run(t.Context(), []string{write(t, given), "visit"}); err == nil {
		t.Fatal("with no agent it says nothing")
	}
	if _, err := os.Stat(filepath.Join(folder, "meeting.json")); err == nil {
		t.Fatal("the same request starts the visit again, for ever")
	}
}

// TestADeviceAloneMeetsNobody is each word of the meeting on a PC that has no other.
func TestADeviceAloneMeetsNobody(t *testing.T) {
	t.Parallel()

	for _, word := range []string{"call", "give", "hear", "visit"} {
		err := run(t.Context(), []string{write(t, &settings{}), word})
		if !errors.Is(err, errAlone) {
			t.Errorf("%s: %v", word, err)
		}
	}
}

// ofNew says whether the owner reads of the device that only a newer release knows.
func ofNew(one notice.Notice) bool {
	return one.Kind == notice.Silent && strings.Contains(one.Text, "cannot meet new")
}
