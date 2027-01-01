// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package rights says which changes count, by what the history holds, and by that alone: two
// devices that know the same changes say the same.
//
// A change counts when its device is in: the first state names it, or a change that counts
// lets it in. Once a change that counts puts a device out, what that device signed counts
// only if who put it out had seen it, so a guest that it let in unseen is not in either. A
// put-out by a device that is itself out, unseen, is none. Two that put each other out are a
// question: only the owner knows which one is theirs.
//
//nolint:maintidx,wrapcheck // Each rule stays explicit, and the history names what it is about.
package rights

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
)

const (
	// It is how many changes one part of a set holds.
	bits = 64

	// Most is how many devices the folder may name: a person has a few.
	Most = 64

	// It is how many a change on its way may name, for the memory alone: the folder may have
	// left them behind since.
	wide = 16 * Most
)

// ErrMany is a change that names more devices than a person has.
var ErrMany = errors.New("it names more than 64 devices. Delete there those that are not yours")

// RivalError is two devices that put each other out: only the owner knows which is theirs.
type RivalError struct {
	// Ours and Theirs are their names: the first is in by our state, the second by the other.
	Ours, Theirs string
	// OursOut and TheirsOut are the changes by which each put the other out.
	OursOut, TheirsOut string
	// Circle is each of them, when they are more than two.
	Circle []string
}

// members is the key of each device that a state lets in, by its name.
type members map[string]string

// removal is a change by which a key is no longer in.
type removal struct {
	change string
	key    string
}

// guest is a key that a change let in, where none that it comes from had.
type guest struct {
	change string
	key    string
}

// set is some changes, a bit for each by its place in the order: a thief may write thousands,
// and each question about them costs a few bytes of one.
type set []uint64

// said is some changes that say who is in, each by its place among those: two changes that
// come after the same ones have the same.
type said struct{ words set }

// view is what a device knew when it made a change.
type view struct {
	said *said
	key  string
}

// verdict is what counts among some changes: the put-outs that hold, and those that only the
// owner can judge.
type verdict struct {
	counts set
	yields set
	holds  []removal
	open   []removal
}

// Asked is of whom the rights are asked.
type Asked struct {
	// Last is our last change, or none before the first meeting.
	Last string
	// Tip is the last change of another device.
	Tip string
	// First is the change by whose state we know whom we trusted at our beginning.
	First string
	// Own is our key.
	Own string
	// Named is each key that our folder names, while we have no change.
	Named []string
}

// Entry is how a device came in: its name then, whose word let it in, and who signed that.
type Entry struct {
	Name, Voice, Signer string
}

// Rights is what the history says of two changes and of all that they hold.
type Rights struct {
	*Asked

	kept     *history.History
	place    map[string]int
	parents  map[string][]string
	signed   map[string]string
	states   map[string]members
	enters   map[string][]string
	says     map[string]*said
	alike    map[string]*said
	verdicts map[string]*verdict
	quotes   history.Quotes
	order    []string
	removals []removal
	guests   []guest
	words    int
}

// Read is the rights by our last change and by the tip of another device.
func Read(ctx context.Context, kept *history.History, asked *Asked) (*Rights, error) {
	changes := []string{asked.Tip}
	if asked.Last != "" {
		changes = append(changes, asked.Last)
	}
	walk, err := kept.Walk(ctx, changes...)
	if err != nil {
		return nil, err
	}
	written, quotes, err := kept.Written(ctx, device.Folder, changes...)
	if err != nil {
		return nil, err
	}

	rights := &Rights{
		Asked:    asked,
		alike:    make(map[string]*said),
		enters:   make(map[string][]string),
		kept:     kept,
		order:    make([]string, 0, len(walk)),
		parents:  make(map[string][]string, len(walk)),
		place:    make(map[string]int, len(walk)),
		quotes:   quotes,
		says:     make(map[string]*said, len(walk)),
		signed:   make(map[string]string),
		states:   make(map[string]members, len(walk)),
		verdicts: make(map[string]*verdict),
	}
	keys, err := rights.keys(ctx, written)
	if err != nil {
		return nil, err
	}
	for at, line := range walk {
		rights.order = append(rights.order, line[0])
		rights.parents[line[0]], rights.place[line[0]] = line[1:], at
		rights.enter(line[0], written[line[0]], keys)
	}
	ours := rights.over(asked.Last)
	for at, change := range rights.order {
		if len(rights.states[change]) > wide && !ours.has(at) {
			return nil, ErrMany
		}
	}
	rights.guests = rights.first()

	return rights, nil
}

