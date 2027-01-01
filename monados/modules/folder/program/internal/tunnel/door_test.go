// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:cyclop,gocognit,goconst,gosec,maintidx,testpackage // Stand-ins and fixtures.
package tunnel

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/netip"
	"os/exec"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"
)

const (
	guestOfLap = "ksNcYJqmTbWKfcIZi10HCX0s3TS08QhuCv3Iq7YGzbA="
	entersAs   = "EGq1ZlISJMjGYaKPqOZH48WjRgg7gDusgPEnpeVn10Q="
	opens      = "nft destroy element inet nixos-fw doors { 9 }; " +
		"add element inet nixos-fw doors { 9 timeout 1m }; flush set inet nixos-fw guests\n"
	shuts = "nft list set inet nixos-fw guests\nnft destroy element inet nixos-fw doors { 9 }\n"
)

// TestTheGuestHasTheKeyThatBothWorkOut is a value that a new device and one that is in find
// apart, whatever their version.
func TestTheGuestHasTheKeyThatBothWorkOut(t *testing.T) {
	t.Parallel()

	private, own, err := Guest(lap)
	if err != nil || private != guestOfLap || own != entersAs {
		t.Fatalf("it is %s, %s: %v", private, own, err)
	}
	if other, _, otherErr := Guest(bed); otherErr != nil || other == private {
		t.Fatalf("the guest of another device has the same key: %v", otherErr)
	}
}

// TestTheDoorShutsAfterEachErrand is what root tells the system, however the errand ends.
//
//nolint:paralleltest // It sets PATH.
func TestTheDoorShutsAfterEachErrand(t *testing.T) {
	const from = "fe80::1"

	for _, story := range []struct {
		want              error
		does, heard, gave string
		fails             bool
	}{
		{nil, `echo '{"from":"fe80::1","gave":"bGFw","why":""}'`, "", "lap", false},
		{
			nil, `echo '{"from":"fe80::1","gave":"bGFw","why":""}'`,
			from + " timeout 1m", "lap", false,
		},
		{
			ErrTwo, `echo '{"from":"fe80::1","gave":"bGFw","why":""}'`,
			from + "2 timeout 1m", "", false,
		},
		{ErrTwo, `echo '{"from":"fe80::1","gave":"bGFw","why":""}'`, from + ", fe80::2", "", false},
		{
			ErrTwo, `echo '{"from":"fe80::1","gave":"bGFw","why":""}'`,
			from + ", febf:1::2", "", false,
		},
		{ErrNobody, `echo '{"why":"nobody"}'`, "", "", false},
		{ErrMute, `echo '{"why":"mute"}'`, from, "", false},
		{ErrTwo, `echo '{"why":"mute"}'`, from + ", fe80::2", "", false},
		{ErrMuch, `echo '{"why":"much"}'`, "", "", false},
		{ErrOther, `echo '{"why":"other"}'`, "", "", false},
		{nil, `echo no key >&2; exit 1`, "", "", true},
		{nil, `echo half`, "", "", true},
	} {
		said := stand(t, "case \"$1\" in list*) echo 'elements = { "+story.heard+" }' ;; esac")
		goes := exec.CommandContext(t.Context(), "sh", "-c", "cat >/dev/null; "+story.does)
		answer, err := door().Send(t.Context(), &Errand{}, goes)
		switch {
		case story.fails && (err == nil || errors.Is(err, ErrNobody)),
			!story.fails && !errors.Is(err, story.want),
			story.gave != "" && (answer == nil || string(answer.Gave) != story.gave),
			err != nil && answer != nil:
			t.Errorf("after %s, heard %q: %+v, %v", story.does, story.heard, answer, err)
		default:
		}
		words := said()
		if !strings.HasPrefix(words, "ip link add name in netns ") ||
			!strings.HasSuffix(words, " type wireguard\n"+opens+shuts) {
			t.Errorf("after %s the system is told\n%s", story.does, words)
		}
	}
}

// TestAStopShutsTheDoor is the keys Ctrl and C as it looks.
//
//nolint:paralleltest // It sets PATH.
func TestAStopShutsTheDoor(t *testing.T) {
	said := stand(t, "")
	ctx, stop := context.WithTimeout(t.Context(), 300*time.Millisecond)
	defer stop()

	if _, err := door().Send(ctx, &Errand{}, exec.CommandContext(ctx, "sleep", "9")); err == nil {
		t.Fatal("a stopped errand ends well")
	}
	if words := said(); !strings.HasSuffix(words, opens+
		"nft destroy element inet nixos-fw doors { 9 }\n") {
		t.Fatalf("the system is told\n%s", words)
	}
}

// TestWaitsForASecondThatAnswers is a guest that is heard at once.
//
//nolint:paralleltest // It sets PATH.
func TestWaitsForASecondThatAnswers(t *testing.T) {
	stand(t, "case \"$3\" in dump) printf '"+entersAs+"\\t(none)\\t[fe80::1%%eth0]:51820\\t"+
		"fd6d::1/128\\t1798748558\\t1\\t1\\toff\\n' ;; esac")
	begun := time.Now()
	found, err := wire().search(t.Context(),
		&Errand{Each: time.Second, Links: []Link{{Index: "2"}}}, []string{entersAs})
	if took := time.Since(begun); err != nil || found != entersAs || took < 500*time.Millisecond {
		t.Fatalf("it finds %q in %v: %v", found, took, err)
	}
}

