// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // As in wire.go.
package tunnel

import (
	"bytes"
	"context"
	"crypto/ecdh"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"strconv"
	"time"
)

const (
	guest  = "monad-folder guest of "
	most   = 8 << 10
	others = 500 * time.Millisecond
	talk   = 15 * time.Second
	whole  = 128
)

// Guest is the private key that a new device has for those that know the public key of one
// that is in, and its public half. It hides nothing from them: the owner compares who enters.
func Guest(public string) (private, own string, err error) {
	sum := sha256.Sum256([]byte(guest + public))
	key, err := ecdh.X25519().NewPrivateKey(sum[:])
	if err != nil {
		return "", "", err
	}

	return base64.StdEncoding.EncodeToString(sum[:]),
		base64.StdEncoding.EncodeToString(key.PublicKey().Bytes()), nil
}

// Greet gives who has just connected what this device says of itself, and says whether they
// answer with the word: only one that is in reaches it.
func Greet(guest *net.TCPConn, gives []byte, word string) (bool, error) {
	err := guest.SetDeadline(time.Now().Add(talk))
	if err == nil {
		_, err = guest.Write(gives)
	}
	if err == nil {
		err = guest.CloseWrite()
	}
	if err != nil {
		return false, err
	}
	said, err := io.ReadAll(io.LimitReader(guest, int64(len(word)+1)))

	return string(said) == word, err
}

// Seek does the errand that it reads, in the network of this program alone, and writes the
// answer. What the new device gives is only counted here. The interface goes before the end:
// the kernel takes away the network of a program later, and the port with it.
func Seek(ctx context.Context, asked io.Reader, answers io.Writer) (err error) {
	errand := &Errand{}
	if err = json.NewDecoder(asked).Decode(errand); err != nil {
		return fmt.Errorf("the errand does not read: %w", err)
	}
	guests := make([]string, 0, len(errand.Publics))
	for _, public := range errand.Publics {
		_, one, guestErr := Guest(public)
		if guestErr != nil {
			return guestErr
		}
		guests = append(guests, one)
	}
	here := errand.Wire
	here.Interface, here.Port = errand.Door.Interface, errand.Door.Port
	defer func() {
		err = errors.Join(err, say(context.WithoutCancel(ctx),
			[]string{"ip", card, deletes, behind, here.Interface}))
	}()
	if failed := here.stand(ctx, errand.Key, guests); failed != nil {
		return failed
	}
	here.Port = errand.Wire.Port
	found, err := here.search(ctx, errand, guests)
	if err != nil {
		return refuse(err, answers)
	}
	gave, err := errand.talk(ctx, here.Address(found))
	if err != nil {
		return refuse(errors.Join(err, ErrMute), answers)
	}
	known, err := here.peers(ctx)
	if err != nil {
		return err
	}

	return json.NewEncoder(answers).Encode(&Answer{From: known[found].at, Gave: gave})
}

// talk takes what the new device gives, and says that it is in when it is what was wanted.
func (errand *Errand) talk(ctx context.Context, address netip.Addr) (gave []byte, err error) {
	dialer := &net.Dialer{Timeout: talk}
	guest, err := dialer.DialContext(ctx, "tcp6",
		net.JoinHostPort(address.String(), strconv.Itoa(errand.Wire.Port)))
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, guest.Close()) }()

	if late := guest.SetDeadline(time.Now().Add(talk)); late != nil {
		return nil, late
	}
	gave, err = io.ReadAll(io.LimitReader(guest, most+1))
	switch {
	case err != nil:
		return nil, err
	case len(gave) > most:
		return nil, ErrMuch
	case errand.Says == "":
		return gave, nil
	case !bytes.Equal(gave, errand.Wants):
		return nil, ErrOther
	}
	_, err = io.WriteString(guest, errand.Says)

	return gave, err
}

// search calls the guests on each link, as often as a device does when it comes, and is the
// one that answers, once another had the time to answer too.
func (wire *Wire) search(ctx context.Context, errand *Errand, guests []string) (string, error) {
	for range Looks {
		for _, link := range errand.Links {
			if err := wire.rings(ctx, link, guests); err != nil {
				return "", err
			}
			found, err := wire.answers(ctx, guests, errand.Each)
			if err != nil || found != "" {
				return found, errors.Join(err, wait(ctx, others))
			}
		}
	}

	return "", ErrNobody
}

// rings calls each guest on a link.
func (wire *Wire) rings(ctx context.Context, link Link, guests []string) error {
	for _, one := range guests {
		err := wire.set(ctx, one, remove, who, one, allowed, wire.only(one), endpoint,
			fmt.Sprintf(everyone, link.Index, wire.Port), keepalive, "25")
		if err != nil {
			return err
		}
	}

	return nil
}

// answers is the first guest that the kernel hears in that time.
func (wire *Wire) answers(
	ctx context.Context,
	guests []string,
	each time.Duration,
) (string, error) {
	for end := time.Now().Add(each); time.Now().Before(end); {
		if err := wait(ctx, blink); err != nil {
			return "", err
		}
		known, err := wire.peers(ctx)
		if err != nil {
			return "", err
		}
		for _, one := range guests {
			if !known[one].heard.IsZero() {
				return one, nil
			}
		}
	}

	return "", nil
}

func (wire *Wire) only(public string) string {
	return netip.PrefixFrom(wire.Address(public), whole).String()
}

// stand gives the interface its key and its address, and the way to each guest.
func (wire *Wire) stand(ctx context.Context, file string, guests []string) error {
	err := say(ctx, []string{
		"wg", sets, wire.Interface, listenPort, strconv.Itoa(wire.Port), privateKey, file,
	})
	if err != nil {
		return err
	}
	own, err := run("wg").Text(ctx, shows, wire.Interface, publicKey)
	if err != nil {
		return err
	}
	does := [][]string{
		{"ip", addresses, adds, wire.only(own), behind, wire.Interface},
		{"ip", card, sets, behind, wire.Interface, "up"},
	}
	for _, one := range guests {
		does = append(does, []string{"ip", "route", adds, wire.only(one), behind, wire.Interface})
	}

	return say(ctx, does...)
}

// refuse is an answer that says why there is no device, or the error of what failed.
func refuse(why error, answers io.Writer) error {
	for _, word := range []string{wordMuch, wordNobody, wordOther, wordMute} {
		if errors.Is(why, whyNot(word)) {
			return json.NewEncoder(answers).Encode(&Answer{Why: word})
		}
	}

	return why
}

func wait(ctx context.Context, long time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(long):
		return nil
	}
}