// Error is what the owner reads when nobody asks them.
func (rival *RivalError) Error() string {
	if len(rival.Circle) > 0 {
		return strings.Join(rival.Circle, ", ") + " put each other out, in a circle"
	}

	return rival.Ours + " and " + rival.Theirs + " put each other out"
}

// after is who is in once some files are written, by the key of each.
func (members members) after(wrote, keys map[string]string) members {
	state := make(map[string]string, len(members)+len(wrote))
	maps.Copy(state, members)
	for file, object := range wrote {
		state[device.Name(file)] = keys[object]
	}
	maps.DeleteFunc(state, func(name, key string) bool { return name == "" || key == "" })

	return state
}

func (members members) holds(key string) bool {
	for _, one := range members {
		if one == key {
			return true
		}
	}

	return false
}

func (members members) name(key string) string {
	for _, name := range slices.Sorted(maps.Keys(members)) {
		if members[name] == key {
			return name
		}
	}

	return ""
}

func (some set) add(at int) { some[at/bits] |= 1 << (at % bits) }

// both is what is in each of two sets.
func (some set) both(other set) set {
	both := make(set, len(some))
	for part := range min(len(some), len(other)) {
		both[part] = some[part] & other[part]
	}

	return both
}

// covers says whether a set has all that another one has.
func (some set) covers(other set) bool {
	for part, places := range other {
		if places != 0 && (part >= len(some) || places&^some[part] != 0) {
			return false
		}
	}

	return true
}

func (some set) has(at int) bool { return some[at/bits]&(1<<(at%bits)) != 0 }

// isNone says whether a set is empty.
func (some set) isNone() bool {
	return !slices.ContainsFunc(some, func(places uint64) bool { return places != 0 })
}

// with is what is in either of two sets.
func (some set) with(other set) set {
	both := make(set, max(len(some), len(other)))
	copy(both, some)
	for part, places := range other {
		both[part] |= places
	}

	return both
}

// without is what is in a set and not in the other.
func (some set) without(other set) set {
	left := slices.Clone(some)
	for part := range min(len(some), len(other)) {
		left[part] &^= other[part]
	}

	return left
}

// Came is how a device came in: what it wrote of itself later is not asked.
func (rights *Rights) Came(ctx context.Context, key string) (*Entry, error) {
	for _, change := range rights.enters[key] {
		err := rights.sign(ctx, []string{change})

		return &Entry{
			Name: rights.states[change].name(key), Signer: rights.signed[change],
			Voice: rights.voice(change),
		}, err
	}

	return &Entry{}, nil
}

// Cleared is a change without all that does not count once we know the pick, and with what its
// maker took out by a lie: what one still believes of who is in is no word of its own.
func (rights *Rights) Cleared(ctx context.Context, change, pick string) (string, error) {
	if len(rights.removals) == 0 {
		return change, nil
	}
	known, err := rights.judge(ctx, rights.Own, rights.Last, pick)
	if err != nil {
		return "", err
	}

	return rights.mended(ctx, change, rights.of(rights.over(change)), known,
		func(change string) bool {
			place := rights.place[change]

			return !known.counts.has(place) && !known.yields.has(place)
		})
}

// Devices is the key of each device that a change holds in.
func (rights *Rights) Devices(change string) []string {
	return slices.Collect(maps.Values(rights.states[change]))
}

// Fallen is our last change without all that would count if nobody were out, and does not once
// we know the pick. The pick may hold that too: it took it out there, in a change that does not
// come. A quote that yields to what it quotes has not fallen, or a put-out would come back.
// Nothing comes back in here: the pick may say that it is out, and that does not come either.
func (rights *Rights) Fallen(ctx context.Context, pick string) (string, error) {
	if len(rights.removals) == 0 {
		return rights.Last, nil
	}
	known, err := rights.judge(ctx, rights.Own, rights.Last, pick)
	if err != nil {
		return "", err
	}
	ours := rights.over(rights.Last)
	all := rights.counting(ours, rights.of(ours), nil)

	nothing := &verdict{counts: rights.none(), holds: known.holds}

	return rights.mended(ctx, rights.Last, rights.of(ours), nothing,
		func(change string) bool {
			place := rights.place[change]

			return all.counts.has(place) && !known.counts.has(place) && !known.yields.has(place)
		})
}

