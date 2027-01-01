// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // As in restore.go.
package restore

import (
	"archive/tar"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/rights"
)

const (
	after   = "%s\n%w"
	bundle  = "# v3 git bundle\n"
	largest = 256 << 20
	longest = 2 * time.Minute
	// Who restores has no key of their own: none at all would pass for an unsigned change.
	nobody = "nobody"
)

var (
	errAlone = errors.New("it holds no history, by which to see who made it")
	errWho   = errors.New("no device that this stick knows signed it")
)

// copied is a copy on the stick, with the last change of its history, and who made it.
type copied struct {
	name   string
	change string
	day    string
	// The key of who made it, its name, and who let it in.
	signs, by, came string
	// The keys of the devices that it holds in.
	keys []string
	// Left says that a device left it on a server.
	left bool
}

// newest is the copy whose history holds the ones of all the others that count.
func (taking *taking) newest(ctx context.Context, found *found) (*copied, error) {
	ones := taking.judged(ctx, taking.opened(ctx, found), found.chosen)
	if len(ones) == 0 {
		return nil, fmt.Errorf(after, strings.Join(taking.said, "\n"), ErrStranger)
	}
	stick := ones
	if found.chosen == "" {
		more, err := taking.more(ctx, ones)
		if err != nil {
			return nil, err
		}
		ones = more
	}
	newest, err := taking.picked(ctx, ones)
	if err == nil && newest.left {
		newest, err = taking.trusted(ctx, stick, newest)
	}
	if err == nil {
		err = taking.leftOut(ctx, newest, ones)
	}
	if found.chosen != "" {
		taking.next = append(taking.next, offline)
	}

	return newest, err
}

// picked is the copy whose history holds all the others, among those of the device that the
// owner named, if they did.
func (taking *taking) picked(ctx context.Context, ones []*copied) (*copied, error) {
	ones = taking.changedBy(slices.Clone(ones))
	if len(ones) == 0 {
		return nil, fmt.Errorf(after, strings.Join(taking.said, "\n"), ErrOf)
	}
	newest, last, err := taking.latest(ctx, ones)
	if err == nil && !last {
		err = taking.apart(ones)
	}

	return newest, err
}

// apart says all that the owner has to choose by: who made each copy, and whether another one
// holds that device out.
func (taking *taking) apart(ones []*copied) error {
	for _, one := range ones {
		said := []string{one.name + ": " + one.by + one.came + " changed it on " + one.day}
		for _, other := range ones {
			if !slices.Contains(one.keys, other.signs) {
				said = append(said, "and "+other.by+" is not in it")
			}
		}
		taking.said = append(taking.said, strings.Join(said, ", ")+".")
	}

	return fmt.Errorf(after, strings.Join(taking.said, "\n"), ErrApart)
}

// begun is the last change that a copy has in common with the one at which the list of the
// stick was written, or none: all that came before it, the owner held then. One that is not
// here follows nothing, itself neither.
func (taking *taking) begun(ctx context.Context, change string) (string, error) {
	has, err := taking.kept.Follows(ctx, taking.since, taking.since)
	if err != nil || !has {
		return "", err
	}

	return taking.kept.Base(ctx, change, taking.since)
}

// called is the name that the list has for a key, or the one that it came in by.
func (taking *taking) called(
	ctx context.Context,
	held *rights.Rights,
	key string,
) (string, error) {
	if name := taking.known[key]; name != "" {
		return name, nil
	}
	entry, err := held.Came(ctx, key)
	if err != nil {
		return "", err
	}

	return called(entry.Name), nil
}

// counts refuses a copy that no device of the stick signed, and says who did, and when.
func (taking *taking) counts(ctx context.Context, one *copied) error {
	ctx, end := context.WithTimeout(ctx, longest)
	defer end()

	err := taking.signer(ctx, one)
	if err != nil {
		return err
	}
	one.day, err = taking.kept.Day(ctx, one.change)

	return err
}

// judged is each copy that counts, or the one that the owner named, if it does.
func (taking *taking) judged(ctx context.Context, ones []*copied, chosen string) []*copied {
	return slices.DeleteFunc(ones, func(one *copied) bool {
		if chosen != "" && one.name != chosen {
			return true
		}
		err := taking.counts(ctx, one)
		if err != nil {
			taking.leaves(one.name, err)
		}

		return err != nil
	})
}

