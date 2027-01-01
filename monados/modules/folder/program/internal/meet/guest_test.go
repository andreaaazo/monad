// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:cyclop,funlen,gocognit,goconst,gosec,maintidx // Names and fixtures are the specification.
package meet_test

import (
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/meet"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
)

// TestANewDeviceWaitsToBeLetIn is the PC that an ISO of this folder installed: it calls
// nobody, gives itself and no more to who comes, and visits the others once it is told.
func TestANewDeviceWaitsToBeLetIn(t *testing.T) {
	t.Parallel()

	pcs := house(t, desk, lap)
	one := pcs[lap]
	one.device.Git("update-ref", "-d", shared)
	one.links(wired)
	asks := func(want *meet.Meeting) {
		t.Helper()

		err := one.Ask(t.Context())
		if asked := one.asks(); err != nil || (asked == nil) != (want == nil) || want != nil &&
			(asked.Guest != want.Guest || asked.Back || !slices.Equal(asked.Peers, want.Peers)) {
			t.Fatalf("it asks %+v, not %+v: %v", asked, want, err)
		}
	}
	says := func(want string) {
		t.Helper()

		said, err := one.Notices(t.Context())
		if err != nil || len(said) != 1 || said[0].Kind != notice.Outside || said[0].Text != want {
			t.Fatalf("it says %+v: %v", said, err)
		}
	}
	known := places()[desk].meets
	identity, err := device.Identity(named(t, one, desk), named(t, one, lap))
	if err != nil {
		t.Fatal(err)
	}
	waits := "This machine is not in your folder yet. On desk, on the same network, type: sudo " +
		"monad-folder let-in. Say yes there only if it shows " + identity

	says(waits)
	asks(&meet.Meeting{Guest: known, Peers: []string{known}})
	one.goes()
	if found := one.found(); len(found.Missed)+len(found.Heard)+len(found.Failed) > 0 {
		t.Fatalf("it visited the others: %+v", found)
	}
	asks(nil)

	presents, err := named(t, one, lap).Presents()
	if err != nil {
		t.Fatal(err)
	}
	for _, word := range []string{"", "i", "into", "SSH-2.0-OpenSSH_10.6\r\n"} {
		if gave := one.greeted(word); gave != string(presents) {
			t.Fatalf("to %q it gives %s", word, gave)
		}
		says(waits)
		asks(nil)
	}
	one.greeted("in")
	says("This machine is in, and waits for the first visit of desk: type there: nh os switch")
	if asked := one.asks(); asked == nil || asked.Guest != "" || asked.Back ||
		!slices.Equal(asked.Peers, []string{known}) {
		t.Fatalf("once in it asks %+v", asked)
	}
	if said := pcs[desk].types(lap, "id"); !strings.Contains(said, "it gives the folder alone") {
		t.Fatalf("once in it answers %q", said)
	}
	one.goes()
	if one.has(desk) != pcs[desk].gives() {
		t.Fatal("once in it takes no history")
	}
}

// TestEachDeviceHasItsIdentity is a new PC of a folder with two devices.
func TestEachDeviceHasItsIdentity(t *testing.T) {
	t.Parallel()

	one := house(t, bed, desk, lap)[lap]
	one.device.Git("update-ref", "-d", shared)
	said, err := one.Notices(t.Context())
	if err != nil || len(said) != 2 {
		t.Fatalf("it says %+v: %v", said, err)
	}
	for place, name := range []string{bed, desk} {
		identity, identityErr := device.Identity(named(t, one, name), named(t, one, lap))
		if identityErr != nil || !strings.HasSuffix(said[place].Text, " "+identity) ||
			!strings.Contains(said[place].Text, "On "+name+", ") {
			t.Errorf("of %s it says %s: %v", name, said[place].Text, identityErr)
		}
	}
}

// TestAGuestWaitsAnHourAtMost is a tunnel that went, and a clock that went back.
func TestAGuestWaitsAnHourAtMost(t *testing.T) {
	t.Parallel()

	one := house(t, desk, lap)[lap]
	one.links(wired)
	//nolint:exhaustive // Three waits, not the units of time.
	for ago, want := range map[time.Duration]bool{
		59 * time.Minute: false, 61 * time.Minute: true, -time.Minute: true,
	} {
		one.visited(ago, nil)
		one.device.Git("update-ref", "-d", shared)
		if err := one.Ask(t.Context()); err != nil || (one.asks() != nil) != want {
			t.Fatalf("after %v it asks %+v: %v", ago, one.asks(), err)
		}
		if want {
			one.goes()
		}
		one.signs("again")
	}
	one.device.Git("update-ref", "-d", shared)
	one.Interface = "gone"
	if err := one.Ask(t.Context()); err != nil || one.asks() == nil {
		t.Fatalf("with no tunnel it asks nothing: %v", err)
	}
}

// greeted is what the device gives to a connection that says the word, then ends.
func (one *pc) greeted(word string) string {
	one.tb.Helper()

	door := listen(one.tb, "127.0.0.1:0")
	comes, err := (&net.Dialer{}).DialContext(one.tb.Context(), "tcp", door.Addr().String())
	if err != nil {
		one.tb.Fatal(err)
	}
	heard, err := door.Accept()
	if err != nil {
		one.tb.Fatal(err)
	}
	tcp, isTCP := heard.(*net.TCPConn)
	if !isTCP {
		one.tb.Fatal("the door is of another kind")
	}
	socket, err := tcp.File()
	if err != nil {
		one.tb.Fatal(err)
	}
	hear := exec.CommandContext(one.tb.Context(), os.Args[0])
	hear.Env = append(os.Environ(), "ROLE=hear",
		"PART="+filepath.Join(one.device.State, "part.json"))
	hear.Stdin, hear.Stderr = socket, os.Stderr
	if err = hear.Start(); err != nil {
		one.tb.Fatal(err)
	}
	for _, end := range []io.Closer{socket, heard, door} {
		if err = end.Close(); err != nil {
			one.tb.Fatal(err)
		}
	}
	gave, err := io.ReadAll(comes)
	if err == nil {
		_, err = io.WriteString(comes, word)
	}
	if err == nil {
		err = comes.Close()
	}
	if err != nil {
		one.tb.Fatal(err)
	}
	if err = hear.Wait(); err != nil {
		one.tb.Fatal(err)
	}

	return string(gave)
}

// named is a device as the folder of another says it.
func named(tb testing.TB, one *pc, name string) *device.Named {
	tb.Helper()

	read, err := device.Read(name, []byte(one.device.Read(device.Place(name))))
	if err != nil {
		tb.Fatal(err)
	}

	return &device.Named{Device: read, Name: name}
}