// HasQuoted says whether one of our changes quotes this one, whatever that is worth by now.
func (rights *Rights) HasQuoted(change string) bool {
	ours := rights.over(rights.Last)
	for quoting, quote := range rights.quotes {
		if quote.Change == change && rights.signed[quoting] == rights.Own &&
			ours.has(rights.place[quoting]) {
			return true
		}
	}

	return false
}

// In says whether a key is one of those that our last change lets in.
func (rights *Rights) In(key string) bool {
	return key != "" && rights.states[rights.Last].holds(key)
}

// Late says whether a change holds something that its maker believed and that does not count,
// by a put-out that it did not hear of yet: once it does, it takes that back by itself. It is
// a RivalError when it is the owner that both wait for.
func (rights *Rights) Late(ctx context.Context, pick string) (bool, error) {
	if len(rights.removals) == 0 {
		return false, nil
	}
	known, err := rights.judge(ctx, rights.Own, rights.Last, rights.Tip)
	if err != nil {
		return false, err
	}
	believed, err := rights.judge(ctx, rights.Own, pick)
	if err != nil {
		return false, err
	}
	if !slices.ContainsFunc(rights.newest(pick, rights.Last), func(change string) bool {
		return believed.counts.has(rights.place[change]) &&
			!known.counts.has(rights.place[change]) && !rights.gaveWay(change)
	}) {
		return false, nil
	}

	return true, rights.rivals(known, rights.newest(rights.Tip, rights.Last))
}

// Ours is our last change without what does not count once we know the pick, and with what a
// join of ours took out by the word of a device that is out itself.
func (rights *Rights) Ours(ctx context.Context, pick string) (string, error) {
	if len(rights.removals) == 0 {
		return rights.Last, nil
	}
	known, err := rights.judge(ctx, rights.Own, rights.Last, pick)
	if err != nil {
		return "", err
	}

	return rights.mended(ctx, rights.Last, rights.newest(rights.Last, pick), known,
		func(change string) bool { return !known.counts.has(rights.place[change]) })
}

// Outs is each key that is out, once we know some more changes.
func (rights *Rights) Outs(ctx context.Context, more ...string) ([]string, error) {
	known, err := rights.judge(ctx, rights.Own, append([]string{rights.Last}, more...)...)
	if err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(known.holds))
	for _, out := range known.holds {
		keys = append(keys, out.key)
	}

	return keys, nil
}

// Pick is the newest change of the tip that counts, or none when there is nothing to take. It
// is a RivalError when only the owner can say.
func (rights *Rights) Pick(ctx context.Context) (string, error) {
	news := rights.newest(rights.Tip, rights.Last)
	if err := rights.sign(ctx, news); err != nil || len(news) == 0 {
		return "", err
	}
	if len(rights.removals) == 0 {
		return rights.signedByOne(news), nil
	}
	known, err := rights.judge(ctx, rights.Own, rights.Last, rights.Tip)
	if err != nil {
		return "", err
	}
	first := slices.IndexFunc(news, func(change string) bool {
		return known.counts.has(rights.place[change])
	})
	if first >= 0 {
		return news[first], nil
	}

	return "", rights.rivals(known, news)
}

// Quoted is the newest quote of a device among ours that counts, whoever made it, and what it
// quotes, or none.
func (rights *Rights) Quoted(
	ctx context.Context,
	key string,
) (change string, quote history.Quote, err error) {
	known, err := rights.judge(ctx, rights.Own, rights.Last)
	if err != nil {
		return "", quote, err
	}
	for _, change = range slices.Backward(rights.of(known.counts)) {
		if quote = rights.quotes[change]; quote.Key == key {
			return change, quote, nil
		}
	}

	return "", history.Quote{}, nil
}

// Signer is the key that signed a change of the tip, once it was picked.
func (rights *Rights) Signer(change string) string { return rights.signed[change] }