// last says whether the history of a copy holds the ones of all the others.
func (taking *taking) last(ctx context.Context, one *copied, others []*copied) (bool, error) {
	for _, other := range others {
		follows, err := taking.kept.Follows(ctx, one.change, other.change)
		if err != nil || !follows {
			return false, err
		}
	}

	return true, nil
}

// leaves says why a copy is not taken.
func (taking *taking) leaves(name string, why error) {
	taking.said = append(taking.said, "Not taken: "+name+": "+notice.Shown(why.Error())+".")
}

// names gives the signer of a copy its name, and says who let in one that the list lacks: by
// whose word, and who signed that when it was another.
func (taking *taking) names(ctx context.Context, held *rights.Rights, one *copied) (err error) {
	one.by, err = taking.called(ctx, held, one.signs)
	if err != nil || taking.known[one.signs] != "" {
		return err
	}
	entry, err := held.Came(ctx, one.signs)
	if err != nil {
		return err
	}
	host, err := taking.called(ctx, held, entry.Voice)
	if err != nil {
		return err
	}
	if entry.Signer == entry.Voice {
		one.came = ", which " + host + " let in,"

		return nil
	}
	teller, err := taking.called(ctx, held, entry.Signer)
	one.came = ", which " + host + " (as " + teller + " says) let in,"

	return err
}

// opened is each copy that opens. None is judged before all are here: one may hold the change
// of the list, by which another counts, also when the owner asked for that one alone.
func (taking *taking) opened(ctx context.Context, found *found) []*copied {
	ones := make([]*copied, 0, len(found.names))
	for number, name := range found.names {
		one, err := taking.unpack(ctx, filepath.Join(found.stick, name), strconv.Itoa(number))
		if err == nil {
			ones = append(ones, one)
		} else if found.chosen == "" || name == found.chosen {
			taking.leaves(name, err)
		}
	}

	return ones
}

// signer finds who signed a copy, by the devices that the stick knows: whom the last change
// of theirs that counts holds in may have gone on, and so to the end.
func (taking *taking) signer(ctx context.Context, one *copied) error {
	first, unread := taking.begun(ctx, one.change)
	if unread != nil {
		return unread
	}
	named, known := slices.Sorted(maps.Keys(taking.known)), 0
	for len(named) > known {
		held, err := rights.Read(ctx, taking.kept, &rights.Asked{
			First: first, Tip: one.change, Own: nobody, Named: named,
		})
		if err != nil {
			return err
		}
		pick, err := held.Pick(ctx)
		if err != nil {
			return err
		}
		if pick == one.change {
			one.keys, one.signs = held.Devices(pick), held.Signer(pick)

			return taking.names(ctx, held, one)
		}
		known = len(named)
		named = slices.Compact(slices.Sorted(slices.Values(append(named, held.Devices(pick)...))))
	}

	return errWho
}

// unpack opens a copy, and keeps the history that it holds.
func (taking *taking) unpack(ctx context.Context, file, number string) (*copied, error) {
	ctx, end := context.WithTimeout(ctx, longest)
	defer end()

	state, err := os.Stat(file)
	if err != nil {
		return nil, err
	}
	if state.Size() > largest {
		return nil, history.ErrLarge
	}
	held, err := taking.age.Output(ctx, taking.identity, decrypt, "--identity", "-", "--", file)
	if err != nil {
		return nil, err
	}
	packs, err := inside(held)
	if err != nil {
		return nil, err
	}
	draft := filepath.Join(taking.drafts, number)
	if err = os.WriteFile(draft, packs, ours); err != nil {
		return nil, fmt.Errorf("the history of a copy: %w", err)
	}
	change, err := taking.kept.Copied(ctx, number, draft, largest)

	return &copied{change: change, name: filepath.Base(file)}, err
}

// inside is the history that an archive holds, or none.
func inside(held []byte) ([]byte, error) {
	archive := tar.NewReader(bytes.NewReader(held))
	for {
		entry, err := archive.Next()
		if errors.Is(err, io.EOF) {
			return nil, errAlone
		}
		if err != nil {
			return nil, fmt.Errorf("it does not read: %w", err)
		}
		if path.Clean(entry.Name) == packed {
			return whole(archive, entry.Size)
		}
	}
}

// whole is a bundle of Git, and nothing else that Git would open by its name.
func whole(archive io.Reader, size int64) ([]byte, error) {
	if size > largest {
		return nil, history.ErrLarge
	}
	packs, err := io.ReadAll(archive)
	if err == nil && !bytes.HasPrefix(packs, []byte(bundle)) {
		err = errAlone
	}

	return packs, err
}
