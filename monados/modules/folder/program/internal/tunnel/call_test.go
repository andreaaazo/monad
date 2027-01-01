// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:gocognit,goconst,maintidx,paralleltest,testpackage,wrapcheck // Fixtures; tell is parallel.
package tunnel

import (
	"context"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

const (
	bed = "YmVkIGJlZCBiZWQgYmVkIGJlZCBiZWQgYmVkIGJlZCA="
	lap = "bGFwIGxhcCBsYXAgbGFwIGxhcCBsYXAgbGFwIGxhcCA="
)

// TestWhereNobodyAnswersItSendsFivePacketsThenNone is a network with no other device.
func TestWhereNobodyAnswersItSendsFivePacketsThenNone(t *testing.T) {
	tell(t, func(story *story) {
		begun := time.Now()
		story.sends(story.call([]string{lap}, cable()), five()...)
		if took := time.Since(begun); took > 25*time.Second {
			story.Fatalf("it looked for %v", took)
		}
		time.Sleep(time.Hour)
		story.sends(story.stand.sent, five()...)
		story.sends(story.call([]string{lap}, cable()))
		called := Remember(story.file)
		if called.Unasked([]Link{cable()}, []string{lap}) || len(called.Here) > 0 {
			story.Fatalf("it would look again, or believes that it found %v", called.Here)
		}
		if _, there := story.stand.known[lap]; !there || len(story.stand.drops) > 0 {
			story.Fatal("the kernel forgets which packets of lap are old")
		}
	})
}

// TestEachNetworkIsLookedAt is a cable and a Wi-Fi with no other device.
func TestEachNetworkIsLookedAt(t *testing.T) {
	tell(t, func(story *story) {
		story.sends(story.call([]string{lap}, cable(), air()),
			slices.Repeat([]string{"eth0", "wlan0"}, 5)...)
	})
}

// TestALinkThatComesUpAgainIsAnotherNetwork is a laptop that goes from house to house.
func TestALinkThatComesUpAgainIsAnotherNetwork(t *testing.T) {
	tell(t, func(story *story) {
		story.call([]string{lap}, cable())
		again := Link{Name: "eth0", Ups: "2"}
		if !Remember(story.file).Unasked([]Link{again}, []string{lap}) {
			story.Fatal("it asks for no look")
		}
		story.sends(story.call([]string{lap}, again), five()...)
	})
}

// TestANewDeviceIsLookedForAtOnce is one let in while the network stays.
func TestANewDeviceIsLookedForAtOnce(t *testing.T) {
	tell(t, func(story *story) {
		story.call([]string{lap}, cable())
		if !Remember(story.file).Unasked([]Link{cable()}, []string{lap, bed}) {
			story.Fatal("it asks for no look")
		}
		story.stand.where[bed] = "eth0"
		story.sends(story.call([]string{lap, bed}, cable()), "eth0")
	})
}

// TestOnePacketFindsWhoIsThere is a device on the Wi-Fi, and a cable with nobody.
func TestOnePacketFindsWhoIsThere(t *testing.T) {
	tell(t, func(story *story) {
		story.stand.where[lap] = "wlan0"
		story.sends(story.call([]string{lap}, cable(), air()), "eth0", "wlan0")
		if one := story.stand.known[lap]; one.link != "wlan0" {
			story.Fatal("it lost the address that answered")
		}
		if here := Remember(story.file).Here; !slices.Equal(here, []string{lap}) {
			story.Fatalf("it says that %v are here", here)
		}
	})
}

// TestAnAnswerBesideTheNextAddressIsHeard is a device whose answer the kernel has once it was read,
// before the next address: to a packet on another link, to the one after, and to the last.
func TestAnAnswerBesideTheNextAddressIsHeard(t *testing.T) {
	t.Parallel()

	for from, test := range map[string]struct {
		sent  []string
		links []Link
	}{
		"eth0 first":   {[]string{"eth0"}, []Link{cable(), air()}},
		"wlan0 then":   {[]string{"eth0", "wlan0"}, []Link{cable(), air()}},
		"eth0 at last": {five(), []Link{cable()}},
	} {
		t.Run(from, func(t *testing.T) {
			tell(t, func(story *story) {
				story.stand.after = len(test.sent)
				story.stand.late, _, _ = strings.Cut(from, " ")
				link, begun := story.stand.late, time.Now()
				story.sends(story.call([]string{lap}, test.links...), test.sent...)
				story.finds(link)
				if took, most := time.Since(begun), 6*time.Second*time.Duration(len(test.sent)); took >= most {
					story.Fatalf("it heard the answer, and looked on for %v", took)
				}
			})
		})
	}
}

// TestWhoCallsAsTheSearchBeginsIsHeard is a device that finds this one before the first packet.
func TestWhoCallsAsTheSearchBeginsIsHeard(t *testing.T) {
	tell(t, func(story *story) {
		begun := time.Now()
		story.stand.early = lap
		story.sends(story.call([]string{lap}, cable()))
		if took := time.Since(begun); took > time.Second {
			story.Fatalf("it was called, and looked for %v", took)
		}
		story.finds("eth0")
	})
}

// TestWhoLostItsAddressIsLookedForLater is a device that was heard a minute ago, and that no packet
// reaches: the kernel sends no greeting while it holds the session.
func TestWhoLostItsAddressIsLookedForLater(t *testing.T) {
	tell(t, func(story *story) {
		story.stand.known[lap] = peer{heard: time.Now().Add(-time.Minute)}
		story.sends(story.call([]string{lap}, cable()))
		if here := Remember(story.file).Here; len(here) > 0 {
			story.Fatalf("it says that %v are here", here)
		}
		if Remember(story.file).Unasked([]Link{cable()}, []string{lap}) {
			story.Fatal("it asks for a look at once")
		}
		time.Sleep(alive)
		if !Remember(story.file).Unasked([]Link{cable()}, []string{lap}) {
			story.Fatal("it asks for no look once the session is over")
		}
		story.sends(story.call([]string{lap}, cable()), five()...)
	})
}

// TestWhoWentAwayIsLookedForOnceMore is a device that is off, then one that comes back.
func TestWhoWentAwayIsLookedForOnceMore(t *testing.T) {
	tell(t, func(story *story) {
		story.stand.where[lap] = "eth0"
		story.call([]string{lap}, cable(), air())
		delete(story.stand.where, lap)
		time.Sleep(time.Hour)
		story.sends(story.call([]string{lap}, cable(), air()), "eth0", "eth0")
		time.Sleep(time.Hour)
		story.sends(story.call([]string{lap}, cable(), air()))
		story.stand.calls(lap, "wlan0")
		time.Sleep(time.Hour)
		story.sends(story.call([]string{lap}, cable(), air()), "wlan0", "wlan0")
	})
}

// TestWhoCalledIsLookedForThere is a device that came after the search.
func TestWhoCalledIsLookedForThere(t *testing.T) {
	tell(t, func(story *story) {
		story.call([]string{lap}, cable())
		story.stand.calls(lap, "eth0")
		time.Sleep(time.Hour)
		story.stand.where[lap] = "eth0"
		story.sends(story.call([]string{lap}, cable()), "eth0")
	})
}

// TestWhoTalksIsNotCut is a device that is taking files as a new link comes up.
func TestWhoTalksIsNotCut(t *testing.T) {
	tell(t, func(story *story) {
		story.stand.calls(lap, "eth0")
		time.Sleep(2 * time.Minute)
		story.sends(story.call([]string{lap}, cable()))
		if story.stand.known[lap].link != "eth0" {
			story.Fatal("it cut a session")
		}
		called := Remember(story.file)
		if called.Unasked([]Link{cable()}, []string{lap}) ||
			!slices.Equal(called.Here, []string{lap}) {
			story.Fatalf("it asks for a look at once, or finds %v here", called.Here)
		}
	})
}

// TestWhoWasFoundIsNotCutByTheNextCall is a device that is taking files, found by the call
// before, as another one is looked for.
func TestWhoWasFoundIsNotCutByTheNextCall(t *testing.T) {
	tell(t, func(story *story) {
		story.stand.where[lap] = "eth0"
		story.call([]string{lap}, cable())
		time.Sleep(time.Minute)
		story.sends(story.call([]string{lap, bed}, cable()), five()...)
		if story.stand.known[lap].link != "eth0" {
			story.Fatal("it cut a session")
		}
		if here := Remember(story.file).Here; !slices.Equal(here, []string{lap}) {
			story.Fatalf("it says that %v are here", here)
		}
	})
}

// TestWhoTalksIsLookedForOnceItIsSilent is a card put in while a device talks: each visit
// may renew the session, and none may ask for the next for ever.
func TestWhoTalksIsLookedForOnceItIsSilent(t *testing.T) {
	tell(t, func(story *story) {
		both := []Link{cable(), air()}
		story.stand.where[lap] = "wlan0"
		story.call([]string{lap}, air())
		calls := 0
		for range 60 {
			if Remember(story.file).Unasked(both, []string{lap}) {
				calls++
				story.call([]string{lap}, both...)
				if time.Since(story.stand.known[lap].heard) > 2*time.Minute {
					story.stand.calls(lap, "wlan0")
				}
			}
			time.Sleep(time.Minute)
		}
		if calls < 2 || calls > 4 {
			story.Fatalf("in an hour it calls %d times", calls)
		}
	})
}

// TestWhoCallsDuringTheSearchIsFoundThere is a device that looks for this one meanwhile.
func TestWhoCallsDuringTheSearchIsFoundThere(t *testing.T) {
	tell(t, func(story *story) {
		time.AfterFunc(2502*time.Millisecond, func() { story.stand.calls(lap, "wlan0") })
		story.sends(story.call([]string{lap}, cable(), air()), "eth0")
		if story.stand.known[lap].link != "wlan0" {
			story.Fatal("it cut who called")
		}
		time.Sleep(time.Hour)
		story.sends(story.call([]string{lap}, cable(), air()), "wlan0", "wlan0")
	})
}

// TestALookIsNotPutOffForEver is a clock that went back after a call.
func TestALookIsNotPutOffForEver(t *testing.T) {
	tell(t, func(story *story) {
		called := &Called{Links: map[string]*Asked{"eth0": {
			Later: map[string]time.Time{lap: time.Now().Add(time.Hour)}, Ups: "1",
		}}}
		if !called.Unasked([]Link{cable()}, []string{lap}) {
			story.Fatal("it waits for a time that is far")
		}
	})
}

// TestAnAnswerIsNoLook is a device that begins to talk as the search of it ends.
func TestAnAnswerIsNoLook(t *testing.T) {
	tell(t, func(story *story) {
		time.AfterFunc(21307*time.Millisecond, func() { story.stand.answers(lap) })
		story.sends(story.call([]string{lap}, cable()), five()...)
	})
}

// TestWhoWasHeardInTheFutureIsLookedFor is a clock that went back.
func TestWhoWasHeardInTheFutureIsLookedFor(t *testing.T) {
	tell(t, func(story *story) {
		story.stand.known[lap] = peer{heard: time.Now().Add(time.Hour), link: "eth0"}
		story.stand.where[lap] = "eth0"
		story.sends(story.call([]string{lap}, cable()), "eth0")
	})
}

// TestWhoLeftTheFolderIsHeardNoMore is a device that was put out.
func TestWhoLeftTheFolderIsHeardNoMore(t *testing.T) {
	tell(t, func(story *story) {
		story.stand.calls(bed, "eth0")
		story.call([]string{lap}, cable())
		if _, there := story.stand.known[bed]; there {
			story.Fatal("a device that was put out is still heard")
		}
	})
}

// TestACallThatIsStoppedSendsNothingMore is a machine that turns off meanwhile, and one
// whose kernel says no: neither leaves somebody to visit.
func TestACallThatIsStoppedSendsNothingMore(t *testing.T) {
	tell(t, func(story *story) {
		story.stand.where[bed] = "eth0"
		story.call([]string{bed}, cable())
		ctx, stop := context.WithCancel(story.Context())
		time.AfterFunc(1503*time.Millisecond, stop)
		err := Call(ctx, story.stand, []Link{air()}, []string{bed, lap}, story.file)
		if err == nil {
			story.Fatal("it says nothing")
		}
		time.Sleep(time.Hour)
		story.sends(story.stand.sent, "eth0", "wlan0")
		if here := Remember(story.file).Here; len(here) > 0 {
			story.Fatalf("after a stop %v are here", here)
		}
	})
}

// TestRefusesWhatIsNoKey is each word that wg would take for something else.
func TestRefusesWhatIsNoKey(t *testing.T) {
	tell(t, func(story *story) {
		for _, public := range []string{
			"", "remove", lap[:42] + "B=", lap + "\n", strings.ToLower(lap[:43]),
		} {
			err := Call(story.Context(), story.stand, nil, []string{public}, story.file)
			if err == nil {
				story.Fatalf("it takes %q", public)
			}
		}
	})
}

// kernel stands for WireGuard: who is where, the address of each, and each packet that
// leaves, repeated as it does.
type kernel struct {
	known map[string]peer
	where map[string]string
	faces map[string]string
	early string
	late  string
	after int
	sent  []string
	drops []string
	lock  sync.Mutex
}

func (stand *kernel) add(ctx context.Context, public string) error {
	stand.lock.Lock()
	defer stand.lock.Unlock()

	stand.known[public] = peer{}
	if public == stand.early {
		stand.known[public] = peer{heard: time.Now(), link: "eth0"}
	}

	return ctx.Err()
}

// answers is the packet that ends the handshake of another device.
func (stand *kernel) answers(public string) {
	stand.lock.Lock()
	defer stand.lock.Unlock()

	const packet = 92

	one := stand.known[public]
	one.sent += packet
	stand.known[public] = one
}

// calls is another device that finds this one.
func (stand *kernel) calls(public, link string) {
	stand.lock.Lock()
	defer stand.lock.Unlock()

	stand.known[public] = peer{heard: time.Now(), link: link, sent: stand.known[public].sent}
}

func (stand *kernel) drop(ctx context.Context, public string) error {
	stand.lock.Lock()
	defer stand.lock.Unlock()

	delete(stand.known, public)
	stand.drops = append(stand.drops, public)

	return ctx.Err()
}

func (stand *kernel) knock(ctx context.Context, public string) error {
	stand.sends(public, 1)

	return ctx.Err()
}

func (stand *kernel) peers(ctx context.Context) (map[string]peer, error) {
	stand.lock.Lock()
	defer stand.lock.Unlock()

	return maps.Clone(stand.known), ctx.Err()
}

// sends is one packet, and the next ones until an answer comes.
func (stand *kernel) sends(public string, attempt int) {
	stand.lock.Lock()
	defer stand.lock.Unlock()

	const attempts, packet = 18, 148

	one, link := stand.known[public], stand.faces[public]
	age := time.Since(one.heard)
	if age >= 0 && age < alive || attempt > attempts {
		return
	}
	one.sent += packet
	stand.known[public] = one
	if link != "" {
		stand.sent = append(stand.sent, link)
	}
	if link != "" && stand.where[public] == link {
		time.AfterFunc(time.Millisecond, func() { stand.calls(public, link) })
	}
	time.AfterFunc(5203*time.Millisecond, func() { stand.sends(public, attempt+1) })
}

func (stand *kernel) turn(ctx context.Context, public, link string) error {
	stand.lock.Lock()
	defer stand.lock.Unlock()

	if ctx.Err() == nil {
		one := stand.known[public]
		if stand.late != "" && len(stand.sent) == stand.after {
			stand.late, one.heard = "", time.Now()
		}
		one.link = ""
		stand.faces[public], stand.known[public] = link, one
	}

	return ctx.Err()
}

// story is a machine whose links come and go.
type story struct {
	*testing.T

	stand *kernel
	file  string
}

// finds wants a device to be here, with the address of that link.
func (story *story) finds(link string) {
	story.Helper()

	if one := story.stand.known[lap].link + story.stand.faces[lap]; !strings.HasPrefix(one, link) {
		story.Fatalf("it answered by %s, and the next packet goes by %q", link, one)
	}
	if here := Remember(story.file).Here; !slices.Equal(here, []string{lap}) {
		story.Fatalf("it says that %v are here", here)
	}
}

func (story *story) call(publics []string, links ...Link) []string {
	story.Helper()

	story.stand.sent = nil
	if err := Call(story.Context(), story.stand, links, publics, story.file); err != nil {
		story.Fatal(err)
	}

	return story.stand.sent
}

func (story *story) sends(sent []string, want ...string) {
	story.Helper()

	if !slices.Equal(sent, want) {
		story.Fatalf("it sent %v, and not %v", sent, want)
	}
}

func air() Link { return Link{Name: "wlan0", Ups: "1", air: true} }

func cable() Link { return Link{Name: "eth0", Ups: "1"} }

func five() []string { return slices.Repeat([]string{"eth0"}, 5) }

func tell(t *testing.T, does func(*story)) {
	t.Helper()
	t.Parallel()

	file := filepath.Join(t.TempDir(), "called.json")
	synctest.Test(t, func(t *testing.T) {
		does(&story{T: t, file: file, stand: &kernel{
			faces: make(map[string]string), known: make(map[string]peer),
			where: make(map[string]string),
		}})
	})
}