// Strangers is each device of a folder that we come to, with who let it in, when nothing there
// counts: who let in the one that gave it was gone before we came, and nobody here knows that
// one. It is none for a device that our folder does not name, and once the owner has told.
func (rights *Rights) Strangers() []string {
	if rights.Last != "" || rights.First != "" ||
		!slices.Contains(rights.Named, rights.signed[rights.Tip]) {
		return nil
	}

	var strangers []string
	state := rights.states[rights.Tip]
	for _, name := range slices.Sorted(maps.Keys(state)) {
		if host := rights.host(state, state[name]); host != "" && state[name] != rights.Own {
			strangers = append(strangers, name+", by "+host)
		}
	}

	return strangers
}

// Theirs is the pick with what a join in it took out by such a word, and without each quote
// that gave way to what it quotes: what that says of who is in may be old by now. It is the
// pick itself when that makes no difference.
func (rights *Rights) Theirs(ctx context.Context, pick string) (string, error) {
	if len(rights.removals) == 0 {
		return pick, nil
	}
	known, err := rights.judge(ctx, rights.Own, rights.Last, pick)
	if err != nil {
		return "", err
	}
	mended, err := rights.mended(ctx, pick, rights.newest(pick, rights.Last), known,
		func(change string) bool {
			return rights.gaveWay(change) && !known.counts.has(rights.place[change])
		})
	if err != nil || mended == pick {
		return pick, err
	}
	more, err := rights.kept.Changed(ctx, pick, mended)
	if err != nil || len(more) == 0 {
		return pick, err
	}

	return mended, nil
}

// Who is the name of the device that signed a change, with the one that it quotes.
func (rights *Rights) Who(ctx context.Context, change string) (string, error) {
	err := rights.sign(ctx, []string{change})

	return rights.whose(change), err
}

// Writer is the name of the device that signed a change, by our state or else by the state of
// the change itself. It is none for one that is in neither.
func (rights *Rights) Writer(ctx context.Context, change string) (string, error) {
	err := rights.sign(ctx, []string{change})
	key := rights.signed[change]

	return cmp.Or(rights.states[rights.Last].name(key), rights.states[change].name(key)), err
}

// all is the name of each device that some put-outs come from.
func (rights *Rights) all(outs []removal) []string {
	names := make([]string, 0, len(outs))
	for _, out := range outs {
		names = append(names, rights.whose(out.change))
	}
	slices.Sort(names)

	return slices.Compact(names)
}

// before says whether a change comes after another one that held a key.
func (rights *Rights) before(change, key string) bool {
	others := slices.DeleteFunc(slices.Clone(rights.enters[key]), func(other string) bool {
		return other == change
	})
	if len(others) == 0 {
		return false
	}
	over := rights.over(change)

	return slices.ContainsFunc(others, func(other string) bool {
		return over.has(rights.place[other])
	})
}

// counting is which of the changes count while these put-outs are in force, and those of
// them that hold: one ends when a change that counts without that lets the device in again.
func (rights *Rights) counting(held set, changes []string, outs []removal) *verdict {
	found := &verdict{counts: rights.none(), holds: slices.Clone(outs), yields: rights.none()}
	seen := make(map[string]map[string]set)
	inside := rights.roots(held)
	heard := func(key string, place int) bool {
		return inside[key] && rights.sees(seen, inside, key, found.holds, place)
	}
	next := func(change string) bool {
		place := rights.place[change]
		if found.counts.has(place) || !rights.isHeard(change, held, heard) {
			return false
		}
		found.counts.add(place)
		for _, ended := range rights.speaks(change, found, inside) {
			delete(seen, ended)
		}

		return true
	}
	for more := true; more; {
		more = false
		for _, change := range changes {
			more = next(change) || more
		}
	}
	rights.yields(held, found, heard)

	return found
}

// ended is the put-outs without those that a change ends, which knows of them and lets the
// key in again.
func (rights *Rights) ended(outs []removal, change, key string) []removal {
	if !slices.ContainsFunc(outs, func(out removal) bool { return out.key == key }) {
		return outs
	}
	over := rights.over(change)

	return slices.DeleteFunc(outs, func(out removal) bool {
		return out.key == key && over.has(rights.place[out.change])
	})
}

