// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Counts how often random pairs turn FuzzEveryWordIsTrue red, and whether each red one is of the
// cause: differences with fewer decimals than the runs. Copy it into results/ of a scratch copy:
//
//	START=30000000 MANY=6000000 LOST=1 go test -count=1 -v -run '^TestCountPairs$' ./results
//
// With LOST it reads only the results that have the cause, which is fast. Without it, it reads all
// the pairs, and shows that no other is red. It counts those that Read() takes. SEED=<n> of its
// output is the start of one result.
package results

import (
	"math/big"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
)

const countWorkers = 6

func environment(t *testing.T, name string) uint64 {
	t.Helper()

	number, err := strconv.ParseUint(os.Getenv(name), 10, 64)
	if err != nil {
		t.Skip(name + " is no number")
	}

	return number
}

func isPairs(content []byte) bool {
	from := &choices{bytes: content}
	from.below(3)
	from.below(3)
	from.conditions()

	return from.below(11) == 7
}

func hasTheCause(held *given) bool {
	first, second, most := held.Things[0].values(), held.Things[1].values(), 0

	for index := range min(len(first), len(second)) {
		places, _ := new(big.Rat).Sub(second[index], first[index]).FloatPrec()
		most = max(most, places)
	}

	return most < held.places()
}

func TestCountPairs(t *testing.T) {
	start, many := environment(t, "START"), environment(t, "MANY")
	onlyLost := os.Getenv("LOST") != ""

	total, lock, group := map[string]int{}, sync.Mutex{}, sync.WaitGroup{}

	add := func(name string) {
		lock.Lock()
		defer lock.Unlock()

		total[name]++
	}

	for worker := range uint64(countWorkers) {
		group.Go(func() {
			for index := worker; index < many; index += countWorkers {
				content := randomBytes(start + index)
				if !isPairs(content) {
					continue
				}

				whole := encoded(t, randomResult(content))

				lost := hasTheCause(decoded(t, whole))
				if onlyLost && !lost {
					continue
				}

				faults, tally := make([]string, 0), newCounts()

				for _, texts := range textsOf(t, whole, tally, nil) {
					for _, text := range texts {
						if text.fault != "" {
							faults = append(faults, text.fault)
						}
					}
				}

				if tally.held["refused"] > 0 {
					continue
				}

				add("taken, with the cause: " + strconv.FormatBool(lost))

				if len(faults) > 0 {
					add("red, with the cause: " + strconv.FormatBool(lost))
					t.Logf("SEED=%d %s", start+index, strings.Join(faults, "; "))
				}
			}
		})
	}

	group.Wait()
	t.Logf("of %d results: %v", many, total)
}
