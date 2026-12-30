// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // The telling and the step end together, in sight of each other.
package installation

import (
	"context"
	"fmt"
	"sync"
	"time"
)

const goesOnFormat = `
Still at "%s", for %d min. When nothing above has moved for long, Ctrl+C stops it, and says
what the disk of the server holds.`

// still says each minute that a long step of a cloud server goes on: it may print nothing for
// long, and a server that answers can stand still for ever.
func (todo *job) still(long step) step {
	return step{name: long.name, run: func(ctx context.Context) error {
		ended := make(chan struct{})
		var telling sync.WaitGroup
		telling.Go(func() { todo.tellMinutes(long.name, ended) })
		defer func() {
			close(ended)
			telling.Wait()
		}()

		return long.run(ctx)
	}}
}

func (todo *job) tellMinutes(name string, ended <-chan struct{}) {
	minute := time.NewTicker(time.Minute)
	defer minute.Stop()

	for passed := 1; ; passed++ {
		select {
		case <-ended:
			return
		case <-minute.C:
			if todo.person.Say(fmt.Sprintf(goesOnFormat, name, passed)) != nil {
				return
			}
		}
	}
}