// enter works out who is in by a change. One that writes no device has the state of its first
// parent, not a copy.
func (rights *Rights) enter(change string, wrote, keys map[string]string) {
	var before members
	if parents := rights.parents[change]; len(parents) > 0 {
		before = rights.states[parents[0]]
	}
	rights.states[change] = before
	if len(wrote) > 0 {
		rights.states[change] = before.after(wrote, keys)
	}
	for _, key := range rights.states[change] {
		if len(wrote) > 0 && !before.holds(key) {
			rights.enters[key] = append(rights.enters[key], change)
		}
	}
	rights.leave(change)
	rights.says[change] = rights.speech(change)
}

// first is each key that a change let in, where none that it comes from had it.
func (rights *Rights) first() []guest {
	var guests []guest
	for _, change := range rights.order {
		for _, key := range rights.lets(change) {
			if !rights.before(change, key) {
				guests = append(guests, guest{change: change, key: key})
			}
		}
	}

	return guests
}

// gaveWay says whether what a change quotes is here itself.
func (rights *Rights) gaveWay(change string) bool {
	_, here := rights.place[rights.quotes[change].Change]

	return here
}

// host is who let a key in, by the name that a state has for that one.
func (rights *Rights) host(state members, key string) string {
	const unknown = "a key that this folder does not know"

	host := ""
	for _, guest := range rights.guests {
		if guest.key == key && host != unknown {
			host = cmp.Or(state.name(rights.voice(guest.change)), unknown)
		}
	}

	return host
}

// isHeard says whether a change counts by who signed it, and by whom it quotes: as long as a
// change of that device would, and until the very change that it quotes is among these and
// speaks for itself.
func (rights *Rights) isHeard(
	change string,
	held set,
	heard func(key string, place int) bool,
) bool {
	if !heard(rights.signed[change], rights.place[change]) {
		return false
	}
	quote, isQuote := rights.quotes[change]
	if !isQuote {
		return true
	}
	place, here := rights.place[quote.Change]

	return heard(quote.Key, rights.place[change]) &&
		(!here || !held.has(place) || !heard(quote.Key, place))
}

// isOf says whether a change is of a device: signed by it, or by another in its name.
func (rights *Rights) isOf(change, key string) bool {
	return rights.signed[change] == key || rights.voice(change) == key
}

// isOver says whether a put-out that some changes knew of holds no more.
func (rights *Rights) isOver(over set, known *verdict) bool {
	return slices.ContainsFunc(rights.removals, func(out removal) bool {
		return over.has(rights.place[out.change]) && !slices.Contains(known.holds, out)
	})
}

// isOwn says whether a key puts itself out. That holds whatever else its change is worth: it
// harms nobody else.
func (rights *Rights) isOwn(out removal) bool { return rights.signed[out.change] == out.key }

// judge is what counts among these changes and all that they come from. It takes each
// put-out at its worst, then at its best: one that counts whatever the others are worth is
// good, one that does not count by the good ones alone is none, and so on with what is left.
// Those that are neither in the end wait for each other: they are open, and in force. That we
// are out ourselves we never believe: the owner writes here, and a thief may have said it.
func (rights *Rights) judge(
	ctx context.Context,
	key string,
	tips ...string,
) (*verdict, error) {
	name := key + " " + strings.Join(tips, " ")
	if known := rights.verdicts[name]; known != nil {
		return known, nil
	}
	held := rights.over(tips...)
	changes := rights.of(held)
	if err := rights.sign(ctx, rights.order); err != nil {
		return nil, err
	}

	outs := slices.DeleteFunc(slices.Clone(rights.removals), func(out removal) bool {
		return !held.has(rights.place[out.change]) || out.key == key
	})
	for {
		worst := rights.counting(held, changes, outs)
		good := func(out removal) bool {
			return rights.isOwn(out) || worst.counts.has(rights.place[out.change])
		}
		best := rights.counting(held, changes, slices.DeleteFunc(slices.Clone(outs),
			func(out removal) bool { return !good(out) }))
		left := slices.DeleteFunc(slices.Clone(outs), func(out removal) bool {
			return !rights.isOwn(out) && !best.counts.has(rights.place[out.change])
		})
		if len(left) == len(outs) {
			worst.open = slices.DeleteFunc(slices.Clone(outs), good)
			rights.verdicts[name] = worst

			return worst, nil
		}
		outs = left
	}
}