// TestTheErrandHasANetworkOfItsOwn is one that ends with this program, whatever ends it.
func TestTheErrandHasANetworkOfItsOwn(t *testing.T) {
	t.Parallel()

	want := syscall.SysProcAttr{Cloneflags: 0x40000000, Pdeathsig: 9}
	if have := Private(); !reflect.DeepEqual(*have, want) {
		t.Fatalf("it runs with %+v", have)
	}
}

// TestNothingOpensWithoutItsNetwork is a kernel that refuses the interface: the program
// that waits for it ends, and the port stays shut.
//
//nolint:paralleltest // It sets PATH.
func TestNothingOpensWithoutItsNetwork(t *testing.T) {
	said := stand(t, "case \"$1\" in link) echo refused >&2; exit 1 ;; esac")
	goes := exec.CommandContext(t.Context(), "sh", "-c", "read -r line || exit 7")
	if answer, err := door().Send(t.Context(), &Errand{}, goes); err == nil ||
		!strings.Contains(err.Error(), "refused") {
		t.Fatalf("it goes on: %+v, %v", answer, err)
	}
	if strings.Contains(said(), "add element") {
		t.Fatalf("the port opens:\n%s", said())
	}
}

// TestTheErrandCallsTheGuestOnEachNetwork is what the kernel is told by the program behind the
// door, when nobody answers.
//
//nolint:paralleltest // It sets PATH.
func TestTheErrandCallsTheGuestOnEachNetwork(t *testing.T) {
	said := stand(t, "case \"$3\" in public-key) echo "+bed+" ;; esac")
	one := wire()
	asked, err := json.Marshal(&Errand{
		Door:    *door(),
		Each:    60 * time.Millisecond,
		Key:     "/key",
		Links:   []Link{{Index: "2"}, {Index: "5"}},
		Publics: []string{lap},
		Wire:    *one,
	})
	if err != nil {
		t.Fatal(err)
	}
	var answers bytes.Buffer
	if err = Seek(t.Context(), bytes.NewReader(asked), &answers); err != nil ||
		answers.String() != `{"from":"","why":"nobody","gave":null}`+"\n" {
		t.Fatalf("it answers %s: %v", answers.String(), err)
	}
	guest := one.Address(entersAs).String() + "/128"
	words := said()
	begins := "wg set in listen-port 9 private-key /key\nwg show in public-key\n" +
		"ip address add fd6d:6f6e:6164:0:9563:d123:7fba:f0bb/128 dev in\n" +
		"ip link set dev in up\nip route add " + guest + " dev in\n"
	if !strings.HasPrefix(words, begins) || !strings.HasSuffix(words, "\nip link delete dev in\n") {
		t.Fatalf("the kernel is told\n%s", words)
	}
	for _, link := range []string{"2", "5"} {
		calls := "wg set in peer " + entersAs + " remove peer " + entersAs + " allowed-ips " +
			guest +
			" endpoint [ff02::1%" + link + "]:51820 persistent-keepalive 25\n"
		if count := strings.Count(words, calls); count != 5 {
			t.Errorf("on link %s it calls %d times:\n%s", link, count, words)
		}
	}
}

// TestTheTwoTalk is each thing that a new device may give, and what it hears.
func TestTheTwoTalk(t *testing.T) {
	t.Parallel()

	full := strings.Repeat("x", 8<<10)
	for _, talk := range []struct {
		want               error
		gives, wants, says string
		isIn               bool
	}{
		{nil, "lap", "", "", false},
		{nil, "lap", "lap", "in", true},
		{ErrOther, "sofa", "lap", "in", false},
		{ErrOther, "lapx", "lap", "in", false},
		{nil, "lap", "lap", "into", false},
		{nil, full, "", "", false},
		{ErrMuch, full + "x", "", "", false},
	} {
		listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp6", "[::1]:0")
		if err != nil {
			t.Fatal(err)
		}
		heard := make(chan bool, 1)
		go func() {
			guest, acceptErr := listener.Accept()
			tcp, isTCP := guest.(*net.TCPConn)
			if acceptErr != nil || !isTCP {
				heard <- false

				return
			}
			//nolint:errcheck // The test reads what it returns alone.
			isIn, _ := Greet(tcp, []byte(talk.gives), "in")
			heard <- isIn && tcp.Close() == nil
		}()
		port := netip.MustParseAddrPort(listener.Addr().String()).Port()
		errand := &Errand{Says: talk.says, Wants: []byte(talk.wants), Wire: Wire{Port: int(port)}}
		gave, err := errand.talk(t.Context(), netip.IPv6Loopback())
		if !errors.Is(err, talk.want) || err == nil && string(gave) != talk.gives {
			t.Errorf("of %.9s it takes %.9s: %v", talk.gives, gave, err)
		}
		if isIn := <-heard; isIn != talk.isIn {
			t.Errorf("told %q, after %.9s the new device is in: %v", talk.says, talk.gives, isIn)
		}
		if err = listener.Close(); err != nil && !errors.Is(err, io.EOF) {
			t.Error(err)
		}
	}
}

func door() *Door {
	return &Door{
		Heard: "guests", Interface: "in", Open: "doors", Port: 9, Table: "inet nixos-fw",
	}
}