// keys is the key of each device that the changes wrote, by its object, and none for a file
// that this program does not read: who takes the state refuses it by its name.
func (rights *Rights) keys(
	ctx context.Context,
	written map[string]map[string]string,
) (map[string]string, error) {
	files := make(map[string]string)
	for _, wrote := range written {
		for file, object := range wrote {
			if object != "" {
				files[object] = file
			}
		}
	}
	contents, err := rights.kept.Blobs(ctx, slices.Sorted(maps.Keys(files)))
	if err != nil {
		return nil, err
	}

	keys := make(map[string]string, len(files))
	for object, file := range files {
		if one, readErr := device.Read(file, contents[object]); readErr == nil {
			keys[object] = Fingerprint(one.Signs)
		}
	}

	return keys, nil
}

// leave notes each key that a change puts out.
func (rights *Rights) leave(change string) {
	for _, parent := range rights.parents[change][:min(1, len(rights.parents[change]))] {
		for _, key := range rights.states[parent] {
			if rights.puts(change, key) {
				rights.removals = append(rights.removals, removal{change: change, key: key})
			}
		}
	}
}

// lets is each key that a change lets in: none of its parents held it. A state with no
// parent is what a machine held before its first meeting: it lets nobody in.
func (rights *Rights) lets(change string) []string {
	parents := rights.parents[change]
	if len(parents) == 0 {
		return nil
	}

	return slices.DeleteFunc(slices.Collect(maps.Values(rights.states[change])),
		func(key string) bool {
			return slices.ContainsFunc(parents, func(parent string) bool {
				return rights.states[parent].holds(key)
			})
		})
}

// mended is a change made again: some of the news are gone, and what a join of them took out
// is back in, when that counts after all. What a join took out is the same for all that one
// device made after the same words.
func (rights *Rights) mended(
	ctx context.Context,
	change string,
	news []string,
	known *verdict,
	isGone func(change string) bool,
) (string, error) {
	void := &history.Void{
		Back: make(map[string]*history.Out), Gone: make(map[string]bool),
		Parents: rights.parents, Place: rights.place,
	}
	joins := make(map[view][]string)
	for _, change := range news {
		if isGone(change) {
			void.Gone[change] = true
		} else if len(rights.parents[change]) > 1 {
			of := view{said: rights.says[change], key: rights.signed[change]}
			joins[of] = append(joins[of], change)
		}
	}
	for of, alike := range joins {
		if err := rights.takenOut(ctx, of.key, alike, known, void); err != nil {
			return "", err
		}
	}
	if len(void.Gone) == 0 && len(void.Back) == 0 {
		return change, nil
	}

	return rights.kept.Without(ctx, change, void)
}

// named is the name of the device whose word a change is, by its state or by the one before.
func (rights *Rights) named(change, key string) string {
	for _, state := range append([]string{change}, rights.parents[change]...) {
		if name := rights.states[state].name(key); name != "" {
			return name
		}
	}

	return "a device with no name"
}

// newest is what a change holds and the other does not, the newest first.
func (rights *Rights) newest(change, other string) []string {
	news := rights.of(rights.over(change).without(rights.over(other)))
	slices.Reverse(news)

	return news
}

// none is no change.
func (rights *Rights) none() set {
	return make(set, len(rights.order)/bits+1)
}

// of is the changes of a set, the oldest first.
func (rights *Rights) of(some set) []string {
	changes := make([]string, 0, len(rights.order))
	for at, change := range rights.order {
		if some.has(at) {
			changes = append(changes, change)
		}
	}

	return changes
}

// onSide is which of some changes were on the side of who made a join.
func (rights *Rights) onSide(join string, some set) set {
	if some.isNone() {
		return some
	}

	return some.both(rights.over(rights.parents[join][0]))
}

// once is the same one for the same words.
func (rights *Rights) once(words set) *said {
	name := fmt.Sprint(words)
	if rights.alike[name] == nil {
		rights.alike[name] = &said{words: words}
	}

	return rights.alike[name]
}

// out is some changes that a join took out.
func (rights *Rights) out(took set) *history.Out {
	out := &history.Out{Changes: make(map[string]bool)}
	for _, change := range rights.of(took) {
		out.Changes[change] = true
	}

	return out
}

// over is some changes and all that they come from.
func (rights *Rights) over(changes ...string) set {
	over := rights.none()
	next := slices.Clone(changes)
	for len(next) > 0 {
		one := next[len(next)-1]
		next = next[:len(next)-1]
		if at, known := rights.place[one]; known && !over.has(at) {
			over.add(at)
			next = append(next, rights.parents[one]...)
		}
	}

	return over
}

// puts says whether a change puts a key out: all its parents held it, and it does not. What a
// join leaves out of one parent alone is no word of its own: another change said it.
func (rights *Rights) puts(change, key string) bool {
	return !rights.states[change].holds(key) &&
		!slices.ContainsFunc(rights.parents[change], func(parent string) bool {
			return !rights.states[parent].holds(key)
		})
}

// rivals is the question that some put-outs leave to the owner, one of them among the news.
func (rights *Rights) rivals(known *verdict, news []string) error {
	for _, theirs := range known.open {
		place := slices.IndexFunc(known.open, func(ours removal) bool {
			return rights.isOf(theirs.change, ours.key)
		})
		if place < 0 || !slices.Contains(news, theirs.change) {
			continue
		}
		ours := known.open[place]
		rival := &RivalError{
			Ours: rights.whose(ours.change), OursOut: ours.change,
			Theirs: rights.whose(theirs.change), TheirsOut: theirs.change,
		}
		if !rights.isOf(ours.change, theirs.key) {
			rival.Circle = rights.all(known.open)
		}

		return rival
	}

	return nil
}

// roots is each key that needs no change to let it in: ours, and those that we knew at our
// beginning. But one that somebody let in is as good as that change, unless nobody had let in
// who did, and that was before our beginning: of those the owner was asked.
func (rights *Rights) roots(held set) map[string]bool {
	inside := map[string]bool{rights.Own: true}
	begun, known := rights.over(rights.First), make(map[string]bool)
	for _, guest := range rights.guests {
		place, host := rights.place[guest.change], rights.voice(guest.change)
		if !held.has(place) || host == guest.key {
			continue
		}
		if begun.has(place) && !known[host] {
			inside[guest.key] = true
		}
		known[guest.key] = true
	}
	for _, key := range slices.AppendSeq(slices.Clone(rights.Named),
		maps.Values(rights.states[rights.First])) {
		if !known[key] {
			inside[key] = true
		}
	}

	return inside
}

// sees says whether a change counts for all the put-outs of who signed it: each device that
// made one had seen it, or one that is in without it had. So a thief that puts itself out, or
// whose guest does, is no witness for itself. What they had seen is worked out once.
func (rights *Rights) sees(
	seen map[string]map[string]set,
	inside map[string]bool,
	key string,
	outs []removal,
	place int,
) bool {
	witnesses, asked := seen[key]
	if !asked {
		witnesses = rights.witnesses(key, outs)
		seen[key] = witnesses
	}

	every := true
	for witness, had := range witnesses {
		if had.has(place) && inside[witness] {
			return true
		}
		every = every && had.has(place)
	}

	return every
}

// sign reads who signed the changes, once for each.
func (rights *Rights) sign(ctx context.Context, changes []string) error {
	unread := slices.DeleteFunc(slices.Clone(changes), func(change string) bool {
		_, read := rights.signed[change]

		return read
	})
	if len(unread) == 0 {
		return nil
	}
	signs, err := rights.kept.Signs(ctx, unread)
	if err != nil {
		return err
	}
	for _, change := range unread {
		rights.signed[change] = signs[change]
	}

	return nil
}

// signedByOne is the first of the changes that a device which is in signed, while nobody was
// ever put out: whom that one let in is known once it is taken.
func (rights *Rights) signedByOne(changes []string) string {
	inside := slices.AppendSeq(append([]string{rights.Own}, rights.Named...),
		maps.Values(rights.states[rights.Last]))
	for _, change := range changes {
		if slices.Contains(inside, rights.signed[change]) {
			return change
		}
	}

	return ""
}

// speaks is what a change that counts says of others: whom it lets in, and that whom it puts
// out was in. It gives back each key whose put-outs it ended.
func (rights *Rights) speaks(change string, found *verdict, inside map[string]bool) []string {
	var ended []string
	for _, key := range rights.lets(change) {
		inside[key] = true
		before := len(found.holds)
		found.holds = rights.ended(found.holds, change, key)
		if len(found.holds) != before {
			ended = append(ended, key)
		}
	}
	for _, parent := range rights.parents[change][:min(1, len(rights.parents[change]))] {
		for _, key := range rights.states[parent] {
			if !rights.states[change].holds(key) && rights.puts(change, key) {
				inside[key] = true
			}
		}
	}

	return ended
}

// speech is the changes that say who is in among one and all that it comes from. Most say
// nothing of it, and have those of their parent.
func (rights *Rights) speech(change string) *said {
	all := &said{}
	for _, parent := range rights.parents[change] {
		one := rights.says[parent]
		switch {
		case one.words.covers(all.words):
			all = one
		case !all.words.covers(one.words):
			all = rights.once(all.words.with(one.words))
		default:
		}
	}
	_, isQuote := rights.quotes[change]
	left := len(rights.removals) > 0 && rights.removals[len(rights.removals)-1].change == change
	if !isQuote && !left && len(rights.lets(change)) == 0 {
		return all
	}
	rights.words++
	word := make(set, rights.words/bits+1)
	word.add(rights.words)

	return &said{words: all.words.with(word)}
}

// takenOut notes each change that did not count for the device that made some joins, all after
// the same words, and that counts now. So it does one that is gone now too, when it was on the
// side of that device: what it took out leaves an older word in its place, which is none of its
// own. What came in under the pick it never took out.
func (rights *Rights) takenOut(
	ctx context.Context,
	key string,
	joins []string,
	known *verdict,
	void *history.Void,
) error {
	over := rights.over(joins...)
	if len(void.Gone) == 0 && !rights.isOver(over, known) {
		return nil
	}
	then, err := rights.judge(ctx, key, joins...)
	if err != nil {
		return err
	}

	gone := rights.none()
	for change := range void.Gone {
		gone.add(rights.place[change])
	}
	hidden := over.without(then.counts)
	back, lost := hidden.both(known.counts), hidden.both(gone)
	same := make(map[string]*history.Out)
	for _, join := range joins {
		took := back.with(rights.onSide(join, lost))
		if took.isNone() {
			continue
		}
		name := fmt.Sprint(took)
		if same[name] == nil {
			same[name] = rights.out(took)
		}
		void.Back[join] = same[name]
	}

	return nil
}

// voice is the key of the device whose word a change is: who signed it, or whom it quotes.
// Nobody but this machine quotes this machine: here it would have no use, as its own changes
// are here.
func (rights *Rights) voice(change string) string {
	if quote, isQuote := rights.quotes[change]; isQuote && quote.Key != rights.Own {
		return quote.Key
	}

	return rights.signed[change]
}

// whose is the name of the device that signed a change, with the one that it quotes: another
// may have made that up.
func (rights *Rights) whose(change string) string {
	name := rights.named(change, rights.signed[change])
	if voice := rights.voice(change); voice != rights.signed[change] {
		return rights.named(change, voice) + " (as " + name + " says)"
	}

	return name
}

// witnesses is what each device that put a key out had seen by then, by who signed that. One
// that puts itself out is none, and who quotes another is none for what that one had seen: each
// such change stands alone.
func (rights *Rights) witnesses(key string, outs []removal) map[string]set {
	witnesses := make(map[string]set)
	for _, out := range outs {
		if out.key != key {
			continue
		}
		witness := rights.signed[out.change]
		if _, isQuote := rights.quotes[out.change]; isQuote || witness == key {
			witness = out.change
		}
		witnesses[witness] = rights.over(out.change).with(witnesses[witness])
	}

	return witnesses
}

// yields notes each quote that would count, if what it quotes did not itself.
func (rights *Rights) yields(
	held set,
	found *verdict,
	heard func(key string, place int) bool,
) {
	for change, quote := range rights.quotes {
		place := rights.place[change]
		if held.has(place) && !found.counts.has(place) &&
			heard(rights.signed[change], place) && heard(quote.Key, place) {
			found.yields.add(place)
		}
	}
}

// Fingerprint is how a signature names a public key of SSH, or nothing for no key.
func Fingerprint(key string) string {
	const parts = 2

	words := strings.Fields(key)
	if len(words) < parts {
		return ""
	}
	blob, err := base64.StdEncoding.DecodeString(words[1])
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(blob)

	return "SHA256:" + base64.RawStdEncoding.EncodeToString(sum[:])
}
